//go:build windows

package main

import "syscall"

// osLang : "fr" si l'interface de Windows est en français, "en" sinon.
func osLang() string {
	id, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	if id&0x3ff == 0x0c { // LANG_FRENCH
		return "fr"
	}
	return "en"
}
