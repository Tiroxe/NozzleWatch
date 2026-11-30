//go:build !windows

package main

// Hors Windows (tests) : pas de chiffrement système.
func protect(b []byte) ([]byte, error)   { return b, nil }
func unprotect(b []byte) ([]byte, error) { return b, nil }
