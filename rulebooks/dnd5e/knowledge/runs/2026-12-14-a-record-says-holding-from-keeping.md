# Run — 2026-12-14 — Status wiring S4: a record says holding from keeping

Slice [rpg-project#1781](https://github.com/KirkDiggler/rpg-project/issues/1781) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`727a42a9bd69d123c9cbe85a2888a5be411e6520`](https://github.com/KirkDiggler/rpg-toolkit/commit/727a42a9bd69d123c9cbe85a2888a5be411e6520).

## Shipped

- `events.ConditionHoldingProvider` lets a loaded linked record say whether its holder has the condition or only keeps the giving: true for the recipient (including a mark), false for the coordinator; a condition that does not answer, such as Prone, is held by its holder — [slice](https://github.com/KirkDiggler/rpg-project/issues/1781).
- Tests give through the rules, save the actual sheet records, and reload them through `LoadJSON` before asking; all nine linked records retain byte-identical stored JSON, and no event or content-hash path changes — [slice](https://github.com/KirkDiggler/rpg-project/issues/1781).

## Decided

- A record says whether it is its holder's own or only the keeping of a giving · options: let callers read `IsCoordinatorRecord()` (the session may not learn roles, and the question is holding, which a role only happens to answer today); write a rules function to list the statuses a stored sheet holds (a second reader of the same fact, when the session already walks loaded records) · because: the fact belongs to the rules, and one answer on the record serves every caller — [slice](https://github.com/KirkDiggler/rpg-project/issues/1781).

## Found

- The character's status display still shows a keeper-only row, and the raw ref and address readers still include coordinator records; these are unchanged and are not safe substitutes for a recipient's holding answer — [slice](https://github.com/KirkDiggler/rpg-project/issues/1781).
- The session's held status IDs and NPC landing facts both count an origin-matching keeper record as held; adopting the answer there is the session slice, not this one — [review finding 2](https://github.com/KirkDiggler/rpg-toolkit/pull/3039#issuecomment-7682462331).
- Rulebook Poisoned loads as a named linked recipient, so it answers true; the lead confirmed loaded Prone as the non-linked control — [slice](https://github.com/KirkDiggler/rpg-project/issues/1781).

## Mistaken

- The first Poisoned fixture supplied no coordinator part declarations and was refused during preparation; adding an explicit rest ending made it reach the same missing-answer assertion as the five site shapes before implementation — [slice](https://github.com/KirkDiggler/rpg-project/issues/1781).
