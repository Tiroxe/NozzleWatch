package main

// Notifications partagées : la version NAS garde les dernières notifications (/api/events) ;
// sur le PC, le mode « notifications seulement » les affiche près de l'horloge.

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

type Event struct {
	ID     int64  `json:"id"`
	Time   int64  `json:"time"`
	Title  string `json:"title"`
	Text   string `json:"text"`
	Kind   string `json:"kind"`
	Target string `json:"target"`
}

var (
	evMu   sync.Mutex
	events []Event
	evNext = time.Now().UnixMilli() // ids croissants, même après un redémarrage
)

func emit(title, text, kind, target string) {
	TrayNotify(title, text, kind, target)
	evMu.Lock()
	evNext++
	events = append(events, Event{evNext, time.Now().Unix(), title, text, kind, target})
	if len(events) > 50 {
		events = events[len(events)-50:]
	}
	evMu.Unlock()
}

func eventsHandler(w http.ResponseWriter, r *http.Request) {
	since, _ := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
	evMu.Lock()
	out := []Event{}
	for _, e := range events {
		if e.ID > since {
			out = append(out, e)
		}
	}
	last := evNext
	evMu.Unlock()
	writeJSON(w, map[string]any{"events": out, "last": last})
}

// runClient : PC en mode « notifications seulement ».
func runClient(ln net.Listener, nas string) {
	logf(T("%s %s démarré en mode notifications (appli sur %s)", "%s %s started in notifications-only mode (app on %s)"), appName, version, nas)
	go updateWatcher(ln)
	go nasUpdateForwarder(nas)
	go http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { // ancien raccourci : renvoie vers le NAS
		http.Redirect(w, r, nas+r.URL.Path, http.StatusFound)
	}))
	var mu sync.Mutex
	status, lastOK := []map[string]any{}, time.Time{}
	c := http.Client{Timeout: 8 * time.Second}
	get := func(path string, v any) error {
		r, err := c.Get(nas + path)
		if err != nil {
			return err
		}
		defer r.Body.Close()
		if r.StatusCode != 200 {
			return fmt.Errorf("%s", r.Status)
		}
		return json.NewDecoder(r.Body).Decode(v)
	}
	refresh := func() {
		mu.Lock()
		st, ok := status, time.Since(lastOK) < 30*time.Second
		mu.Unlock()
		if !ok {
			TraySet("err", appName+T(" · serveur injoignable", " · server unreachable"))
			return
		}
		run, pause, off := counts(st)
		tip := fmt.Sprintf(T("%s · %d en cours", "%s · %d printing"), appName, run)
		if pause > 0 {
			tip += fmt.Sprintf(T(" · %d en pause", " · %d paused"), pause)
		}
		if off > 0 {
			tip += fmt.Sprintf(T(" · %d hors ligne", " · %d offline"), off)
		}
		icon := "ok"
		if len(st) == 0 || off == len(st) {
			icon = "err"
		}
		TraySet(icon, tip)
	}
	go func() {
		var since int64 = -1
		for tick := 0; ; tick++ {
			var st []map[string]any
			if err := get("/status/all", &st); err == nil {
				mu.Lock()
				status, lastOK = st, time.Now()
				mu.Unlock()
				var obs map[string]any // live.js pour les overlays OBS du PC (inchangés, ils lisent toujours le fichier local)
				if d := overlaysDir(); d != "" && get("/status", &obs) == nil {
					obs["ts"] = float64(time.Now().UnixMilli()) / 1000
					obs["printers"] = st
					if b, err := json.Marshal(obs); err == nil {
						tmp := filepath.Join(d, "live.js.tmp")
						if os.WriteFile(tmp, []byte("window.TIROXE_LIVE = window.PRINTMONITOR_LIVE = "+string(b)+";\n"), 0644) == nil {
							os.Rename(tmp, filepath.Join(d, "live.js"))
						}
					}
				}
			}
			if tick%2 != 0 {
				time.Sleep(2 * time.Second)
				continue
			}
			var ev struct {
				Events []Event `json:"events"`
				Last   int64   `json:"last"`
			}
			if err := get("/api/events?since="+strconv.FormatInt(since, 10), &ev); err == nil {
				if since >= 0 { // au premier passage, on ne rejoue pas les anciennes notifications
					for _, e := range ev.Events {
						if time.Since(time.Unix(e.Time, 0)) < 10*time.Minute {
							TrayNotify(e.Title, e.Text, e.Kind, e.Target)
							time.Sleep(1500 * time.Millisecond)
						}
					}
				}
				since = ev.Last
			}
			refresh()
			time.Sleep(2 * time.Second)
		}
	}()
	notifyBase = nas
	TrayRun(func() []MenuItem {
		mu.Lock()
		st := status
		mu.Unlock()
		run, pause, off := counts(st)
		items := []MenuItem{{Label: fmt.Sprintf(T("%d en cours · %d en pause · %d hors ligne", "%d printing · %d paused · %d offline"), run, pause, off), Disabled: true}, {Sep: true}}
		for _, s := range st {
			line := fmt.Sprint(s["printer"]) + " — "
			stt, _ := s["state"].(string)
			if s["ok"] != true {
				line += T("hors ligne", "offline")
			} else if stt == "RUNNING" || stt == "PAUSE" {
				line += fmt.Sprintf("%v %% · %s", s["percent"], niceName(s["name"]))
			} else {
				line += T("au repos", "idle")
			}
			id := fmt.Sprint(s["id"])
			items = append(items, MenuItem{Label: line, Action: func() { openURL(nas + "/#imp-" + id) }})
		}
		return append(items, MenuItem{Sep: true},
			MenuItem{Label: T("Ouvrir l'appli (serveur)", "Open the app (server)"), Action: func() { openURL(nas + "/") }},
			MenuItem{Label: T("Démarrer avec Windows", "Start with Windows"), Checked: startupEnabled(), Action: func() { setStartup(!startupEnabled()) }},
			MenuItem{Label: T("Quitter", "Quit"), Action: func() { logf("%s", T("Arrêt", "Stopped")); TrayQuit() }},
		)
	}, func() { refresh() })
	ln.Close()
	os.Exit(0)
}
