package app

import (
	"bytes"
	"encoding/json"
	"log"
	"strings"
	"testing"
)

func TestNativeStopProvenanceDoesNotRecordDrafts(t *testing.T) {
	a, _ := liveApp()
	a.draft["t1"] = "PRIVATE_DRAFT"
	var out bytes.Buffer
	old := log.Writer()
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(old) })
	first := a.stopPayload("t1", "composer-button")
	second := a.stopPayload("t1", "escape-shortcut")
	one := first["stopOrigin"].(map[string]any)
	two := second["stopOrigin"].(map[string]any)
	if one["requestId"] == two["requestId"] || one["source"] != "composer-button" || two["source"] != "escape-shortcut" {
		t.Fatal("stop requests cannot be distinguished")
	}
	if !strings.Contains(one["caller"].(string), "stop_origin_test.go:") {
		t.Fatalf("missing actual stop call site: %v", one["caller"])
	}
	b, _ := json.Marshal(first)
	if strings.Contains(out.String()+string(b), "PRIVATE_DRAFT") {
		t.Fatal("stop provenance recorded a draft")
	}
}
