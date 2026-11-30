//go:build !windows

package main

func osLang() string { return "" } // Linux : on lit LANG
