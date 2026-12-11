# Run — 2026-12-11 — Status and effects an ending inside an activation is handed back once

Slice [rpg-project#1732](https://github.com/KirkDiggler/rpg-project/issues/1732) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`42ef6b0e`](https://github.com/KirkDiggler/rpg-toolkit/commit/42ef6b0ed).

## Shipped

- `Output.Ended` leaves out the endings the machine's own outcome already carries (`carriedRemovals`: activation, cast, contest, strike conditions, giving, obey); a Dodge that lifts a status and a contest that removes one tell it once; a cast's damage that wakes a sleeper is still in `Output.Ended` — [rpg-project#1732](https://github.com/KirkDiggler/rpg-project/issues/1732).

## Decided

- One function (`carriedRemovals`, a case for every outcome type, an unknown type reading as unknown) reads what each outcome type carries, rather than a method on each outcome, because it is one switch in one place and the outcomes stay data — [ruling](https://github.com/KirkDiggler/rpg-project/issues/1732#issuecomment-7611864772).
- A linked status is matched by holder and application, not by raw address: a contest's removal names the coordinator and `Output.Ended` named the member's own binding, so an address match told the status twice — [rpg-project#1732](https://github.com/KirkDiggler/rpg-project/issues/1732).

## Found

- The activation's own list is a superset of `Output.Ended` (every condition, no concentration filter); `Output.Ended` tells linked statuses only — [issue comment](https://github.com/KirkDiggler/rpg-project/issues/1732#issuecomment-7611852606).
- An address match alone left a contest's removal of a status in both lists (`Cursed`, reason `broken`) — [rpg-project#1732](https://github.com/KirkDiggler/rpg-project/issues/1732).

## Mistaken

- The 1729 slice checked "nothing told twice" for a boundary, a rest and a departure and not for an activation, so v0.104.0 told a Dodge's ending twice; the new tests run the activation, a contest and a cast — [rpg-project#1732](https://github.com/KirkDiggler/rpg-project/issues/1732).
