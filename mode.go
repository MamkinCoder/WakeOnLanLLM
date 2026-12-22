package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/MamkinCoder/WakeOnLanLLM/internal/strata"
)

type modelChoice struct {
	Selected string `json:"selected"`
	Current  string `json:"current"`
	Changed  int64  `json:"changed"`
}

func (g *gateway) choice() modelChoice {
	m := g.db.Mode
	if m.Current == "" {
		m.Current = "compact"
	}
	if m.Selected == "" {
		m.Selected = m.Current
	}
	return m
}

func (g *gateway) selectMode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	mode := r.Header.Get("X-Lab-Mode")
	if !strata.ValidMode(mode) || (r.Header.Get("Sec-Fetch-Site") != "" && r.Header.Get("Sec-Fetch-Site") != "same-origin") {
		http.Error(w, "invalid mode", 400)
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	m := g.choice()
	if m.Selected != mode {
		if time.Now().Unix()-m.Changed < 60 || g.switching {
			http.Error(w, "switch pending or cooling down", 429)
			return
		}
		prev := m
		m.Selected = mode
		m.Changed = time.Now().Unix()
		g.db.Mode = m
		if err := g.save(); err != nil {
			g.db.Mode = prev
			http.Error(w, "could not save mode", 500)
			return
		}
		g.modeError = false
		go g.syncMode()
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m)
}

func (g *gateway) syncMode() {
	g.mu.Lock()
	m := g.choice()
	if m.Current == m.Selected || g.switching || g.modeError {
		g.mu.Unlock()
		return
	}
	g.switching = true
	g.mu.Unlock()
	defer func() { g.mu.Lock(); g.switching = false; g.mu.Unlock() }()
	ctx, cancel := context.WithTimeout(context.Background(), strata.SwitchTimeout(m.Selected)+90*time.Second)
	defer cancel()
	if g.isGaming() || !g.upstreamReady(ctx) {
		return
	}
	u := *g.upstream
	u.Path = "/strata/mode"
	u.RawQuery = ""
	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), nil)
	if err != nil {
		return
	}
	req.Header.Set("X-Lab-Mode", m.Selected)
	resp, err := g.client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	g.mu.Lock()
	defer g.mu.Unlock()
	switch resp.StatusCode {
	case http.StatusNoContent:
		g.db.Mode.Current = m.Selected
		g.atomicLast = strata.Request{}
	case http.StatusConflict:
		return
	default:
		g.db.Mode.Selected = m.Current
		g.modeError = true
	}
	if err := g.save(); err != nil {
		g.db.Mode = m
	}
}

func (g *gateway) waitMode(ctx context.Context) error {
	for {
		g.mu.Lock()
		m := g.choice()
		g.mu.Unlock()
		if m.Selected == m.Current {
			return nil
		}
		g.syncMode()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(300 * time.Millisecond):
		}
		g.mu.Lock()
		failed := g.modeError
		g.mu.Unlock()
		if failed {
			return errors.New("model switch failed")
		}
	}
}

func (g *gateway) restartStrata(w http.ResponseWriter, r *http.Request) {
	if !g.checkPassword(w, r) {
		return
	}
	if g.isGaming() {
		w.WriteHeader(503)
		return
	}
	g.mu.Lock()
	if g.switching {
		g.mu.Unlock()
		w.WriteHeader(409)
		return
	}
	g.switching = true
	g.mu.Unlock()
	defer func() { g.mu.Lock(); g.switching = false; g.mu.Unlock() }()
	ctx, cancel := context.WithTimeout(r.Context(), 105*time.Second)
	defer cancel()
	u := *g.upstream
	u.Path = "/strata/restart"
	u.RawQuery = ""
	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), nil)
	if err != nil {
		w.WriteHeader(500)
		return
	}
	req.Header.Set("X-Lab-Restart", "confirm")
	resp, err := g.client.Do(req)
	if err != nil {
		w.WriteHeader(503)
		return
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case 204, 409, 429:
		w.WriteHeader(resp.StatusCode)
	default:
		w.WriteHeader(503)
	}
}
