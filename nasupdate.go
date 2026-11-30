package main

// Mises à jour de la version NAS envoyées depuis le PC : le fichier « update-nas » déposé dans le dossier
// de l'appli du PC est transmis au NAS, signé avec le secret commun aux deux configs.

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func signBody(b []byte) string {
	cfgMu.Lock()
	k := cfg.Secret
	cfgMu.Unlock()
	m := hmac.New(sha256.New, []byte(k))
	m.Write(b)
	return hex.EncodeToString(m.Sum(nil))
}

// côté NAS
func nasUpdateHandler(w http.ResponseWriter, r *http.Request) {
	cfgMu.Lock()
	noSecret := cfg.Secret == ""
	cfgMu.Unlock()
	if !serverMode || r.Method != http.MethodPost || noSecret {
		http.Error(w, T("refusé", "forbidden"), 403)
		return
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 60<<20))
	if err != nil || len(b) < 1<<20 {
		http.Error(w, "fichier invalide", 400)
		return
	}
	if !hmac.Equal([]byte(r.Header.Get("X-PM-Sign")), []byte(signBody(b))) {
		logf(T("Mise à jour refusée : signature incorrecte (%s)", "Update rejected: bad signature (%s)"), r.RemoteAddr)
		http.Error(w, "signature incorrecte", 403)
		return
	}
	tmp := filepath.Join(exeDir, "update.tmp")
	if err := os.WriteFile(tmp, b, 0755); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	os.Rename(tmp, filepath.Join(exeDir, "update"))
	logf(T("Mise à jour reçue du PC (%d Mo)", "Update received from the PC (%d MB)"), len(b)>>20)
	writeJSON(w, map[string]any{"ok": true})
}

// côté PC (mode notifications)
func nasUpdateForwarder(nas string) {
	path := filepath.Join(exeDir, "update-nas")
	var last int64 = -1
	for {
		time.Sleep(6 * time.Second)
		st, err := os.Stat(path)
		if err != nil {
			last = -1
			continue
		}
		if st.Size() != last {
			last = st.Size()
			continue
		}
		b, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		req, _ := http.NewRequest(http.MethodPost, nas+"/api/nas-update", bytes.NewReader(b))
		req.Header.Set("X-PM-Sign", signBody(b))
		c := http.Client{Timeout: 2 * time.Minute}
		r, err := c.Do(req)
		if err != nil {
			logf(T("Envoi de la mise à jour au serveur impossible : %v", "Sending the update to the server failed: %v"), err)
			time.Sleep(time.Minute)
			continue
		}
		r.Body.Close()
		if r.StatusCode == 200 {
			os.Rename(path, path+".envoye")
			logf("%s", T("Mise à jour envoyée au serveur", "Update sent to the server"))
		} else {
			logf(T("Mise à jour refusée par le serveur : %s", "Update rejected by the server: %s"), r.Status)
			os.Rename(path, path+".refusee")
		}
		last = -1
	}
}
