package main

// Raccourci sur le bureau, créé par Windows lui-même (WScript.Shell) pour qu'il soit toujours valide,
// même si le bureau est déplacé sur un autre disque ou dans OneDrive.

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func makeShortcut() error {
	if runtime.GOOS != "windows" {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	name := appName
	ps := "$s=(New-Object -ComObject WScript.Shell).CreateShortcut((Join-Path ([Environment]::GetFolderPath('Desktop')) " + q(name+".lnk") + "));" +
		"$s.TargetPath=" + q(exe) + ";$s.WorkingDirectory=" + q(filepath.Dir(exe)) + ";$s.IconLocation=" + q(exe+",0") + ";$s.Description=" + q(appName) + ";$s.Save()"
	err = hiddenCmd("powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", ps).Run()
	if err != nil {
		logf(T("Raccourci bureau impossible : %v", "Desktop shortcut failed: %v"), err)
	} else {
		logf("%s", T("Raccourci créé sur le bureau", "Desktop shortcut created"))
	}
	return err
}
