# A channel mapping fixture omitted its platform after the 0.4.3129 merge

Reported by later0day on GitHub.

The local 0.4.3129 integration's first complete Node run passed 9,221 tests,
skipped 19, and failed the Bash channel-chat-id case. The same failure
reproduced in an unmodified worktree of the merge.

The new plugin address support checks `mapping.platform` to distinguish a
plugin's complete chat address from a built-in network's chat id. The real
`channelMappingService.getMappingByThreadId` returns `platform`, `chatId`
and `userId`; this older test fake only supplied `chatId`. Accessing the
missing platform threw inside the mapping lookup's catch block, leaving
the test command's `ALMA_CHAT_ID` empty.

The fixture now supplies the real mapping shape for both lookup methods.
The existing assertions still require a channel-originated or resumed turn
to receive its chat id and an ordinary app-originated turn to receive none.
No production behavior, routing, data schema, assertion or test deadline
was weakened to accommodate the fake.

The upgrade's local audit retains the original failing report and isolated
reproduction. Full-suite verification, repeated channel/ACP regressions,
native UI checks, isolated Go+Node plugin contracts, fixed-signature checks
and restart/data proofs are recorded separately with their actual results.
