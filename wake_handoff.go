package main

import (
	"crypto/subtle"
	"encoding/json"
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
		BootTime time.Time `json:"boot_time"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.BootTime.IsZero() {
		http.Error(w, "invalid boot time", http.StatusBadRequest)
		return
	}
	now := time.Now()
	g.wakeMu.Lock()
	claim := !g.pendingWake.IsZero() && !g.wakeClaimed && now.Sub(g.pendingWake) >= 0 && now.Sub(g.pendingWake) <= 8*time.Minute && body.BootTime.After(g.pendingWake.Add(2*time.Second)) && !body.BootTime.After(now.Add(5*time.Second))
	if claim {
		g.wakeClaimed = true
	}
	g.wakeMu.Unlock()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"boot_arch": claim})
}
