# Run — 2026-12-30 — classes to level 3 s30: the sorcerer's origin, Draconic Resilience

Slice [rpg-project#2004](https://github.com/KirkDiggler/rpg-project/issues/2004) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`74a24ee17`](https://github.com/KirkDiggler/rpg-toolkit/commit/74a24ee17).

## Shipped

- A sorcerer chooses its Sorcerous Origin at level 1. Draconic Bloodline is the only option, and its level 1 row gives `draconic_resilience`. See [rpg-toolkit#3195](https://github.com/KirkDiggler/rpg-toolkit/pull/3195).
- Creation gives the statuses in a subclass's level 1 row, recorded as coming from the subclass. See [rpg-toolkit#3195](https://github.com/KirkDiggler/rpg-toolkit/pull/3195).
- `Character.hitPointsFollowTheMaximum` is the one rule for current hit points when the sheet's own growth raises the maximum. It applies at creation and at each level. See [rpg-toolkit#3195](https://github.com/KirkDiggler/rpg-toolkit/pull/3195).

## Decided

- The armor class is a `Bonus` of 3, not a `Base` of 13 + Dex, because the sheet's total counts a shield and a Base replaces that total. Mutation testing confirmed it on the shield cases. See [rpg-toolkit#3195](https://github.com/KirkDiggler/rpg-toolkit/pull/3195).
- Stacking with another unarmored formula is recorded as a departure, not prevented. No character can hold both while multiclassing is refused. See [rpg-toolkit#3195](https://github.com/KirkDiggler/rpg-toolkit/pull/3195).
- The origin's description says, in player words, that Dragon Ancestor is missing. See [rpg-toolkit#3195](https://github.com/KirkDiggler/rpg-toolkit/pull/3195).
- A sorcerer saved before this version has no origin and is not refused. The ruling: characters are created new before every playtest, so the docs say to re-create it, and #2009 re-seeds the sandbox one. See [the reply on the review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3195#discussion_r5104873984).
- A level, and creation, refuse a hit point maximum they cannot read, rather than grow current from the base-only fallback. See [rpg-toolkit#3195](https://github.com/KirkDiggler/rpg-toolkit/pull/3195).

## Found

- rpg-api maps `SUBCLASS_DRACONIC_BLOODLINE` in neither direction. So once the api pins this rulebook, a sorcerer made through the server is offered no origin and is refused. The slice's F2 said only a pin was needed. See [rpg-project#2004 finding](https://github.com/KirkDiggler/rpg-project/issues/2004#issuecomment-8239581213).
- At main, a probe of every class reached level 3 for only five classes. The others are refused at a subclass level with no rows, or for spells the build lacks. So the "no other class's hit points change" claim covers only the levels reached, which are the same at both heads. See [rpg-toolkit#3195](https://github.com/KirkDiggler/rpg-toolkit/pull/3195).
- The base-only fallback in `GetMaxHitPoints` lost a raise's growth for good when a world status was held with no game (15/18, not 16/18). Session's `LevelUp` advances with no game set, so session must give the character its game before it re-pins. See [rpg-project#2020](https://github.com/KirkDiggler/rpg-project/issues/2020).

## Mistaken

- The first hit point probe printed through `fmt` without `-v` and showed nothing. This repeats the s16 run's mistake. Running a probe with `-v` from the start would prevent it. See [rpg-toolkit#3195](https://github.com/KirkDiggler/rpg-toolkit/pull/3195).
- The first version of "current follows the maximum's growth" read the maximum through `GetMaxHitPoints`, whose fallback hides an unreadable read. A rule whose input can fail must read through the error-returning path. See [the review thread](https://github.com/KirkDiggler/rpg-toolkit/pull/3195#discussion_r5104874118).
