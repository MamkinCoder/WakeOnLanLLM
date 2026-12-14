package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"sync"
	"time"
)

type controller struct {
	mu          sync.Mutex
	active      int
	last        time.Time
	lastUnload  time.Time
	start       func(context.Context) error
	stop        func() error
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

func (c *controller) unload(now time.Time, idle time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.active != 0 || now.Sub(c.last) < idle || (!c.lastUnload.IsZero() && now.Sub(c.lastUnload) < idle) {
		return nil
	}
	if err := c.stop(); err != nil {
		return err
	}
	c.lastUnload = now
	return nil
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
	return exec.CommandContext(ctx, "/usr/bin/systemctl", action, "smalltide-qwen4.service").Run()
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

func handler(c *controller, target *url.URL) http.Handler {
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, err error) {
		log.Printf("model proxy: %v", err)
		http.Error(w, "model unavailable", http.StatusBadGateway)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
		if r.URL.Path != "/v1/tide/stats" && r.URL.Path != "/expert-map" && r.URL.Path != "/v1/expert-map" {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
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
		}
		proxy.ServeHTTP(w, r)
	})
}

func main() {
	idle := 20 * time.Minute
	if value := os.Getenv("SMALLTIDE_IDLE_TIMEOUT"); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil || parsed <= 0 {
			log.Fatal("invalid SMALLTIDE_IDLE_TIMEOUT")
		}
		idle = parsed
	}
	shutdownIdle := 40 * time.Minute
	if value := os.Getenv("SMALLTIDE_SHUTDOWN_IDLE_TIMEOUT"); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil || parsed <= 0 {
			log.Fatal("invalid SMALLTIDE_SHUTDOWN_IDLE_TIMEOUT")
		}
		shutdownIdle = parsed
	}
	target, _ := url.Parse("http://127.0.0.1:8083")
	client := &http.Client{Timeout: 2 * time.Second}
	c := &controller{last: time.Now()}
	c.start = func(ctx context.Context) error {
		if err := systemctl(ctx, "start"); err != nil {
			return err
		}
		return waitReady(ctx, client, target.String())
	}
	c.stop = func() error { return systemctl(context.Background(), "stop") }
	c.poweroff = func() error { return exec.Command("/usr/bin/systemctl", "poweroff").Run() }
	watcher := &desktopWatcher{activity: make(map[string]*desktopActivity)}
	c.canPoweroff = watcher.idle
	log.Printf("model idle timeout %s; PC idle shutdown timeout %s", idle, shutdownIdle)
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for now := range ticker.C {
			if err := c.unload(now, idle); err != nil {
				log.Printf("model unload: %v", err)
			}
			if err := c.shutdownIfIdle(now, shutdownIdle); err != nil {
				log.Printf("idle shutdown: %v", err)
			}
		}
	}()
	server := &http.Server{Addr: ":8081", Handler: handler(c, target), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}
