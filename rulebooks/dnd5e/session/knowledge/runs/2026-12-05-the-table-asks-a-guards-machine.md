# Run — 2026-12-05 — the table asks a guard's machine how he plays

Slice [rpg-project#1560](https://github.com/KirkDiggler/rpg-project/issues/1560) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the session half.

## Shipped

- `tableDecider`: a `tableplay.Decider` over `Encounter.AnswerNow{Creature, Key: table, Die}`, with the session's own dice; passed on every verb that lets a guard play (Deal, Keep, Leave, and the leave of an Exit or End) — [rpg-project#1560](https://github.com/KirkDiggler/rpg-project/issues/1560).
- `ErrUnknownWay` is translated as a content defect (`ErrUnknownContent`, "This table's guard names a way of playing the game does not have.") — [rpg-project#1560](https://github.com/KirkDiggler/rpg-project/issues/1560).
- Pins: dnd5e v0.276.1, encounter v0.314.0 — [rpg-project#1560](https://github.com/KirkDiggler/rpg-project/issues/1560).

## Decided

- No answer (`ErrNoAnswer`) is best-two, as today; an unknown way is never replaced, tableplay refuses it and the move ends with the sentence — [rpg-project#1560](https://github.com/KirkDiggler/rpg-project/issues/1560).
- The die is the verb's own `diceSeam` over the session's roller, so the ask draws from the same stream as the rolls and a replay of the same stream picks the same ways. A guard with no rows is not asked (no die drawn), so a site with no `table` rows plays exactly as before — [rpg-project#1560](https://github.com/KirkDiggler/rpg-project/issues/1560).

## Found

- A way shows in how a guard keeps: on a first roll of 3 1 2 5 6, careful keeps three dice, best-two two and reckless one; on five alike best-two and careful keep all five at once and reckless one at a time — [rpg-project#1560](https://github.com/KirkDiggler/rpg-project/issues/1560).
- The status can be given mid-hand through a line said to the guard: in the second hand guard-1 plays after bob, so a status given after the deal is read on his next roll — [rpg-project#1560](https://github.com/KirkDiggler/rpg-project/issues/1560).
- No golden or recorded bytes moved: the player-paths golden and every existing table test pass unedited — [rpg-project#1560](https://github.com/KirkDiggler/rpg-project/issues/1560).

## Mistaken

- none observed
