package threads

// Stop provenance is diagnostic data for the local log, never analytics.
// Only this small allowlist crosses the Go/Node bridge; never log a frame.
import (
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/yetone/alma/server-go/internal/wshub"
)

type stopTrace struct {
	RequestID   string `json:"requestId"`
	Source      string `json:"source"`
	Client      string `json:"client,omitempty"`
	Caller      string `json:"caller,omitempty"`
	RequestedAt string `json:"requestedAt,omitempty"`
	ReceivedAt  string `json:"receivedAt,omitempty"`
	ClientID    string `json:"clientId,omitempty"`
}

var stopTraceSeq atomic.Uint64
var stopTraceToken = regexp.MustCompile(`^[a-zA-Z0-9_.:/-]{1,160}$`)

func stopToken(s string) string {
	if stopTraceToken.MatchString(s) {
		return s
	}
	return "unknown"
}

func readStopTrace(raw json.RawMessage) stopTrace {
	var t stopTrace
	_ = json.Unmarshal(raw, &t)
	t.RequestID, t.Source, t.Client, t.Caller = stopToken(t.RequestID), stopToken(t.Source), stopToken(t.Client), stopToken(t.Caller)
	for _, p := range []*string{&t.RequestedAt, &t.ReceivedAt} {
		if _, err := time.Parse(time.RFC3339Nano, *p); err != nil {
			*p = ""
		}
	}
	t.ClientID = stopToken(t.ClientID)
	return t
}

func stopLog(stage string, fields map[string]any) {
	fields["stage"], fields["backend"] = stage, "go"
	b, _ := json.Marshal(fields)
	log.Printf("[stop-origin] %s", b)
}

// stampStop records receipt BEFORE a frame can wait in a client's queue.
// This distinguishes an old queued stop from a new cancellation request.
func (s *Service) stampStop(c *wshub.Client, clientID string, msg []byte) []byte {
	var f struct {
		Type string                     `json:"type"`
		Data map[string]json.RawMessage `json:"data"`
	}
	if json.Unmarshal(msg, &f) != nil || f.Type != "stop_generation" || f.Data == nil {
		return msg
	}
	var threadID string
	_ = json.Unmarshal(f.Data["threadId"], &threadID)
	t := readStopTrace(f.Data["stopOrigin"])
	if t.RequestID == "unknown" {
		t.RequestID = fmt.Sprintf("go-%x-%x-%x", os.Getpid(), time.Now().UnixMilli(), stopTraceSeq.Add(1))
	}
	if t.Source == "unknown" {
		t.Source = "unlabelled-client"
	}
	t.ReceivedAt, t.ClientID = time.Now().UTC().Format(time.RFC3339Nano), clientID
	fields := map[string]any{"threadId": stopToken(threadID), "origin": t}
	if c != nil && c.Request != nil {
		fields["peer"] = c.Request.RemoteAddr
		if u, err := url.Parse(c.Request.Header.Get("Origin")); err == nil && u.Host != "" {
			fields["webOrigin"] = u.Scheme + "://" + u.Host
		}
		ua := c.Request.UserAgent()
		switch {
		case strings.HasPrefix(ua, "Go-http-client/"):
			fields["transportClient"] = "go-http-client"
		case strings.Contains(ua, "Mozilla/"):
			fields["transportClient"] = "browser"
		default:
			fields["transportClient"] = "other"
		}
	}
	if s.ctl != nil && s.ctl.Gen != nil {
		if e, ok := s.ctl.Gen.Get(threadID); ok {
			fields["generation"] = e.Gid
		}
	}
	stopLog("received", fields)
	f.Data["stopOrigin"], _ = json.Marshal(t)
	// Preserve unrelated top-level fields instead of narrowing the protocol.
	var top map[string]json.RawMessage
	_ = json.Unmarshal(msg, &top)
	top["data"], _ = json.Marshal(f.Data)
	out, err := json.Marshal(top)
	if err != nil {
		return msg
	}
	return out
}

func internalStopTrace(source string) json.RawMessage {
	_, file, line, _ := runtime.Caller(2)
	t := stopTrace{
		RequestID: fmt.Sprintf("go-%x-%x-%x", os.Getpid(), time.Now().UnixMilli(), stopTraceSeq.Add(1)),
		Source:    source, Client: "go-server", Caller: fmt.Sprintf("%s:%d", filepath.Base(file), line),
		RequestedAt: time.Now().UTC().Format(time.RFC3339Nano),
	}
	b, _ := json.Marshal(t)
	return b
}
