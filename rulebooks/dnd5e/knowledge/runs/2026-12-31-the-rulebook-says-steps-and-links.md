# Run — 2026-12-31 — Classes to level 3 S53: the rulebook says which status kinds are steps and whether a status reads its link

Slice [rpg-project#2040](https://github.com/KirkDiggler/rpg-project/issues/2040) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), found by the review of rpg-toolkit#3205. Base: `rpg-toolkit` `main` at [`c5050326f`](https://github.com/KirkDiggler/rpg-toolkit/commit/c5050326f). Package `status` only.

## Shipped

- `status.Role` (`RoleStep`, `RoleAnswer`), `status.RoleOf(d) (Role, error)`, `status.Kind{Name, Roles}` and `status.Kinds()`.
  - Every entry in the kinds table is made with its role (`kindOf[E](name, role)`), so a kind cannot be added unclassified.
  - `RoleOf` fails on a do of no kind.
- `Game.ReadsLink(id) (bool, error)`: whether the status's text names `$link`. It is read from the holes the giving walk finds, kept on the template at `templateOf`.
- `Game.Check` and `rows` now place answers through `answersQuestions`, derived from the kinds table, and the second hand list `answerKinds` is gone. The set is unchanged, pinned by `TestTheKindsThatAnswerAQuestionAreUnchanged`.

## Decided

- **Who handles a do is the role, not where it may be written.** `cancel` is read by whoever heard the event (the pending test, a giving, a cast, leaving reach): an answer. But it is read only where an event is heard, so `Game.Check` keeps refusing it on a question and on `damaged`. That is the kind's `heard()` mark. The old private list called it a step because it conflated the two questions.
- **A show plays both roles**, by its own fields, as `Game.Check` already placed it.
- **A query, not a Give fill, for the link.** Resolution's `giveStatusMachine` needs the bool itself (`m.linked`), not only a filled With. The query changes no giving, refusal or saved key.
- **One pattern for the three guards?** The pattern is the same: the type owns its own enumeration, and drift fails. The mechanism is not:
  - `EffectProfile.Parts` (rpg-toolkit#3204) enumerates struct fields, held by a reflection test;
  - `SpendProfile.Differs` (#3198) compares struct fields, held by its own field test;
  - the kinds table enumerates the members of a union. Go has no reflection over an interface's implementations, so the guard is the constructor's required role plus the table test.

## Found

- **Resolution's `isStep` and the rulebook disagree on three kinds:**
  - `grant` (the silent drop);
  - `cancel`, which resolution files as an answer, rightly;
  - a `show` with only `what`, which resolution files as an answer. To the rulebook it is a step, and the courier's `act` would tell it as empty words. No status on main writes `what`.
- **Readers of the answers:**
  - `become` has none, anywhere, and no status writes it.
  - `obscures` and `sees_through` are read by the rulebook itself (`ReadVeils`, `SheetRead`).
  - Every other answer is read by resolution (the PR has the table).
- Mutants, each tried and restored, all killed:
  - `grant` an answer;
  - `cancel` not heard-only;
  - `cancel` a step;
  - `show`'s `drawn` ignored;
  - `ReadsLink` always true;
  - holes not collected;
  - placement ignoring the heard-only mark.

## Mistaken

- Nothing so far.
