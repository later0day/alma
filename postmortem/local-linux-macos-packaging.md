# Linux macOS packaging and the verification boundaries

Reported by later0day on GitHub.

The first Linux experiment compiled the real Go programs and one Swift
helper. That did not prove a complete Alma package: its Node runtime,
native modules, remaining system helpers, Web UI, vendor resources and
update artifacts still needed validation.

The full workflow reuses almapack's staging, target-Node installation,
architecture checks and minimum-OS checks. An explicit `-bundle-only`
phase leaves final signing and archiving to the pinned Linux packager;
ordinary almapack runs retain their existing signing/release path.
Explicit helper inputs are mandatory and cannot fall back to stale apps
or silently omit Activity helpers. The existing four build scripts and
Activity helper compiler run through iDroid/Xcode; plain Swift/Clang calls
select the macOS SDK explicitly rather than the guest's default SDK.

The final ZIP and DMG are accepted on real Intel and Apple Silicon Macs.
These jobs verify native modules through the bundled Node, real SQLite
and PTY operations, system helper signatures, DMG mounting and three
isolated full-bundle starts. Update feed hashes and blockmaps are generated
from the final signed bytes. Ad hoc CI artifacts are separate from
Developer ID signing, notarization and system-permission/UI acceptance.

The Intel cross install exposed a node-gyp-build trap: its install hook
does not merely locate a target prebuild; it tries to load it on the host.
Mach-O cannot load on Linux, so the hook fell back to compiling with the
host C compiler. Darwin cross installation now skips lifecycle hooks and
fetches only better-sqlite3's ABI-specific release explicitly; the remaining
addons ship their prebuilds in npm packages. A post-prune check rejects
ELF or other non-Mach-O `.node` / `.dylib` files before signing, in addition
to the existing target architecture check and real-Mac load acceptance.

Both Linux packaging jobs initially passed while Apple's strict verifier
rejected the actual artifact: rcodesign omitted the script-only Squirrel
framework from the outer Frameworks seal. The external bundle now moves
that generated stand-in under Resources and keeps a relative Frameworks
link. The legacy and resolved script paths both reopen the containing app.
The same rcodesign version used by CI was exercised on a downloaded artifact
copy on a real Mac: deep/strict verification passes, changing the script is
rejected, all ten native-module/PTY checks pass, and three isolated bundled
starts pass, including Node readiness through the Go proxy. No local
Developer ID or fixed Preview identity is used for this ad hoc validation.

The acceptance script also had `lipo -verify_arch` arguments in the wrong
order: Apple treats every following argument as an architecture, including
the executable path. Put the input path first. The hosted macOS 15 jobs
were separately cancelled by GitHub before acquiring a runner; this was not
a code or test pass. The next full acceptance uses stable macOS 26 pools.

## Additional local regressions found while integrating upstream

Two Herdr fixtures were not isolated from a developer's running agents:
the archive fixture saw real Codex history, and the workspace-routing
fixture replaced Core with a partial fake while a real Core subscription
was still decorating panes. Each fixture now uses its own named transport;
archive history also uses an isolated HOME and CODEX_HOME. Their assertions
are unchanged.

An extended Go race sweep found two Bash timer/hook handoff races. A short
background deadline could fire before its timer had been appended to the
shell's timer slice, while the callback appended the force-kill timer under
the mutex. The initial timer is now published under that same mutex.
An abandoned RTK rewrite read its global hook after the caller returned;
it now captures the hook before launching the goroutine. The hanging-RTK
fixture uses an atomic call count and waits for its released worker before
restoring hooks. The two existing regressions passed twenty consecutive
race-instrumented iterations after the repair.

The LAN firewall store fixture could manually store its test result before
the asynchronous startup check finished; the latter then overwrote it.
The fixture now supplies a visible fake startup result and waits for that
check before exercising wrong-instance and current-instance writes. No
production firewall behavior changes. One hundred race-instrumented
repetitions and the complete server-Go suite passed with the fixture fix.

The later 0.4.3144 merge sweep exposed an ACP Stop fixture PID collision.
It mixed the real worker PID with hard-coded fake descendants 200..302.
An owner PID of 300, 301 or 302 makes the fake process table cyclic;
the real planner then sees the old agent below the turn's new command.
Those three inputs reproduced the exact seven-PID failure. The fixture now
allocates descendants above the owner and actual worker IDs and exercises
all three former collisions. Ten fresh-process runs of the lifecycle and
process-plan suites passed. The production Stop behavior is unchanged.

A full macOS process-scan comparison also caught transient external
processes; an initial race sweep disagreed with pgrep on live `npm pack`
processes. The package's production and test sources are identical to
the original local base, whose ten-round race check passed. A fresh twenty-
round check of the integrated branch passed too. The initial failing logs
remain in the audit; no process is stopped or test assertion removed to
make this machine's live process list stable.

The broad desktop rendering suite is not the existing CI fence suite.
Its guide/button static guards also fail on the original local base
`e0ee316e3`, and the full software-raster run exceeded its ten-minute
aggregate budget. These initial results remain in the local audit; they
are not represented as new passing tests or fixed by changing production
UI controls. Existing native ledger/message-motion fences and the changed
Herdr view-mode checks are verified separately. Linux compilation is not
a substitute for the native macOS behavioral gates.
