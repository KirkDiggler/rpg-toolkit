# Run — 2026-12-30 — A death save says it rolls no ability

Part 2 of [rpg-project#1994](https://github.com/KirkDiggler/rpg-project/issues/1994), of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e/resolution`. Part 1 was [rpg-toolkit#3181](https://github.com/KirkDiggler/rpg-toolkit/pull/3181) (`status.NoAbility`).

## Shipped

- Resolution pins `rulebooks/dnd5e` v0.337.1, which carries `status.NoAbility` and Danger Sense — [lead's go](https://github.com/KirkDiggler/rpg-project/issues/1994).
- The death save's `save` event states `ability: none` beside `seen: no` (`death_save.go`). A dying creature holding the rulebook's dodging, or its danger_sense, makes a death save and it resolves — `TestADyingCreatureHoldingDodgingMakesADeathSave`, `TestADyingCreatureHoldingDangerSenseMakesADeathSave`.
- A When naming no ability fires on a death save and not on a Dexterity save — `TestAStatusNamingNoAbilityFiresOnADeathSaveAndNotOnADexteritySave`.
- The Danger Sense end-to-end rows, with a level 2 barbarian's holdings from `character.StatusesAtLevel`: a seen caster's Sacred Flame gives advantage, and behind a wall it does not; a host-raised save and an authored pit's save resolve with no advantage; a save from an off-map giver is refused — `death_save_ability_test.go`.

## Decided

- Only the event built outside the save door states `NoAbility`; the door states one of the six. No courier branch knows what a death save is — [ruling](https://github.com/KirkDiggler/rpg-project/issues/1994#issuecomment-8236538872).

## Found

- The sweep of every `save` or `check` event built outside the door: the contest carrier states its rolled ability (since rpg-toolkit#3172); every check goes through `statusCheckEvent`, which states its ability; a `rolled` event copies its base's facts. `save_result` and `roll_result` carry no ability, and no rulebook status reads one there — [issue](https://github.com/KirkDiggler/rpg-project/issues/1994).
- The real danger_sense on a death save resolved before this change, because `seen: no` already refused it. Its test passes before and after, and dies only when both facts are wrong — [issue](https://github.com/KirkDiggler/rpg-project/issues/1994).

## Mistaken

- Nothing in this slice.
