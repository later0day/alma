# Cold fixture setup consumed the process assertions' budget

Reported by later0day on GitHub.

The next Intel CI run passed the repaired launcher regression, but two
real-process tests exceeded their default five-second case deadlines:
the ACP SDK handshake and the worktree preference case. The latter also
removed its fixture directory while its real Git subprocess was still
writing, producing `ENOTEMPTY` in cleanup.

Load the ACP SDK in setup, keeping the case's real child, provider env and
complete protocol assertion under the same deadline. Cleanup always stops
and waits for that owned agent before removing its temporary directory,
including when the case fails.

Build the worktree preference fork in setup. Test remote quoting and the
explicit local base override separately, retaining all their assertions.
Track actual worktree operations and drain them before restoring the
environment or deleting the fixture tree.

No production timeout, launcher, transport, worktree behavior, CI job,
assertion or test deadline changes. Keep the original failing logs and
record fresh-process repetitions and the resulting CI runs in the local
integration audit.
