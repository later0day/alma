# Dev 0.4.3104: runtime parity and isolated regression tests

Reported by later0day on GitHub.

## Scope

The development branch merges upstream `f775c9389096c4be35347673b758e75a9ed23f66` (0.4.3104) with four local fixes: `83518a2be`, `6a078ad86`, `f11c8d024`, and `3cf9c7c2c`. The initial merged tree reproduced the upstream unit failures; they were not evidence that these four patches should be removed.

## Runtime defects

- Node used the running engine's Unicode character properties for terminal cell widths, while Go used its pinned Unicode 16 table. Newer engines shifted some cursor columns. Node now reads a shared pinned range table; a Go contract test checks every range against Go's existing table, and the original all-code-point golden remains unchanged.
- Windows shell discovery split a Windows PATH using the host delimiter and treated backslash paths using the host basename function. Windows drive letters and PowerShell executable names are now interpreted with Windows semantics, including when tests run on macOS.
- macOS process matching counted zombie processes as live matches. The matcher now excludes zombies; a regression creates and inspects an actual exited-but-unreaped child.

## Test and generated-contract drift

- Main CLI help omitted the newly supported dedupe aliases. Thread list assertions omitted the new explicit `archived: false` field.
- Herdr pane goldens mocked obsolete OpenCode/Grok reader entry points. The rig now stubs current session resolvers and isolates permission/health readers that have their own fixtures. The pane extras, pane sources, and screen goldens are retained, not rewritten to conceal reader calls.
- The source selection golden, UI compaction prompt fixture, built-in token overhead table, and generated route words were stale. They were regenerated through their existing generators and checked on both runtimes. The compaction fixture changes prompts only; its result/messages remain unchanged. Two tool token units change without tool schema digest changes.
- A transcript fixture used a fixed historical timestamp against the real clock; it now pins the clock. The OpenCode test now covers both the current short-absence grace period and a genuine restart.
- The Pi paste recovery fixture contained one more stuck screen than the initial read plus one retry consumes; its sent-byte assertions remain intact.
- Git merge-cache tests asserted the newer object-merge fast path on Apple Git 2.39. Tests now detect Git's capabilities, retain correctness comparisons with a real Git oracle, and explicitly assert the older merge-tree fallback. Modern Git help can spell the flag `--[no-]object-id`.
- The room scheduling fixture kept the same member fastest across every seed. Rotating the base rank between seeds makes the existing fairness and no-fixed-rotation assertions exercise varied timing profiles.
- The standard JSON decoder now has a depth limit. Differential checks stay within its contract, while independent tests still verify the custom parser's unlimited-depth contract at depths 10,001 and 50,000, including rejection of unclosed values.
- The bundled bots skill lacked its two localized descriptions. Only frontmatter descriptions are added.

## Local environment isolation

Presentation installation tests now mock system renderer discovery and separately verify using an available system renderer without a download. Startup readiness tests isolate the home directory so a developer's existing Chrome extension cannot trigger an unrelated lazy child wake. Telegram history fixtures route media downloads to an in-process receiver, verify all three downloads, and compare persisted messages with their complete live history, including appended media paths.

## Socket performance sampling

The socket poll test was still intermittent in a standalone run: it allowed at most three scheduler-first reads out of only 50 calls. One extra preemption failed the suite. The test now counts the fake server's actual empty first reads and samples 500 calls with the same 6% miss budget (30/500). A long elapsed time without an empty read is no longer misreported as a poll wait. Production socket I/O and the per-call deadline are unchanged.

## Verification policy

Run the backend unit suites, native-runtime suite, and focused ACP/SSH/stop race regressions. Run modern- and older-Git paths separately. Wall-clock socket performance assertions should run without a simultaneous all-app race run saturating CPU cores; a slow optional race sweep is not grounds for weakening the socket assertions. Existing TypeScript diagnostics are compared against the merged baseline so unrelated debt does not conceal new errors.

The runtime update keeps the data directory, credentials, user settings, Alma analytics preference, and agent telemetry overrides. Back up the live database before maintenance, explicitly label any maintenance stop, and use separate diagnostic conversations for resume checks.
