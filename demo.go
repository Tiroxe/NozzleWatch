package main

// Mode démo : 15 imprimantes simulées, pour les captures d'écran et la présentation de l'appli.

import (
	"fmt"
	"math"
	"time"
)

type demoSim struct {
	start    time.Time
	duration float64 // secondes
	file     string
	fil      string
	color    string
	layers   int
	kind     string // running, pause, finish, idle, offline, failed
	nozzle   float64
	bed      float64
}

var demoStart = time.Now()

func demoPrinters() []*Printer {
	models := []string{"X1 Carbon", "P1S", "P2S", "A1", "A1 mini", "H2D", "X1E", "P1P"}
	files := []string{"Support casque", "Boîte modulaire", "Vase spirale", "Engrenage 40 dents", "Porte-clés logo", "Charnière renforcée",
		"Pot à crayons", "Figurine dragon", "Clip de câble x20", "Coque manette", "Lampe tressée", "Organiseur tiroir", "Plaque gravée", "Benchy", "Support casque audio"}
	if lang() == "en" {
		files = []string{"Headphone stand", "Modular box", "Spiral vase", "40-tooth gear", "Logo keychain", "Reinforced hinge",
			"Pencil cup", "Dragon figurine", "Cable clip x20", "Controller shell", "Braided lamp", "Drawer organizer", "Engraved plate", "Benchy", "Headset stand"}
	}
	fils := [][2]string{{"PLA", "#FF9016"}, {"PETG", "#0A2989"}, {"PLA", "#00AE42"}, {"ASA", "#1A1A1A"}, {"PLA", "#F2F2EC"}, {"TPU", "#C12E1F"}, {"PETG", "#8E9089"}, {"PLA", "#F5547C"}}
	kinds := []string{"running", "running", "running", "pause", "running", "finish", "running", "idle", "running", "offline", "running", "running", "failed", "running", "idle"}
	var out []*Printer
	for i := 0; i < 15; i++ {
		f := fils[i%len(fils)]
		d := &demoSim{start: demoStart.Add(-time.Duration((i*37)%180) * time.Minute), duration: float64(60+(i*53)%420) * 60,
			file: files[i], fil: f[0], color: f[1], layers: 120 + (i*97)%600, kind: kinds[i]}
		switch f[0] {
		case "PETG":
			d.nozzle, d.bed = 250, 70
		case "ASA":
			d.nozzle, d.bed = 260, 100
		case "TPU":
			d.nozzle, d.bed = 230, 45
		default:
			d.nozzle, d.bed = 220, 55
		}
		p := newPrinter(PrinterCfg{ID: fmt.Sprintf("demo%02d", i+1), Name: fmt.Sprintf(T("Imprimante %02d", "Printer %02d"), i+1), Model: models[i%len(models)], Enabled: true})
		p.demo = d
		out = append(out, p)
	}
	return out
}

func (d *demoSim) summary(p *Printer) map[string]any {
	el := time.Since(d.start).Seconds()
	pct := math.Mod(el/d.duration, 1)
	st := "RUNNING"
	switch d.kind {
	case "pause":
		st, pct = "PAUSE", 0.62
	case "finish":
		st, pct = "FINISH", 1
	case "failed":
		st, pct = "FAILED", 0.18
	case "idle":
		st = "IDLE"
	}
	w := math.Sin(el/3) * 0.8
	out := map[string]any{"id": p.Cfg.ID, "printer": p.Cfg.Name, "model": p.Cfg.Model, "enabled": true, "demo": true,
		"ok": d.kind != "offline", "error": "", "state": st, "percent": int(pct * 100), "name": d.file, "stage": "Impression",
		"layer": int(pct * float64(d.layers)), "layers": d.layers, "filament": d.fil, "color": d.color, "speed": 2,
		"remaining_sec": int((1 - pct) * d.duration), "nozzle": d.nozzle + w, "nozzle_target": d.nozzle, "bed": d.bed + w/3, "bed_target": d.bed}
	if i := int(p.Cfg.ID[len(p.Cfg.ID)-1]-'0') + int(p.Cfg.ID[len(p.Cfg.ID)-2]-'0')*10; i%3 != 0 {
		pal := [][2]string{{"PLA", "#FF9016"}, {"PETG", "#0A2989"}, {"PLA", "#00AE42"}, {"ASA", "#1A1A1A"}, {"PLA", "#F2F2EC"}, {"TPU", "#C12E1F"}, {"PETG", "#8E9089"}, {"PLA", "#F5547C"}}
		var trays []map[string]any
		for k := 0; k < 4; k++ {
			f := pal[(i+k*3)%len(pal)]
			t := map[string]any{"slot": k, "type": f[0], "color": f[1], "remain": (i*29 + k*41) % 100, "active": false, "empty": false}
			if k == 0 {
				t["type"], t["color"], t["active"] = d.fil, d.color, st == "RUNNING" || st == "PAUSE"
			}
			if (i+k)%7 == 3 {
				t = map[string]any{"slot": k, "type": "", "empty": true, "active": false}
			}
			trays = append(trays, t)
		}
		out["ams"] = []map[string]any{{"id": 0, "humidity": 18 + i%9, "temp": 24.5, "trays": trays}}
	}
	details(map[string]any{"cooling_fan_speed": "12", "big_fan1_speed": "6", "big_fan2_speed": "4", "heatbreak_fan_speed": "15", "spd_lvl": "2", "spd_mag": "100",
		"wifi_signal": "-48dBm", "nozzle_diameter": "0.4", "nozzle_type": "hardened_steel", "lights_report": []any{map[string]any{"node": "chamber_light", "mode": "on"}}}, out)
	out["ip"], out["serial"] = "192.168.1."+fmt.Sprint(100+len(p.Cfg.ID)), "DEMO"+p.Cfg.ID
	if d.kind == "failed" {
		out["hms"] = []string{"0300-1A00-0002-0001"}
	}
	if st == "RUNNING" || st == "PAUSE" {
		out["start_ts"] = time.Now().Unix() - int64(pct*d.duration)
	}
	if d.kind == "offline" {
		out["error"], out["state"] = "plus de nouvelles de l'imprimante", nil
	}
	if st == "IDLE" || st == "FINISH" {
		out["nozzle"], out["bed"], out["remaining_sec"] = 31.5+w, 28.2, 0
		if st == "IDLE" {
			out["name"], out["percent"], out["layer"] = "", 0, 0
		}
	}
	if st == "PAUSE" {
		out["stage"] = "Pause utilisateur"
	}
	return out
}

func (d *demoSim) temps() [][4]float64 {
	var out [][4]float64
	now := float64(time.Now().Unix())
	for i := 179; i >= 0; i-- {
		t := now - float64(i*10)
		w := math.Sin(t/40) * 1.2
		nz, bd := d.nozzle+w, d.bed+w/3
		if i > 160 { // chauffe au début de la fenêtre
			k := float64(179-i) / 19
			nz, bd = 30+(d.nozzle-30)*k, 28+(d.bed-28)*k
		}
		out = append(out, [4]float64{t, nz, bd, 31 + math.Sin(t/300)})
	}
	return out
}
