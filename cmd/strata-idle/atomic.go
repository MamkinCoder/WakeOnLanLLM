package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"time"
)

const atomicConfig = "/home/ya/strata/atomic.json"

func atomicSelected() bool {
	path, _ := os.Readlink(configLink)
	return path == atomicConfig
}

func atomicState(client *http.Client, target string) string {
	resp, err := client.Get(target + "/slots")
	if err != nil {
		return "unloaded"
	}
	defer resp.Body.Close()
	var slots []struct {
		Processing bool `json:"is_processing"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&slots) != nil || len(slots) != 1 {
		return "busy"
	}
	if slots[0].Processing {
		return "generating"
	}
	return "idle"
}

func atomicStats(w http.ResponseWriter, client *http.Client, target string) {
	state := atomicState(client, target)
	if state == "busy" {
		state = "generating"
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"engine": map[string]any{"images": false, "max_context": 524288}, "live": map[string]any{"state": state, "parallel": 1}})
}

func (c *controller) unloadAtomic(now time.Time, client *http.Client, target string) {
	if !atomicSelected() || !c.mu.TryLock() {
		return
	}
	defer c.mu.Unlock()
	if c.active != 0 || now.Sub(c.last) < 20*time.Minute || !atomicSelected() || atomicState(client, target) != "idle" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	systemctl(ctx, "stop")
}
