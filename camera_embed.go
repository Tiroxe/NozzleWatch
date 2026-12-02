//go:build embedcam

package main

import _ "embed"

// go2rtc embarqué dans l'appli (build avec -tags embedcam, fichier copié dans camera_bin/go2rtc).
//
//go:embed camera_bin/go2rtc
var camBin []byte
