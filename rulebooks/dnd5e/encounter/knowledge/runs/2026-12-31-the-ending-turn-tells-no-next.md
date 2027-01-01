# Run — 2026-12-31 — Classes to level 3: the turn a fight ends on tells no next turn

Slice [rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949): the four minors of the review of rpg-toolkit#3276 ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3276#pullrequestreview-6579239395)). Base: `main` at [`cabdc83d0`](https://github.com/KirkDiggler/rpg-toolkit/commit/cabdc83d0).

## Shipped

- m-a: the turn-ended beat moved into `closeTurnBoundary`. When the fight ends on that turn, the beat carries no `next` and the turn reports no wrap. This holds for the caller's own turn end, a driven one and an auto-pass ([unseen.go](../../unseen.go), [clocks.go](../../clocks.go)).
- m-b: a test that the last look's deltas reach `EndTurnOutput.IntelDeltas` at each of the three turn ends ([unseen_internal_test.go](../../unseen_internal_test.go), `TestTheLastLooksDeltasReachTheCaller`).
- m-c: a test that a save after a leaver loads ([unseen_internal_test.go](../../unseen_internal_test.go), `TestASaveAfterALeaverLoads`).
- m-d: the doc names what does leave an enemy in plain sight with no fight: the drop, a decision end, and a blow until rpg-toolkit#3269 ([unseen.go](../../unseen.go)).

## Decided

- **The last look is told before the turn's end.** Whether a next turn starts is what the beat says, and the look decides it, so its sighted beats now come before the turn-ended beat ([unseen.go](../../unseen.go)). The order also reaches fights that do not end: the last look runs whenever every member has had a quiet turn, so a turn the look rescues also tells its sightings first. No transcript pins either ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3292#pullrequestreview-6579431340)).
- **The round's time is kept.** Only the next turn's start is dropped, not the round-start milestone. That milestone stamps the round just lived ([flip.go](../../flip.go), `noticeRounds`).

## Found

- For the integration list: session renders the beat as `TurnPassed{Member, Next}` (`act_family.go`). After this change, `Next` is empty on the turn a fight ends on ([status.md](../../../../../docs/status.md)).
- Mutants, each tried and restored, all 6 killed: every quiet member saved (the review's M5); the last look's deltas dropped (M11); the auto-pass merge dropped (M12); the driven merge dropped; `next` kept on the ending turn; the wrap kept ([unseen_internal_test.go](../../unseen_internal_test.go)).

## Mistaken

- The first run record called the dark 24-a-side cost "within noise". The review measured +17% with ranges that barely overlap, and the record now says so ([run record](2026-12-31-a-fight-ends-when-the-hunt-is-given-up.md)).
