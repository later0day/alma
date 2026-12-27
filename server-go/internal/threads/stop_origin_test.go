package threads

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yetone/alma/server-go/internal/wshub"
)

func TestStopReceiptPreservesFrameAndRecordsProvenance(t *testing.T) {
	s := &Service{}
	c := &wshub.Client{Request: httptest.NewRequest("GET", "http://localhost/ws/threads", nil)}
	c.Request.Header.Set("Origin", "http://localhost:23001/private?token=PRIVATE_QUERY")
	in := []byte(`{"type":"stop_generation","extra":true,"data":{"threadId":"t1","goesOn":true,"expectedCronGeneration":{"cronRunId":"r1"},"stopOrigin":{"requestId":"native-1-2-3","source":"composer-button","caller":"composer.go:435","prompt":"PRIVATE_PROMPT"}}}`)
	var logs bytes.Buffer
	old := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(old) })
	out := s.stampStop(c, "c4", in)
	var f struct {
		Extra bool `json:"extra"`
		Data  struct {
			ThreadID string          `json:"threadId"`
			Expected json.RawMessage `json:"expectedCronGeneration"`
			Origin   stopTrace       `json:"stopOrigin"`
			GoesOn   bool            `json:"goesOn"`
		} `json:"data"`
	}
	if err := json.Unmarshal(out, &f); err != nil {
		t.Fatal(err)
	}
	if !f.Extra || !f.Data.GoesOn || f.Data.ThreadID != "t1" || !strings.Contains(string(f.Data.Expected), "r1") || f.Data.Origin.RequestID != "native-1-2-3" || f.Data.Origin.ClientID != "c4" {
		t.Fatalf("lost control or provenance: %s", out)
	}
	if _, err := time.Parse(time.RFC3339Nano, f.Data.Origin.ReceivedAt); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(logs.String(), "PRIVATE_") || strings.Contains(string(out), "PRIVATE_PROMPT") {
		t.Fatal("diagnostic data leaked arbitrary input")
	}
}

func TestStopReceiptDoesNotTouchOtherFrames(t *testing.T) {
	s := &Service{}
	for _, input := range []string{`{"type":"generate_response","data":{"threadId":"t1"}}`, `null`, `{`} {
		if string(s.stampStop(nil, "c1", []byte(input))) != input {
			t.Fatalf("changed unrelated frame %s", input)
		}
	}
}

func TestLegacyStopReceiptsHaveDistinctIDs(t *testing.T) {
	s := &Service{}
	input := []byte(`{"type":"stop_generation","data":{"threadId":"t1"}}`)
	first, second := s.stampStop(nil, "c1", input), s.stampStop(nil, "c1", input)
	var a, b clientFrame
	_ = json.Unmarshal(first, &a)
	_ = json.Unmarshal(second, &b)
	ta, tb := readStopTrace(a.Data.StopOrigin), readStopTrace(b.Data.StopOrigin)
	if ta.RequestID == tb.RequestID || ta.Source != "unlabelled-client" {
		t.Fatal("legacy receipt cannot be correlated")
	}
}
