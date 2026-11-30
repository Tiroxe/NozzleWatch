package main

// Historique des impressions : enregistré dans history.json à côté de l'exe.

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Fil struct {
	Type  string `json:"type"`
	Color string `json:"color"`
}

type Job struct {
	ID        string             `json:"id"`
	PrinterID string             `json:"printer_id"`
	Printer   string             `json:"printer"`
	Name      string             `json:"name"`
	Start     int64              `json:"start"`
	End       int64              `json:"end"`
	Duration  int64              `json:"duration"` // secondes
	Result    string             `json:"result"`   // ok, failed, cancelled
	Layers    int                `json:"layers"`
	Percent   int                `json:"percent"`
	Filaments []Fil              `json:"filaments"`
	Linked    string             `json:"linked,omitempty"`
	Partial   bool               `json:"partial,omitempty"` // début non vu par l'appli : durée estimée
	V         int                `json:"v,omitempty"`
	Source    string             `json:"source,omitempty"`
	Grams     float64            `json:"grams,omitempty"`      // filament utilisé (g)
	GramsSrc  string             `json:"grams_src,omitempty"`  // ams (relevé des bobines), manuel
	AmsStart  map[string]float64 `json:"ams_start,omitempty"`  // % restant de chaque bobine au début
	AmsLast   map[string]float64 `json:"ams_last,omitempty"`   // % restant au dernier relevé
	AmsWeight map[string]float64 `json:"ams_weight,omitempty"` // "bambu" : importé de l'historique Bambu (durée = estimation du découpage)
	LastSeen  int64              `json:"last_seen,omitempty"`  // dernière nouvelle de l'impression en cours
	LastRem   int64              `json:"last_rem,omitempty"`   // temps restant annoncé à ce moment (s)
}

var (
	histMu sync.Mutex
	hist   []Job
)

func histPath() string { return filepath.Join(exeDir, "history.json") }

func loadHistory() {
	histMu.Lock()
	defer histMu.Unlock()
	if b, err := os.ReadFile(histPath()); err == nil {
		json.Unmarshal(b, &hist)
	}
	changed := false
	for i := range hist { // avant la v3.3, l'heure de début pouvait être fausse (appli lancée en cours d'impression)
		if hist[i].V == 0 {
			hist[i].V, hist[i].Partial, changed = 1, true, true
		}
	}
	if changed {
		saveHistoryLocked()
	}
	if b, err := os.ReadFile(runningPath()); err == nil {
		json.Unmarshal(b, &running)
	}
	if running == nil {
		running = map[string]Job{}
	}
}

func saveHistoryLocked() {
	if len(hist) > 2000 {
		hist = hist[len(hist)-2000:]
	}
	b, _ := json.MarshalIndent(hist, "", " ")
	tmp := histPath() + ".tmp"
	if os.WriteFile(tmp, b, 0644) == nil {
		os.Rename(tmp, histPath())
	}
}

// trackJob : appelée à chaque mise à jour d'une imprimante (hors démo).
func trackJob(p *Printer, s map[string]any) *Job {
	if p.demo != nil || s["ok"] != true {
		return nil
	}
	st, _ := s["state"].(string)
	name, _ := s["name"].(string)
	now := time.Now().Unix()
	p.mu.Lock()
	defer p.mu.Unlock()
	switch st {
	case "RUNNING", "PREPARE", "PAUSE":
		if p.job == nil || (name != "" && p.job.Name != name) {
			pct, _ := num(s["percent"])
			histMu.Lock()
			prev, had := running[p.Cfg.ID]
			histMu.Unlock()
			switch {
			case had && prev.Name == name && now-prev.Start < 4*86400 && int(pct) >= prev.Percent-1:
				j := prev // même impression qu'avant un redémarrage de l'appli : on garde son heure de début
				p.job = &j
			default:
				j := &Job{ID: newID(), PrinterID: p.Cfg.ID, Printer: p.Cfg.Name, Name: name, Start: now, V: 1}
				if v, ok := s["start_ts"].(int64); ok && v <= now && now-v < 7*86400 {
					j.Start = v
				} else if pct > 1 && pct < 100 { // impression déjà commencée : on estime d'après l'avancement
					j.Partial = true
					if rem, ok := s["remaining_sec"].(int); ok && rem > 0 {
						j.Start = now - int64(float64(rem)*pct/(100-pct))
					}
				}
				p.job = j
			}
			saveRunning(p.Cfg.ID, p.job)
		}
		j := p.job
		if j.Name == "" {
			j.Name = name
		}
		if v, ok := num(s["percent"]); ok && int(v) > j.Percent {
			j.Percent = int(v)
		}
		if v, ok := num(s["layers"]); ok && int(v) > 0 {
			j.Layers = int(v)
		}
		amsTrack(j, s)
		if now-j.LastSeen >= 60 { // repère gardé sur disque : si l'appli est fermée, on saura quand l'impression devait finir
			j.LastSeen = now
			j.LastRem = 0
			if rem, ok := s["remaining_sec"].(int); ok && rem > 0 {
				j.LastRem = int64(rem)
			}
			saveRunning(p.Cfg.ID, j)
		}
		if st == "RUNNING" {
			ty, _ := s["filament"].(string)
			co, _ := s["color"].(string)
			if ty != "" {
				seen := false
				for _, f := range j.Filaments {
					if f.Type == ty && strings.EqualFold(f.Color, co) {
						seen = true
					}
				}
				if !seen && len(j.Filaments) < 16 {
					j.Filaments = append(j.Filaments, Fil{ty, co})
					saveRunning(p.Cfg.ID, j)
				}
			}
		}
	case "FINISH", "FAILED", "IDLE":
		if p.job == nil { // fin arrivée pendant que l'appli était fermée ?
			histMu.Lock()
			prev, had := running[p.Cfg.ID]
			histMu.Unlock()
			if !had || (name != "" && prev.Name != name) || now-prev.Start > 4*86400 {
				return nil
			}
			prev.Partial = true // heure de fin inconnue : estimée plus bas
			p.job = &prev
		}
		j := *p.job
		p.job = nil
		saveRunning(p.Cfg.ID, nil)
		j.End = now
		if j.Partial && j.LastSeen > 0 && now-j.LastSeen > 120 { // fin arrivée appli fermée : fin prévue au dernier relevé
			if est := j.LastSeen + j.LastRem; est < now {
				j.End = est
			}
		}
		j.Duration = j.End - j.Start
		if g := amsGrams(&j); g > 0 && j.GramsSrc == "" {
			j.Grams, j.GramsSrc = g, "ams"
		}
		j.AmsStart, j.AmsLast, j.AmsWeight = nil, nil, nil
		if st == "FAILED" {
			logf(T("[%s] arrêt : code %v, alertes %v", "[%s] stopped: code %v, alerts %v"), p.Cfg.Name, s["print_error"], s["hms"])
		}
		switch st {
		case "FINISH":
			j.Result, j.Percent = "ok", 100
		case "FAILED":
			j.Result = "failed"
			if s["print_error"] == "0300400C" { // annulée depuis l'écran ou le logiciel
				j.Result = "cancelled"
			}
		default:
			j.Result = "cancelled"
		}
		if j.Duration < 60 && j.Result != "ok" { // faux départ, on ne garde pas
			return nil
		}
		histMu.Lock()
		hist = append(hist, j)
		saveHistoryLocked()
		histMu.Unlock()
		logf(T("[%s] historique : %s (%s, %s)", "[%s] history: %s (%s, %s)"), j.Printer, j.Name, j.Result, fmtDur(j.Duration))
		return &j
	}
	return nil
}

// importWatcher : un fichier historique_import.json déposé dans le dossier remplace l'historique
// (l'ancien est sauvegardé) ; les impressions terminées depuis la préparation du fichier sont gardées.
func importWatcher() {
	path := filepath.Join(exeDir, "historique_import.json")
	for {
		time.Sleep(5 * time.Second)
		b, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var in []Job
		if json.Unmarshal(b, &in) != nil || len(in) == 0 {
			logf("%s", T("Import d'historique : fichier illisible", "History import: unreadable file"))
			os.Rename(path, path+".erreur")
			continue
		}
		histMu.Lock()
		d := filepath.Join(exeDir, "sauvegardes")
		os.MkdirAll(d, 0755)
		if old, err := os.ReadFile(histPath()); err == nil {
			os.WriteFile(filepath.Join(d, "historique-avant-import-"+time.Now().Format("2006-01-02-1504")+".json"), old, 0644)
		}
		ids, maxEnd := map[string]bool{}, int64(0)
		for _, j := range in {
			ids[j.ID] = true
			if j.End > maxEnd {
				maxEnd = j.End
			}
		}
		for _, j := range hist {
			if !ids[j.ID] && j.End > maxEnd {
				in = append(in, j)
			}
		}
		sort.Slice(in, func(a, b int) bool { return in[a].End < in[b].End })
		hist = in
		saveHistoryLocked()
		histMu.Unlock()
		os.Rename(path, strings.TrimSuffix(path, ".json")+".fait.json")
		logf(T("Import d'historique : %d impressions", "History import: %d prints"), len(in))
	}
}

var running map[string]Job // impressions en cours, gardées sur disque pour survivre à un redémarrage

func runningPath() string { return filepath.Join(exeDir, "en_cours.json") }

func saveRunning(pid string, j *Job) {
	histMu.Lock()
	defer histMu.Unlock()
	if running == nil {
		running = map[string]Job{}
	}
	if j == nil {
		delete(running, pid)
	} else {
		running[pid] = *j
	}
	b, _ := json.Marshal(running)
	os.WriteFile(runningPath(), b, 0644)
}

func setJobResult(id, res string) error {
	if res != "ok" && res != "failed" && res != "cancelled" {
		return errors.New(T("résultat inconnu", "unknown result"))
	}
	histMu.Lock()
	defer histMu.Unlock()
	for i := range hist {
		if hist[i].ID == id {
			hist[i].Result = res
			if res == "ok" {
				hist[i].Percent = 100
			}
			saveHistoryLocked()
			return nil
		}
	}
	return errors.New(T("impression introuvable", "print not found"))
}

func fmtDur(s int64) string { return fmt.Sprintf("%dh%02d", s/3600, s%3600/60) }

func historyList() []Job {
	cfgMu.Lock()
	demo := cfg.Demo
	cfgMu.Unlock()
	if demo {
		return demoHistory()
	}
	histMu.Lock()
	defer histMu.Unlock()
	out := append([]Job(nil), hist...)
	sort.Slice(out, func(i, j int) bool { return out[i].End > out[j].End })
	return out
}

// amsTrack : relevé du % restant de chaque bobine (puces Bambu) pendant l'impression.
func amsTrack(j *Job, s map[string]any) {
	units, _ := s["ams"].([]map[string]any)
	for _, u := range units {
		uid := fmt.Sprint(u["id"])
		trays, _ := u["trays"].([]map[string]any)
		for _, t := range trays {
			r, ok := t["remain"].(int)
			if !ok {
				continue
			}
			k := uid + "-" + fmt.Sprint(t["slot"])
			if j.AmsStart == nil {
				j.AmsStart, j.AmsLast, j.AmsWeight = map[string]float64{}, map[string]float64{}, map[string]float64{}
			}
			if _, seen := j.AmsStart[k]; !seen {
				j.AmsStart[k] = float64(r)
			}
			if float64(r) > j.AmsStart[k] { // bobine changée en cours de route : on repart de là
				j.AmsStart[k] = float64(r)
			}
			j.AmsLast[k] = float64(r)
			w, _ := t["weight"].(float64)
			if w <= 0 {
				w = 1000
			}
			j.AmsWeight[k] = w
		}
	}
}

func amsGrams(j *Job) float64 {
	var g float64
	for k, a := range j.AmsStart {
		if d := a - j.AmsLast[k]; d > 0 {
			g += d * j.AmsWeight[k] / 100
		}
	}
	return g
}

// JobOut : une impression avec ses coûts estimés (calculés à l'affichage).
type JobOut struct {
	Job
	Kwh     float64 `json:"kwh"`
	Cost    float64 `json:"cost"`     // électricité
	FilCost float64 `json:"fil_cost"` // filament, au prix d'achat
}

func withElec(list []Job) []JobOut {
	c, cok := calcParams()
	out := make([]JobOut, len(list))
	for i, j := range list {
		out[i].Job = j
		out[i].AmsStart, out[i].AmsLast, out[i].AmsWeight = nil, nil, nil
		if cok && c.Kw > 0 && c.Kwh > 0 {
			out[i].Kwh = c.Kw * float64(j.Duration) / 3600
			out[i].Cost = out[i].Kwh * c.Kwh
		}
		if cok && j.Grams > 0 {
			out[i].FilCost = j.Grams / 1000 * c.kgPrice()
		}
	}
	return out
}

func setJobGrams(id string, g float64, src string) error {
	if g < 0 || g > 20000 {
		return errors.New(T("poids invalide", "invalid weight"))
	}
	histMu.Lock()
	defer histMu.Unlock()
	for i := range hist {
		if hist[i].ID == id {
			hist[i].Grams, hist[i].GramsSrc = g, src
			if g == 0 {
				hist[i].GramsSrc = ""
			}
			saveHistoryLocked()
			return nil
		}
	}
	return errors.New(T("impression introuvable", "print not found"))
}

func historyStats(list []Job) map[string]any {
	var total, ok, okTime, month int64
	byFil := map[string]int64{}
	m0 := time.Now()
	m0 = time.Date(m0.Year(), m0.Month(), 1, 0, 0, 0, 0, time.Local)
	for _, j := range list {
		total++
		if j.Result == "ok" {
			ok++
			okTime += j.Duration
		}
		if time.Unix(j.End, 0).After(m0) {
			month++
		}
		if len(j.Filaments) > 0 {
			byFil[j.Filaments[0].Type] += j.Duration
		}
	}
	rate := 0
	if total > 0 {
		rate = int(ok * 100 / total)
	}
	out := map[string]any{"total": total, "ok": ok, "rate": rate, "hours": okTime / 3600, "month": month, "by_filament": byFil}
	if kw, price, okE := elecParams(); okE {
		var all, mon float64
		for _, j := range list { // toutes les impressions comptent, ratées comprises : l'imprimante a consommé
			k := kw * float64(j.Duration) / 3600
			all += k
			if time.Unix(j.End, 0).After(m0) {
				mon += k
			}
		}
		out["elec"] = map[string]any{"kw": kw, "price": price, "kwh": all, "cost": all * price, "kwh_month": mon, "cost_month": mon * price}
	}
	if c, okC := calcParams(); okC && c.Kg > 0 {
		var g, gm float64
		known := 0
		for _, j := range list {
			if j.Grams > 0 {
				known++
				g += j.Grams
				if time.Unix(j.End, 0).After(m0) {
					gm += j.Grams
				}
			}
		}
		kp := c.kgPrice()
		out["fil"] = map[string]any{"kg_price": kp, "grams": g, "cost": g / 1000 * kp, "grams_month": gm, "cost_month": gm / 1000 * kp, "known": known, "total": len(list)}
	}
	return out
}

var (
	demoHistOnce sync.Once
	demoHist     []Job
)

func demoHistory() []Job {
	demoHistOnce.Do(func() {
		r := rand.New(rand.NewSource(7))
		names := []string{"Support casque", "Boîte modulaire", "Vase spirale", "Porte-clés logo", "Figurine dragon", "Clip de câble x20", "Organiseur tiroir", "Lampe tressée", "Benchy", "Coque manette"}
		if lang() != "fr" {
			names = []string{"Headphone stand", "Modular box", "Spiral vase", "Logo keychain", "Dragon figurine", "Cable clip x20", "Drawer organizer", "Braided lamp", "Benchy", "Controller shell"}
		}
		fils := []Fil{{"PLA", "#FF9016"}, {"PETG", "#0A2989"}, {"PLA", "#00AE42"}, {"ASA", "#1A1A1A"}, {"PLA", "#F2F2EC"}, {"TPU", "#C12E1F"}}
		t := time.Now().Add(-2 * time.Hour).Unix()
		for i := 0; i < 48; i++ {
			d := int64(900 + r.Intn(9*3600))
			res := "ok"
			if x := r.Intn(14); x == 0 {
				res = "failed"
			} else if x == 1 {
				res = "cancelled"
			}
			n := 1 + r.Intn(15)
			fs := []Fil{fils[r.Intn(len(fils))]}
			if r.Intn(4) == 0 {
				fs = append(fs, fils[r.Intn(len(fils))])
			}
			j := Job{ID: fmt.Sprint(i), PrinterID: fmt.Sprintf("demo%02d", n), Printer: fmt.Sprintf(T("Imprimante %02d", "Printer %02d"), n), Name: names[r.Intn(len(names))],
				End: t, Start: t - d, Duration: d, Result: res, Layers: 80 + r.Intn(500), Percent: 100, Filaments: fs}
			if res != "ok" {
				j.Percent = 5 + r.Intn(80)
			}
			if r.Intn(6) > 0 { // poids connu pour la plupart des impressions (≈ 8 à 14 g/h)
				j.Grams, j.GramsSrc = math.Round(float64(d)/3600*float64(8+r.Intn(7))*float64(j.Percent)/100), "ams"
			}
			demoHist = append(demoHist, j)
			t -= d + int64(r.Intn(6*3600))
		}
	})
	return demoHist
}
