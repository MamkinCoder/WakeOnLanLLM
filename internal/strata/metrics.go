package strata

import (
	"encoding/json"
	"io"
)

type imageSupport bool

func (v *imageSupport) UnmarshalJSON(b []byte) error {
	switch string(b) {
	case "0":
		*v = false
	case "1":
		*v = true
	default:
		return json.Unmarshal(b, (*bool)(v))
	}
	return nil
}

type RadianceSnapshot struct {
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
	Requests      []struct {
		TPS   float64 `json:"tps"`
		TTFTS float64 `json:"ttft_s"`
	} `json:"requests"`
}

func ReadRadiance(r io.Reader) (RadianceSnapshot, bool) {
	var s RadianceSnapshot
	if json.NewDecoder(io.LimitReader(r, 1<<20)).Decode(&s) != nil {
		return s, false
	}
	if len(s.Requests) > 1 {
		s.Requests = s.Requests[:1]
	}
	return s, true
}

type Snapshot struct {
	Engine struct {
		Context  *int          `json:"max_context"`
		Experts  *int          `json:"experts"`
		Resident *int          `json:"expert_slots"`
		Images   *imageSupport `json:"images"`
	} `json:"engine"`
	Live struct {
		State     string   `json:"state"`
		Rate      *float64 `json:"tok_s"`
		Read      *int     `json:"prompt_read"`
		Total     *int     `json:"prompt_total"`
		Parallel  *int     `json:"parallel"`
		Generated *int     `json:"generated"`
	} `json:"live"`
	Requests []Request `json:"requests"`
}

type Request struct {
	Rate   *float64 `json:"decode_tok_s"`
	First  *float64 `json:"first_engine_token_s"`
	Hit    *float64 `json:"hit_rate"`
	Cached *int     `json:"reused"`
	Prompt *int     `json:"prompt_total"`
	Output *int     `json:"output_tokens"`
}

func Read(r io.Reader) (Snapshot, bool) {
	var m Snapshot
	if json.NewDecoder(io.LimitReader(r, 1<<20)).Decode(&m) != nil {
		return Snapshot{}, false
	}
	switch m.Live.State {
	case "generating", "reading", "idle", "unloaded":
	default:
		return Snapshot{}, false
	}
	if len(m.Requests) > 1 {
		m.Requests = m.Requests[:1]
	}
	return m, true
}
