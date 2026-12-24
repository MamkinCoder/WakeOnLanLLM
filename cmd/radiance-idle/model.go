package main

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/MamkinCoder/WakeOnLanLLM/internal/radiance"
)

const (
	radianceService = "radiance.service"
)

var (
	configLink  = "/home/ya/radiance/radiance.yaml"
	modelMarker = "/var/lib/radiance-idle/model"
	modelDir    = "/home/ya/radiance"
	radTargetURL = "http://127.0.0.1:8084"
	startStop   = systemctlSvc
)

var models = map[string]struct {
	config string
	file   string
	log    string
	gib    float64
	bytes  int64
}{
	"fast":    {config: "radiance-fast.yaml", file: "qwen4-35b-a3b-uncensored-iq3r-v4-df2.rad", log: "dl-iq4r.log", gib: 36.1, bytes: 38763888640},
	"quality": {config: "radiance-quality.yaml", file: "swift-qwen4-heretic-iq4r-v4-df2.rad", log: "dl-iq4r.log", gib: 39.4, bytes: 42312105984},
	"turbo":   {config: "radiance-turbo.yaml", file: "inkling-2-mini-abliterated-iq4r-v4.rad", log: "dl-turbo.log", gib: 14.5, bytes: 15539941888},
}

func systemctlSvc(ctx context.Context, action, unit string) error {
	return exec.CommandContext(ctx, "/usr/bin/systemctl", action, unit).Run()
}

func radTarget() *url.URL {
	u, _ := url.Parse(radTargetURL)
	return u
}

func activeModel() string {
	b, err := os.ReadFile(modelMarker)
	if err != nil {
		return "fast"
	}
	mode := strings.TrimSpace(string(b))
	if !radiance.ValidMode(mode) {
		return "fast"
	}
	return mode
}

func writeModel(mode string) {
	if err := os.WriteFile(modelMarker, []byte(mode), 0o644); err != nil {
		log.Printf("write model marker: %v", err)
	}
}

func modelList() []map[string]any {
	out := make([]map[string]any, 0, len(models))
	for _, mode := range []string{"fast", "quality", "turbo"} {
		entry := models[mode]
		path := filepath.Join(modelDir, entry.file)
		info, err := os.Stat(path)
		_, perr := os.Stat(path + ".aria2")
		partial := perr == nil
		ready := err == nil && !partial && info.Size() >= entry.bytes
		progress := 0.0
		if ready {
			progress = 1
		} else if log, err := os.ReadFile(filepath.Join(modelDir, entry.log)); err == nil {
			tail := string(log)
			if len(tail) > 4096 {
				tail = tail[len(tail)-4096:]
			}
			if i := strings.LastIndex(tail, "%) "); i > 0 {
				if j := strings.LastIndex(tail[:i], "("); j >= 0 {
					if pct, perr := strconv.Atoi(tail[j+1 : i]); perr == nil {
						progress = min(1, float64(pct)/100)
					}
				}
			}
		}
		out = append(out, map[string]any{"id": mode, "gib": entry.gib, "ready": ready, "progress": progress, "loaded": activeModel() == mode})
	}
	return out
}

func setConfig(mode string) error {
	tmp := configLink + ".next"
	os.Remove(tmp)
	if err := os.Symlink(models[mode].config, tmp); err != nil {
		return err
	}
	return os.Rename(tmp, configLink)
}

func changeModel(ctx context.Context, client *http.Client, mode string) int {
	if !radiance.ValidMode(mode) {
		return 400
	}
	if activeModel() == mode {
		return 204
	}
	prev := activeModel()
	running := startStop(ctx, "is-active", radianceService) == nil
	if running {
		if err := startStop(ctx, "stop", radianceService); err != nil {
			return 503
		}
	}
	if err := setConfig(mode); err != nil {
		return 500
	}
	writeModel(mode)
	if err := startStop(ctx, "start", radianceService); err != nil {
		writeModel(prev)
		setConfig(prev)
		if running {
			startStop(ctx, "start", radianceService)
		}
		return 503
	}
	if err := waitReady(ctx, client); err != nil {
		writeModel(prev)
		setConfig(prev)
		startStop(context.Background(), "stop", radianceService)
		if running {
			startStop(ctx, "start", radianceService)
		}
		return 503
	}
	return 204
}

func (c *controller) selectModel(w http.ResponseWriter, r *http.Request, client *http.Client) {
	mode := r.Header.Get("X-Lab-Mode")
	if !radiance.ValidMode(mode) {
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
	ctx, cancel := context.WithTimeout(r.Context(), radiance.SwitchTimeout(mode)+90*time.Second)
	defer cancel()
	code := changeModel(ctx, client, mode)
	if code != 409 {
		log.Printf("model %s: %d", mode, code)
	}
	w.WriteHeader(code)
}