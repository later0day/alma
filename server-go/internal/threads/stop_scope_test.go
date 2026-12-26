package threads

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yetone/alma/server-go/internal/genreg"
	"github.com/yetone/alma/server-go/internal/nodebridge"
)

type heldSteerBridge struct {
	*ctlBridge
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (b *heldSteerBridge) TurnSteeringAdd(ctx context.Context, id string, add nodebridge.TurnSteeringAdd) (*nodebridge.TurnSteeringAddResponse, error) {
	b.once.Do(func() { close(b.entered) })
	select {
	case <-b.release:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return b.ctlBridge.TurnSteeringAdd(ctx, id, add)
}

// A client may be serving another thread while this stop waits in its
// queue. It must keep targeting the generation present at receipt, even
// if another client starts a new turn on the same conversation meanwhile.
func TestQueuedStopCannotCancelNextGeneration(t *testing.T) {
	h := newCtlHarness(t)
	b := &heldSteerBridge{ctlBridge: h.bridge, entered: make(chan struct{}), release: make(chan struct{})}
	h.svc.ctl.Bridge = b
	var release sync.Once
	unblock := func() { release.Do(func() { close(b.release) }) }
	t.Cleanup(unblock)
	h.runner.live["u2"] = true
	h.runner.live["u3"] = true
	h.own(t)
	h.gen.NodeSetGen("th2", 22)
	h.gen.GoOwnGen("th2", "u2", 22)
	h.write(t, `{"type":"steer_generation","data":{"threadId":"th1","userMessage":{"id":"steer1","role":"user","parts":[{"type":"text","text":"continue"}]}}}`)
	select {
	case <-b.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("first control did not enter its bridge")
	}
	h.write(t, `{"type":"stop_generation","data":{"threadId":"th2"}}`)
	deadline := time.Now().Add(5 * time.Second)
	for {
		h.svc.mu.Lock()
		var waiting bool
		for _, st := range h.svc.byID {
			st.qmu.Lock()
			waiting = waiting || len(st.q) > 0
			st.qmu.Unlock()
		}
		h.svc.mu.Unlock()
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("stop never queued")
		}
		time.Sleep(time.Millisecond)
	}
	h.gen.NodeDelete("th2")
	h.gen.NodeSetGen("th2", 23)
	h.gen.GoOwnGen("th2", "u3", 23)
	unblock()
	for {
		h.svc.mu.Lock()
		busy := false
		for _, st := range h.svc.byID {
			st.qmu.Lock()
			busy = busy || st.busy
			st.qmu.Unlock()
		}
		h.svc.mu.Unlock()
		if !busy {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("control queue did not drain")
		}
		time.Sleep(time.Millisecond)
	}
	for _, ev := range h.log.snapshot() {
		if strings.Contains(ev, "u3") || ev == "node:message stop_generation" || strings.Contains(ev, "broadcast generation_stopped") {
			t.Errorf("stale stop affected the next generation: %s", ev)
		}
	}
}

type rolloverStopGate struct {
	*ctlRunner
	rollover func()
}

func (r *rolloverStopGate) StopGate(string) string {
	r.rollover()
	return stopGateWaited
}

func TestStopFinishingAfterItsGenerationCannotFallBackToNextTurn(t *testing.T) {
	h := newCtlHarness(t)
	h.own(t)
	st := &clientState{}
	q := h.svc.queueControl(st, []byte(`{"type":"stop_generation","data":{"threadId":"th1"}}`), claimRef{})
	h.svc.ctl.Runner = &rolloverStopGate{ctlRunner: h.runner, rollover: func() {
		h.gen.NodeSetGen("th1", 24)
		h.gen.GoOwnGen("th1", "u2", 24)
	}}
	if result := h.svc.serve(st, "test", q); result != served {
		t.Fatalf("old stop can escape to Node after finalize: %v", result)
	}
	for _, ev := range h.log.snapshot() {
		if strings.HasPrefix(ev, "hold ") || strings.HasPrefix(ev, "abort ") || strings.Contains(ev, "broadcast") {
			t.Errorf("old stop produced a side effect: %s", ev)
		}
	}
}

func TestStopScopeSurvivesNodeHandoffAndPreservesOrderedSends(t *testing.T) {
	h := newCtlHarness(t)
	h.gen.NodeSetGen("th1", 31)
	stop := []byte(`{"type":"stop_generation","extra":true,"data":{"threadId":"th1","stopOrigin":{"requestId":"scope-test"}}}`)
	for _, decision := range []string{"", genreg.DecisionFold, genreg.DecisionTurn, genreg.DecisionSupersede} {
		t.Run(decision, func(t *testing.T) {
			st := &clientState{}
			if decision != "" {
				st.q = append(st.q, queued{claim: claimRef{ThreadID: "th1", Decision: decision}})
			}
			q := h.svc.queueControl(st, stop, claimRef{})
			ordered := decision == genreg.DecisionTurn || decision == genreg.DecisionSupersede
			if (q.stopTarget == nil) != ordered {
				t.Fatalf("wrong stop scope for queued %q", decision)
			}
			var f struct {
				Extra bool `json:"extra"`
				Data  struct {
					Expected uint64    `json:"expectedGeneration"`
					Origin   stopTrace `json:"stopOrigin"`
				} `json:"data"`
			}
			if err := json.Unmarshal(q.msg, &f); err != nil || !f.Extra || f.Data.Origin.RequestID != "scope-test" {
				t.Fatalf("lost protocol data: %s, %v", q.msg, err)
			}
			if !ordered && f.Data.Expected != 31 {
				t.Fatal("Node fallback lost the captured generation")
			}
		})
	}
}
