# Run — 2026-12-30 — A save says whether its source is seen

PR [rpg-toolkit#3172](https://github.com/KirkDiggler/rpg-toolkit/pull/3172) of [rpg-project#1988](https://github.com/KirkDiggler/rpg-project/issues/1988), slice S20 of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949).

## Shipped

- The `save` event carries `seen`: yes when the saver sees the creature the save came from, no when she cannot. That creature is the caster of a spell, the attacker of an on-hit save, whoever gave the status that asks the save, the holder of an ungiven status that asks someone else, or the maker of a spell's place. The answer is read from the call's sight (`gamectx.Visibility`) — [rpg-toolkit#3172](https://github.com/KirkDiggler/rpg-toolkit/pull/3172).
- A saver holding the rulebook's `blinded` status, and a saver with a wall between her and the caster, each say `seen: no` — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3172#discussion_r5103555221).
- A turn-end save on a status another creature gave the saver reads whether she sees the giver (`courier.sourceOf`) — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3172#discussion_r5103555209).
- A save with no creature but the saver behind it (host-raised, bare roll, her own ungiven status, a death save) says `seen: no` — [ruling](https://github.com/KirkDiggler/rpg-project/issues/1988#issuecomment-8235466376).
- A save from a place (a trap or an authored place) says `seen: no`, because a place is no creature — [ruling](https://github.com/KirkDiggler/rpg-project/issues/1988#issuecomment-8235593926).

## Decided

- The courier's save door takes the call's context (`saveTest(ctx, …)`, the issue's path step 2, option 1). Every caller already held one — [rpg-toolkit#3172](https://github.com/KirkDiggler/rpg-toolkit/pull/3172).
- A member-held status's asked save names its giver, or its holder when nobody gave it (`courier.sourceOf`), and a place's maker keeps precedence. Wrath of the Storm's save on the attacker names the cleric who holds it, so it says whether the attacker sees her — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3172#discussion_r5103555209).
- Where sight cannot be answered, the module's precedent is followed. If the visibility cannot say, the fact is left out (`resolution/frame.go:317-320`, `resolution/status_move.go:314-317`). If no visibility is installed, the save is refused with `ErrBadWorld` (`frame.go:297-300`, `status_move.go:310-313`). The issue's `TestASaveWithNoVisibilityInstalledStillThrows` is therefore `TestASaveWithNoVisibilityInstalledIsABrokenWorld` — [ruling](https://github.com/KirkDiggler/rpg-project/issues/1988#issuecomment-8235466376).
- The death save and a contest's carrier build their own `save` events, and both now say `seen: no`. The carrier is never heard, so its line is for the fact's completeness only — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3172#discussion_r5103555215).
- The unreachable `source == ""` guard is deleted: every door names a source — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3172#discussion_r5103555227).
- Traps are not covered by Danger Sense yet (G1, named and open) — [ruling](https://github.com/KirkDiggler/rpg-project/issues/1988#issuecomment-8235593926).

## Found

- A missing `seen` does not make a status that reads it do nothing. The courier refuses the firing (`answerable`, law 9), and law 9 stands — [gap](https://github.com/KirkDiggler/rpg-project/issues/1988#issuecomment-8235187033).
- The rpg-project#1989 sweep found that an authored place's save named the place, which is not on the canvas. Its sight was unknown, so a status reading `seen` refused the save at turn start and at a world round. That was fixed here before review — [ruling](https://github.com/KirkDiggler/rpg-project/issues/1988#issuecomment-8235593926).
- A death save names no `ability`, so a held status whose When reads it refuses the death save. Dodging does this on main today, so a dying creature holding dodging cannot make a death save. Danger Sense's shape is refused by `seen: no` first and resolves (`TestADangerSenseShapedStatusLetsADeathSaveResolve`) — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3172#discussion_r5103555215).
- A host-raised save names the saver as its source whatever its `D20Source.SourceID` says (`TestASaveWithNoOtherSourceSaysUnseen`) — [rpg-toolkit#3172](https://github.com/KirkDiggler/rpg-toolkit/pull/3172).

## Mistaken

- The implementation was written before the tests. It was stashed, the tests were written and seen to fail against main, then the stash was restored — [rpg-toolkit#3172](https://github.com/KirkDiggler/rpg-toolkit/pull/3172).
- The first draft of `statusSaveEvent`'s doc repeated the issue's "a status that reads it does nothing (law 9)", which the test run showed false — [gap](https://github.com/KirkDiggler/rpg-project/issues/1988#issuecomment-8235187033).
- A sight-unknown test installed a stub visibility with `gamectx.WithVisibility`, and `TestOnlyTheDoorInstallsGameContext` refused it. The test now asks the door itself with no world — [rpg-toolkit#3172](https://github.com/KirkDiggler/rpg-toolkit/pull/3172).
- A member-held status's asked save named the saver even when a seen creature gave it, so it said `seen: no`. The PR body, `docs/status.md` and the issue's Outcome all claimed the giver — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3172#discussion_r5103555209).
- The blinded test used a sight-range double rather than the `blinded` status, and the wall had no test — [review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3172#discussion_r5103555221).
- During the fix round, one mutant run printed nothing because the mutant did not build, and the grep hid the build error. Mutants since then are run with `-count=1` and the build line shown — [rpg-toolkit#3172](https://github.com/KirkDiggler/rpg-toolkit/pull/3172).
