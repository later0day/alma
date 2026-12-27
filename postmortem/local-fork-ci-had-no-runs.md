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

## Real unit-test failures once the runner started

The Intel dev unit job then executed the complete suite and reported two
5-second test timeouts: the skill uninstall traversal fixture and Herdr's
no-auto-archive service scenario. The other 9,215 tests passed, with 24
environment-dependent skips. These were executed test failures, unlike
the earlier runner-acquisition cancellations, and were investigated before
starting a new run.

The uninstall fixture put ten independent dangerous names in one test,
starting two real Node processes per name. All twenty process startups
shared one default test deadline. Each name now has its own parameterized
test, a fresh sandbox, the same default deadline, and all the same rejection
and file-preservation assertions. No payload or subprocess execution was
removed.

The Herdr fixture supplied a fake snapshot and invoked every sweep itself,
but constructing each service also started its real Hub. Advancing the
fake clock over three 25-hour restarts repeatedly polled a nonexistent
socket, including the hubs from previous restart phases. These fixture
services now stop their unused Hub immediately, as other service fixtures
already do. All fourteen chats, three service instances on one data folder,
150 sweeps, 75 simulated hours, sleep assertions, and persisted archive
checks remain. The temporary data folders are cleaned after each case.
No production service, timer interval, test timeout, or CI job was changed.

Before the fix, the original eight focused tests passed locally, including
about 1.1 seconds spent in the long-clock Herdr scenario; the remote timeout
was not reproduced on the local ARM64 host. After the fix, three rounds of
the six related suites passed all 80 tests each, with that scenario taking
105–160 ms. Strict TypeScript also passed. Local validation and the new
remote branch results remain separate evidence in the CI audit.

The touched Herdr fixture also had fourteen existing lint errors. Its
private test seam now declares the fields it actually exercises instead of
using `any`, and its existing long literals follow the repository formatter.
The normal lint-staged hook remains enabled.
