# Run — 2026-12-30 — A save says whether its source is seen

PR [rpg-toolkit#3172](https://github.com/KirkDiggler/rpg-toolkit/pull/3172) of [rpg-project#1988](https://github.com/KirkDiggler/rpg-project/issues/1988), slice S20 of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949).

## Shipped

- The `save` event carries `seen`: yes when the saver sees the creature the save came from (a spell's caster, an on-hit attacker, a status's giver), no when it cannot. The answer is read from the call's sight (`gamectx.Visibility`) — [rpg-toolkit#3172](https://github.com/KirkDiggler/rpg-toolkit/pull/3172).
- A blinded saver (sight range 0) gives `seen: no` — `TestASpellSaveIsUnseenWhenTheSaverCannotSeeTheCaster`.
- A save with no other creature behind it (host-raised, bare roll, a member-held status asking a save) says `seen: no`, because `seen` is defined as seeing the creature the save came from — `TestASaveWithNoOtherSourceSaysUnseen`, [ruling](https://github.com/KirkDiggler/rpg-project/issues/1988#issuecomment-8235187033).

## Decided

- The courier's save door takes the call's context (`saveTest(ctx, …)`, the issue's path step 2, option 1). Every caller already held one — [rpg-toolkit#3172](https://github.com/KirkDiggler/rpg-toolkit/pull/3172).
- A source equal to the saver is no source: a host-raised save, a bare roll and an asked save with no known giver all name the saver, and they say `seen: no` (G2, ruled) — `saverSees`.
- When sight cannot be answered, `saverSees` follows the module's precedent and does not invent a second convention. If the visibility cannot say, `seen` is left out, as `strikeMachine.attackRollFrame` (`resolution/frame.go:317-320`) and `reactorSight` (`resolution/status_move.go:314-317`) leave theirs. If no visibility is installed, the save is refused with `ErrBadWorld`, as both of them refuse (`frame.go:297-300`, `status_move.go:310-313`). The issue's `TestASaveWithNoVisibilityInstalledStillThrows` is therefore `TestASaveWithNoVisibilityInstalledIsABrokenWorld`. Every entry installs a visibility (`installTruth`), so only a courier asked outside an entry meets the refusal.
- A place is no creature: a save whose source is a place (`courier.isPlace`) says `seen: no`. A trap or a place an author put in the room names itself as the source (`courier.madeBy`), and a real creature off the map keeps the attack precedent and stays unknown. Traps are not covered by Danger Sense yet (G1, named and open) — `TestAnAuthoredPlacesSaveSaysUnseen`.

## Found

- The #1989 sweep found that an authored place's save named the place, which is not on the canvas, so its sight was unknown and a status reading `seen` refused the save (turn start and world round in the authored pit). That was a reachable error in ordinary play for a Danger Sense holder, and it was fixed here before review — `TestAnAuthoredPlacesSaveSaysUnseen`.
- A member-held status that asks a save names the saver, not the creature whose status it is (Wrath of the Storm's Dexterity save names the attacker), so Danger Sense does not apply where 5e says it does. Named in `docs/status.md`.
- A missing `seen` does not make a status that reads it do nothing; the gap was ruled as above, and law 9 stands. The courier refuses the whole firing (`answerable`, `ErrStatusCannotAnswer`). A status reading `seen` on saves would therefore refuse every save its holder makes that leaves `seen` out and that its other facts do not refuse — [gap](https://github.com/KirkDiggler/rpg-project/issues/1988#issuecomment-8235187033).
- A host-raised save names the saver as its source whatever its `D20Source.SourceID` says — `TestASaveWithNoOtherSourceLeavesSeenOut`.

## Mistaken

- A first sight-unknown test installed a stub visibility with `gamectx.WithVisibility`. `TestOnlyTheDoorInstallsGameContext` refused it, because only the door may install game context. The test now asks the door itself with no world, which is the real unknown case — `TestASaveWhoseSightCannotBeAnsweredLeavesSeenOut`.
- The implementation was written before the tests. It was stashed, the tests were written and seen to fail against main, then the stash was restored — [rpg-toolkit#3172](https://github.com/KirkDiggler/rpg-toolkit/pull/3172).
- The first draft of `statusSaveEvent`'s doc repeated the issue's "a status that reads it does nothing (law 9)". The test run showed that to be false, and the doc now names the refusal — [gap](https://github.com/KirkDiggler/rpg-project/issues/1988#issuecomment-8235187033).
