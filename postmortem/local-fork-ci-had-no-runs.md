# The fork's branch updates had no CI runs

Reported by later0day on GitHub.

After the 0.4.3129 update reached both fork branches, the commit had no
workflow runs, check runs or commit statuses. The repository's complete
workflow-run history was also empty. A workflow definition reporting
`state: active` did not establish that the fork was allowed to execute it.

The signed-in Actions page showed GitHub's fork notice: workflows were not
being run because the repository already contained workflow files when it
was forked. Enabling Actions produced the explicit `Actions Enabled`
confirmation. That setting is outside the Git tree and does not replay
past push events.

There was also a separate trigger gap: Tests listened only to pushes to
`main` and pull requests. A push to `dev` would not create a run even with
Actions enabled. Tests now listens to both branch pushes and supports a
manual dispatch. The existing four jobs, test commands, branch-scoped
concurrency and time limits stay intact; its token explicitly has only
`contents: read` permission.

Workflow parsing checks the event configuration and compares the jobs to
the previous definition. New pushes to each branch must then be checked
through GitHub's actual run and job results. Local test reports and an
empty run list are not evidence that remote CI passed. No release,
website deployment, credential changes or application restart is part of
this trigger repair.

## Hosted macOS capacity follow-up

The first real runs could not acquire ARM64 macOS runners. GitHub's check
annotations reported that no hosted runner was acquired after multiple
attempts and warned of macOS ARM64 capacity constraints. The affected jobs
had no runner and no executed steps. Retrying only unsuccessful jobs kept
Android's result and let Native-runtime pass on ARM64 in both branches;
the remaining dev macOS jobs were again canceled before execution.

The default now uses the standard macOS 15 Intel runner, another supported
target of the existing desktop packaging. A manual choice retains the
macOS 15 ARM64 runner. The four job names, test commands, assertions, time
limits, read-only permissions and branch concurrency remain intact. The
OS version stays pinned; the default CPU architecture is explicitly x64.
See GitHub's [standard runner reference](https://docs.github.com/en/actions/reference/runners/github-hosted-runners).

The RTK real-shell fixture previously ran only on ARM64 and hard-coded its
vendor path. It now runs on either supported macOS architecture and picks
the pinned native binary using process.arch. Both archives are already
provided by download-rtk. The actual execution, quoting, environment,
tracking and required-vendor assertions remain, so Intel also executes this
regression rather than skipping it. No production runtime is changed.

Local ARM64 checks and the new branches' actual Intel CI results are
recorded independently. ARM64's earlier capacity cancellations remain in
the run history; only the latest verified commit/run establishes a pass.
