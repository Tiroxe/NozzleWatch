package main

// Coûts : électricité et filament, calculés à partir de trois réglages (Réglages > Coûts).

import (
	"embed"
	"encoding/json"
	"errors"
	"net/http"
)

type calcCfg struct {
	Kw  float64 // puissance moyenne (kW)
	Kwh float64 // prix du kWh (€)
	Kg  float64 // prix du filament (€/kg)
}

func calcParams() (c calcCfg, ok bool) {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	c = calcCfg{Kw: cfg.Watts / 1000, Kwh: cfg.KwhPrice, Kg: cfg.KgPrice}
	return c, c.Kg > 0 || (c.Kw > 0 && c.Kwh > 0)
}

func (c calcCfg) kgPrice() float64 { return c.Kg }

func elecParams() (kw, price float64, ok bool) {
	c, _ := calcParams()
	if c.Kw <= 0 || c.Kwh <= 0 {
		return 0, 0, false
	}
	return c.Kw, c.Kwh, true
}

func atelierEnabled() bool { return false }

func jsonNum(v int64) string { b, _ := json.Marshal(v); return string(b) }

var errNotFound = errors.New("impression introuvable")

func registerAtelier(m *http.ServeMux) { registerWebApp(m) }

//go:embed web/icons
var webIcons embed.FS

const webManifest = `{"name":"Print Monitor","short_name":"Print Monitor","start_url":"/","scope":"/","display":"standalone",
"background_color":"#0f1115","theme_color":"#0f1115","icons":[{"src":"/icon-192.png","sizes":"192x192","type":"image/png"},
{"src":"/icon-512.png","sizes":"512x512","type":"image/png"},{"src":"/icon-maskable.png","sizes":"512x512","type":"image/png","purpose":"maskable"}]}`

// Service worker minimal : nécessaire pour que le navigateur propose « Installer l'appli » (en HTTPS).
const serviceWorker = `self.addEventListener("install",e=>self.skipWaiting());self.addEventListener("activate",e=>self.clients.claim());self.addEventListener("fetch",()=>{});`

func registerWebApp(m *http.ServeMux) {
	for _, n := range []string{"icon-192.png", "icon-512.png", "icon-maskable.png", "apple-touch-icon.png", "favicon.png"} {
		n := n
		m.HandleFunc("/"+n, func(w http.ResponseWriter, r *http.Request) {
			b, err := webIcons.ReadFile("web/icons/" + n)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Cache-Control", "max-age=86400")
			w.Write(b)
		})
	}
	m.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/favicon.png", http.StatusFound) })
	m.HandleFunc("/manifest.webmanifest", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/manifest+json")
		w.Write([]byte(webManifest))
	})
	m.HandleFunc("/sw.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		w.Write([]byte(serviceWorker))
	})
}
