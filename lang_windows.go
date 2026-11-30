//go:build windows

package main

import "syscall"

// osLang : langue de l'interface de Windows (fr, de, es, sinon en).
func osLang() string {
	id, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	switch id & 0x3ff {
	case 0x0c: // LANG_FRENCH
		return "fr"
	case 0x07: // LANG_GERMAN
		return "de"
	case 0x0a: // LANG_SPANISH
		return "es"
	}
	return "en"
}
