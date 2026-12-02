//go:build !embedcam

package main

// Build sans go2rtc embarqué : l'appli cherche go2rtc à côté de l'exe.
var camBin []byte
