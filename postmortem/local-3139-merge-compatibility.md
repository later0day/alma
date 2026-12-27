# Local 0.4.3139 merge compatibility

Reported by later0day on GitHub.

The local development branch integrates the official `v0.4.3139` tag
(`4c7030ff493c188b982ba8b725e92f53f62c07c0`) while retaining the existing
ACP prompt, stop/resume, file-tree isolation, stop provenance, keychain,
typecheck, Herdr timer, Unicode width and CLI fixture repairs.

## Stop controls

Upstream's `goesOn` flag distinguishes a stop that makes room for the next
turn from one that ends the commanded operation. The local provenance
patch labels those same requests. Choosing either side of the native stop
conflicts would discard one of these behaviors.

Keep both fields on one request. Queue-send-now and regeneration carry
`goesOn: true` and their own source; an ordinary Stop carries its source
without the continuation flag. Keep the local generation ownership fence
in Go and Node. The native WebSocket regression checks the actual three
requests, unique provenance, and stop-before-regenerate ordering. Go's
receipt and subagent tests cover both fields together.

## Test portability

The new filesystem-permission fixture created forty directory names by
adding to the character `A`. On the local case-insensitive volume, `sA`
and `sa` are the same path, so mkdir failed before the bounded-open
assertion. Decimal suffixes make all forty paths distinct across volumes
and retain the exact eight-open cap and original waiting limits.

Herdr's Go-to-Node source guard expected two calls on one line. The local
strict-type repairs had wrapped those calls, preserving their behavior.
The guard now ignores whitespace while retaining every checked expression;
the actual goal-reading and transcript behavior tests remain in place.

The new Legion stop fixture copied `[]*Halt` but returned the live pointed-to
objects after unlocking. Its poll then raced with the stop's background
`Tick`. The fixture now takes a complete JSON snapshot under the service
mutex, including halt and member objects. Production stop synchronization
and all stop/resume assertions are retained; repeat the race suite rather
than suppressing the detector.

Expanded real Go/Node contracts exposed old stop expectations as well:
an ordered stop during preparation now stops that turn, and a scoped stop
whose finalize window ends is consumed instead of issuing an idle reset.
The contracts assert the retained user row, no provider request after a
preparation stop, and no unwanted completion or reset. A separate, reviewed
scoped-stop golden retains the original
Node-mode golden. No production fence is removed to match an old fixture.
The contract launcher also passes an explicit temporary directory template,
so its sandbox HOME stays under the runner's TMPDIR and the compaction
tests execute rather than being skipped by the home-directory safety guard.

## Validation and installation

Use an isolated worktree and test data directories. Run strict TypeScript,
the full Node and native-runtime suites, repeated ACP/SSH/stop regressions,
the Go server suite, repeated race checks, native message/startup checks,
and sandboxed Go-plus-Node contracts. Retain the failed first Go run in the
external audit alongside the repaired runs.

Build the native app, Go front and Node backend from the validated tree.
Keep the existing local signing identity, bundle identifiers, launch
settings and data directory. Back up SQLite online before maintenance and
quit only after all conversations are idle. Verify message/configuration
preservation, encrypted credential readback, enabled Alma statistics and
disabled agent telemetry after the normal restart. Exact results belong
in the local audit, not in a release claim for other platforms.
