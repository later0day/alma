# Go-only remote sleep reads entered the Node snapshot golden

Reported by later0day on GitHub.

The 0.4.3200 integration's full Go suite failed `TestCoreSourceGolden`.
The snapshots, transcript errors and process counts still matched Node;
the Go fixture recorded an extra `exec n 15` while reading that remote
computer's sleeping-chat list. That protocol was added only to Go by the
remote sleeping-chat fix (postmortem 797), after the shared Node golden.

Give FarSleep its own immediate empty-list response in the differential
fixture. Check its exact request and timeout, and retain every original
shared-call and snapshot comparison. Its synchronous fake also avoids
waiting for a queued callback that this fixture settles only after the
snapshot returns. The production reader, backoff and wake-up behavior are
unchanged and remain covered by the dedicated FarSleep tests.

Do not regenerate Node's golden from Go output or remove the call assertions
to absorb a Go-only extension. Validate the shared contract and the new
protocol independently. Exact executed results are retained in the local
integration audit.
