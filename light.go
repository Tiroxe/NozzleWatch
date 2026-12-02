package main

// Commande lumière de la chambre (système « ledctrl »).
// Contrairement aux commandes d'impression, elle n'exige PAS le mode développeur.

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// Light allume ou éteint la lumière de la chambre de l'imprimante.
func (p *Printer) Light(on bool) error {
	if p.demo != nil {
		return nil // mode démo : on ne touche à rien
	}
	mode := "off"
	if on {
		mode = "on"
	}
	msg := map[string]any{"system": map[string]any{
		"command": "ledctrl", "led_node": "chamber_light", "led_mode": mode,
		"led_on_time": 500, "led_off_time": 500, "loop_times": 0, "interval_time": 0,
	}}
	return p.sendCmd(msg)
}

// sendCmd envoie un message MQTT à l'imprimante sur la connexion en cours.
func (p *Printer) sendCmd(msg map[string]any) error {
	p.mu.Lock()
	c, serial := p.out, p.Cfg.Serial
	p.mu.Unlock()
	if c == nil {
		return errors.New(T("imprimante non connectée", "printer not connected"))
	}
	seq := strconv.FormatInt(time.Now().UnixMilli(), 10)
	for _, k := range []string{"print", "system"} {
		if m, ok := msg[k].(map[string]any); ok {
			m["sequence_id"] = seq
		}
	}
	req, _ := json.Marshal(msg)
	p.wmu.Lock()
	c.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_, err := c.Write(packet(0x30, append(mstr("device/"+serial+"/request"), req...)))
	p.wmu.Unlock()
	if err != nil {
		return fmt.Errorf(T("envoi impossible : %w", "send failed: %w"), err)
	}
	logf(T("[%s] commande lumière envoyée", "[%s] light command sent"), p.Cfg.Name)
	return nil
}
