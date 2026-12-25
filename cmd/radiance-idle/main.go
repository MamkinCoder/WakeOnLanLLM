package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
"os"
	"os/exec"
	"strings"
	"sync"
	"time"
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

func waitReady(ctx context.Context, client *http.Client) error {
	target := radTargetURL + "/health"
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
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

func handler(c *controller) http.Handler {
	metricsClient := &http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	proxy := &httputil.ReverseProxy{Rewrite: func(req *httputil.ProxyRequest) {
		req.SetURL(radTarget())
		req.Out.Header.Del("Authorization")
	}, ModifyResponse: func(resp *http.Response) error {
		if strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream") {
			resp.Body = newSSETap(resp.Body, tel)
		} else {
			resp.Body = newBodyTap(resp.Body, tel, resp.StatusCode)
		}
		return nil
	}}
	proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, err error) {
		log.Printf("model proxy: %v", err)
		http.Error(w, "model unavailable", http.StatusBadGateway)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" && r.URL.Path == "/restart" {
			c.restartModel(w, r)
			return
		}
		if r.Method == "POST" && r.URL.Path == "/mode" {
			c.selectModel(w, r, metricsClient)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/stats" {
			statsClient(w, r, metricsClient)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/models" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(modelList())
			return
		}
		if r.URL.Path == "/health" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"status": "ok", "model": "qwen4-35b-a3b", "loaded": activeModel()})
			return
		}
		if r.URL.Path == "/v1/models" {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"object":"list","data":[{"id":"qwen4-35b-a3b","object":"model","owned_by":"qwen"}]}`))
			return
		}
		if r.Method != http.MethodPost || (r.URL.Path != "/v1/chat/completions" && r.URL.Path != "/v1/completions") {
			http.NotFound(w, r)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
		tel.setLoading(true)
		err := c.begin(ctx)
		cancel()
		tel.setLoading(false)
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				log.Printf("model startup: %v", err)
			}
			http.Error(w, "model unavailable", http.StatusServiceUnavailable)
			return
		}
		tel.start()
		defer c.end()
		defer tel.end()
		proxy.ServeHTTP(w, r)
	})
}

func statsClient(w http.ResponseWriter, r *http.Request, client *http.Client) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, radTargetURL+"/stats", nil)
	if err != nil {
		w.WriteHeader(503)
		return
	}
	resp, err := client.Do(req)
	if err != nil {
		w.WriteHeader(503)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		w.WriteHeader(503)
		return
	}
	io.Copy(w, resp.Body)
}

func main() {
	shutdownIdle := 40 * time.Minute
	if value := os.Getenv("RADIANCE_SHUTDOWN_IDLE_TIMEOUT"); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil || parsed <= 0 {
			log.Fatal("invalid RADIANCE_SHUTDOWN_IDLE_TIMEOUT")
		}
		shutdownIdle = parsed
	}
	client := &http.Client{Timeout: 2 * time.Second}
	c := &controller{last: time.Now()}
	c.start = func(ctx context.Context) error {
		if err := startStop(ctx, "start", radianceService); err != nil {
			return err
		}
		return waitReady(ctx, client)
	}
	c.restart = func(ctx context.Context) error {
		if err := startStop(ctx, "stop", radianceService); err != nil {
			return err
		}
		if err := startStop(ctx, "start", radianceService); err != nil {
			return err
		}
		return waitReady(ctx, client)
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
	server := &http.Server{Addr: ":8081", Handler: handler(c), ReadHeaderTimeout: 10 * time.Second}
	telemetryDir()
	go telemetryLoop(client)
	log.Fatal(server.ListenAndServe())
}

func (c *controller) restartModel(w http.ResponseWriter, r *http.Request) {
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
	log.Printf("Lab restarting the model with %d active requests", c.active)
	err = c.restart(ctx)
	c.last = time.Now()
	if err != nil {
		log.Printf("model restart: %v", err)
		w.WriteHeader(503)
		return
	}
	w.WriteHeader(204)
}