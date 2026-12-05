# Run — 2026-12-05 — the encounter tells what ended on someone, with no actor

Slice [rpg-project#1576](https://github.com/KirkDiggler/rpg-project/issues/1576) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`87bbe9ac`](https://github.com/KirkDiggler/rpg-toolkit/commit/87bbe9ac).

## Shipped

- `Encounter.TellEnded(*TellEndedInput{Ended []ActivationResult})`, beside `TellConcentration`: one `activation-result` beat per condition removal, told to the member it ended on and everyone whose sight reaches them, in or out of a fight, with no actor, no price and no "uses" beat — [rpg-project#1576](https://github.com/KirkDiggler/rpg-project/issues/1576).

## Decided

- The beat's `actor` key is the member the removal ended on, as the area-membership beat writes it, because the existing beat has no empty-actor form and the slice adds no field — [Rests on, F4](https://github.com/KirkDiggler/rpg-project/issues/1576#issuecomment-7427362817).
- The audience is `audienceOf` of the member each entry names, the function a rest's ended entry is told by, so an unplaced member is refused rather than told to nobody — [Rests on, F3](https://github.com/KirkDiggler/rpg-project/issues/1576#issuecomment-7427362817).
- A "current member" is one in the encounter's member set: seated and not departed — [rpg-project#1576](https://github.com/KirkDiggler/rpg-project/issues/1576).
- The verb returns where each removal landed (member, seq, audience) and runs no sight refresh, as the issue names none — [rpg-project#1576](https://github.com/KirkDiggler/rpg-project/issues/1576).

## Found

- A rest's ended entry is not a beat of its own: it is the `ended` list of the member's `rested` beat, each element the payload an `activation-result` beat carries as `result` — [Rests on, F2](https://github.com/KirkDiggler/rpg-project/issues/1576#issuecomment-7427362817).

## Mistaken

- none observed
