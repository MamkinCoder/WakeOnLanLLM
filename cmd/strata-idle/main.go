package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/MamkinCoder/WakeOnLanLLM/internal/strata"
)

type controller struct {
	mu          sync.Mutex
	active      int
	lastRestart time.Time
	restart     func(context.Context) error
	last        time.Time
	start       func(context.Context) error
	poweroff    func() error
	canPoweroff func(time.Time, time.Duration) (bool, error)
}

func (c *controller) begin(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.active++
	if err := c.start(ctx); err != nil {
		c.active--
		c.last = time.Now()
		return err
	}
	return nil
}

func (c *controller) end() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.active--
	c.last = time.Now()
}

func (c *controller) shutdownIfIdle(now time.Time, idle time.Duration) error {
	allowed, err := c.canPoweroff(now, idle)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.active != 0 || now.Sub(c.last) < idle {
		return nil
	}
	if !allowed {
		return nil
	}
	return c.poweroff()
}

func systemctl(ctx context.Context, action string) error {
	return exec.CommandContext(ctx, "/usr/bin/systemctl", action, "strata-qwen4.service").Run()
}

func waitReady(ctx context.Context, client *http.Client, target string) error {
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target+"/health", nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func handler(c *controller, strataTarget, radTarget *url.URL) http.Handler {
	metricsClient := &http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	proxy := &httputil.ReverseProxy{Rewrite: func(req *httputil.ProxyRequest) {
		req.SetURL(activeTarget(strataTarget, radTarget))
		req.Out.Header.Del("Authorization")
	}}
	proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, err error) {
		log.Printf("model proxy: %v", err)
		http.Error(w, "model unavailable", http.StatusBadGateway)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		target := activeTarget(strataTarget, radTarget)
		if r.Method == "POST" && r.URL.Path == "/strata/restart" {
			c.restartStrata(w, r)
			return
		}
		if r.Method == "POST" && r.URL.Path == "/strata/mode" {
			c.selectMode(w, r, metricsClient, strataTarget, radTarget)
			return
		}
		if r.URL.Path == "/health" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"status": "ok", "model": "qwen4-35b-a3b"})
			return
		}
		if r.URL.Path == "/v1/models" {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"object":"list","data":[{"id":"qwen4-35b-a3b","object":"model","owned_by":"qwen"}]}`))
			return
		}
		if r.Method == http.MethodGet && (r.URL.Path == "/strata/stats" || r.URL.Path == "/strata/monitor" || r.URL.Path == "/strata/heat") {
			endpoint := "/metrics"
			if r.URL.Path == "/strata/heat" {
				endpoint = "/api/expert-heat"
			}
			req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target.String()+endpoint, nil)
			if err != nil {
				w.WriteHeader(503)
				return
			}
			resp, err := metricsClient.Do(req)
			if err != nil {
				w.WriteHeader(503)
				return
			}
			defer resp.Body.Close()
			var m any
			var ok bool
			switch r.URL.Path {
			case "/strata/monitor":
				m, ok = strata.Monitor(resp.Body)
			case "/strata/heat":
				m, ok = strata.ReadHeat(resp.Body)
			default:
				m, ok = strata.Read(resp.Body)
			}
			if !ok || resp.StatusCode != 200 {
				w.WriteHeader(503)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(m)
			return
		}
		if r.Method != http.MethodPost || (r.URL.Path != "/v1/chat/completions" && r.URL.Path != "/v1/completions") {
			http.NotFound(w, r)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
		err := c.begin(ctx)
		cancel()
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("model startup: %v", err)
			}
			http.Error(w, "model unavailable", http.StatusServiceUnavailable)
			return
		}
		defer c.end()
		proxy.ServeHTTP(w, r)
	})
}

func main() {
	shutdownIdle := 40 * time.Minute
	if value := os.Getenv("STRATA_SHUTDOWN_IDLE_TIMEOUT"); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil || parsed <= 0 {
			log.Fatal("invalid STRATA_SHUTDOWN_IDLE_TIMEOUT")
		}
		shutdownIdle = parsed
	}
	strataTarget, _ := url.Parse("http://127.0.0.1:8083")
	radTarget, _ := url.Parse("http://127.0.0.1:8084")
	client := &http.Client{Timeout: 2 * time.Second}
	c := &controller{last: time.Now()}
	c.start = func(ctx context.Context) error {
		if activeEngine() == "radiance" {
			if err := systemctlSvc(ctx, "start", radianceService); err != nil {
				return err
			}
			return waitReady(ctx, client, radTarget.String())
		}
		if err := systemctl(ctx, "start"); err != nil {
			return err
		}
		return waitReady(ctx, client, strataTarget.String())
	}
	c.restart = func(ctx context.Context) error {
		if activeEngine() == "radiance" {
			if err := systemctlSvc(ctx, "restart", radianceService); err != nil {
				return err
			}
			return waitReady(ctx, client, radTarget.String())
		}
		if err := systemctl(ctx, "restart"); err != nil {
			return err
		}
		return waitReady(ctx, client, strataTarget.String())
	}
	c.poweroff = func() error { return exec.Command("/usr/bin/systemctl", "poweroff").Run() }
	watcher := &desktopWatcher{activity: make(map[string]*desktopActivity)}
	c.canPoweroff = watcher.idle
	log.Printf("PC idle shutdown timeout %s", shutdownIdle)
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for now := range ticker.C {
			if err := c.shutdownIfIdle(now, shutdownIdle); err != nil {
				log.Printf("idle shutdown: %v", err)
			}
		}
	}()
	server := &http.Server{Addr: ":8081", Handler: handler(c, strataTarget, radTarget), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}

func (c *controller) restartStrata(w http.ResponseWriter, r *http.Request) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || host != "10.77.0.1" || r.Header.Get("X-Lab-Restart") != "confirm" {
		w.WriteHeader(403)
		return
	}
	if !c.mu.TryLock() {
		w.WriteHeader(409)
		return
	}
	defer c.mu.Unlock()
	if time.Since(c.lastRestart) < time.Minute {
		w.WriteHeader(429)
		return
	}
	c.lastRestart = time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	log.Printf("Lab restarting Strata with %d active requests", c.active)
	err = c.restart(ctx)
	c.last = time.Now()
	if err != nil {
		log.Printf("Strata restart: %v", err)
		w.WriteHeader(503)
		return
	}
	w.WriteHeader(204)
}
