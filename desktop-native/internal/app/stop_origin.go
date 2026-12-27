package app

// Stop diagnostics stay in the local runtime log. In particular, never send
// them to analytics or include a draft, tool input, credentials or URL query.
import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
)

var stopOriginSeq atomic.Uint64

func (a *App) stopPayload(threadID, source string) map[string]any {
	var pcs [12]uintptr
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs[:])])
	var file string
	var line int
	for {
		frame, more := frames.Next()
		name := filepath.Base(frame.Function)
		if name != "app.(*App).stopWithSource" && name != "app.(*App).stopWith" && name != "app.(*App).ux1StopFrom" && name != "app.(*App).ux1Stop" && name != "app.(*App).stop" {
			file, line = frame.File, frame.Line
			break
		}
		if !more {
			break
		}
	}
	origin := map[string]any{
		"requestId":   fmt.Sprintf("native-%x-%x-%x", os.Getpid(), time.Now().UnixMilli(), stopOriginSeq.Add(1)),
		"source":      source,
		"client":      "desktop-native",
		"caller":      fmt.Sprintf("%s:%d", filepath.Base(file), line),
		"requestedAt": time.Now().UTC().Format(time.RFC3339Nano),
	}
	fields := map[string]any{
		"stage": "requested", "threadId": threadID, "currentThreadId": a.current,
		"generating": a.generating[threadID], "origin": origin, "pid": os.Getpid(),
	}
	if a.win != nil && !a.win.IsDestroyed() {
		fields["windowFocused"] = a.win.IsFocused()
	}
	if at := ui.LastInput(); !at.IsZero() {
		fields["inputAgeMs"] = time.Since(at).Milliseconds()
	}
	b, _ := json.Marshal(fields)
	log.Printf("[stop-origin] %s", b)
	return map[string]any{"threadId": threadID, "stopOrigin": origin}
}

func (a *App) stopWithSource(threadID, source string) {
	a.stopWith(threadID, source, false)
}

// goesOn stops only this turn to make way for another, without stopping the
// operation the chat commands. Keep its origin on the same request.
func (a *App) stopWith(threadID, source string, goesOn bool) {
	payload := a.stopPayload(threadID, source)
	if goesOn {
		payload["goesOn"] = true
	}
	if a.socket == nil {
		return
	}
	a.held.takeBack(threadID)
	send := a.ux34Sender(threadID, a.socket, "stop_generation", payload)
	go func() {
		err := send()
		b, _ := json.Marshal(map[string]any{
			"stage": "written", "threadId": threadID,
			"origin": payload["stopOrigin"], "ok": err == nil,
		})
		log.Printf("[stop-origin] %s", b)
	}()
}
