# Run — 2026-12-07 — The world's moments land through one door (encounter)

Slice S1 of the one-door plan, story [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583). Base: `rpg-toolkit` `main` at `ff6d270b`.

## Shipped

- `(*Encounter).landMoment`, `moment`, `landed`, `SenderName` and `SenderWorld` in `moment.go`: every world beat that steps a creature's machine (time, turn, bump, hail, sighting, every observed beat) goes through one function that steps it and returns what he picked without executing it — [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583).
- `behaviorOpportunity` is gone; `moment.about` replaces its `subject` — [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583).
- Nothing observable changed: the castle suite and every existing test pass unedited and the castle content hash did not move.

## Decided

- The door is named `landMoment`, not `land`: `(*Encounter).land(wakeBeat)` already queues a beat for the wake pass — [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583).
- `landMoment` also takes the creature's `Temper`, because a pick is judged under his mood and the plan's signature left it out — [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583).

## Found

- The plan's S1 file list says "create `enc/door.go`" and names an `enc/` directory; the package is flat and `door.go` is the doors' own file, so the new file is `moment.go` — [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583).
- A pick can only be asked of time, turn, seen, barred and approached, so "an observe-only beat that would pick" is proven on `time`, not `heard` — [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583).

## Mistaken

- The first draft of the observe-only test used a `heard` transition with a pick; the module refused to seat that member, which is the rule above — [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583).
