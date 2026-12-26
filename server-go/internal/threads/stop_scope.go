package threads

import (
	"encoding/json"

	"github.com/yetone/alma/server-go/internal/genreg"
)

// stopTarget belongs to one generation, not the conversation's next turn.
// Keep the turn id as a fallback for legacy Node clients without gids.
type stopTarget struct {
	gid    uint64
	turnID string
}

func (s *Service) queueControl(st *clientState, msg []byte, cl claimRef) queued {
	q := queued{msg: msg, claim: cl}
	kind, f := controlOf(msg, cl.Decision)
	if kind != "stop" {
		return q
	}
	// A stop sent after a queued send/retry must still stop that send when
	// it starts. Its generation does not exist at receipt, so preserve the
	// client's ordering rather than binding it to the superseded turn.
	for _, prev := range st.q {
		if prev.claim.ThreadID == f.Data.ThreadID && (prev.claim.Decision == genreg.DecisionTurn || prev.claim.Decision == genreg.DecisionSupersede) {
			return q
		}
	}
	e, ok := s.ctl.Gen.Get(f.Data.ThreadID)
	if !ok {
		return q // idle reset / preparation stop
	}
	q.stopTarget = &stopTarget{gid: e.Gid, turnID: e.TurnID}
	if e.Gid > 0 {
		// Node can be ahead of Go's mirror when a stop falls back to it.
		// Carry the same generation fence across that asynchronous handoff.
		var top map[string]json.RawMessage
		var data map[string]json.RawMessage
		if json.Unmarshal(msg, &top) == nil && json.Unmarshal(top["data"], &data) == nil {
			data["expectedGeneration"], _ = json.Marshal(e.Gid)
			top["data"], _ = json.Marshal(data)
			q.msg, _ = json.Marshal(top)
		}
	}
	return q
}

func (s *Service) staleStop(q queued, f *clientFrame) bool {
	if q.stopTarget == nil {
		return false
	}
	e, ok := s.ctl.Gen.Get(f.Data.ThreadID)
	target := q.stopTarget
	if ok && (target.gid == 0 || target.gid == e.Gid) && (target.turnID == "" || e.TurnID == "" || target.turnID == e.TurnID) {
		return false
	}
	stopLog("stale-ignored", map[string]any{
		"threadId": stopToken(f.Data.ThreadID), "origin": readStopTrace(f.Data.StopOrigin),
		"expectedGeneration": target.gid, "currentGeneration": e.Gid,
		"expectedTurnId": stopToken(target.turnID), "currentTurnId": stopToken(e.TurnID),
	})
	return true
}
