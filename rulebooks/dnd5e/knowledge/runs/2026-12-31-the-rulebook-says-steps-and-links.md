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

## Review round 1 (MERGE-READY with minors)

- **A show with both a look and a step act was a fourth disagreement** (the rulebook said answer, resolution's `isStep` said step), and the PR did not list it. `Show.Check` now refuses it at decode. None of the 36 show literals in the rulebook's Go fixtures has both, and authored statuses compile looks and screen acts into separate shows, so no status changes.
- **Cancel's heard-only mark was private**, and `Game.Check` still said "a cancel is a step". Exported as `Kind.HeardOnly`, a property of the kind, not a third role: whoever reads a cancel reads it as any answer, and the mark says where it may be written, the same axis as an answer's home. The check now says "a cancel is read only where an event is heard, and \"weapon\" is a question that hears none".
- **The link test could not fail**: it compared `ReadsLink` with the field `ReadsLink` returns. It now compares against the status's text.
- `become` (no reader, no writer) is filed for deletion: rpg-project#2045.

## Mistaken

- The first round's list of disagreements missed the both-fields show: I classified show by `does`/`drawn` without asking what a show with both is.
