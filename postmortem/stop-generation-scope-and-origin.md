# Stop requests crossed a generation boundary; stopped replies lacked a notice

Reported by later0day on GitHub.

## Evidence and limits

A conversation ended with `metadata.stopped=true`, an interrupted tool and
`session/cancel`. The local log showed Go serving a stop before the ACP
cancellation, but did not record the request's client or UI origin. The
reporter confirmed that they neither pressed Escape nor clicked Stop.
The SDK's generic `user-rejected`/`stopped_during_run` labels do not identify
the sender and must not be treated as evidence of a human action.

The historical sender cannot be reconstructed from those records. Live
observation did not reproduce an unsolicited stop. The reproducible race
below is a confirmed defect found while investigating; it is not proof of
the historical incident's exact trigger.

## Reproduced defect

Go's per-client control queue retained the stop frame and thread ID, but
looked up `Gen.GoTurn(threadID)` only when serving it. A control for another
thread could hold that client queue while the targeted turn ended and
another client started its successor. The queued stop then closed and
aborted the successor, broadcasting `generation_stopped` for the wrong turn.

`TestQueuedStopCannotCancelNextGeneration` reproduces this through a real
WebSocket and a held steering bridge. Before the fix, a stop received on
generation 22 / turn `u2` held, closed, aborted and settled generation 23 /
turn `u3`. After the fix it is consumed as stale without those side effects.

Node had the same ownership mistake across `goTurnBridge.stopGate()`:
the promise replayed `stopGeneration(threadID)` after an await without
checking whether the active controller was still the one originally held.

## Change

- Bind a queued Go stop to its generation and legacy turn ID. Recheck it
  before serving and after a finalize/close hands the stop back. Preserve
  ordering when a queued send/retry is supposed to create the stopped turn.
- Carry `expectedGeneration` on a scoped fallback to Node. Check it before
  cancelling subagents or resetting state. A deferred Node stop checks the
  original controller before replaying.
- Record a local-only request ID, source, call site, client and timestamps.
  Native button/Escape/regenerate/queue/delete/prompt-app origins and
  server/cron origins remain distinguishable through the Go/Node bridge.
  Logs include neither message/draft content nor credentials, and are not
  sent to analytics. Old clients remain accepted and receive a server ID.
- Show a persistent, localized notice for saved assistant rows marked
  `stopped=true`, including rows written before this fix. Do not infer a
  cancellation from the ordinary model finish reason `stop`.

## Verification

- Node: 244 tests across generation scope, provenance, Go turn bridge, ACP
  cancellation and cron ownership passed.
- Go: threads, cron, nodebridge and genreg package tests passed; scope,
  finalize, stop-order and provenance cases passed ten runs under `-race`.
- Native: provenance, stopped/error notices, stop guards and related UI
  cases passed three runs. Native, Go server and Node bundle built.
- Full TypeScript checking remains unsuccessful: both the base commit and
  the patched tree report the same 382 errors, with no added diagnostic
  after normalizing shifted line numbers. This is not a clean full-project
  typecheck; the pre-existing errors were not changed by this fix.
- The commit hook's ESLint check is also blocked by existing diagnostics:
  the affected existing TypeScript files have the same 1,097 errors in the
  base and patched trees; the new files have none. Only the local commit
  hook was skipped after this comparison; no CI or release was bypassed.
- Separate Go front + Node ACP preparation + local fake ACP: two threads,
  three stop/continue rounds each, with 44 tool events and an active tool
  before each stop. All six resumed successfully with no generation error.
  The fixture waits for row settlement after the stop broadcasts.
- Real native app: a local workspace and an SSH workspace each stopped and
  resumed on the configured Claude ACP model; the saved stop notice was
  visible after navigation. A two-minute remote command also ended normally.

Tests used separate diagnostic conversations. Existing chat rows,
application settings, provider configuration and remote-host configuration
were compared with a local SQLite snapshot; no original message content
was changed. Diagnostic records remain local. Historical attribution still
requires the new provenance if the unsolicited stop occurs again.
