package strata

import (
	"encoding/json"
	"io"
	"strings"
)

var fields = map[string]string{
	"engine":             "max_context experts expert_slots expert_cache_mib gen spec mtp_max",
	"live":               "tok_s tok_s_mean prompt_read prompt_total prompt_tokens reused parallel running generated queued max_tokens prefill_tok_s_mean",
	"hardware":           "gpu_util gpu_mem_used gpu_mem_total gpu_temp gpu_power gpu_power_limit gpu_pcie_gen gpu_pcie_gen_max gpu_pcie_width gpu_pcie_width_max gpu_pcie_rx_mb cpu ram_used ram_total disk_read_mb disk_write_mb",
	"hardware_static":    "threads cores",
	"totals":             "since requests prompt_tokens reused output_tokens prompt_ms decode_ms drafts_offered drafts_accepted",
	"conversation_cache": "budget_mib slots parked bytes parks restores evictions last_tokens last_at requests requests_reused reused_tokens prompt_tokens last_reused last_prompt",
}

func numbers(src map[string]any, keys string) map[string]any {
	dst := map[string]any{}
	for _, key := range strings.Fields(keys) {
		if n, ok := src[key].(float64); ok {
			dst[key] = n
		}
	}
	return dst
}

func word(v any, allowed string) string {
	for _, s := range strings.Fields(allowed) {
		if v == s {
			return s
		}
	}
	return ""
}

func Monitor(r io.Reader) (map[string]any, bool) {
	var raw map[string]any
	if json.NewDecoder(io.LimitReader(r, 1<<20)).Decode(&raw) != nil {
		return nil, false
	}
	out := map[string]any{}
	for section, keys := range fields {
		src, _ := raw[section].(map[string]any)
		dst := numbers(src, keys)
		switch section {
		case "live":
			state := word(src["state"], "reading generating idle unloaded")
			if state == "" {
				return nil, false
			}
			dst["state"] = state
		case "engine":
			dst["drafting"] = word(src["drafting"], "mtp off")
		case "conversation_cache":
			dst["enabled"] = src["enabled"] == true
			dst["last_event"] = word(src["last_event"], "parked restored")
		}
		out[section] = dst
	}
	history, _ := raw["history"].(map[string]any)
	series := map[string][]any{}
	for _, k := range strings.Fields("gpu_util gpu_mem_used gpu_temp gpu_power gpu_pcie_rx_mb cpu disk_read_mb tok_s prefill_tok_s_mean") {
		samples, _ := history[k].([]any)
		if len(samples) > 60 {
			samples = samples[len(samples)-60:]
		}
		for i, s := range samples {
			if _, ok := s.(float64); !ok {
				samples[i] = nil
			}
		}
		series[k] = samples
	}
	out["history"] = series
	rows, _ := raw["requests"].([]any)
	requests := make([]map[string]any, 0, 12)
	for _, row := range rows {
		src, ok := row.(map[string]any)
		if !ok {
			continue
		}
		dst := numbers(src, "time gen prompt_tokens reused output_tokens prompt_ms decode_tok_s hit_rate pcie_share duration_s drafts_accepted drafts_offered")
		dst["finish"] = word(src["finish"], "stop length cancel disconnect error timeout tool_calls")
		requests = append(requests, dst)
		if len(requests) == 12 {
			break
		}
	}
	out["requests"] = requests
	return out, true
}

type Heat struct {
	Layers  int     `json:"layers"`
	Experts int     `json:"experts"`
	Ranked  int     `json:"ranked"`
	Rank    []int   `json:"rank"`
	SavedAt float64 `json:"saved_at"`
	Every   int     `json:"every_min"`
}

func ReadHeat(r io.Reader) (Heat, bool) {
	var h Heat
	if json.NewDecoder(io.LimitReader(r, 128<<10)).Decode(&h) != nil || h.Layers != 40 || h.Experts != 256 || len(h.Rank) != 10240 {
		return Heat{}, false
	}
	return h, true
}
