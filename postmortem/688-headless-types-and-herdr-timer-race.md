# Headless type contracts and Herdr timer isolation

Reported by later0day on GitHub.

The local 0.4.3128 merge inherited 382 TypeScript diagnostics. The native app still ran because the server build bundles TypeScript without checking it. Most failures came from the headless compatibility facade losing the structure of the backend APIs, an unnecessarily required environment shape, circular MCP loader types, and fixtures that had not followed the current host contracts.

The repair retains strict checking and includes all active backend and shared code. Controlled browser scripts now declare their return contracts; arbitrary scripts remain `unknown`. Optional database values and Node buffer/Blob boundaries are handled explicitly. Test hosts supply the actual current interfaces rather than suppressing errors. The misplaced personal-agent voice reply callback now belongs to its `PersonalHost`.

Herdr's later-tab timer captured a mutable timer pointer assigned after `time.AfterFunc`. The timer goroutine read that pointer without synchronization. Each arm/cancel now advances a generation under the existing mutex; callbacks capture an immutable generation and only act when it is current. A deterministic stale-callback regression test checks that an expired callback cannot cancel a replacement.

The extended race/repetition sweep also found test isolation defects: a scheduler fake clock was read by asynchronous persistence while the test advanced it; process/session discovery caches survived `-count` iterations; and a thread-hub test replaced a global close callback while another hub was winding down. The fake clock is synchronized, discovery fixtures restore their caches, and the close hook is owned by the individual service.

The login-shell read used an unsupported `execFile` option. Its extracted helper uses `spawn` with a detached process, a 15-second deadline, bounded output, an allowlist of Herdr environment names, and a failure fallback. Node tests exercise this boundary and Go's compatibility test follows the extracted module.

Validation includes strict TypeScript, full Node and native SQLite suites, all Go server packages, three shuffled race rounds for Herdr/transcripts and the ACP/thread/stop/storage packages, and three focused Node rounds. The local restart uses the existing native binary and pinned signing identity, replaces only the staged Go/Node backend after all sessions are idle, and verifies the original database records, settings, analytics, and telemetry flags. Exact run results are recorded in the local validation report.

## Verified local result

- Strict TypeScript: 382 diagnostics before the repair, zero after it; strictness, unused checks, and source inclusion retained.
- Full Node suite: 9,212 passed, 19 skipped. Native SQLite: 188 passed, one skipped.
- All Go server packages: 230 passed; 19 packages contain no tests.
- Herdr + transcript shuffled race sweep, three iterations: 2,820 top-level passes, 30 environment-dependent skips, no failures or race warnings.
- ACP/thread/stop/storage shuffled race sweep, nine packages and three iterations: 1,314 top-level passes, three skips, no failures or race warnings.
- Focused Node regressions: 400 passed in each of three rounds. Final shell/display cases: six passed in each of three additional rounds.
- Native UI sample: 45 passed, one skipped. Native credential/stop race sample: 57 top-level passes and three skips over three iterations. Native search without race instrumentation: 12 passes over three iterations.
- Preview restarted normally into 0.4.3128. Credential-store read finished in 10 ms. Three owned-secret encrypted readbacks succeeded, then the temporary record was removed.
- All 21 original threads, 305 message bodies/metadata, settings, provider/host/project rows, 121 usage records and 18 auxiliary usage records were retained. The native binary and signing identity stayed identical; the signed Go and Node artifacts match the staged build. Alma analytics remains enabled and agent telemetry remains disabled.

## Validation boundaries

This does not claim a clean repository-wide ESLint or desktop-wide race suite. Existing touched TypeScript files still report 1,342 ESLint diagnostics (1,357 at the starting revision); the three new TypeScript files pass ESLint. An expanded GUI search race run exceeded its 10-second polling budget in four search tests, without a data-race warning; all four passed three ordinary iterations. No native search implementation was changed. These results and the earlier failed attempts are retained in the local audit rather than hidden by increasing test deadlines.

The pre-restart Alma computer-use helper reported `ax_not_granted`. The already-authorized desktop control channel performed a normal Quit instead; no OS permission or signing access policy was changed.
