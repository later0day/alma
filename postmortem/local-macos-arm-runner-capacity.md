# Hosted ARM acceptance failed before acquiring a runner

The 0.4.3200 Linux packages and Intel Mac acceptance passed, but the
macOS 15 and 26 ARM jobs repeatedly waited about fifteen minutes and ended
cancelled with an empty runner and zero steps. GitHub's annotations
explicitly reported hosted-runner acquisition failure and macOS arm64
capacity constraints. Both labels were supported, the workflow was active,
and no other workflow in this repository was queued or running at the
start of the investigation. The branch-specific concurrency groups did
not cancel each other.

Reuse the existing native acceptance probe against the current dev and
main artifacts, pinning checkout and artifact source to
703cc3c1efcb8d29cc9df67b89f394ca5b3f90ab. On the officially supported
xcode-27 ARM image, run 52819773032 passed both artifacts' complete 29
checks and three isolated bundled starts. The dev job was 163502249415;
the main job was 163512872743. This included real native Node modules,
PTY, helpers, signing, DMG mount and Go / Node-through-Go / Go startup.

The formal workflow on f5d0a6701913f725f699012b091b76bea7ba5705 then
exhausted three Xcode 27 acquisition attempts. On the same source,
dispatching the existing macos-15 choice passed complete ARM and Intel
acceptance in run 52837073962. ARM job 163563991590 passed all 29 checks
and three starts. The pool shortage is intermittent across images.

Prefer this most recently verified macos-15 pool in both the manual input
default and the push-event fallback, so ordinary pushes use the same pool
as the successful full workflow. Retain macos-26 and xcode-27 as manual choices.
The Linux builds, Intel runner, artifact integrity checks, native acceptance
script, assertions, timeouts and telemetry settings stay unchanged. The
probe stays on its experiment branch; production workflows reuse the
existing acceptance job. Changing the image is a scheduling mitigation,
not a guarantee of future hosted capacity. A runner-acquisition failure
must remain visibly unpassed until the real checks execute successfully.

References:
- https://github.com/later0day/alma/actions/runs/52819773032
- https://github.com/orgs/community/discussions/211885
- https://docs.github.com/en/actions/reference/runners/github-hosted-runners
