package main

import (
	"encoding/json"
	"github.com/MamkinCoder/WakeOnLanLLM/internal/strata"
)

func hasMedia(body []byte) bool {
	var req struct {
		Messages []struct{ Content json.RawMessage }
	}
	if json.Unmarshal(body, &req) != nil {
		return false
	}
	for _, m := range req.Messages {
		var parts []struct{ Type string }
		if len(m.Content) == 0 || m.Content[0] != '[' || json.Unmarshal(m.Content, &parts) != nil {
			continue
		}
		for _, p := range parts {
			switch p.Type {
			case "image_url", "input_image", "image", "video_url", "input_audio":
				return true
			}
		}
	}
	return false
}

func includeUsage(body []byte) []byte {
	var req, opts map[string]json.RawMessage
	if json.Unmarshal(body, &req) != nil || req == nil {
		return body
	}
	if raw := req["stream_options"]; raw != nil && json.Unmarshal(raw, &opts) != nil {
		return body
	}
	if opts == nil {
		opts = make(map[string]json.RawMessage)
	}
	opts["include_usage"] = json.RawMessage("true")
	req["stream_options"], _ = json.Marshal(opts)
	out, _ := json.Marshal(req)
	return out
}

type atomicTimings struct {
	Rate float64 `json:"predicted_per_second"`
}

func atomicResult(t atomicTimings, first float64, count usage) strata.Request {
	p, o, c := int(count.PromptTokens), int(count.CompletionTokens), int(count.PromptTokensDetails.CachedTokens)
	r := strata.Request{Prompt: &p, Output: &o, Cached: &c}
	if t.Rate > 0 {
		r.Rate = &t.Rate
	}
	if first > 0 {
		r.First = &first
	}
	return r
}
