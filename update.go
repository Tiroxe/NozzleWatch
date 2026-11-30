package main

// Mise à jour sans fermer l'appli : un nouveau « update.exe » déposé dans le dossier
// remplace l'appli en marche (Windows autorise à renommer un exe lancé), puis elle redémarre.

import (
	"net"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

func updateWatcher(ln net.Listener) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	for i := 0; i < 10; i++ { // reste de la mise à jour précédente
		if err := os.Remove(exe + ".old"); err == nil || os.IsNotExist(err) {
			break
		}
		time.Sleep(time.Second)
	}
	upd := filepath.Join(filepath.Dir(exe), "update.exe")
	if runtime.GOOS != "windows" { // version NAS : « update », relancé par la boucle de demarrer.sh
		upd = filepath.Join(filepath.Dir(exe), "update")
	}
	var last int64 = -1
	for {
		time.Sleep(4 * time.Second)
		st, err := os.Stat(upd)
		if err != nil {
			last = -1
			continue
		}
		if st.Size() != last || st.Size() < 1<<20 { // attend que la copie soit finie
			last = st.Size()
			continue
		}
		logf("%s", T("Mise à jour trouvée : redémarrage", "Update found: restarting"))
		if err := os.Rename(exe, exe+".old"); err != nil {
			logf(T("Mise à jour impossible : %v", "Update failed: %v"), err)
			os.Remove(upd)
			continue
		}
		if err := os.Rename(upd, exe); err != nil {
			os.Rename(exe+".old", exe)
			logf(T("Mise à jour impossible : %v", "Update failed: %v"), err)
			continue
		}
		camStop()
		remMu.Lock()
		if remSrv != nil {
			remSrv.Close()
		}
		remMu.Unlock()
		ln.Close()
		if runtime.GOOS != "windows" {
			os.Chmod(exe, 0755)
			os.Exit(0) // demarrer.sh relance l'appli
		}
		if err := hiddenCmd(exe, "--fond").Start(); err != nil {
			logf(T("Relancement impossible : %v", "Restart failed: %v"), err)
		}
		os.Exit(0)
	}
}
