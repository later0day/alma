# PR #653 supplements on the local fork

Reported by later0day on GitHub.

Upstream PR #653 (Thauma109, commit
`bbfb560f7414ae569625f3f08fc022425dbef069`) repairs eleven failing test files
on the upstream CI baseline. The local fork already contained most of
those fixes, so importing the whole upstream branch would replace working
local compatibility patches and bring unrelated version changes.

## Changes carried over

- Guard a channel mapping whose platform is absent before building
  `ALMA_CHAT_ID`. Real Bash executions now cover the absent-platform case
  and a plugin's fully qualified address, alongside the existing app,
  channel and resumed-turn cases.
- Forward an optional explicit clock through both reads in
  `OngoingScan.ofWhole`. The long-transcript fixture supplies its own time
  instead of replacing the process-wide clock. Ordinary callers continue
  using the existing real-time default.
- Accept help aliases with an optional `alma ` prefix.
- Use #653's WebSocket CLI helper, which ends the real child's stdin and
  reports numeric error exits. The local helper already ended stdin; this
  aligns its error handling without changing its WebSocket assertions.

## Existing patches retained

The archived thread field, source and token goldens already match #653.
The pane harnesses already stub current session resolvers and isolate
permission/health readers. The OpenCode fixture already verifies both a
short absence and a genuine restart. These equivalent fixes are retained.

The fork pins terminal cell widths to one shared Unicode 16 range table
used by Node and checked exhaustively against Go. #653 regenerates Go's
table and screen golden for the upstream Node engine's Unicode 17 behavior.
Applying only those generated files here would break the existing shared
contract. The shared table, Go table, screen golden and full-code-point
contract test therefore stay unchanged.

The original CLI/Herdr timeout fixes, ACP prompt/resume/file-tree/stop
patches, typecheck and Herdr timer repairs, keychain handling, and CI
workflow remain in place. No package version, dependency lockfile,
database, user setting, signing identity or release tag is changed.

## Verification

The missing-platform regression fails without the defensive guard and
passes with it. Three rounds of the eighteen related CLI/Herdr/Bash suites
each passed all 232 tests. The full local Node suite passed 9,233 tests
with 19 existing platform skips and no failures. Native-runtime passed
188 tests with one existing skip. Strict typecheck and touched-file lint
passed. Go Herdr's 37 golden/width tests, turntools' 9 tests, and all five
ACP/session/host/thread/turn packages passed without test caching.

After syncing the same descendant commit to dev and main, inspect both
branches' actual four-job CI results; local success and historical
upstream CI are separate evidence. The official run links and raw logs
belong in the external CI audit rather than another source commit that
would invalidate the tested branch head.

## Executed Intel CI follow-up

The first main branch unit run passed 9,227 tests but hit one five-second
deadline in the native-image activity recompression fixture. That case
spent 7,424 ms generating a noisy four-megapixel JPEG, cold-loading its
native codec, recompressing, and validating the result. The sips case
rebuilt the same input a second time.

The fixture now prepares the same full-size JPEG once and loads the codec
in its setup hook. Each encoder still reads a fresh file, performs real
decoding/resizing/encoding, and verifies the warm tier, 1152 by 720 output,
smaller persisted bytes, and decoded JPEG dimensions under the original
test deadline. The production rotator and both real encoders are unchanged.

Five fresh-process repetitions passed all eight fixture tests each, with
the local native-image case taking 352–375 ms and sips 106–113 ms. Strict
typecheck and the fixture's full ESLint check passed as well.

Some macOS jobs were also cancelled before acquiring a hosted runner.
Their runner id was zero, no test steps executed, and GitHub's annotations
reported that the hosted runner could not be acquired after multiple
attempts. Those infrastructure results are retained separately from the
executed fixture failure.
