# Run — 2026-12-03 — a creature launched by the session starts with what it holds

Slice [rpg-project#1497](https://github.com/KirkDiggler/rpg-project/issues/1497) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`1a0d25f4`](https://github.com/KirkDiggler/rpg-toolkit/commit/1a0d25f4).

## Shipped

- The session pins encounter `v0.300.0` (was `v0.299.0`); tidy moved only that line of `go.mod` and its two lines of `go.sum` — [rpg-project#1497](https://github.com/KirkDiggler/rpg-project/issues/1497).
- `Launch` passes a placement's `HoldsProps` to the creature's join input, converted to the encounter's prop ids, so a launched creature holds its things from the first moment (`launch.go`) — [facts](https://github.com/KirkDiggler/rpg-project/issues/1497#issuecomment-7370101271).
- Four tests: the guard holds the key, a key-only door refuses while he does, a restart keeps it, a looter of the felled guard holds it — [rpg-project#1497](https://github.com/KirkDiggler/rpg-project/issues/1497).

## Decided

- The change is one assignment after `joinInputFor` in `launch.go`, beside the other fields set there, not a new parameter: `joinInputFor`'s other two callers (`Join`, `PlaceNPC`) have no compiled placement to pass — [facts](https://github.com/KirkDiggler/rpg-project/issues/1497#issuecomment-7370101271).
- A creature that arrives later is left out of the tests: it is the same join input reserved at launch, and the encounter's own test covers a reserved creature holding on arrival — [facts](https://github.com/KirkDiggler/rpg-project/issues/1497#issuecomment-7370101271).

## Found

- A holdable prop is listed in neither the atlas's props nor its placed props, lying or held, so "the floor prop shows and the key does not" is asserted through `Hold` and the encounter's `HeldProps` — [facts](https://github.com/KirkDiggler/rpg-project/issues/1497#issuecomment-7370101271).
- `dnd5e:monsters:guard`, the encounter site's guard, is no monster of the rules this module loads; the site names a goblin — [rpg-project#1497](https://github.com/KirkDiggler/rpg-project/issues/1497).

## Mistaken

- none observed
