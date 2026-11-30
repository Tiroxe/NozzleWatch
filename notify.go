package main

// Notifications sur téléphone via ntfy (appli gratuite Android / iPhone, sans compte).

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func ntfyTarget(t string) (server, topic string) {
	t = strings.TrimSpace(t)
	if t == "" {
		return "", ""
	}
	if strings.HasPrefix(t, "http://") || strings.HasPrefix(t, "https://") {
		if u, err := url.Parse(t); err == nil && strings.Trim(u.Path, "/") != "" {
			return u.Scheme + "://" + u.Host, strings.Trim(u.Path, "/")
		}
		return "", ""
	}
	return "https://ntfy.sh", t
}

func phoneNotify(title, text string, tags ...string) {
	cfgMu.Lock()
	t := cfg.Ntfy
	cfgMu.Unlock()
	sendNtfy(t, title, text, tags...)
}

func sendNtfy(target, title, text string, tags ...string) error {
	server, topic := ntfyTarget(target)
	if topic == "" {
		return nil
	}
	b, _ := json.Marshal(map[string]any{"topic": topic, "title": title, "message": text, "tags": tags})
	c := http.Client{Timeout: 10 * time.Second}
	r, err := c.Post(server, "application/json", bytes.NewReader(b))
	if err != nil {
		logf("Notification téléphone impossible : %v", err)
		return err
	}
	r.Body.Close()
	if r.StatusCode >= 300 {
		logf("Notification téléphone refusée : %s", r.Status)
		return errors.New("refusée par le serveur : " + r.Status)
	}
	return nil
}
