//go:build !windows

package main

// Version de test hors Windows : pas d'icône, on attend simplement l'arrêt.

import (
	"fmt"
	"os/exec"
)

type MenuItem struct {
	Label    string
	Disabled bool
	Checked  bool
	Sep      bool
	Action   func()
}

var quit = make(chan struct{})

func TraySet(icon, tip string) { fmt.Println("[icône]", icon, tip) }
func TrayNotify(title, text, kind, target string) {
	fmt.Println("[notification]", kind, title, "-", text, target)
}
func TrayRun(menu func() []MenuItem, ready func()) {
	if ready != nil {
		go ready()
	}
	<-quit
}
func TrayQuit()                   { close(quit) }
func openURL(u string)            { exec.Command("xdg-open", u).Start() }
func alertBox(title, text string) { fmt.Println("[alerte]", title, text) }

func hiddenCmd(name string, args ...string) *exec.Cmd { return exec.Command(name, args...) }
