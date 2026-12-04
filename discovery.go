package main

// Découverte automatique des imprimantes Bambu sur le réseau local (SSDP / UDP),
// exactement comme Bambu Studio : les imprimantes diffusent leur IP + numéro de
// série en multicast. Le code d'accès (8 caractères), lui, n'est jamais diffusé :
// il reste à saisir à la main. On récupère donc l'IP, le n° de série et le modèle.

import (
	"net"
	"strings"
	"sync"
	"time"
)

type discovered struct {
	Serial string    `json:"serial"`
	IP     string    `json:"ip"`
	Model  string    `json:"model"`
	Name   string    `json:"name"`
	Seen   time.Time `json:"-"`
}

var (
	discMu  sync.Mutex
	discMap = map[string]*discovered{}
)

// modelFromDev traduit le code DevModel.bambu.com en nom de modèle lisible.
// Code inconnu => chaîne vide : on laissera le modèle par défaut du formulaire.
func modelFromDev(code string) string {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	// Codes repris des fiches imprimantes de Bambu Studio (model_id). Le X1 simple
	// n'existe pas dans le formulaire : on prend X1 Carbon (même caméra).
	case "BL-P001", "BL-P002", "3DPRINTER-X1-CARBON", "3DPRINTER-X1":
		return "X1 Carbon"
	case "C13":
		return "X1E"
	case "C11":
		return "P1P"
	case "C12":
		return "P1S"
	case "N7":
		return "P2S"
	case "N1":
		return "A1 mini"
	case "N2S":
		return "A1"
	case "O1D":
		return "H2D"
	case "O1S":
		return "H2S"
	}
	return ""
}

func parseNotify(raw string) *discovered {
	d := &discovered{Seen: time.Now()}
	for _, ln := range strings.Split(raw, "\n") {
		k, v, ok := strings.Cut(ln, ":")
		if !ok {
			continue
		}
		k = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(strings.TrimRight(v, "\r"))
		switch k {
		case "location":
			v = strings.TrimPrefix(v, "http://")
			v = strings.TrimSuffix(v, "/")
			if h, _, err := net.SplitHostPort(v); err == nil {
				v = h
			}
			d.IP = v
		case "usn":
			d.Serial = strings.ToUpper(strings.TrimPrefix(strings.ToUpper(v), "UUID:"))
			d.Serial = strings.TrimSpace(d.Serial)
		case "devmodel.bambu.com":
			d.Model = modelFromDev(v)
		case "devname.bambu.com":
			d.Name = v
		}
	}
	if d.Serial == "" || net.ParseIP(d.IP) == nil {
		return nil
	}
	return d
}

// discListen écoute en continu les annonces multicast sur un port.
func discListen(port int) {
	addr := &net.UDPAddr{IP: net.IPv4(239, 255, 255, 250), Port: port}
	conn, err := net.ListenMulticastUDP("udp4", nil, addr)
	if err != nil {
		logf(T("découverte réseau indisponible (port %d) : %v", "network discovery unavailable (port %d): %v"), port, err)
		return
	}
	conn.SetReadBuffer(1 << 16)
	buf := make([]byte, 2048)
	for {
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		if d := parseNotify(string(buf[:n])); d != nil {
			discMu.Lock()
			discMap[d.Serial] = d
			discMu.Unlock()
		}
	}
}

// startDiscovery lance l'écoute en tâche de fond au démarrage, pour que les
// imprimantes soient déjà repérées quand l'utilisateur ouvre le formulaire.
func startDiscovery() {
	go discListen(2021)
	go discListen(1990)
}

// activeProbe envoie une requête M-SEARCH pour accélérer la découverte.
func activeProbe() {
	msg := "M-SEARCH * HTTP/1.1\r\nHOST: 239.255.255.250:2021\r\nMAN: \"ssdp:discover\"\r\nMX: 1\r\nST: urn:bambulab-com:device:3dprinter:1\r\n\r\n"
	if c, err := net.Dial("udp4", "239.255.255.250:2021"); err == nil {
		c.Write([]byte(msg))
		c.Close()
	}
}

// discoverList : imprimantes vues récemment et pas encore configurées.
func discoverList() []*discovered {
	activeProbe()
	time.Sleep(1600 * time.Millisecond)
	cfgMu.Lock()
	have := map[string]bool{}
	for _, p := range cfg.Printers {
		have[strings.ToUpper(strings.TrimSpace(p.Serial))] = true
	}
	cfgMu.Unlock()
	discMu.Lock()
	defer discMu.Unlock()
	cut := time.Now().Add(-90 * time.Second)
	out := []*discovered{}
	for _, d := range discMap {
		if d.Seen.Before(cut) || have[d.Serial] {
			continue
		}
		out = append(out, d)
	}
	return out
}
