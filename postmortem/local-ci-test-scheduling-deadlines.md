# Mac CI scheduling exposed test-fixture deadlines

The ARM package runner shortage and test failures were separate problems.
On 0.4.3200, run 52840987283 passed the complete automatic Linux-to-Mac
package workflow, including actual ARM and Intel acceptance. Meanwhile,
the Intel unit-test jobs in runs 52838660270 and 52840987227 executed and
failed five timing-sensitive fixtures. These were real failed test runs,
not runner-acquisition failures; retrying acquisition could not fix them.

## Causes and changes

- The relay pairing fixture waited 50 ms for an asynchronous in-memory
  exchange. Await the actual message promises, including replies queued
  while draining a batch. Keep all proof, error and successful-pairing
  assertions and the production protocol unchanged.
- The browser heartbeat fixture expected a ping before a 200 ms liveness
  ceiling. A delayed first timer callback can correctly evict without that
  ping. Drive the original production heartbeat and timeout code with a
  virtual clock; assert it remains connected at 40 ms and evicts by 100 ms.
  Dispose fixture managers before restoring the real clock.
- Fifty turn-title golden cases shared one 5 s deadline and waited eight
  event-loop turns per operation (1,532 operations in total). Give each case
  its own default deadline and drain the controlled summarizer's promise
  work in one host turn. Keep every recorded operation and expected line.
- Nineteen archive golden cases shared one 5 s deadline. Run them separately.
  Only the cap case, which performs over 2,000 real snapshot writes, has a
  bounded 15 s disk-I/O budget; the other cases retain the default 5 s.
  Every archive operation still goes through the real persistent archive.
- The watcher flood fixture spent its delivery deadline creating 3,000
  files and writing their contents. Stage those real files outside the
  watched tree in a scoped setup hook (30 s limit), then rename all 3,000
  into new watched paths. Keep the real OS watcher, 15 s test deadline,
  2.5 s delivery wait, event bounds and final coarse-event assertion.
  Other cases still test direct writes, continuous floods, subdirectories
  and ignored paths. Stop watchers and remove fixtures even if setup fails.

Both golden runners compare every original line independently. Update mode
only writes when all cases completed, preserves case order, and produces
the original bytes. The shared Go golden inputs and outputs are unchanged.
No production code, global test deadline, workflow assertion, app setting
or signing material changed in these fixture fixes.

## Verification

Against the preceding commit, controlled delays reproduced the failures:
110 ms per pairing delivery, a 250 ms heartbeat event-loop pause, a 1 ms
turn-title scheduling yield, a 3 ms archive write, and a 5 ms watcher
fixture write. The corresponding revised fixtures passed with those same
delays and their original functional assertions. The watcher still
received real native events for 3,000 new files.

The pairing, heartbeat and turn-title files passed 20 fresh-process rounds
(67 checks per round). All five affected files passed together (92 checks).
Archive and watcher also passed three additional full-file rounds. Both
golden update modes preserved the exact golden bytes, and the Go
TestArchiveGolden and TestTurnTitlesGolden tests passed three times each.
TypeScript type checking and changed-file lint passed; the two existing
golden runners retain their pre-existing dynamic JSON alias, checked with
only the pre-existing no-explicit-any diagnostics excluded.

Hosted-runner capacity is still intermittent. Report a zero-step runner
failure separately from an executed test failure and only mark the native
acceptance complete after the checks and bundled startups actually run.
