# The launcher fixture deleted the behavior it had not read

Reported by later0day on GitHub.

The 0.4.3200 macOS Intel CI unit run passed 9,458 tests but failed the
new deleted-own-copy launcher regression. Its log contained `0.4.9` only,
instead of that copy followed by the downloaded `0.4.2`.

The fake Node announced its version before reading its `behave` file. The
parent's log poll could delete the package in between. The fake then read
no behavior, defaulted to `exit0`, and never requested the restart. A
200 ms pause at that exact boundary reproduced the CI result locally with
the unchanged production launcher.

Read the fake's behavior before publishing the start marker. In this one
scenario, have it wait until its own directory is removed before installing
the pending version and exiting 75. This is a handshake with the fixture,
not a timing assumption about its 50 ms poll or the launcher's backoff.

The production launcher, its five-second backoff, test deadlines, exact
version sequence and exit-status assertions are unchanged. Validate the
delayed-read reproduction and repeated real-shell launcher suite; retain
the original failing CI log in the integration audit.
