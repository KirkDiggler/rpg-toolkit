# Run — 2026-12-13 — Status work wiring step 3: a member who cannot speak

Slice [rpg-project#1759](https://github.com/KirkDiggler/rpg-project/issues/1759) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`0bbd13cc`](https://github.com/KirkDiggler/rpg-toolkit/commit/0bbd13cc43fde4048caaef40150d86d86e619d67).

## Shipped

- `SheetFacts.CannotSpeak` carries the sheet's ordered display names; a blank name is refused, and the creature line door refuses with `ErrCannotSpeak` or `ErrCannotAnswer` while the offer shows neither refused line — [slice](https://github.com/KirkDiggler/rpg-project/issues/1759).
- The small encounter suite exercises the new refusals, ordering, wording, empty offers and validation, with prop use, down-target precedence and a movement-only hold as controls; the README describes the same refusal and offer — [slice](https://github.com/KirkDiggler/rpg-project/issues/1759).

## Decided

- A member who cannot speak is refused at the line door, and a creature that cannot speak is refused and offered as a down creature is · options: a check in each verb; refusing inside `utter`; saying the line and giving no answer · because: `replyDoor` is the one door every reply comes through, and the 2026-10-29 decision already puts “answers nothing” at that door and at the offer — [slice](https://github.com/KirkDiggler/rpg-project/issues/1759).

## Found

- A creature's own speech, including a silenced guard's hail and its own answer rows, still reaches the existing speech path; this slice does not enforce the hold there or change the audience — [slice](https://github.com/KirkDiggler/rpg-project/issues/1759).
- A target that goes down makes a waiting line unlandable; a speaker or target that loses speech does the same through `askLanding` and `replyDoor`. The check is read-only, but session settlement withdraws the window without a verdict and declines the ledger offer without spending it — [settlement at base](https://github.com/KirkDiggler/rpg-toolkit/blob/0bbd13cc43fde4048caaef40150d86d86e619d67/rulebooks/dnd5e/session/waiting_rolls.go#L86-L118).

## Mistaken

- The first down fixture omitted turn participation and hit invalid-data validation instead of the down check; adding `TurnParticipationWait` exposed the intended ordering failure and passing down control before implementation — [slice](https://github.com/KirkDiggler/rpg-project/issues/1759).
