package main

// Une connexion par imprimante (MQTT local en TLS, port 8883). Lecture seule.

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type PrinterCfg struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Model   string `json:"model"`
	IP      string `json:"ip"`
	Serial  string `json:"serial"`
	Code    string `json:"-"`        // en mémoire uniquement
	CodeEnc string `json:"code_enc"` // chiffré (Windows : DPAPI, lié à ton compte)
	Enabled bool   `json:"enabled"`
	Camera  bool   `json:"camera"` // flux caméra via go2rtc (X1 / P2 / H2)
}

type Printer struct {
	Cfg       PrinterCfg
	mu        sync.Mutex
	state     map[string]any
	connected bool
	lastMsg   time.Time
	lastErr   string
	authErr   bool // dernière erreur = code d'accès refusé par l'imprimante
	remVal    float64
	remAt     time.Time
	lastState string
	cancel    context.CancelFunc
	demo      *demoSim
	job       *Job
	soonFor   string       // impression pour laquelle « plus que 10 min » a déjà été envoyé
	out       net.Conn     // connexion en cours, pour envoyer une commande (lumière)
	wmu       sync.Mutex   // une seule écriture à la fois sur la connexion
	samples   [][4]float64 // historique des températures : [unix, buse, plateau, chambre], 1 point / 10 s, 30 min
}

var stages = map[int]string{0: "Impression", 1: "Nivellement du plateau", 2: "Préchauffage du plateau", 3: "Calibrage vibrations",
	4: "Changement de filament", 5: "Pause", 6: "Filament épuisé", 7: "Chauffe de la buse", 8: "Calibrage extrusion",
	9: "Scan du plateau", 10: "Inspection 1re couche", 11: "Détection du plateau", 12: "Calibrage lidar", 13: "Mise à l'origine",
	14: "Nettoyage de la buse", 16: "Pause utilisateur", 17: "Capot ouvert", 18: "Calibrage lidar", 19: "Calibrage débit",
	20: "Température buse anormale", 21: "Température plateau anormale", 22: "Déchargement filament", 24: "Chargement filament",
	29: "Refroidissement chambre"}

func newPrinter(c PrinterCfg) *Printer { return &Printer{Cfg: c, state: map[string]any{}, remVal: -1} }

// mergeList : les listes d'objets avec un "id" (unités AMS, bobines) sont fusionnées élément par élément,
// car l'imprimante n'envoie souvent que ce qui a changé.
func mergeList(dst, src []any) []any {
	idx := map[string]map[string]any{}
	for _, d := range dst {
		dm, ok := d.(map[string]any)
		if !ok {
			return src
		}
		id, ok := dm["id"]
		if !ok {
			return src
		}
		idx[fmt.Sprint(id)] = dm
	}
	out := dst
	for _, v := range src {
		sm, ok := v.(map[string]any)
		if !ok {
			return src
		}
		id, ok := sm["id"]
		if !ok {
			return src
		}
		if dm, ok := idx[fmt.Sprint(id)]; ok {
			merge(dm, sm)
		} else {
			out = append(out, sm)
		}
	}
	return out
}

func merge(dst, src map[string]any) {
	for k, v := range src {
		if sl, ok := v.([]any); ok {
			if dl, ok2 := dst[k].([]any); ok2 && len(sl) > 0 {
				dst[k] = mergeList(dl, sl)
				continue
			}
		}
		if sm, ok := v.(map[string]any); ok {
			if dm, ok2 := dst[k].(map[string]any); ok2 {
				merge(dm, sm)
				continue
			}
		}
		dst[k] = v
	}
}

func num(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	case string:
		var f float64
		_, err := fmt.Sscan(x, &f)
		return f, err == nil
	}
	return 0, false
}

func cleanName(n string) string {
	for _, ext := range []string{".gcode.3mf", ".3mf", ".gcode"} {
		if strings.HasSuffix(strings.ToLower(n), ext) {
			n = n[:len(n)-len(ext)]
		}
	}
	return n
}

// Summary : état lisible, identique pour le tableau de bord, l'overlay et live.js.
func (p *Printer) Summary() map[string]any {
	if p.demo != nil {
		return p.demo.summary(p)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	s := p.state
	out := map[string]any{
		"id": p.Cfg.ID, "printer": p.Cfg.Name, "model": p.Cfg.Model, "enabled": p.Cfg.Enabled,
		"ok": p.connected && time.Since(p.lastMsg) < 30*time.Second, "error": p.lastErr, "auth_error": p.authErr,
		"state": s["gcode_state"], "percent": s["mc_percent"], "remaining_min": s["mc_remaining_time"],
		"layer": s["layer_num"], "layers": s["total_layer_num"],
		"nozzle": s["nozzle_temper"], "nozzle_target": s["nozzle_target_temper"],
		"bed": s["bed_temper"], "bed_target": s["bed_target_temper"], "chamber": s["chamber_temper"],
		"speed": s["spd_lvl"], "print_error": s["print_error"], "name": "", "stage": "", "filament": nil, "color": nil, "remaining_sec": nil,
	}
	if !p.lastMsg.IsZero() {
		out["age"] = time.Since(p.lastMsg).Seconds()
	}
	name, _ := s["subtask_name"].(string)
	if name == "" {
		name, _ = s["gcode_file"].(string)
	}
	out["name"] = cleanName(name)
	if st, ok := num(s["stg_cur"]); ok {
		out["stage"] = stages[int(st)]
	}
	if p.remVal >= 0 {
		v := p.remVal * 60
		r := v - time.Since(p.remAt).Seconds()
		if r < v-59 {
			r = v - 59
		}
		if r < 0 {
			r = 0
		}
		out["remaining_sec"] = int(r)
	}
	units, ext, cur := amsInfo(s)
	out["ams"], out["ext"] = units, ext
	if cur != nil {
		out["color"], out["filament"] = cur["color"], cur["type"]
	}
	if st, ok := num(s["gcode_start_time"]); ok && st > 1.6e9 {
		out["start_ts"] = int64(st)
	}
	out["camera"] = p.Cfg.Camera && camAvailable()
	details(s, out)
	if p.job != nil {
		out["job_start"] = p.job.Start
	}
	out["ip"], out["serial"] = p.Cfg.IP, p.Cfg.Serial
	return out
}

func (p *Printer) Start(onChange func(*Printer)) {
	p.Stop()
	p.mu.Lock()
	p.state, p.connected, p.lastErr, p.authErr, p.remVal = map[string]any{}, false, "", false, -1
	p.mu.Unlock()
	if !p.Cfg.Enabled || p.demo != nil || p.Cfg.IP == "" || p.Cfg.Serial == "" || p.Cfg.Code == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	go func() {
		for ctx.Err() == nil {
			began := time.Now()
			err := p.session(ctx, onChange)
			p.mu.Lock()
			p.connected = false
			if err != nil && ctx.Err() == nil {
				var ae authError
				p.lastErr, p.authErr = err.Error(), errors.As(err, &ae)
			}
			p.mu.Unlock()
			onChange(p)
			if ctx.Err() != nil {
				return
			}
			wait := 10 * time.Second
			if time.Since(began) > time.Minute { // la session tournait bien : on se reconnecte vite
				wait = 2 * time.Second
			}
			logf(T("[%s] injoignable : %v (nouvel essai dans %d s)", "[%s] unreachable: %v (retry in %d s)"), p.Cfg.Name, err, int(wait.Seconds()))
			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
			}
		}
	}()
}

func (p *Printer) Stop() {
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
}

// ---------- mini client MQTT 3.1.1
func mstr(s string) []byte {
	b := make([]byte, 2+len(s))
	binary.BigEndian.PutUint16(b, uint16(len(s)))
	copy(b[2:], s)
	return b
}
func mlen(n int) []byte {
	var out []byte
	for {
		d := byte(n % 128)
		n /= 128
		if n > 0 {
			d |= 0x80
		}
		out = append(out, d)
		if n == 0 {
			return out
		}
	}
}
func packet(t byte, body []byte) []byte {
	return append(append([]byte{t}, mlen(len(body))...), body...)
}

func readPacket(r *bufio.Reader) (byte, []byte, error) {
	h, err := r.ReadByte()
	if err != nil {
		return 0, nil, err
	}
	mult, ln := 1, 0
	for i := 0; ; i++ {
		d, err := r.ReadByte()
		if err != nil {
			return 0, nil, err
		}
		ln += int(d&127) * mult
		mult *= 128
		if d&128 == 0 {
			break
		}
		if i > 3 {
			return 0, nil, errors.New("paquet invalide")
		}
	}
	if ln > 8<<20 {
		return 0, nil, errors.New("paquet trop grand")
	}
	body := make([]byte, ln)
	_, err = io.ReadFull(r, body)
	return h, body, err
}

func (p *Printer) session(ctx context.Context, onChange func(*Printer)) error {
	c := p.Cfg
	d := net.Dialer{Timeout: 10 * time.Second}
	raw, err := d.DialContext(ctx, "tcp", net.JoinHostPort(c.IP, "8883"))
	if err != nil {
		return err
	}
	conn := tls.Client(raw, &tls.Config{InsecureSkipVerify: true, ServerName: c.IP}) // certificat auto-signé de l'imprimante
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	conn.SetDeadline(time.Now().Add(15 * time.Second))
	if err := conn.Handshake(); err != nil {
		return fmt.Errorf("TLS : %w", err)
	}
	vh := append(mstr("MQTT"), 4, 0xC2, 0, 30)
	pl := append(append(mstr(fmt.Sprintf("pm-%d-%s", os.Getpid(), c.ID)), mstr("bblp")...), mstr(c.Code)...)
	if _, err := conn.Write(packet(0x10, append(vh, pl...))); err != nil {
		return err
	}
	r := bufio.NewReaderSize(conn, 1<<16)
	h, body, err := readPacket(r)
	if err != nil {
		return err
	}
	if h>>4 != 2 || len(body) < 2 || body[1] != 0 {
		rc := -1
		if len(body) > 1 {
			rc = int(body[1])
		}
		return authError{rc}
	}
	conn.SetDeadline(time.Time{}) // fin de la connexion : on lève le délai global (sinon les pings ne partent plus après 15 s)
	conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	conn.Write(packet(0x82, append([]byte{0, 1}, append(mstr("device/"+c.Serial+"/report"), 0)...)))
	req, _ := json.Marshal(map[string]any{"pushing": map[string]string{"sequence_id": "1", "command": "pushall"}})
	conn.Write(packet(0x30, append(mstr("device/"+c.Serial+"/request"), req...)))
	p.mu.Lock()
	p.connected, p.lastErr, p.authErr, p.out = true, "", false, conn
	p.mu.Unlock()
	defer func() { p.mu.Lock(); p.out = nil; p.mu.Unlock() }()
	logf(T("[%s] connectée (%s)", "[%s] connected (%s)"), c.Name, c.IP)
	onChange(p)
	lastPing, lastRx, began, dumped := time.Now(), time.Now(), time.Now(), false
	for {
		if time.Since(lastPing) > 15*time.Second {
			p.wmu.Lock()
			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			_, perr := conn.Write([]byte{0xC0, 0})
			p.wmu.Unlock()
			if perr != nil {
				return fmt.Errorf(T("envoi impossible : %w", "send failed: %w"), perr)
			}
			lastPing = time.Now()
		}
		conn.SetReadDeadline(time.Now().Add(16 * time.Second))
		h, body, err := readPacket(r)
		if err == nil {
			lastRx = time.Now()
		}
		if err != nil {
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				if time.Since(lastRx) < 40*time.Second {
					continue // rien reçu depuis 16 s : on envoie un ping au tour suivant
				}
				return errors.New(T("plus de nouvelles de l'imprimante", "no news from the printer"))
			}
			return err
		}
		if h>>4 != 3 || len(body) < 2 {
			continue
		}
		off := 2 + int(binary.BigEndian.Uint16(body[:2]))
		if (h>>1)&3 != 0 {
			off += 2
		}
		if off > len(body) {
			continue
		}
		var msg map[string]any
		if json.Unmarshal(body[off:], &msg) != nil {
			continue
		}
		if pr, ok := msg["print"].(map[string]any); ok {
			p.mu.Lock()
			if rv, ok := num(pr["mc_remaining_time"]); ok && rv != p.remVal {
				p.remVal, p.remAt = rv, time.Now()
			}
			merge(p.state, pr)
			p.lastMsg = time.Now()
			if !dumped && time.Since(began) > 4*time.Second { // copie de l'état reçu, pour le diagnostic
				dumped = true
				if b, err := json.MarshalIndent(p.state, "", " "); err == nil {
					os.WriteFile(filepath.Join(exeDir, "etat_"+c.ID+".json"), b, 0644)
				}
			}
			p.sample()
			p.mu.Unlock()
			onChange(p)
		}
	}
}

func trayInfo(t map[string]any, slot int, active bool) map[string]any {
	ty, _ := t["tray_type"].(string)
	o := map[string]any{"slot": slot, "type": ty, "active": active, "empty": ty == ""}
	if c, _ := t["tray_color"].(string); len(c) >= 6 {
		o["color"] = "#" + c[:6]
	}
	if b, _ := t["tray_sub_brands"].(string); b != "" {
		o["brand"] = b
	}
	if r, ok := num(t["remain"]); ok && r >= 0 && r <= 100 {
		o["remain"] = int(r)
	}
	if w, ok := num(t["tray_weight"]); ok && w > 0 {
		o["weight"] = w
	}
	return o
}

// amsInfo : unités AMS (4 emplacements chacune), bobine externe, et bobine utilisée en ce moment.
func amsInfo(s map[string]any) (units []map[string]any, ext map[string]any, cur map[string]any) {
	now := -1.0
	if ams, ok := s["ams"].(map[string]any); ok {
		if v, ok := num(ams["tray_now"]); ok {
			now = v
		}
		list, _ := ams["ams"].([]any)
		for ui, u := range list {
			um, ok := u.(map[string]any)
			if !ok {
				continue
			}
			uid := ui
			if v, ok := num(um["id"]); ok {
				uid = int(v)
			}
			unit := map[string]any{"id": uid, "trays": []map[string]any{}}
			if h, ok := num(um["humidity_raw"]); ok && h > 0 {
				unit["humidity"] = int(h)
			}
			if t, ok := num(um["temp"]); ok && t > 0 {
				unit["temp"] = t
			}
			trays, _ := um["tray"].([]any)
			var tl []map[string]any
			for ti, t := range trays {
				tm, ok := t.(map[string]any)
				if !ok {
					continue
				}
				sl := ti
				if v, ok := num(tm["id"]); ok {
					sl = int(v)
				}
				active := now >= 0 && now < 254 && int(now) == uid*4+sl
				info := trayInfo(tm, sl, active)
				if active {
					cur = info
				}
				tl = append(tl, info)
			}
			unit["trays"] = tl
			units = append(units, unit)
		}
	}
	if vt, ok := s["vt_tray"].(map[string]any); ok {
		ext = trayInfo(vt, 254, now == 254 || (now < 0 && len(units) == 0))
		if ext["active"] == true && ext["empty"] == false {
			cur = ext
		}
	}
	return
}

func (p *Printer) sample() { // à appeler avec p.mu verrouillé
	now := float64(time.Now().Unix())
	if n := len(p.samples); n > 0 && now-p.samples[n-1][0] < 10 {
		return
	}
	g := func(k string) float64 { v, _ := num(p.state[k]); return v }
	p.samples = append(p.samples, [4]float64{now, g("nozzle_temper"), g("bed_temper"), g("chamber_temper")})
	if len(p.samples) > 180 {
		p.samples = p.samples[len(p.samples)-180:]
	}
}

var speeds = map[int]string{1: "Silencieux", 2: "Standard", 3: "Sport", 4: "Ludicrous"}

// details : infos complémentaires pour la vue détaillée.
func details(s, out map[string]any) {
	fan := func(k string) any {
		if v, ok := num(s[k]); ok {
			return int(v/15*100 + .5)
		}
		return nil
	}
	out["fan_part"], out["fan_aux"], out["fan_chamber"], out["fan_heatbreak"] = fan("cooling_fan_speed"), fan("big_fan1_speed"), fan("big_fan2_speed"), fan("heatbreak_fan_speed")
	if v, ok := num(s["spd_lvl"]); ok {
		out["speed_name"] = speeds[int(v)]
	}
	if v, ok := num(s["spd_mag"]); ok {
		out["speed_pct"] = int(v)
	}
	out["wifi"] = s["wifi_signal"]
	out["nozzle_diameter"] = s["nozzle_diameter"]
	if t, _ := s["nozzle_type"].(string); t != "" {
		out["nozzle_type"] = map[string]string{"stainless_steel": T("Acier inox", "Stainless steel"), "hardened_steel": T("Acier trempé", "Hardened steel"), "brass": T("Laiton", "Brass")}[t]
		if out["nozzle_type"] == "" {
			out["nozzle_type"] = t
		}
	}
	if l, ok := s["lights_report"].([]any); ok {
		for _, x := range l {
			if m, ok := x.(map[string]any); ok && m["node"] == "chamber_light" {
				out["light"] = m["mode"]
			}
		}
	}
	var hms []string
	if l, ok := s["hms"].([]any); ok {
		for _, x := range l {
			m, ok := x.(map[string]any)
			if !ok {
				continue
			}
			a, _ := num(m["attr"])
			c, _ := num(m["code"])
			ai, ci := uint32(a), uint32(c)
			hms = append(hms, fmt.Sprintf("%04X-%04X-%04X-%04X", ai>>16, ai&0xFFFF, ci>>16, ci&0xFFFF))
		}
	}
	out["hms"] = hms
	if v, ok := num(s["print_error"]); ok && v != 0 {
		out["print_error"] = fmt.Sprintf("%08X", uint32(v))
	} else {
		out["print_error"] = nil
	}
}

func (p *Printer) Temps() [][4]float64 {
	if p.demo != nil {
		return p.demo.temps()
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([][4]float64(nil), p.samples...)
}

// authError : l'imprimante a refusé la connexion MQTT (code d'accès faux ou changé).
// Distinguée des erreurs réseau pour afficher « Code d'accès refusé » au lieu de « injoignable ».
type authError struct{ rc int }

func (e authError) Error() string {
	return fmt.Sprintf(T("connexion refusée (code %d) : vérifie le code d'accès", "connection refused (code %d): check the access code"), e.rc)
}

// checkCode tente une connexion MQTT éphémère pour vérifier le code d'accès avant d'enregistrer.
// Renvoie authError si l'imprimante refuse le code ; toute autre erreur (imprimante éteinte,
// autre réseau, trop de connexions) n'empêche pas l'enregistrement. Ne touche pas à session().
func checkCode(ip, code string) error {
	d := net.Dialer{Timeout: 4 * time.Second}
	raw, err := d.Dial("tcp", net.JoinHostPort(ip, "8883"))
	if err != nil {
		return err
	}
	conn := tls.Client(raw, &tls.Config{InsecureSkipVerify: true, ServerName: ip})
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(6 * time.Second))
	if err := conn.Handshake(); err != nil {
		return err
	}
	vh := append(mstr("MQTT"), 4, 0xC2, 0, 30)
	pl := append(append(mstr(fmt.Sprintf("pm-%d-test", os.Getpid())), mstr("bblp")...), mstr(code)...)
	if _, err := conn.Write(packet(0x10, append(vh, pl...))); err != nil {
		return err
	}
	h, body, err := readPacket(bufio.NewReader(conn))
	if err != nil {
		return err
	}
	if h>>4 != 2 || len(body) < 2 || body[1] != 0 {
		rc := -1
		if len(body) > 1 {
			rc = int(body[1])
		}
		return authError{rc}
	}
	conn.Write([]byte{0xE0, 0}) // DISCONNECT propre : libère tout de suite la place côté imprimante
	return nil
}
