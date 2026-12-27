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
