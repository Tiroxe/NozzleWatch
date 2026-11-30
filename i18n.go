package main

// Langue de l'appli : "fr" ou "en". Vide = automatique (langue de Windows, ou variable LANG sous Linux).
// App language: "fr" or "en". Empty = automatic (Windows UI language, or LANG on Linux).

import (
	"os"
	"strings"
	"sync"
	"sync/atomic"
)

var (
	sysLangOnce sync.Once
	sysLangVal  string
)

func sysLang() string {
	sysLangOnce.Do(func() {
		sysLangVal = "en"
		if l := osLang(); l == "fr" {
			sysLangVal = "fr"
		} else if l == "" {
			for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
				if v := os.Getenv(k); v != "" {
					if strings.HasPrefix(strings.ToLower(v), "fr") {
						sysLangVal = "fr"
					}
					break
				}
			}
		}
	})
	return sysLangVal
}

var curLang atomic.Value // langue effective, mise à jour par setLang (lisible même avec cfgMu verrouillé)

func setLang(l string) { curLang.Store(langOf(l)) }

func lang() string {
	if l, ok := curLang.Load().(string); ok {
		return l
	}
	return sysLang()
}

func langOf(l string) string {
	if l == "fr" || l == "en" {
		return l
	}
	return sysLang()
}

// T : texte en français ou en anglais selon la langue de l'appli.
func T(fr, en string) string {
	if lang() == "en" {
		return en
	}
	return fr
}
