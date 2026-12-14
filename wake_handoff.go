package main

import (
	"crypto/subtle"
	"encoding/json"
	"math"
	"net/http"
	"time"
)

func (g *gateway) claimWake(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Gateway-Secret")), []byte(g.stateSecret)) != 1 {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	var body struct {
		BootAgeSeconds *float64 `json:"boot_age_seconds"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.BootAgeSeconds == nil || math.IsNaN(*body.BootAgeSeconds) || math.IsInf(*body.BootAgeSeconds, 0) || *body.BootAgeSeconds < 0 {
		http.Error(w, "invalid boot age", http.StatusBadRequest)
		return
	}
	now := time.Now()
	g.wakeMu.Lock()
	wakeAge := now.Sub(g.pendingWake).Seconds()
	claim := !g.pendingWake.IsZero() && !g.wakeClaimed && wakeAge >= 0 && wakeAge <= 8*60 && wakeAge-*body.BootAgeSeconds >= 2
	if claim {
		g.wakeClaimed = true
	}
	g.wakeMu.Unlock()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"boot_arch": claim})
}
