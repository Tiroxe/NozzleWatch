package main

// Serveur local : tableau de bord, overlay OBS générique, état JSON et API de réglages.

import (
	"bytes"
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"
)

//go:embed dashboard.html
var dashboardHTML []byte

//go:embed overlay.html
var overlayHTML []byte

//go:embed palettes.js
var palettesJS []byte

func palette() string { // à appeler avec cfgMu verrouillé
	if cfg.Palette != "" {
		return cfg.Palette
	}
	return "classique"
}

func cors(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Allow-Private-Network", "true")
	h.Set("Access-Control-Allow-Headers", "*")
	h.Set("Cache-Control", "no-store")
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

// Les modifications ne sont acceptées que depuis le tableau de bord (protection contre les sites web).
func allowed(w http.ResponseWriter, r *http.Request) bool {
	o := r.Header.Get("Origin")
	if r.Method != http.MethodPost || r.Header.Get("X-PM") != "1" || (o != "" && o != "http://"+addr && o != "http://localhost:8765" && o != "http://"+r.Host) {
		http.Error(w, T("refusé", "forbidden"), 403)
		return false
	}
	return true
}

func page(b []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		l := lang()
		if q := r.URL.Query().Get("lang"); langOK(q) {
			l = q
		}
		w.Write(bytes.Replace(b, []byte(`lang="fr"`), []byte(`lang="`+l+`"`), 1))
	}
}

//go:embed i18n.js
var i18nJS []byte

func decodeJSON(r *http.Request, v any) error {
	return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(v)
}

var mainMux *http.ServeMux

func serveWeb(ln net.Listener) {
	m := http.NewServeMux()
	mainMux = m
	registerAtelier(m)
	m.Handle("/cam/", camProxy())
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		page(dashboardHTML)(w, r)
	})
	m.HandleFunc("/overlay", page(overlayHTML))
	m.HandleFunc("/i18n.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Write(i18nJS)
	})
	m.HandleFunc("/palettes.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(palettesJS)
	})
	m.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) { // compatibilité : imprimante affichée dans OBS
		cors(w)
		if id := r.URL.Query().Get("id"); id != "" {
			for _, s := range allSummaries() {
				if s["id"] == id {
					writeJSON(w, s)
					return
				}
			}
		}
		writeJSON(w, obsSummary())
	})
	m.HandleFunc("/status/all", func(w http.ResponseWriter, r *http.Request) { cors(w); writeJSON(w, allSummaries()) })
	m.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		cfgMu.Lock()
		conf := map[string]any{"theme": cfg.Theme, "obs": cfg.OBSPrinter, "demo": cfg.Demo, "overlays": cfg.Overlays, "ntfy": cfg.Ntfy,
			"brand": brand, "cam": camAvailable(), "camApi": "http://" + camAPI, "camRtsp": "rtsp://" + camRTSP,
			"remote": cfg.Remote, "hasPin": cfg.PinHash != "", "atelier": atelierEnabled(), "palette": palette(), "server": serverMode, "win": runtime.GOOS == "windows",
			"watts": cfg.Watts, "kwh_price": cfg.KwhPrice, "kg_price": cfg.KgPrice,
			"lang": cfg.Lang, "langEff": langOf(cfg.Lang)}
		list := make([]map[string]any, 0, len(cfg.Printers))
		for _, p := range cfg.Printers {
			list = append(list, map[string]any{"id": p.ID, "name": p.Name, "model": p.Model, "ip": p.IP, "serial": p.Serial, "enabled": p.Enabled, "camera": p.Camera, "hasCode": p.Code != ""})
		}
		cfgMu.Unlock()
		logMu.Lock()
		lines := append([]string(nil), logLines...)
		logMu.Unlock()
		if len(lines) > 60 {
			lines = lines[len(lines)-60:]
		}
		conf["overlaysDir"], conf["startup"], conf["version"], conf["app"] = overlaysDir(), startupEnabled(), version, appName
		remMu.Lock()
		conf["remoteErr"], conf["remoteOn"] = remErr, remSrv != nil
		remMu.Unlock()
		conf["lan"] = lanURLs()
		conf["local"] = isLocal(r)
		writeJSON(w, map[string]any{"live": allSummaries(), "printers": list, "settings": conf, "log": lines})
	})
	m.HandleFunc("/api/discover", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(w, r) {
			return
		}
		writeJSON(w, map[string]any{"printers": discoverList()})
	})
	m.HandleFunc("/api/light", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(w, r) {
			return
		}
		var in struct {
			ID string
			On bool
		}
		if decodeJSON(r, &in) != nil {
			http.Error(w, "données invalides", 400)
			return
		}
		pmu.Lock()
		var pr *Printer
		for _, p := range printers {
			if p.Cfg.ID == in.ID {
				pr = p
			}
		}
		pmu.Unlock()
		if pr == nil {
			http.NotFound(w, r)
			return
		}
		if err := pr.Light(in.On); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	})
	m.HandleFunc("/api/printer", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(w, r) {
			return
		}
		var in struct {
			ID, Name, Model, IP, Serial, Code string
			Enabled, Camera                   bool
			Delete                            bool
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			http.Error(w, T("données invalides", "invalid data"), 400)
			return
		}
		// Nouveau code saisi : on le fait vérifier par l'imprimante. Seul un refus du code bloque
		// l'enregistrement (une imprimante éteinte doit pouvoir être ajoutée quand même).
		if !in.Delete && strings.TrimSpace(in.Code) != "" && strings.TrimSpace(in.IP) != "" {
			var ae authError
			if err := checkCode(strings.TrimSpace(in.IP), strings.TrimSpace(in.Code)); errors.As(err, &ae) {
				http.Error(w, T("Code d'accès refusé par l'imprimante. Vérifie-le sur son écran : Paramètres → LAN uniquement → Code d'accès. Il change quand le mode LAN est réactivé.", "Access code refused by the printer. Check it on its screen: Settings → LAN only → Access code. It changes when LAN mode is re-enabled."), 409)
				return
			}
		}
		cfgMu.Lock()
		if in.Delete {
			out := cfg.Printers[:0]
			for _, p := range cfg.Printers {
				if p.ID != in.ID {
					out = append(out, p)
				}
			}
			cfg.Printers = out
			if cfg.OBSPrinter == in.ID {
				cfg.OBSPrinter = ""
			}
			logf("%s", T("Imprimante supprimée", "Printer removed"))
		} else {
			in.Name, in.IP, in.Serial = strings.TrimSpace(in.Name), strings.TrimSpace(in.IP), strings.ToUpper(strings.TrimSpace(in.Serial))
			if in.Name == "" || in.IP == "" || in.Serial == "" {
				cfgMu.Unlock()
				http.Error(w, T("Nom, IP et numéro de série sont obligatoires.", "Name, IP and serial number are required."), 400)
				return
			}
			found := false
			for i := range cfg.Printers {
				if cfg.Printers[i].ID == in.ID && in.ID != "" {
					c := &cfg.Printers[i]
					c.Name, c.Model, c.IP, c.Serial, c.Enabled, c.Camera = in.Name, in.Model, in.IP, in.Serial, in.Enabled, in.Camera
					if strings.TrimSpace(in.Code) != "" {
						c.Code = strings.TrimSpace(in.Code)
					}
					found = true
				}
			}
			if !found {
				if strings.TrimSpace(in.Code) == "" {
					cfgMu.Unlock()
					http.Error(w, T("Le code d'accès est obligatoire pour une nouvelle imprimante.", "The access code is required for a new printer."), 400)
					return
				}
				p := PrinterCfg{ID: newID(), Name: in.Name, Model: in.Model, IP: in.IP, Serial: in.Serial, Code: strings.TrimSpace(in.Code), Enabled: true, Camera: in.Camera}
				cfg.Printers = append(cfg.Printers, p)
				if cfg.OBSPrinter == "" {
					cfg.OBSPrinter = p.ID
				}
			}
			logf(T("Imprimante enregistrée : %s (%s)", "Printer saved: %s (%s)"), in.Name, in.IP)
		}
		err := saveConfig()
		cfgMu.Unlock()
		if err != nil {
			http.Error(w, "enregistrement impossible : "+err.Error(), 500)
			return
		}
		rebuild()
		writeJSON(w, map[string]any{"ok": true})
	})
	m.HandleFunc("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(w, r) {
			return
		}
		var in map[string]json.RawMessage
		json.NewDecoder(r.Body).Decode(&in)
		need, needRemote := false, false
		if !isLocal(r) { // réglages sensibles : seulement depuis le PC
			for _, k := range []string{"pin", "remote", "overlays", "startup"} {
				delete(in, k)
			}
		}
		cfgMu.Lock()
		if v, ok := in["theme"]; ok {
			json.Unmarshal(v, &cfg.Theme)
		}
		if v, ok := in["palette"]; ok {
			json.Unmarshal(v, &cfg.Palette)
		}
		if v, ok := in["lang"]; ok {
			old := lang()
			json.Unmarshal(v, &cfg.Lang)
			if !langOK(cfg.Lang) {
				cfg.Lang = ""
			}
			setLang(cfg.Lang)
			if cfg.Demo && lang() != old {
				need = true // noms des imprimantes de démo
			}
		}
		for k, dst := range map[string]*float64{"watts": &cfg.Watts, "kwh_price": &cfg.KwhPrice, "kg_price": &cfg.KgPrice} {
			if v, ok := in[k]; ok {
				var x float64
				if json.Unmarshal(v, &x) == nil && x >= 0 {
					*dst = x
				}
			}
		}
		if v, ok := in["obs"]; ok {
			json.Unmarshal(v, &cfg.OBSPrinter)
		}
		if v, ok := in["overlays"]; ok {
			json.Unmarshal(v, &cfg.Overlays)
		}
		if v, ok := in["pin"]; ok {
			var pin string
			json.Unmarshal(v, &pin)
			pin = strings.TrimSpace(pin)
			if len(pin) < 4 || len(pin) > 12 || strings.Trim(pin, "0123456789") != "" {
				cfgMu.Unlock()
				writeJSON(w, map[string]any{"ok": false, "error": T("Le code PIN doit faire 4 à 12 chiffres.", "The PIN must be 4 to 12 digits.")})
				return
			}
			ensureSecret()
			cfg.PinHash = pinHash(pin, cfg.Secret)
			needRemote = true
		}
		if v, ok := in["remote"]; ok {
			json.Unmarshal(v, &cfg.Remote)
			needRemote = true
		}
		if v, ok := in["ntfy"]; ok {
			json.Unmarshal(v, &cfg.Ntfy)
			cfg.Ntfy = strings.TrimSpace(cfg.Ntfy)
		}
		if v, ok := in["demo"]; ok {
			json.Unmarshal(v, &cfg.Demo)
			need = true
		}
		saveConfig()
		cfgMu.Unlock()
		var err error
		if v, ok := in["startup"]; ok {
			var on bool
			json.Unmarshal(v, &on)
			err = setStartup(on)
		}
		if _, ok := in["ntfyTest"]; ok {
			cfgMu.Lock()
			t := cfg.Ntfy
			cfgMu.Unlock()
			if t == "" {
				err = errors.New(T("indique d'abord un sujet", "enter a topic first"))
			} else {
				err = sendNtfy(t, "Test "+appName, T("Les notifications arrivent bien sur ton téléphone 👍", "Notifications reach your phone 👍"), "tada")
			}
		}
		if _, ok := in["reconnect"]; ok {
			need = true
		}
		if need {
			rebuild()
		}
		if needRemote {
			remoteApply(mainMux)
		}
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	})
	m.HandleFunc("/api/detail", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		pmu.Lock()
		var pr *Printer
		for _, p := range printers {
			if p.Cfg.ID == id {
				pr = p
			}
		}
		pmu.Unlock()
		if pr == nil {
			http.NotFound(w, r)
			return
		}
		jobs := []Job{}
		for _, j := range historyList() {
			if j.PrinterID == id {
				jobs = append(jobs, j)
			}
		}
		writeJSON(w, map[string]any{"live": pr.Summary(), "temps": pr.Temps(), "jobs": withElec(jobs), "stats": historyStats(jobs)})
	})
	go remoteApply(m)
	m.HandleFunc("/api/jobs/grams", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(w, r) {
			return
		}
		var in struct {
			ID     string
			Grams  float64
			Source string
		}
		if decodeJSON(r, &in) != nil {
			http.Error(w, T("données invalides", "invalid data"), 400)
			return
		}
		src := "manuel"
		if in.Source == "piece" {
			src = "piece"
		}
		if err := setJobGrams(in.ID, in.Grams, src); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	})
	m.HandleFunc("/api/jobs/result", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(w, r) {
			return
		}
		var in struct{ ID, Result string }
		if decodeJSON(r, &in) != nil {
			http.Error(w, T("données invalides", "invalid data"), 400)
			return
		}
		if err := setJobResult(in.ID, in.Result); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	})
	m.HandleFunc("/api/history", func(w http.ResponseWriter, r *http.Request) {
		list := historyList()
		writeJSON(w, map[string]any{"jobs": withElec(list), "stats": historyStats(list)})
	})
	m.HandleFunc("/history.csv", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="`+T("historique-impressions", "print-history")+`.csv"`)
		cw := csv.NewWriter(w)
		en := lang() == "en"
		if !en {
			cw.Comma = ';'
		}
		df := "02/01/2006 15:04"
		if en {
			df = "2006-01-02 15:04"
		} else if lang() == "de" {
			df = "02.01.2006 15:04"
		}
		dec := func(v float64, p int) string {
			x := strconv.FormatFloat(v, 'f', p, 64)
			if en {
				return x
			}
			return strings.Replace(x, ".", ",", 1)
		}
		w.Write([]byte("\ufeff"))
		cw.Write([]string{T("Fin", "End"), T("Début", "Start"), T("Imprimante", "Printer"), T("Fichier", "File"), T("Durée (min)", "Duration (min)"), T("Résultat", "Result"), T("Progression %", "Progress %"), T("Couches", "Layers"), T("Filaments", "Filaments"), T("Électricité (kWh)", "Electricity (kWh)"), T("Coût électricité (€)", "Electricity cost (€)"), T("Filament (g)", "Filament (g)"), T("Coût filament (€)", "Filament cost (€)"), T("Coût de revient (€)", "Total cost (€)")})
		res := map[string]string{"ok": T("Réussie", "Success"), "failed": T("Échouée", "Failed"), "cancelled": T("Annulée", "Cancelled")}
		for _, j := range withElec(filterJobs(historyList(), r)) {
			var fs []string
			for _, f := range j.Filaments {
				fs = append(fs, f.Type+" "+f.Color)
			}
			cw.Write([]string{time.Unix(j.End, 0).Format(df), time.Unix(j.Start, 0).Format(df), j.Printer, j.Name,
				strconv.FormatInt(j.Duration/60, 10), res[j.Result], strconv.Itoa(j.Percent), strconv.Itoa(j.Layers), strings.Join(fs, ", "),
				dec(j.Kwh, 3), dec(j.Cost, 2),
				dec(j.Grams, 1), dec(j.FilCost, 2),
				dec(j.FilCost+j.Cost, 2)})
		}
		cw.Flush()
	})
	m.HandleFunc("/api/events", eventsHandler)
	m.HandleFunc("/api/nas-update", nasUpdateHandler)
	m.HandleFunc("/obs/", func(w http.ResponseWriter, r *http.Request) { // overlays OBS servis par l'appli (version NAS)
		d := overlaysDir()
		if d == "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		http.StripPrefix("/obs/", http.FileServer(http.Dir(d))).ServeHTTP(w, r)
	})
	var h http.Handler = m
	if serverMode {
		public := func(p string) bool {
			return p == "/status" || p == "/status/all" || p == "/api/events" || p == "/api/nas-update" || p == "/overlay" || p == "/palettes.js" || p == "/i18n.js" || p == "/manifest.webmanifest" || p == "/sw.js" || p == "/favicon.ico" || p == "/favicon.png" || p == "/apple-touch-icon.png" || strings.HasPrefix(p, "/icon-") || strings.HasPrefix(p, "/obs/") || strings.HasPrefix(p, "/cam/")
		}
		h = authHandler(m, public, true)
	}
	(&http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}).Serve(ln)
}

// isLocal : requête arrivée par le port réservé à ce PC (pas par l'accès téléphone).
func isLocal(r *http.Request) bool {
	if serverMode { // version NAS : la connexion par PIN a déjà été vérifiée
		return true
	}
	a, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	return ok && strings.HasSuffix(a.String(), ":8765")
}

// filterJobs : impressions d'une imprimante (?printer=) et/ou d'une période (?from=&to=, secondes Unix).
func filterJobs(list []Job, r *http.Request) []Job {
	q := r.URL.Query()
	pr := q.Get("printer")
	from, _ := strconv.ParseInt(q.Get("from"), 10, 64)
	to, _ := strconv.ParseInt(q.Get("to"), 10, 64)
	if pr == "" && from == 0 && to == 0 {
		return list
	}
	out := make([]Job, 0, len(list))
	for _, j := range list {
		if (pr == "" || j.Printer == pr) && (from == 0 || j.End >= from) && (to == 0 || j.End < to) {
			out = append(out, j)
		}
	}
	return out
}
