# Run — 2026-12-05 — The status pass: a status that ends at a boundary says so

Slice [rpg-project#1573](https://github.com/KirkDiggler/rpg-project/issues/1573) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at `e2ac5d9d`.

## Shipped

- `BoundaryOutcome.Ended`: the authored statuses that ended during a boundary, each a condition removal named by the status's own name, once per holder, with its reason — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1573).
- `endedNames.statusesEnded`, the one place a boundary names a status, built on the naming a short rest uses — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1573#issuecomment-7426938379).

## Decided

- The listening is opened by `Resolve`, not by the boundary machine, because a subscription made through a step's bus is recorded as a hook that belongs to no participant, and the existing boundary test pins that the machine attaches nothing — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1573#issuecomment-7426938379).
- Only removals of linked entries are told; every other condition's removal stays untold, which draws the line the issue asked for — [rests-on comment, F4](https://github.com/KirkDiggler/rpg-project/issues/1573#issuecomment-7426938379).
- What a concentration that ended took off is left to `ConcentrationBreaks` and not repeated in `Ended`, as a short rest does — [rests-on comment, F4](https://github.com/KirkDiggler/rpg-project/issues/1573#issuecomment-7426938379).
- `Ended` is not given a json tag: its neighbour `Announced` has none and the outcome is not serialized — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1573).
- A relocation is told as well: it ends a status through this door — [rests-on comment, F7](https://github.com/KirkDiggler/rpg-project/issues/1573#issuecomment-7426938379).

## Found

- Before this slice the boundary handed back `BoundaryOutcome{Announced: 0}` for a lapse and `Announced: 1` for a crossing, and nothing of the status that ended — [rests-on comment, F3](https://github.com/KirkDiggler/rpg-project/issues/1573#issuecomment-7426938379).
- A status ending on a dropped-to-zero beat ends at the damage door, not this one, and is untold today — [rests-on comment, F7](https://github.com/KirkDiggler/rpg-project/issues/1573#issuecomment-7426938379).

## Mistaken

- The first version opened the listening inside the machine; the existing `TestEveryCrossingReachesTheBusInOrder` failed on a hook with no participant, and the listening moved into `Resolve` — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1573).
