package main

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
)

func (g *gateway) upstreamRead(r *http.Request, path string, query string, limit int64) ([]byte, error) {
	u := *g.upstream
	u.Path = path
	u.RawQuery = query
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

func (g *gateway) labStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	g.mu.Lock()
	var requests, prompt, completion, cached, biggest int64
	var active int
	for _, p := range g.db.People {
		requests += p.Requests
		prompt += p.PromptTokens
		completion += p.CompletionTokens
		cached += p.CachedTokens
		active += p.Active
		if p.BiggestPrompt > biggest {
			biggest = p.BiggestPrompt
		}
	}
	rate := g.lastRate
	firstToken := g.lastFirstToken
	g.mu.Unlock()
	result := map[string]any{"active": active, "queued": g.queued.Load(), "requests": requests, "prompt_tokens": prompt, "completion_tokens": completion, "cached_tokens": cached, "biggest_prompt": biggest, "last_rate": rate, "first_token_seconds": firstToken, "online": false}
	if !g.isGaming() {
		body, err := g.upstreamRead(r, "/v1/tide/stats", "", 1<<20)
		if err == nil {
			var raw map[string]json.RawMessage
			if json.Unmarshal(body, &raw) == nil {
				fields := []string{"vram_hit_rate_pct", "vram_resident_experts", "total_experts", "kv_pool_tokens", "max_seq", "lanes", "rescue_disk_reads", "last_req", "prefix_cache", "vram_pressure"}
				safe := make(map[string]json.RawMessage)
				for _, key := range fields {
					if value, ok := raw[key]; ok {
						safe[key] = value
					}
				}
				result["online"] = true
				result["tide"] = safe
			}
		}
	}
	json.NewEncoder(w).Encode(result)
}

func (g *gateway) expertMap(w http.ResponseWriter, r *http.Request) {
	body, err := g.upstreamRead(r, "/expert-map", "", 2<<20)
	if err != nil {
		http.Error(w, "Карта недоступна", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; img-src data:; base-uri 'none'; form-action 'none'; frame-ancestors 'self'")
	w.Write(body)
}

func (g *gateway) expertMapData(w http.ResponseWriter, r *http.Request) {
	if len(r.URL.RawQuery) > 1024 {
		http.Error(w, "invalid query", http.StatusBadRequest)
		return
	}
	body, err := g.upstreamRead(r, "/v1/expert-map", r.URL.RawQuery, 4<<20)
	if err != nil {
		http.Error(w, "Карта недоступна", http.StatusServiceUnavailable)
		return
	}
	var data map[string]json.RawMessage
	if json.Unmarshal(body, &data) != nil {
		http.Error(w, "invalid upstream data", http.StatusBadGateway)
		return
	}
	var routes []map[string]json.RawMessage
	if raw, ok := data["routes"]; ok && string(raw) != "null" {
		if json.Unmarshal(raw, &routes) != nil {
			http.Error(w, "invalid routes", http.StatusBadGateway)
			return
		}
		for _, route := range routes {
			route["token"] = json.RawMessage("null")
		}
		data["routes"], _ = json.Marshal(routes)
	}
	data["tokens_shown"] = json.RawMessage("false")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	json.NewEncoder(w).Encode(data)
}
