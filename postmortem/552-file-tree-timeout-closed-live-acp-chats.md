# 552: a remote file-tree timeout closed live ACP chats

2026-12-26 · Reported by later0day on GitHub.

The kcall conversation repeatedly ended in the middle of a tool call. At
22:21:47, 22:28:54 and 22:31:00 the same sequence appeared in the native log:
the workspace tree RPC timed out, Alma reset the host's SSH ControlMaster,
and the ACP stream immediately reported `ACP connection closed`.

The filesystem helper and ACP shared the host's multiplexed SSH connection.
Both the Node and Go helper clients treated any slow RPC as proof that the
master was dead. Startup retry also reset it. A directory listing could
therefore close an unrelated conversation. Node additionally cleared the child
slot before its close handler ran, leaving peer requests and timers behind;
those timers could later kill a replacement helper.

Filesystem helpers now own independent SSH connections, explicitly overriding
ControlMaster and ControlPath from the user's SSH config. Preparation, upload
and runtime provisioning use independent connections too. Automatic timeout
and startup recovery retire only the affected helper. Pending calls are
settled together, and old process events/timers cannot affect a replacement.
File writes and prompts are not automatically replayed. Explicitly disconnecting
a host retains its existing shared-master reset behavior.

The remote sidebar walk also lacked the local tree's limits. It now walks
breadth-first with a 20,000-entry cap, a 15-second scan budget and at most 13
levels. Internal snapshot directories are excluded and per-file stat is
optional. These bounds affect browsing, not the agent's file operations.

Live checks exposed a second contributor: one bounded kcall tree still
serialized to about 3.3 MB and took about 82 seconds to cross the SSH stdio
connection. A scan deadline alone cannot bound transmission time. Tree RPCs
now negotiate a gzip/base64 response using the standard Node/Go libraries.
Old clients still receive arrays; new clients accept old plain responses.
Decompression is capped at 32 MiB and malformed payloads fail the request
without closing chat transports. No dependency or stored configuration changed.

An interrupted partial reply already persisted `turnEndReason: error`, but its
transient error card could be absent after navigation. The native MyGo message
row now derives a localized interruption notice from that saved metadata.
It preserves the answer, works after navigation/restart and does not label
intentional stops as errors. No message reconciliation rules or schema changed.

Regression coverage includes concurrent timeout cleanup, stale process events,
replacement ownership, startup retries, cancellation, host isolation, tree
bounds, compression compatibility/corruption/expansion limits, preserved
partial ACP output and localized notices. The new lifetime tests fail against
the previous Node/Go implementations. Existing stop/resume, bridge handoff,
compaction and ledger tests remain part of validation.

The live fault test is explicitly opt-in (`ALMA_LIVE_SSH_*`). It uses a temporary
host database and the real production Go transport, pauses only its own helper
SSH process, waits for the real 60-second timeout and verifies replacement.
It must never reset the app's master, kill an ACP adapter or replay a business
command to simulate a filesystem failure. UI verification separately exercises
the original conversations. See the local validation report for measured
results and for the distinction between the app's Node filesystem route and
the separate Go transport integration test.

Related: postmortem/288 (bounded/shared tree builds), postmortem/469 (stop during
compaction), postmortem/551 (prepared-turn delivery and stopped ACP sessions).
