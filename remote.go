package main

// Accès depuis le téléphone : second port (8766) ouvert sur le réseau, protégé par un code PIN.
// Le port 8765 reste réservé à ce PC (OBS, overlays) et ne demande rien.

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"time"
)

const remotePort = "8766"

var (
	remMu     sync.Mutex
	remSrv    *http.Server
	remErr    string
	loginMu   sync.Mutex
	loginFail []time.Time
)

func pinHash(pin, salt string) string {
	h := sha256.Sum256([]byte(salt + ":" + pin))
	return hex.EncodeToString(h[:])
}

func authToken() string { // change si le PIN change
	cfgMu.Lock()
	defer cfgMu.Unlock()
	m := hmac.New(sha256.New, []byte(cfg.Secret))
	m.Write([]byte(cfg.PinHash))
	return hex.EncodeToString(m.Sum(nil))
}

func ensureSecret() { // à appeler avec cfgMu verrouillé
	if cfg.Secret == "" {
		b := make([]byte, 32)
		rand.Read(b)
		cfg.Secret = hex.EncodeToString(b)
	}
}

func lanURLs() []map[string]string {
	var out []map[string]string
	addrs, _ := net.InterfaceAddrs()
	_, ts, _ := net.ParseCIDR("100.64.0.0/10")
	for _, a := range addrs {
		ip, _, err := net.ParseCIDR(a.String())
		if err != nil || ip.To4() == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
			continue
		}
		kind := "wifi"
		if ts.Contains(ip) {
			kind = "tailscale"
		} else if !ip.IsPrivate() {
			continue
		}
		out = append(out, map[string]string{"url": "http://" + ip.String() + ":" + remotePort, "kind": kind})
	}
	return out
}

const loginHTML = `<!DOCTYPE html><html lang="__LANG__"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>__L0__</title>
<style>body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;background:#0d0c0b;color:#f4ebdd;font:16px "Segoe UI",system-ui,sans-serif}
form{background:#171513;border:1px solid #34302b;border-radius:16px;padding:28px;width:min(340px,90vw);display:flex;flex-direction:column;gap:14px;text-align:center}
h1{margin:0;font-size:20px;letter-spacing:1px}p{margin:0;color:#9a9189;font-size:14px}input{font-size:28px;letter-spacing:10px;text-align:center;padding:12px;border-radius:10px;border:1px solid #34302b;background:#221f1c;color:#f4ebdd}
button{font-size:16px;padding:12px;border-radius:10px;border:0;background:#ff6b1a;color:#fff;font-weight:700}.e{color:#ff5a5a;min-height:18px}</style></head><body>
<form id="f"><h1>__APP__</h1><p>__L1__</p><input id="p" type="password" inputmode="numeric" autocomplete="current-password" autofocus><div class="e" id="e"></div><button>__L2__</button></form>
<script>f.onsubmit=async e=>{e.preventDefault();const r=await fetch("/api/login",{method:"POST",headers:{"Content-Type":"application/json","X-PM":"1"},body:JSON.stringify({pin:p.value})});
if(r.ok)location.href="/";else{document.getElementById("e").textContent=r.status==429?"__L3__":"__L4__";p.value="";}}</script></body></html>`

func remoteHandler(m *http.ServeMux) http.Handler { return authHandler(m, nil, false) }

// authHandler : connexion par code PIN. public : chemins ouverts sans code (overlays OBS).
// lanWithoutPin : tant qu'aucun PIN n'est choisi, le réseau local entre librement (pour le choisir).
func authHandler(m *http.ServeMux, public func(string) bool, lanWithoutPin bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if public != nil && public(r.URL.Path) {
			m.ServeHTTP(w, r)
			return
		}
		if lanWithoutPin {
			cfgMu.Lock()
			noPin := cfg.PinHash == ""
			cfgMu.Unlock()
			if noPin && privateClient(r) {
				m.ServeHTTP(w, r)
				return
			}
		}
		switch r.URL.Path {
		case "/login":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(strings.NewReplacer("__APP__", appName, "__LANG__", lang(), "__L0__", T("Connexion", "Sign in"),
				"__L1__", T("Code PIN de l'appli", "App PIN code"), "__L2__", T("Entrer", "Enter"),
				"__L3__", T("Trop d'essais, attends une minute.", "Too many attempts, wait a minute."), "__L4__", T("Code incorrect.", "Wrong code.")).Replace(loginHTML)))
			return
		case "/api/login":
			if r.Method != http.MethodPost || r.Header.Get("X-PM") != "1" {
				http.Error(w, T("refusé", "forbidden"), 403)
				return
			}
			loginMu.Lock()
			var recent []time.Time
			for _, t := range loginFail {
				if time.Since(t) < time.Minute {
					recent = append(recent, t)
				}
			}
			loginFail = recent
			if len(recent) >= 5 {
				loginMu.Unlock()
				http.Error(w, "trop d'essais", 429)
				return
			}
			loginMu.Unlock()
			var in struct{ Pin string }
			decodeJSON(r, &in)
			cfgMu.Lock()
			ok := cfg.PinHash != "" && hmac.Equal([]byte(pinHash(strings.TrimSpace(in.Pin), cfg.Secret)), []byte(cfg.PinHash))
			cfgMu.Unlock()
			if !ok {
				loginMu.Lock()
				loginFail = append(loginFail, time.Now())
				loginMu.Unlock()
				logf(T("Accès téléphone : code refusé (%s)", "Remote access: wrong PIN (%s)"), r.RemoteAddr)
				http.Error(w, "code incorrect", 401)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "pm_auth", Value: authToken(), Path: "/", MaxAge: 365 * 86400, HttpOnly: true, SameSite: http.SameSiteStrictMode})
			logf(T("Accès téléphone : connexion depuis %s", "Remote access: login from %s"), r.RemoteAddr)
			writeJSON(w, map[string]any{"ok": true})
			return
		}
		c, err := r.Cookie("pm_auth")
		if err != nil || !hmac.Equal([]byte(c.Value), []byte(authToken())) {
			if strings.HasPrefix(r.URL.Path, "/api/") || r.Method != http.MethodGet {
				http.Error(w, "connexion requise", 401)
				return
			}
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		m.ServeHTTP(w, r)
	})
}

func privateClient(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	_, ts, _ := net.ParseCIDR("100.64.0.0/10")
	return ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ts.Contains(ip))
}

func remoteApply(m *http.ServeMux) {
	if serverMode {
		return
	}
	cfgMu.Lock()
	on := cfg.Remote && cfg.PinHash != ""
	cfgMu.Unlock()
	remMu.Lock()
	defer remMu.Unlock()
	if !on {
		if remSrv != nil {
			remSrv.Close()
			remSrv = nil
			logf("%s", T("Accès téléphone désactivé", "Remote access disabled"))
		}
		remErr = ""
		return
	}
	if remSrv != nil {
		return
	}
	ln, err := net.Listen("tcp", ":"+remotePort)
	if err != nil {
		remErr = err.Error()
		logf(T("Accès téléphone impossible : %v", "Remote access failed: %v"), err)
		return
	}
	remErr = ""
	remSrv = &http.Server{Handler: remoteHandler(m), ReadHeaderTimeout: 10 * time.Second}
	go remSrv.Serve(ln)
	logf(T("Accès téléphone activé (port %s)", "Remote access enabled (port %s)"), remotePort)
}

// /cam/ : relais caméra accessible aussi depuis le téléphone (même origine que l'appli).
func camProxy() http.Handler {
	u, _ := url.Parse("http://" + camAPI)
	p := httputil.NewSingleHostReverseProxy(u)
	p.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		http.Error(w, T("caméra indisponible", "camera unavailable"), 502)
	}
	return http.StripPrefix("/cam", p)
}
