package main

// NozzleWatch : suivi de plusieurs imprimantes Bambu Lab (réseau local) + fichier pour overlays OBS.

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// brand : nom de marque optionnel, choisi à la compilation (-ldflags "-X main.brand=...").
var brand = ""

var appName = "NozzleWatch"

const (
	version = "1.1.0"
	addr    = "127.0.0.1:8765"
	runName = "NozzleWatch"
)

//go:embed icon.ico
var iconApp []byte

//go:embed icon_ok.ico
var iconOK []byte

//go:embed icon_err.ico
var iconErr []byte

var (
	exeDir, logPath string
	pmu             sync.Mutex
	printers        []*Printer
	logMu           sync.Mutex
	logLines        []string
)

func logf(f string, a ...any) {
	line := time.Now().Format("02/01 15:04:05") + "  " + fmt.Sprintf(f, a...)
	logMu.Lock()
	logLines = append(logLines, line)
	if len(logLines) > 300 {
		logLines = logLines[len(logLines)-300:]
	}
	logMu.Unlock()
	if fh, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644); err == nil {
		fh.WriteString(line + "\r\n")
		fh.Close()
	}
}

// ---------- gestion de la liste
func rebuild() {
	pmu.Lock()
	for _, p := range printers {
		p.Stop()
	}
	cfgMu.Lock()
	demo := cfg.Demo
	list := append([]PrinterCfg(nil), cfg.Printers...)
	cfgMu.Unlock()
	printers = nil
	if demo {
		printers = demoPrinters()
	} else {
		for _, c := range list {
			printers = append(printers, newPrinter(c))
		}
	}
	ps := append([]*Printer(nil), printers...)
	pmu.Unlock()
	for _, p := range ps {
		p.Start(onChange)
	}
	updateTray()
	go camRestart()
}

func allSummaries() []map[string]any {
	pmu.Lock()
	ps := append([]*Printer(nil), printers...)
	pmu.Unlock()
	out := make([]map[string]any, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Summary())
	}
	return out
}

func obsSummary() map[string]any {
	cfgMu.Lock()
	id := cfg.OBSPrinter
	cfgMu.Unlock()
	all := allSummaries()
	for _, s := range all {
		if s["id"] == id {
			return s
		}
	}
	if len(all) > 0 {
		return all[0]
	}
	return map[string]any{"ok": false, "error": "aucune imprimante"}
}

// ---------- notifications + icône
var trayMu sync.Mutex
var trayLast time.Time

func onChange(p *Printer) {
	s := p.Summary()
	st, _ := s["state"].(string)
	name, _ := s["name"].(string)
	label := p.Cfg.Name
	if name != "" {
		label += " · " + name
	}
	p.mu.Lock()
	prev := p.lastState
	if st != "" {
		p.lastState = st
	}
	p.mu.Unlock()
	done := trackJob(p, s)
	if st != "" && st != prev && prev != "" {
		notifyState(p, s, st, prev, done)
	}
	notifySoon(p, s, st)
	trayMu.Lock()
	due := time.Since(trayLast) > 2*time.Second
	if due {
		trayLast = time.Now()
	}
	trayMu.Unlock()
	if due {
		updateTray()
	}
}

func counts(all []map[string]any) (run, pause, off int) {
	for _, s := range all {
		st, _ := s["state"].(string)
		switch {
		case !s["ok"].(bool):
			off++
		case st == "RUNNING" || st == "PREPARE":
			run++
		case st == "PAUSE":
			pause++
		}
	}
	return
}

func updateTray() {
	all := allSummaries()
	run, pause, off := counts(all)
	icon := "ok"
	if len(all) == 0 || off == len(all) {
		icon = "err"
	}
	tip := appName
	if len(all) == 0 {
		tip += T(" · aucune imprimante", " · no printer")
	} else {
		tip += fmt.Sprintf(T(" · %d en cours", " · %d printing"), run)
		if pause > 0 {
			tip += fmt.Sprintf(T(" · %d en pause", " · %d paused"), pause)
		}
		if off > 0 {
			tip += fmt.Sprintf(T(" · %d hors ligne", " · %d offline"), off)
		}
	}
	TraySet(icon, tip)
}

func hm(sec any) string {
	r, ok := sec.(int)
	if !ok {
		return ""
	}
	return fmt.Sprintf("%dh%02d", r/3600, r%3600/60)
}

// ---------- fichier live.js pour les overlays OBS
func overlaysDir() string {
	cfgMu.Lock()
	d := cfg.Overlays
	cfgMu.Unlock()
	if d != "" {
		if !filepath.IsAbs(d) {
			d = filepath.Join(exeDir, d)
		}
		return d
	}
	for _, c := range []string{filepath.Join(exeDir, "..", "overlays"), filepath.Join(exeDir, "overlays")} {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			return filepath.Clean(c)
		}
	}
	return ""
}

func writerLoop() {
	for {
		if d := overlaysDir(); d != "" {
			s := obsSummary()
			s["ts"] = float64(time.Now().UnixMilli()) / 1000
			s["printers"] = allSummaries()
			b, _ := json.Marshal(s)
			tmp := filepath.Join(d, "live.js.tmp")
			if os.WriteFile(tmp, []byte("window.NOZZLEWATCH_LIVE = "+string(b)+";\n"), 0644) == nil {
				os.Rename(tmp, filepath.Join(d, "live.js"))
			}
		}
		time.Sleep(2 * time.Second)
	}
}

// ---------- démarrage avec Windows
const runKey = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`

func startupEnabled() bool {
	if runtime.GOOS != "windows" {
		return false
	}
	out, err := hiddenCmd("reg", "query", runKey, "/v", runName).Output()
	return err == nil && strings.Contains(string(out), runName)
}

func setStartup(on bool) error {
	if runtime.GOOS != "windows" {
		return errors.New(T("disponible seulement sous Windows", "only available on Windows"))
	}
	exe, _ := os.Executable()
	if on {
		return hiddenCmd("reg", "add", runKey, "/v", runName, "/t", "REG_SZ", "/d", `"`+exe+`"`, "/f").Run()
	}
	return hiddenCmd("reg", "delete", runKey, "/v", runName, "/f").Run()
}

func openDashboard() {
	if !serverMode {
		openURL("http://" + addr + "/")
	}
}

// serverMode : l'appli tourne sur un serveur (NAS) et sert le réseau local, protégée par code PIN.
// Par défaut sous Linux ; --bureau pour l'empêcher, --serveur pour le forcer.
var serverMode = runtime.GOOS == "linux"

// notifyBase : page ouverte au clic sur une notification (le NAS en mode notifications).
var notifyBase = "http://" + addr

func main() {
	exe, _ := os.Executable()
	exeDir = filepath.Dir(exe)
	cfgPath = filepath.Join(exeDir, "config.json")
	logPath = filepath.Join(exeDir, "nozzlewatch.log")
	if st, err := os.Stat(logPath); err == nil && st.Size() > 2<<20 {
		os.Remove(logPath)
	}
	quiet := false // --fond : lancé par un raccourci OBS, n'ouvre pas le tableau de bord
	for _, a := range os.Args[1:] {
		if a == "--fond" {
			quiet = true
		}
		if a == "--serveur" {
			serverMode = true
		}
		if a == "--bureau" {
			serverMode = false
		}
	}
	listen := addr
	if serverMode {
		listen, quiet = ":8765", true
	}
	ln, err := net.Listen("tcp", listen)
	if err != nil { // déjà lancé : on ouvre le tableau de bord
		if !quiet {
			openDashboard()
		}
		return
	}
	loadConfig()
	loadHistory()
	camCleanup()
	if startupEnabled() { // l'exe a pu être renommé ou déplacé
		setStartup(true)
	}
	cfgMu.Lock()
	needLnk := cfg.Shortcut != exe
	cfgMu.Unlock()
	if _, err := os.Stat(filepath.Join(exeDir, "installe.txt")); err == nil {
		needLnk = false // installé avec NozzleWatch-Setup : l'installateur gère les raccourcis
	}
	if needLnk { // premier lancement à cet emplacement : (re)crée le raccourci du bureau
		go func() {
			if makeShortcut() == nil {
				cfgMu.Lock()
				cfg.Shortcut = exe
				saveConfig()
				cfgMu.Unlock()
			}
		}()
	}
	cfgMu.Lock()
	nas := strings.TrimRight(cfg.NAS, "/")
	cfgMu.Unlock()
	if nas != "" && !serverMode { // l'appli tourne sur le NAS : ce PC ne fait plus qu'afficher les notifications
		runClient(ln, nas)
		return
	}
	logf(T("%s %s démarré", "%s %s started"), appName, version)
	go serveWeb(ln)
	startDiscovery()
	go updateWatcher(ln)
	go importWatcher()
	go writerLoop()
	go func() {
		for {
			time.Sleep(5 * time.Second)
			updateTray()
		}
	}()
	rebuild()
	cfgMu.Lock()
	first := len(cfg.Printers) == 0 && !cfg.Demo
	cfgMu.Unlock()
	if first || (runtime.GOOS == "darwin" && !quiet) { // macOS : pas d'icône, le navigateur est l'appli
		go func() { time.Sleep(800 * time.Millisecond); openDashboard() }()
	}

	TrayRun(func() []MenuItem {
		all := allSummaries()
		run, pause, off := counts(all)
		items := []MenuItem{{Label: fmt.Sprintf(T("%d en cours · %d en pause · %d hors ligne", "%d printing · %d paused · %d offline"), run, pause, off), Disabled: true}, {Sep: true}}
		sort.SliceStable(all, func(i, j int) bool { return fmt.Sprint(all[i]["printer"]) < fmt.Sprint(all[j]["printer"]) })
		for i, s := range all {
			if i == 15 {
				items = append(items, MenuItem{Label: fmt.Sprintf(T("… et %d autres", "… and %d more"), len(all)-15), Disabled: true})
				break
			}
			st, _ := s["state"].(string)
			line := fmt.Sprint(s["printer"]) + " — "
			switch {
			case !s["ok"].(bool):
				line += T("hors ligne", "offline")
			case st == "RUNNING" || st == "PREPARE" || st == "PAUSE":
				p, _ := num(s["percent"])
				line += fmt.Sprintf("%d %%", int(p))
				if r := hm(s["remaining_sec"]); r != "" {
					line += T(" · reste ", " · ") + r + T("", " left")
				}
				if st == "PAUSE" {
					line += T(" · pause", " · paused")
				}
			case st == "FINISH":
				line += T("terminée", "finished")
			default:
				line += T("au repos", "idle")
			}
			items = append(items, MenuItem{Label: line, Disabled: true})
		}
		return append(items,
			MenuItem{Sep: true},
			MenuItem{Label: T("Ouvrir le tableau de bord", "Open dashboard"), Action: openDashboard},
			MenuItem{Label: T("Tout reconnecter", "Reconnect all"), Action: rebuild},
			MenuItem{Label: T("Créer le raccourci sur le bureau", "Create desktop shortcut"), Action: func() { go makeShortcut() }},
			MenuItem{Label: T("Démarrer avec Windows", "Start with Windows"), Checked: startupEnabled(), Action: func() { setStartup(!startupEnabled()) }},
			MenuItem{Sep: true},
			MenuItem{Label: T("Quitter", "Quit"), Action: func() { logf("%s", T("Arrêt", "Stopped")); camStop(); TrayQuit() }},
		)
	}, nil)
	camStop()
	ln.Close()
	os.Exit(0) // on s'assure que tout est bien fermé (port libéré pour le prochain lancement)
}

// ---------- textes des notifications
func hmN(sec int64) string {
	if sec < 0 {
		sec = 0
	}
	if sec >= 3600 {
		return fmt.Sprintf("%d h %02d", sec/3600, sec%3600/60)
	}
	return fmt.Sprintf("%d min", (sec+59)/60)
}

func niceName(v any) string {
	n, _ := v.(string)
	n = strings.TrimSpace(strings.NewReplacer("_", " ", "+", " + ").Replace(n))
	n = strings.Join(strings.Fields(n), " ")
	if n == "" {
		return T("Impression", "Print")
	}
	return n
}

func euro(v float64) string {
	if lang() == "en" { // virgule décimale en français, allemand et espagnol
		return fmt.Sprintf("%.2f €", v)
	}
	return strings.Replace(fmt.Sprintf("%.2f €", v), ".", ",", 1)
}

func notifyState(p *Printer, s map[string]any, st, prev string, done *Job) {
	name := niceName(s["name"])
	pr, target := p.Cfg.Name, "#imp-"+p.Cfg.ID
	pct, _ := num(s["percent"])
	layer, _ := num(s["layer"])
	layers, _ := num(s["layers"])
	send := func(title, text, kind string, tags ...string) {
		emit(title, text, kind, target)
		go phoneNotify(title, text, tags...)
	}
	switch {
	case st == "FINISH" && prev == "RUNNING":
		parts := []string{pr}
		if done != nil {
			parts = append(parts, hmN(done.Duration))
			o := withElec([]Job{*done})[0]
			if done.Grams > 0 {
				g := fmt.Sprintf("%.0f g", done.Grams)
				if done.GramsSrc == "ams" {
					g = "≈ " + g
				}
				parts = append(parts, g)
			}
			if c := o.FilCost + o.Cost; c > 0 {
				parts = append(parts, euro(c))
			}
		}
		send(T("✓ Terminée : ", "✓ Finished: ")+name, strings.Join(parts, " · ")+T("\nÀ récupérer sur le plateau.", "\nReady to collect from the plate."), "ok", "white_check_mark")
	case st == "FAILED":
		if done != nil && done.Result == "cancelled" {
			send(T("Impression annulée : ", "Print cancelled: ")+name, fmt.Sprintf(T("%s · arrêtée à %.0f %%", "%s · stopped at %.0f %%"), pr, pct), "app", "stop_button")
			return
		}
		txt := fmt.Sprintf(T("%s · arrêtée à %.0f %%", "%s · stopped at %.0f %%"), pr, pct)
		if layers > 0 {
			txt += fmt.Sprintf(T(" (couche %.0f/%.0f)", " (layer %.0f/%.0f)"), layer, layers)
		}
		if done != nil {
			txt += T(" après ", " after ") + hmN(done.Duration)
		}
		if h, _ := s["hms"].([]string); len(h) > 0 {
			txt += T("\nCode : ", "\nCode: ") + h[0]
		}
		send(T("✗ Échec : ", "✗ Failed: ")+name, txt, "err", "x")
	case st == "PAUSE" && prev == "RUNNING":
		txt := fmt.Sprintf(T("%s · en pause à %.0f %%", "%s · paused at %.0f %%"), pr, pct)
		if h, _ := s["hms"].([]string); len(h) > 0 {
			txt += T("\nAlerte : ", "\nAlert: ") + h[0] + T(" (bobine vide ou bourrage ?)", " (filament runout or jam?)")
		} else {
			txt += T("\nVa voir l'imprimante pour reprendre.", "\nCheck the printer to resume.")
		}
		send(T("⏸ En pause : ", "⏸ Paused: ")+name, txt, "err", "pause_button")
	case st == "RUNNING" && (prev == "IDLE" || prev == "FINISH" || prev == "PREPARE" || prev == "FAILED"):
		txt := pr
		if rem, ok := s["remaining_sec"].(int); ok && rem > 0 {
			txt += " · " + hmN(int64(rem)) + T(", fin vers ", ", done at ") + time.Now().Add(time.Duration(rem)*time.Second).Format("15:04")
		}
		emit(T("▶ Lancée : ", "▶ Started: ")+name, txt, "app", target)
	}
}

// notifySoon : « plus que 10 min », une fois par impression (pas pour les impressions courtes).
func notifySoon(p *Printer, s map[string]any, st string) {
	rem, _ := s["remaining_sec"].(int)
	if st != "RUNNING" || rem <= 0 || rem > 600 {
		return
	}
	p.mu.Lock()
	j := p.job
	var id string
	var start int64
	if j != nil {
		id, start = j.ID, j.Start
	}
	already := p.soonFor == id
	if id != "" && !already && time.Now().Unix()-start > 20*60 {
		p.soonFor = id
	} else {
		already = true
	}
	p.mu.Unlock()
	if already {
		return
	}
	emit(T("⏳ Plus que ", "⏳ ")+hmN(int64(rem))+T(" : ", " left: ")+niceName(s["name"]), p.Cfg.Name+T(" · fin vers ", " · done at ")+time.Now().Add(time.Duration(rem)*time.Second).Format("15:04"), "app", "#imp-"+p.Cfg.ID)
}
