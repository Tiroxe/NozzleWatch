package main

// Caméra : on lance go2rtc (fichier go2rtc.exe posé à côté de l'appli) qui lit le flux RTSPS
// des imprimantes X1 / P2 / H2 (port 322) et le rend lisible par le navigateur et par OBS.
// Les codes d'accès passent par variables d'environnement : ils ne sont jamais écrits en clair.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const camAPI = "127.0.0.1:1984"
const camRTSP = "127.0.0.1:8554"

var (
	camMu   sync.Mutex
	camCmd  *exec.Cmd
	camGen  int
	camLast string
)

func camExe() string {
	n := "go2rtc"
	if runtime.GOOS == "windows" {
		n += ".exe"
	}
	return filepath.Join(exeDir, n)
}

func camAvailable() bool { _, err := os.Stat(camExe()); return err == nil }

// Modèles dont la caméra est lisible en réseau local (RTSPS).
func camModel(m string) bool {
	m = strings.ToUpper(m)
	return strings.HasPrefix(m, "X1") || strings.HasPrefix(m, "P2") || strings.HasPrefix(m, "H2")
}

func camStream(id string) string { return "pm_" + id }

func camStop() {
	camMu.Lock()
	defer camMu.Unlock()
	camGen++
	if camCmd != nil && camCmd.Process != nil {
		camCmd.Process.Kill()
	}
	camCmd = nil
}

// camRestart : (re)lance go2rtc avec la liste actuelle des caméras.
func camRestart() {
	cfgMu.Lock()
	demo := cfg.Demo
	var list []PrinterCfg
	for _, p := range cfg.Printers {
		if p.Enabled && p.Camera && p.Code != "" && p.IP != "" {
			list = append(list, p)
		}
	}
	cfgMu.Unlock()
	if demo || !camAvailable() || len(list) == 0 {
		camStop()
		return
	}
	var y strings.Builder
	y.WriteString("api:\n  listen: \"" + camAPI + "\"\n  origin: \"*\"\nrtsp:\n  listen: \"" + camRTSP + "\"\nwebrtc:\n  listen: \"\"\nlog:\n  level: warn\nstreams:\n")
	env := os.Environ()
	sig := ""
	for _, p := range list {
		v := "PM_CODE_" + strings.ToUpper(p.ID)
		fmt.Fprintf(&y, "  %s: rtspx://bblp:${%s}@%s:322/streaming/live/1#backchannel=0\n", camStream(p.ID), v, p.IP)
		env = append(env, v+"="+p.Code)
		sig += p.ID + p.IP + p.Code + ";"
	}
	camMu.Lock()
	running := camCmd != nil
	if running && sig == camLast {
		camMu.Unlock()
		return
	}
	camMu.Unlock()
	camStop()
	path := filepath.Join(exeDir, "go2rtc.yaml")
	if err := os.WriteFile(path, []byte(y.String()), 0644); err != nil {
		logf(T("Caméra : impossible d'écrire go2rtc.yaml : %v", "Camera: cannot write go2rtc.yaml: %v"), err)
		return
	}
	camMu.Lock()
	camGen++
	gen := camGen
	camLast = sig
	camMu.Unlock()
	go func() {
		for {
			cmd := hiddenCmd(camExe(), "-config", path)
			cmd.Dir, cmd.Env = exeDir, env
			camMu.Lock()
			if gen != camGen {
				camMu.Unlock()
				return
			}
			err := cmd.Start()
			if err == nil {
				camCmd = cmd
			}
			camMu.Unlock()
			if err != nil {
				logf(T("Caméra : go2rtc ne démarre pas : %v", "Camera: go2rtc does not start: %v"), err)
				return
			}
			logf(T("Caméra : relais lancé pour %d imprimante(s)", "Camera: relay started for %d printer(s)"), len(list))
			cmd.Wait()
			camMu.Lock()
			stopped := gen != camGen
			if camCmd == cmd {
				camCmd = nil
			}
			camMu.Unlock()
			if stopped {
				return
			}
			logf("%s", T("Caméra : relais arrêté, relance dans 10 s", "Camera: relay stopped, restarting in 10 s"))
			time.Sleep(10 * time.Second)
		}
	}()
}

// Ancien relais resté ouvert (appli fermée brutalement) : on le ferme au démarrage.
func camCleanup() {
	if runtime.GOOS == "windows" {
		hiddenCmd("taskkill", "/F", "/IM", "go2rtc.exe").Run()
	}
}
