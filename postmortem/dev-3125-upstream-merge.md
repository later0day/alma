# dev 0.4.3125: preserve local fixes while adopting upstream follow-ups

Reported by later0day on GitHub.

The local dev branch already contained four fixes: Codex's first system
prompt and title input (`83518a2be`), ACP stop/resume recovery
(`6a078ad86`), file-helper timeout isolation (`f11c8d024`), and scoped stop
requests with local provenance and persistent stop notices (`3cf9c7c2c`).
Upstream main `e315e0654` includes the first three, their follow-ups, and
other changes through 0.4.3125. Merging by choosing either whole side
would discard either the follow-ups or the fourth local fix.

The merge keeps the four commits in dev's history and adopts upstream's
ACP implementation, including `1d635a9ce`: after Stop, a session gets a
short opportunity to settle before replacement, so an agent that stops
promptly retains its context. The Codex model-choice follow-up and the
file-helper change that reuses an authenticated SSH connection without
resetting it on helper timeouts are also retained.

The native error notice now takes thread state and avoids repeating an
error already shown or already answered. The local stopped notice remains
persistent and visually distinct. Both test suites are retained, with an
additional case covering a saved stopped reply followed by another turn
while an error card is present.

Three verification adjustments are independent of chat behavior:

- The CLI WebSocket fixture must close the child process's stdin pipe.
  Otherwise the CLI correctly waits up to ten seconds for piped input,
  exceeding the fixture's five-second test deadline.
- Apple's older Git uses the full merge fallback and has no per-file
  conflict/path cache. The new retained-answer regression now checks that
  fallback explicitly; modern Git still has the original exact cache-size
  and retained-string assertions.
- Upstream now bounds JSON nesting at 10,000 containers. The local deep
  structure regression exercises that boundary; upstream's over-limit
  rejection cases remain intact.

The opt-in live SSH fault fixture also needed to follow upstream's
connection reuse. A multiplexed SSH client hands its stdio descriptors to
ControlMaster, so stopping only that client no longer pauses the helper's
RPC stream. The fixture now relays its own stdout locally before pausing
that relay. It still uses the production transport and shared connection;
the app's master and agents keep running. Python 3 is needed only by this
explicitly enabled Unix fault fixture, not by the production server.

Test subprocesses use the normal file creation mask independently of the
private audit directory. The new node-pty permission repair is applied via
upstream's existing install/build hook. Neither requires changing app data,
SSH credentials, keychain access controls, or user preferences.

Validation includes the full Node and SQLite suites, all Go server
packages, repeated ACP/SSH/stop race checks, native ledger/i18n and UI
fences, and repeated targeted Node regressions. The merged tree and clean
upstream have the same 382 TypeScript diagnostics after normalizing source
positions, with none added or removed. Local execution evidence and backups
are kept outside the repository; private chats and configuration are not
part of the commit.

On macOS arm64, two real helper RPC deadlines (60.001 s and 60.001 s)
preserved the authenticated shared master and left the diagnostic SSH chat
generating until an intentional native Stop. The native UI completed two
local and three SSH stop/continue rounds, with persisted stop notices,
exact reply markers, and the configured workspace confirmed by `pwd`.
The first attempt with the old fault fixture did not induce a timeout and
is not counted as a passing timeout check. No adapter PID assertion is
claimed: the SSH adapter could not be identified by thread ID in the local
process arguments. Live adapter coverage is the configured Claude ACP
path; Codex behavior is covered by the request/session regressions.
