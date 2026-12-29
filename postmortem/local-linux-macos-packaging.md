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

## Fork enablement and native runner capacity

The 0.4.3193 sync had no Actions runs even though the individual workflow
API states were `active`. The repository's Actions page showed that GitHub
had disabled workflows for the entire fork. Re-enable the fork and verify
that each run belongs to the pushed branch and exact commit; the older
version's green jobs are not evidence for the update.

After re-enabling, all four Linux macOS packages built successfully. The
macOS 26 Intel tests instead waited without a runner or any executed step
and were cancelled after about fifteen minutes. Their scheduler log says
all hosted runners with that label are busy. This is capacity failure, not
a failed assertion or a reason to remove the native gates.

Use the supported macOS 15 pools by default and retain macOS 26 as a
manual choice. Package acceptance now selects arm64 and Intel runners
independently, using the same typed choice-input pattern as Tests. The
Linux helper/package jobs, target architectures, timeouts, native-module
loads, signing checks, DMG mount and three real bundled starts remain
unchanged. A local physical-Mac acceptance may supplement the hosted job;
it must not be reported as a hosted CI pass.

## Long simulated time in the cron timeout fixture

The first macOS 15 Intel unit run reached the full suite and passed 9,416
tests, but the live cron-limit case exceeded its five-second test budget.
It advanced fake timers through five hours to check an unlimited run. That
also replayed the daily calendar schedule's Croner polling callbacks, which
the watchdog assertion does not need.

Jump the fake wall clock for this long interval, then run the existing
watchdog/async flush. Retain the original default-limit restoration and
failure assertion, and also require the exact original generation and a
single dispatch to survive the unlimited interval. The test timeout and
production cron behavior stay unchanged.

## A successful download step left an incomplete extraction

The 0.4.3193 dev Intel acceptance failed before running the app: its
`build/accept/SHA256SUMS` was missing even though `download-artifact@v4`
reported success. Its log stopped after starting the download, without the
normal completion/digest messages. The Linux producer had uploaded six
files. An independent full download matched the 551,224,062-byte artifact's
GitHub SHA-256; the root checksum manifest and all five checksummed files
were present and their hashes matched. The producer's archive was intact.

This matches actions/toolkit#2124: the artifact SDK's timeout callback
destroyed the response without rejecting the enclosing promise, so an
interrupted download could silently exit without retrying. The old v4
action bundles the affected 2.3.x SDK line. Reuse the upstream repair by
pinning download-artifact v8.0.2 at
`9000827ccba6bdab643e8b6fd33ac0654aef8333` (Node 24, artifact SDK 6.3.1),
for both helper staging and final-package acceptance. Its single-artifact
extraction remains direct to the requested path and supports the existing
upload-artifact v4 ZIPs. Keep the checksum manifest and all real-Mac checks
mandatory; never regenerate a missing manifest on the acceptance runner.

The manual macOS 26 runs had meanwhile passed complete ARM and Intel
acceptance and acquired runners where repeated macOS 15 jobs were cancelled
before execution. Prefer the verified macOS 26 pools for the next runs and
retain macOS 15 as a manual choice. This is a pool preference, not a claim
that image selection guarantees capacity. Test cases, timeouts, Linux build
commands, signing and native-load checks remain unchanged.

Upstream fix: https://github.com/actions/toolkit/pull/2124
Pinned release: https://github.com/actions/download-artifact/releases/tag/v8.0.2
