# Run — 2026-12-30 — A save says whether its source is seen

PR [rpg-toolkit#3172](https://github.com/KirkDiggler/rpg-toolkit/pull/3172) of [rpg-project#1988](https://github.com/KirkDiggler/rpg-project/issues/1988), slice S20 of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949).

## Shipped

- The `save` event carries `seen`: yes when the saver sees the creature the save came from (a spell's caster, an on-hit attacker, a status's giver), no when it cannot. The answer is read from the call's sight (`gamectx.Visibility`) — [rpg-toolkit#3172](https://github.com/KirkDiggler/rpg-toolkit/pull/3172).
- A blinded saver (sight range 0) gives `seen: no` — `TestASpellSaveIsUnseenWhenTheSaverCannotSeeTheCaster`.

## Decided

- The courier's save door takes the call's context (`saveTest(ctx, …)`, the issue's path step 2, option 1). Every caller already held one — [rpg-toolkit#3172](https://github.com/KirkDiggler/rpg-toolkit/pull/3172).
- A source equal to the saver is no source: a host-raised save, a bare roll and an asked save with no known giver all name the saver, so `seen` is left out (G2) — `saverSees`.

## Found

- A missing `seen` does not make a status that reads it do nothing. The courier refuses the whole firing (`answerable`, `ErrStatusCannotAnswer`). A status reading `seen` on saves would therefore refuse every save its holder makes that leaves `seen` out and that its other facts do not refuse — [gap](https://github.com/KirkDiggler/rpg-project/issues/1988#issuecomment-8235187033).
- A host-raised save names the saver as its source whatever its `D20Source.SourceID` says — `TestASaveWithNoOtherSourceLeavesSeenOut`.

## Mistaken

- The implementation was written before the tests. It was stashed, the tests were written and seen to fail against main, then the stash was restored — [rpg-toolkit#3172](https://github.com/KirkDiggler/rpg-toolkit/pull/3172).
- The first draft of `statusSaveEvent`'s doc repeated the issue's "a status that reads it does nothing (law 9)". The test run showed that to be false, and the doc now names the refusal — [gap](https://github.com/KirkDiggler/rpg-project/issues/1988#issuecomment-8235187033).
