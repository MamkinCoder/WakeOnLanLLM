package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"

	"github.com/MamkinCoder/WakeOnLanLLM/internal/strata"
)

const (
	configLink       = "/var/lib/strata-idle/current.json"
	engineMarker     = "/var/lib/strata-idle/engine"
	strataService    = "strata-qwen4.service"
	radianceService  = "radiance.service"
)

func systemctlSvc(ctx context.Context, action, unit string) error {
	return exec.CommandContext(ctx, "/usr/bin/systemctl", action, unit).Run()
}

func activeEngine() string {
	b, err := os.ReadFile(engineMarker)
	if err != nil {
		return "strata"
	}
	return strings.TrimSpace(string(b))
}

func writeEngine(name string) {
	if err := os.WriteFile(engineMarker, []byte(name), 0o644); err != nil {
		log.Printf("write engine marker: %v", err)
	}
}

func activeTarget(strataTarget, radTarget *url.URL) *url.URL {
	if activeEngine() == "radiance" {
		return radTarget
	}
	return strataTarget
}

func setConfig(path string) error {
	tmp := configLink + ".next"
	os.Remove(tmp)
	if err := os.Symlink(path, tmp); err != nil {
		return err
	}
	return os.Rename(tmp, configLink)
}

func engineIdle(client *http.Client, target string) bool {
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

func changeMode(client *http.Client, strataTarget, radTarget *url.URL, mode string) int {
	if !strata.ValidMode(mode) {
		return 400
	}
	ctx, cancel := context.WithTimeout(context.Background(), strata.SwitchTimeout(mode))
	defer cancel()

	if mode == "radiance" {
		if activeEngine() == "radiance" {
			return 204
		}
		running := systemctlSvc(ctx, "is-active", strataService) == nil
		if running && !engineIdle(client, strataTarget.String()) {
			return 409
		}
		if running {
			if err := systemctlSvc(ctx, "stop", strataService); err != nil {
				return 503
			}
		}
		if err := systemctlSvc(ctx, "start", radianceService); err != nil {
			if running {
				systemctlSvc(context.Background(), "start", strataService)
			}
			return 503
		}
		if waitReady(ctx, client, radTarget.String()) != nil {
			systemctlSvc(context.Background(), "stop", radianceService)
			if running {
				systemctlSvc(context.Background(), "start", strataService)
			}
			return 503
		}
		writeEngine("radiance")
		return 204
	}

	path := "/home/ya/strata/" + mode + ".json"
	old, err := os.Readlink(configLink)
	if err != nil {
		return 500
	}
	if activeEngine() == "radiance" {
		if err := systemctlSvc(ctx, "stop", radianceService); err != nil {
			return 503
		}
		writeEngine("strata")
	}
	if old == path {
		return 204
	}
	if _, err := os.Stat(path); err != nil {
		return 503
	}
	running := systemctlSvc(ctx, "is-active", strataService) == nil
	if running && !engineIdle(client, strataTarget.String()) {
		return 409
	}
	if err := setConfig(path); err != nil {
		return 500
	}
	if !running {
		writeEngine("strata")
		return 204
	}
	if err := systemctlSvc(ctx, "restart", strataService); err == nil && waitReady(ctx, client, strataTarget.String()) == nil {
		writeEngine("strata")
		return 204
	}
	if err := setConfig(old); err != nil {
		log.Printf("restore model config: %v", err)
	} else if err := systemctlSvc(context.Background(), "restart", strataService); err != nil {
		log.Printf("restore model service: %v", err)
	}
	writeEngine("strata")
	return 503
}

func (c *controller) selectMode(w http.ResponseWriter, r *http.Request, client *http.Client, target, radTarget *url.URL) {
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
	code := changeMode(client, target, radTarget, mode)
	if code != 409 {
		log.Printf("model %s: %d", mode, code)
	}
	w.WriteHeader(code)
}
