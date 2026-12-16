# Run — 2026-12-17 — A placed loot's act names the thing

Slice [rpg-project#1843](https://github.com/KirkDiggler/rpg-project/issues/1843) of story [rpg-project#1824](https://github.com/KirkDiggler/rpg-project/issues/1824). Base: `rpg-toolkit` `main` at [`65f7e8c89`](https://github.com/KirkDiggler/rpg-toolkit/commit/65f7e8c890358aa2e9c9a762325515eb8bf7802c).

## Shipped

- The session fold names a looted placement as a prop party; the storeroom play test checks live delivery to the looter and a witness, and the fold test checks the recorded payload — [slice](https://github.com/KirkDiggler/rpg-project/issues/1843).
- The body-loot control pins the guard as a member party; the session README and godoc describe both source kinds — [slice](https://github.com/KirkDiggler/rpg-project/issues/1843).

## Decided

- Name the source from `prop` for a placed thing and `target` for a body; do not add the taken item's ref or name or change the audience — [slice outcome](https://github.com/KirkDiggler/rpg-project/issues/1843).

## Found

- All four base facts hold. The old fold delivers a zero `From` to both witnesses of the placed loot, although the beat names the placement — [base check](https://github.com/KirkDiggler/rpg-project/issues/1843#issuecomment-7787027680).
- Ignoring `prop` breaks `TestPlacedLootFoldsToAPropParty` and both recipients of `TestPlacedLootActNamesThePlacementToLooterAndWitness`; body loot and the existing played loot tests pass before and after the fix — [slice test contract](https://github.com/KirkDiggler/rpg-project/issues/1843).

## Mistaken

- The first red command selected the played test but not the suite method; an explicit `TestActFoldSuite` subtest selector showed the unit test red before the fold changed — [slice test contract](https://github.com/KirkDiggler/rpg-project/issues/1843).
