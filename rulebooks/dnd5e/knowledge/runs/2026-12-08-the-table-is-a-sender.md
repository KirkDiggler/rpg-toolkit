# Run — 2026-12-08 — the table is a sender

Slice S6a of the one-door plan, part of [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583), slice [rpg-project#1592](https://github.com/KirkDiggler/rpg-project/issues/1592); supersedes the draft [rpg-toolkit#2833](https://github.com/KirkDiggler/rpg-toolkit/pull/2833).

## Shipped

- `tableplay.Teller`, `Telling`, `Told`, `Moment` (`dealt`, `rolled`, `caught`, `sat`): a guard is told what a player in his seat would be told; `dealt` and `rolled` ask, `caught` and `sat` do not. Every verb that plays guards takes `Teller` in place of `Decider`; `Sit` and `Turn` take one too.
- The table's answer: `Answer{Keep *KeepRule, Turn, Watch}`, `DecodeAnswer` (canonical bytes), `CheckAnswer` (a game's legality), `AnswerWords` (full and folded), `AnswerOpen` (from the answer and the handed numbers only), `ErrBadAnswer`. `Moments()`, `HandedNumbers()`, `ShowingNumbers`, `NoticesFor`.
- Carrying an answer out: a watch at the deal; at the roll a turn then a keep, asked again with fresh numbers after a turn that keeps nothing; a turn that cannot be made is skipped and recorded; no keep falls back to the best two and records it (`StepMoved`, record only).
- Deleted `Decider`, `Way`, `WayDef`, the built-in way names, `Game.Ways` and `ErrUnknownWay`.

## Decided

- The table holds no randomness of its own and draws in a fixed order: its roll, then each ask's skill rolls. A Teller's own dice are the host's.
- Numbers are built from the view a player in the guard's seat would have, so no telling can hold another seat's cupped dice.
- An answer the table cannot carry out ends the verb with `ErrBadAnswer` and changes nothing. A telling to a seat that does not ask has its answer ignored.
- The type of a keep is `KeepRule`, because `Keep` is the verb.

## Found

- `session` pins `rulebooks/dnd5e v0.278.0` and uses `Decider`, `Way` and `WayDef`; it breaks only when it bumps.

## Mistaken

- none observed
- Left for the next slice (the plan grew while this was built): the `dealing` and `turn` moments, `Told.CannotAct`, `StepNotDealt` and the per-game `Words` (D1, D2).

## Review round

- A verb given a Teller and no Checker is refused as its first act (`needsChecker`), before any die is rolled or anyone told, for Deal, Keep, Leave, FoldSeat and Unseat; the zero-roll assertions are back, by reason.
- `turns_left` is read from the view the seat has (its own `TurnsLeft`), so a telling's numbers all come from that seat's own view, and a test fails if the whole table's sight is used.
- Having no turn left is an ordinary state of a hand: a turn he cannot make is skipped and recorded at every moment, a keep on the same answer still made, a turn-only answer falling back to the best two, recorded. `ErrBadAnswer` is only for an answer illegal for the game itself (unreadable, a face the die lacks, a count out of range), which can arrive only if the site check was bypassed; at `rolled` that is after the roll, because the answer can only arrive after it.
- The order of draws comment now says what the order test pins.
