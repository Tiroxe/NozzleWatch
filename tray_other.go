//go:build !windows

package main

// Hors Windows (Linux / NAS, macOS) : pas d'icône près de l'horloge.
// L'appli tourne dans le terminal et s'utilise depuis le navigateur.

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"sync"
	"syscall"
)

type MenuItem struct {
	Label    string
	Disabled bool
	Checked  bool
	Sep      bool
	Action   func()
}

var (
	quit     = make(chan struct{})
	quitOnce sync.Once
)

func TraySet(icon, tip string) {}

// TrayNotify : notification système sur macOS, simple ligne dans le terminal ailleurs.
func TrayNotify(title, text, kind, target string) {
	fmt.Println("[notification]", kind, title, "-", text, target)
	if runtime.GOOS == "darwin" {
		esc := func(s string) string {
			s = strings.ReplaceAll(s, `\`, `\\`)
			return strings.ReplaceAll(s, `"`, `\"`)
		}
		exec.Command("osascript", "-e", `display notification "`+esc(text)+`" with title "`+esc(title)+`"`).Start()
	}
}

// TrayRun attend l'arrêt : Quitter, Ctrl+C ou fermeture du terminal.
// Le relais caméra est arrêté proprement pour libérer ses ports au prochain lancement.
func TrayRun(menu func() []MenuItem, ready func()) {
	if ready != nil {
		go ready()
	}
	sig := make(chan os.Signal, 1)
	sigs := []os.Signal{os.Interrupt, syscall.SIGTERM}
	if !signal.Ignored(syscall.SIGHUP) { // lancé avec nohup (NAS) : on garde ce choix
		sigs = append(sigs, syscall.SIGHUP)
	}
	signal.Notify(sig, sigs...)
	select {
	case <-quit:
	case <-sig:
		logf("%s", T("Arrêt", "Stopped"))
	}
}

func TrayQuit() { quitOnce.Do(func() { close(quit) }) }

func openURL(u string) {
	if runtime.GOOS == "darwin" {
		exec.Command("open", u).Start()
		return
	}
	exec.Command("xdg-open", u).Start()
}

func alertBox(title, text string) { fmt.Println("[alerte]", title, text) }

func hiddenCmd(name string, args ...string) *exec.Cmd { return exec.Command(name, args...) }
