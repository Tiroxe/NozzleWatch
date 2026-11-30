package main

// Réglages de l'appli : config.json à côté de l'exe. Les codes d'accès y sont chiffrés.

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type AppConfig struct {
	Printers   []PrinterCfg `json:"printers"`
	Theme      string       `json:"theme"`       // "dark" ou "light"
	OBSPrinter string       `json:"obs_printer"` // imprimante affichée dans OBS (live.js / overlay)
	Overlays   string       `json:"overlays"`    // dossier où écrire live.js (vide = automatique)
	Demo       bool         `json:"demo"`
	Lang       string       `json:"lang"` // "fr", "en" ou vide (automatique)
	Schema     int          `json:"schema"`
	Ntfy       string       `json:"ntfy"`          // sujet ntfy (notifications téléphone)
	Shortcut   string       `json:"shortcut"`      // exe pour lequel le raccourci bureau a été créé
	Palette    string       `json:"palette"`       // thème de couleurs (nuit, foret, ardoise, prune, sable, classique)
	NAS        string       `json:"nas,omitempty"` // adresse de l'appli sur un serveur (NAS) : ce PC passe en mode « notifications seulement »
	Remote     bool         `json:"remote"`        // accès téléphone (port 8766)
	PinHash    string       `json:"pin_hash"`      // code PIN haché
	Secret     string       `json:"secret"`        // secret commun PC / serveur (cookie PIN, mises à jour signées)
	Watts      float64      `json:"watts"`         // consommation moyenne d'une imprimante pendant l'impression (W)
	KwhPrice   float64      `json:"kwh_price"`     // prix du kWh (€)
	KgPrice    float64      `json:"kg_price"`      // prix d'achat du filament (€/kg)
}

var (
	cfgMu   sync.Mutex
	cfg     AppConfig
	cfgPath string
)

func newID() string { b := make([]byte, 4); rand.Read(b); return hex.EncodeToString(b) }

func loadConfig() {
	cfg = AppConfig{Theme: "dark"}
	if b, err := os.ReadFile(cfgPath); err == nil {
		json.Unmarshal(b, &cfg)
	} else {
		migrateIni() // première ouverture : reprise d'un ancien bambu.ini s'il existe
	}
	setLang(cfg.Lang)
	for i := range cfg.Printers {
		if cfg.Printers[i].CodeEnc != "" {
			if raw, err := base64.StdEncoding.DecodeString(cfg.Printers[i].CodeEnc); err == nil {
				if pt, err := unprotect(raw); err == nil {
					cfg.Printers[i].Code = string(pt)
				}
			}
		}
	}
	if cfg.Theme == "" {
		cfg.Theme = "dark"
	}
	if cfg.Schema < 2 { // v2.1 : caméra activée d'office sur les modèles compatibles
		for i := range cfg.Printers {
			cfg.Printers[i].Camera = camModel(cfg.Printers[i].Model)
		}
		cfg.Schema = 2
		cfgMu.Lock()
		saveConfig()
		cfgMu.Unlock()
	}
}

// saveConfig : à appeler avec cfgMu verrouillé.
func saveConfig() error {
	for i := range cfg.Printers {
		if cfg.Printers[i].Code != "" {
			if enc, err := protect([]byte(cfg.Printers[i].Code)); err == nil {
				cfg.Printers[i].CodeEnc = base64.StdEncoding.EncodeToString(enc)
			}
		}
	}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	tmp := cfgPath + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, cfgPath)
}

func migrateIni() {
	f, err := os.Open(filepath.Join(exeDir, "bambu.ini"))
	if err != nil {
		return
	}
	defer f.Close()
	p := PrinterCfg{ID: newID(), Name: T("Imprimante 1", "Printer 1"), Model: "P2S", Enabled: true, Camera: true}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(sc.Text()), "\ufeff"), "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "ip":
			p.IP = v
		case "serie":
			p.Serial = strings.ToUpper(v)
		case "code":
			p.Code = v
		}
	}
	if p.IP != "" && p.Serial != "" {
		cfg.Printers = append(cfg.Printers, p)
		cfg.OBSPrinter = p.ID
		cfgMu.Lock()
		saveConfig()
		cfgMu.Unlock()
	}
}
