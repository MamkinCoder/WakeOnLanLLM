package radiance

import (
	"encoding/json"
	"io"
)

type Stats struct {
	Model         string  `json:"model"`
	Version       string  `json:"version"`
	UptimeS       float64 `json:"uptime_s"`
	Running       int     `json:"running"`
	Waiting       int     `json:"waiting"`
	PrefillTPS    float64 `json:"prefill_tps"`
	DecodeTPS     float64 `json:"decode_tps"`
	DraftAccept   float64 `json:"draft_accept"`
	TotalRequests int     `json:"total_requests"`
	KVUsed        int     `json:"kv_tokens_used"`
	KVTotal       int     `json:"kv_tokens_total"`
	KVMax         int     `json:"kv_tokens_max"`
	PrefixHitRate float64 `json:"prefix_hit_rate"`
	Experts       struct {
		NUnits int `json:"n_units"`
		Tiers  []struct {
			Name  string `json:"name"`
			Units int    `json:"units"`
		} `json:"tiers"`
	} `json:"experts"`
	Requests []struct {
		TPS   float64 `json:"tps"`
		TTFTS float64 `json:"ttft_s"`
	} `json:"requests"`
}

func (s Stats) VRAMExperts() (int, bool) {
	for _, tier := range s.Experts.Tiers {
		if tier.Name == "vram" {
			return tier.Units, s.Experts.NUnits > 0
		}
	}
	return 0, false
}

func Read(r io.Reader) (Stats, bool) {
	var s Stats
	if json.NewDecoder(io.LimitReader(r, 1<<20)).Decode(&s) != nil {
		return s, false
	}
	if len(s.Requests) > 1 {
		s.Requests = s.Requests[:1]
	}
	return s, true
}