# Local 0.4.3193 merge compatibility

Reported by later0day on GitHub.

Integrate upstream `2935d3279aa8cdd7d2a64e9588f462f6626ebbe3` into the
local 0.4.3144 development branch without replacing the existing runtime or
user data while the merge is being validated.

## Conflict resolutions

- Native interrupted replies keep the local muted Stop notice and its
  provenance behavior, and gain upstream's Retry/Continue actions and F5
  hint. Existing translations are reused.
- Herdr Later retains the generation fence that rejects stale timer
  callbacks, alongside upstream's record of panes already asking when a
  tab was postponed. Both fields are independent; replacing the whole
  struct with either side would lose one behavior.
- JSON parsing retains the local maximum-depth regression and all new
  upstream long-string, escape, ownership and allocation tests.
- CLI fixtures retain closed stdin and numeric error exits, help aliases
  retain the optional `alma` prefix, and Bash fixtures retain mutable
  channel mappings for the absent-platform and plugin-address cases.
- Long transcript fixtures retain their explicit clock while asserting
  the exact goal result. OpenCode keeps the brief-missed-poll, real restart
  and intervening-agent cases from the updated fixture.

## CI and runtime boundaries

Keep the full Linux macOS packaging workflow, explicit prebuilt helpers,
Darwin addon validation, legacy Squirrel resource layout and real Mac
acceptance. Keep dev/main CI triggers and selectable native runner pools,
and incorporate upstream's Linux Go build/vet/data tests and real Chrome
tests. The new share-server deployment is restricted to the upstream
repository, like the existing official website deployment.

Validation uses isolated HOME/data directories. Existing Preview binaries,
launch scripts, database, statistics and fixed local signing identity are
backed up before replacement. Install the validated native UI, Go front,
Node workers and matching Web UI together, quit only after active turns
finish, then verify data and credential preservation after a normal launch.
The exact executed results belong in the external task audit.

## First validation findings

The upstream card feature updated Node's managed send-file skill but left
Go's copy describing the old widget. Keep the existing exact mirror test
and update Go's text to the canonical Node text, including companion local
assets. The credential-wait fixture also needs the current "Open log folder"
label after upstream's wording update; the production wait UI is unchanged.

Initial file-mode and proxy failures came from the validation harness,
which inherited its private audit umask and provisioning proxy. Test
children now use the normal 022 umask and isolated proxy-free environments;
production permissions, proxy settings and assertions are unchanged. Keep
the initial failing logs alongside the corrected runs.

Repeat network suites in fresh processes. Their process-wide LAN route
memory intentionally survives successive dials, so `go test -count=3`
reuses decisions from the previous test iteration. A fresh test process
per round preserves the production behavior and the original assertions.
