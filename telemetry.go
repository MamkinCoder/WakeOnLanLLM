package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/MamkinCoder/WakeOnLanLLM/internal/strata"
)

func (g *gateway) labStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	g.mu.Lock()
	var requests, prompt, completion, biggest int64
	var active int
	for _, p := range g.db.People {
		requests += p.Requests
		prompt += p.PromptTokens
		completion += p.CompletionTokens
		if p.BiggestPrompt > biggest {
			biggest = p.BiggestPrompt
		}
		active += p.Active
	}
	rate := g.lastRate
	g.mu.Unlock()
	result := map[string]any{"active": active, "queued": g.queued.Load(), "requests": requests, "prompt_tokens": prompt, "completion_tokens": completion, "biggest_prompt": biggest, "last_rate": rate, "online": false}
	if !g.isGaming() {
		address := os.Getenv("PC_STATS_URL")
		if address == "" {
			address = (&url.URL{Scheme: "http", Host: net.JoinHostPort(g.upstream.Hostname(), "8082"), Path: "/stats"}).String()
		}
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, address, nil)
		if err == nil {
			client := &http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
			resp, err := client.Do(req)
			if err == nil {
				body, readErr := io.ReadAll(io.LimitReader(resp.Body, 65537))
				resp.Body.Close()
				var raw map[string]json.RawMessage
				if resp.StatusCode == http.StatusOK && readErr == nil && len(body) <= 65536 && json.Unmarshal(body, &raw) == nil && raw != nil {
					safe := make(map[string]json.RawMessage)
					for _, key := range []string{"gpu_busy", "vram_used", "vram_total", "ram_used", "ram_total", "load_1m", "cpu_cores", "uptime_seconds"} {
						if value, ok := raw[key]; ok {
							safe[key] = value
						}
					}
					result["online"] = true
					result["pc"] = safe
				}
			}
		}
		if body, err := g.upstreamRead(r, "/strata/stats", 65536); err == nil {
			if m, ok := strata.Read(bytes.NewReader(body)); ok {
				result["strata"] = m
			}
		}
	}
	json.NewEncoder(w).Encode(result)
}

func (g *gateway) upstreamRead(r *http.Request, path string, limit int64) ([]byte, error) {
	u := *g.upstream
	u.Path = path
	u.RawQuery = ""
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, io.ErrUnexpectedEOF
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || int64(len(body)) > limit {
		return nil, io.ErrUnexpectedEOF
	}
	return body, nil
}
