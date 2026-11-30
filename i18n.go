package main

// Langue de l'appli : "fr", "en", "de" ou "es". Vide = automatique (langue de Windows, ou LANG sous Linux).
// App language: "fr", "en", "de" or "es". Empty = automatic (Windows UI language, or LANG on Linux).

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
		l := osLang()
		if l == "" {
			for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
				if v := os.Getenv(k); v != "" {
					l = strings.ToLower(v)
					if len(l) > 2 {
						l = l[:2]
					}
					break
				}
			}
		}
		if langOK(l) {
			sysLangVal = l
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

func langOK(l string) bool { return l == "fr" || l == "en" || l == "de" || l == "es" }

func langOf(l string) string {
	if langOK(l) {
		return l
	}
	return sysLang()
}

// T : texte dans la langue de l'appli. On écrit le français et l'anglais ; l'allemand et
// l'espagnol sont pris dans trOther (indexé par l'anglais), sinon l'anglais.
func T(fr, en string) string {
	switch l := lang(); l {
	case "fr":
		return fr
	case "en":
		return en
	default:
		if v, ok := trOther[l][en]; ok {
			return v
		}
		return en
	}
}
