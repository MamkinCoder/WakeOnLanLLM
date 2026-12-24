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
	strataService   = "strata-qwen4.service"
	radianceService = "radiance.service"
)

var (
	configLink   = "/var/lib/strata-idle/current.json"
	radTargetURL = "http://127.0.0.1:8084"
	engineMarker = "/var/lib/strata-idle/engine"
	startStop    = systemctlSvc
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

func activeTarget(strataTarget *url.URL) *url.URL {
	if activeEngine() == "radiance" {
		radTarget, _ := url.Parse(radTargetURL)
		return radTarget
	}
	return strataTarget
}

func radTarget() *url.URL {
	u, _ := url.Parse(radTargetURL)
	return u
}

func stopEngine(ctx context.Context) error {
	if activeEngine() == "radiance" {
		return startStop(ctx, "stop", radianceService)
	}
	return startStop(ctx, "stop", strataService)
}

func startEngine(ctx context.Context, client *http.Client, strataTarget *url.URL) error {
	if activeEngine() == "radiance" {
		if err := startStop(ctx, "start", radianceService); err != nil {
			return err
		}
		return waitReady(ctx, client, radTargetURL)
	}
	if err := startStop(ctx, "start", strataService); err != nil {
		return err
	}
	return waitReady(ctx, client, strataTarget.String())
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

func changeMode(client *http.Client, strataTarget *url.URL, mode string) int {
	if !strata.ValidMode(mode) {
		return 400
	}
	ctx, cancel := context.WithTimeout(context.Background(), strata.SwitchTimeout(mode))
	defer cancel()

	if mode == "radiance" {
		if activeEngine() == "radiance" {
			return 204
		}
		prev := activeEngine()
		if prev == "strata" {
			running := startStop(ctx, "is-active", strataService) == nil
			if running && !engineIdle(client, strataTarget.String()) {
				return 409
			}
			if running {
				if err := startStop(ctx, "stop", strataService); err != nil {
					return 503
				}
			}
		}
		writeEngine("radiance")
		if err := startEngine(ctx, client, strataTarget); err != nil {
			writeEngine(prev)
			if prev == "strata" {
				startStop(context.Background(), "start", strataService)
			}
			return 503
		}
		return 204
	}

	path := "/home/ya/strata/" + mode + ".json"
	old, err := os.Readlink(configLink)
	if err != nil {
		return 500
	}
	switching := activeEngine() == "radiance"
	if switching {
		if err := stopEngine(ctx); err != nil {
			return 503
		}
	}
	if old == path && !switching {
		return 204
	}
	if _, err := os.Stat(path); err != nil {
		return 503
	}
	if !switching {
		running := startStop(ctx, "is-active", strataService) == nil
		if running && !engineIdle(client, strataTarget.String()) {
			return 409
		}
	}
	if err := setConfig(path); err != nil {
		return 500
	}
	if err := startEngine(ctx, client, strataTarget); err != nil {
		if err := setConfig(old); err != nil {
			log.Printf("restore model config: %v", err)
		}
		startStop(context.Background(), "start", strataService)
		writeEngine("strata")
		return 503
	}
	writeEngine("strata")
	return 204
}

func (c *controller) selectMode(w http.ResponseWriter, r *http.Request, client *http.Client, strataTarget *url.URL) {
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
	code := changeMode(client, strataTarget, mode)
	if code != 409 {
		log.Printf("model %s: %d", mode, code)
	}
	w.WriteHeader(code)
}
