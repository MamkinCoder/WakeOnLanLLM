package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/MamkinCoder/WakeOnLanLLM/internal/strata"
)

const configLink = "/var/lib/strata-idle/current.json"

func setConfig(path string) error {
	tmp := configLink + ".next"
	os.Remove(tmp)
	if err := os.Symlink(path, tmp); err != nil {
		return err
	}
	return os.Rename(tmp, configLink)
}

func engineIdle(client *http.Client, target string) bool {
	if atomicSelected() {
		return atomicState(client, target) == "idle"
	}
	resp, err := client.Get(target + "/metrics")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var d struct {
		Engine struct{ Arch string }
		Live   struct {
			State                               string
			Running, Queued, Waiting, Admitting *int
			Outside                             int `json:"outside_slots"`
		}
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&d) != nil {
		return false
	}
	if d.Live.Queued == nil || *d.Live.Queued != 0 || d.Live.Outside != 0 {
		return false
	}
	serial := d.Engine.Arch == "nemochonk" || d.Engine.Arch == "muse-glimmer"
	unloaded := d.Live.State == "unloaded"
	for _, n := range []*int{d.Live.Running, d.Live.Waiting, d.Live.Admitting} {
		if n == nil && (serial || unloaded) {
			continue
		}
		if n == nil || *n != 0 {
			return false
		}
	}
	return unloaded || !serial || d.Live.State == "idle"
}

func changeMode(client *http.Client, target, mode string) int {
	if !strata.ValidMode(mode) {
		return 400
	}
	path := "/home/ya/strata/" + mode + ".json"
	old, err := os.Readlink(configLink)
	if err != nil {
		return 500
	}
	if old == path {
		return 204
	}
	if _, err := os.Stat(path); err != nil {
		return 503
	}
	ctx, cancel := context.WithTimeout(context.Background(), strata.SwitchTimeout(mode))
	defer cancel()
	running := systemctl(ctx, "is-active") == nil
	if running && !engineIdle(client, target) {
		return 409
	}
	if err := setConfig(path); err != nil {
		return 500
	}
	if !running && !strata.Atomic(mode) && old != atomicConfig {
		return 204
	}
	if err := systemctl(ctx, "restart"); err == nil && waitReady(ctx, client, target) == nil {
		return 204
	}
	if err := setConfig(old); err != nil {
		log.Printf("restore model config: %v", err)
	} else if err := systemctl(context.Background(), "restart"); err != nil {
		log.Printf("restore model service: %v", err)
	}
	return 503
}

func (c *controller) selectMode(w http.ResponseWriter, r *http.Request, client *http.Client, target string) {
	mode := r.Header.Get("X-Lab-Mode")
	if !strata.ValidMode(mode) {
		http.Error(w, "invalid mode", 400)
		return
	}
	if !c.mu.TryLock() {
		w.WriteHeader(409)
		return
	}
	defer c.mu.Unlock()
	if c.active != 0 {
		w.WriteHeader(409)
		return
	}
	code := changeMode(client, target, mode)
	if code == 204 {
		c.last = time.Now()
	}
	if code != 409 {
		log.Printf("model %s: %d", mode, code)
	}
	w.WriteHeader(code)
}
