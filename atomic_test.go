package main

import (
	"encoding/json"
	"testing"
)

func TestAtomicRequest(t *testing.T) {
	if !hasMedia([]byte(`{"messages":[{"content":[{"type":"image_url"}]}]}`)) || hasMedia([]byte(`{"messages":[{"content":"image_url"}]}`)) {
		t.Fatal("media detection")
	}
	var r struct {
		StreamOptions map[string]bool `json:"stream_options"`
	}
	if json.Unmarshal(includeUsage([]byte(`{"stream":true,"stream_options":{"keep":true}}`)), &r) != nil || !r.StreamOptions["include_usage"] || !r.StreamOptions["keep"] {
		t.Fatal("missing usage")
	}
}
