# Keychain authorization outlived the desktop startup timeout

Reported by later0day on GitHub.

## Symptom and evidence

A locally signed macOS Preview could start its backend without the
safe-storage key even though the existing keychain item was present and the
login keychain was unlocked. The native log said the credential store had
not answered in eight seconds and secrets would remain unencrypted.
`securityd` recorded a real authorization request for that app at startup.

This was an interactive Aqua session, unlike the Background-session failure
in postmortem 369. Finding the item's metadata or verifying the app's fixed
signature did not establish that the password read had been authorized.

## Cause

`SafeStorageEnv` treated eight seconds as a hard deadline. It returned an
empty environment while the OS read could still be waiting for the user.
The launcher wrapped that result in `sync.OnceValue`, so later authorization
could not repair that launch: the keyless result had already been cached
and the backend had started.

## Change

- Eight seconds now reveals a localized credential-authorization panel.
  The asynchronous read continues, and its eventual result prepares the
  owned server's environment before spawning it.
- Credential errors propagate through `Options.EnvLater`. A refused or
  damaged key does not start a replacement server without its key. A truly
  unsupported store retains the existing unsupported-platform behavior.
- Quitting cancels startup. A late lookup cannot spawn a server, and a
  canceled missing-item lookup does not create a replacement key.
- Healthy backend attachment skips the credential lookup altogether. The
  unconditional warmup and cached empty environment were removed.
- The generic backend deadline is suspended while authorization waits and
  starts afresh afterward. Existing Retry and Open Log Folder actions
  remain available.
- A daemon handoff reports key preparation failure before writing service
  configuration or stopping the current owned backend.

No credential values, encryption formats, keychain ACLs, signing identities,
or telemetry preferences are changed by this code.

## Verification

- Native startup tests cover authorization after nine virtual seconds,
  refusal with a partial environment, cancellation while an OS read is
  blocked, fast reads, canceled missing-item reads, and unsupported stores.
- Sidecar tests verify no spawn on credential failure or cancellation and
  no lookup when attaching to a healthy backend. UI tests verify the wait
  panel and the fresh server startup budget. Daemon tests cover key failure
  before handoff.
- Three shuffled race-test rounds passed for the native credential paths
  and sidecar launch paths. Two shuffled UI/startup rounds passed. The
  existing opt-in real-store test was skipped; it was not run against an
  unidentified existing keychain test item.
- Node safe-storage, provider-key routes, secrets, ACP environment injection
  and redaction suites passed (37 tests). Go secrets interoperability tests
  passed three shuffled race-test rounds (39 top-level test executions).
  Native locale synchronization checks passed.
- On the real signed Preview, the first read took about 94 seconds while
  the user completed OS authorization. The waiting UI remained responsive,
  the key was accepted, and the backend started automatically. Two more
  launches of the same binary read the key in 10 ms and 11 ms without an
  authorization wait or another manual approval.
- A temporary diagnostic value was stored as `enc:` and read through
  Alma's normal secret environment injection after each launch. The check
  printed only a success marker and removed only its own temporary value.
  Existing chat/message hashes, configuration, usage rows and the pinned
  local signing identity were checked separately; analytics remained on
  and the existing agent telemetry flags remained off.

## Boundary

A fixed local signing identity is not a general exemption from macOS
keychain authorization. The successful same-binary restarts do not promise
that every future rebuild, keychain lock or permission change will be
silent. The application must handle the OS wait rather than discard its
result or weaken the item's access controls.
