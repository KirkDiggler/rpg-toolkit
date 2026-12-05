# Run — 2026-12-04 — the session takes the ways, the numbers and the cup

Slice [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562) and [rpg-project#1569](https://github.com/KirkDiggler/rpg-project/issues/1569), of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458): `rulebooks/dnd5e/session` takes what tableplay and the encounter now carry.

## Shipped

- Pins: `rulebooks/dnd5e` v0.276.1 to v0.280.0 (authored ways, watch, pot and stake to the Decider, guards under the cup, the turn); `rulebooks/dnd5e/encounter` v0.314.0 to v0.318.0 (`CompiledGame.Ways`, `AnswerNowInput.Numbers`, `number:`, a guard's `status:`); `mind/behavior` v0.30.0 to v0.31.0, which tidy takes with them. Resolution stays at v0.98.1.
- `tableWaysOf` maps `CompiledGame.Ways` onto `tableplay.Game.Ways` (keep, keepFaces) where the session builds the table's game; `TestEveryFieldOfACompiledWayIsMapped` makes a field a later encounter adds fail until it is carried.
- `tableDecider` passes `WayAsk.Numbers` (pot and stake, copper) into `AnswerNowInput.Numbers`.
- The session's `tableChecker` goes to every verb that plays guards on: `Deal`, `Keep`, `Leave` and the leave an Exit or End makes.

## Decided

- A CLOSED run's leave passes no decider: guards finish as best-two and the door writes no beat (it wrote two record-only `answered` beats per ask); it still passes the Checker, because a game that defines a watching or turning way refuses a verb without one.
- The compiler's `watch:` and `turn:` ways keys are not in the encounter this pins ([rpg-toolkit#2812](https://github.com/KirkDiggler/rpg-toolkit/pull/2812) is open), so the session maps keep and keepFaces only; the Checker tests arm a watching way by editing the stored sitting, as the host would have it once the key lands.

## Found

- One becomes three: a guard's `rolled` is told to the guard alone now and followed by `cupped` and `shown`. For every human the table acts lose each guard's `rolled` and gain `cupped` and `shown`, nothing else; a player's own `rolled` still reaches her.
- A sitting saved mid-hand holds no steps (a sitting carries state, never a story) and never a guard's cup, so it loads and the guards play on in the new shape; the record already written keeps a guard's old single public `rolled` as history and is not rewritten.

## Mistaken

- none observed
