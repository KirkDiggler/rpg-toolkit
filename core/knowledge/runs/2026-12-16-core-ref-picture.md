# Run — 2026-12-16 — refs as built S1, PR C: a ref drawn in the core README

Slice [rpg-project#1834](https://github.com/KirkDiggler/rpg-project/issues/1834) of story [rpg-project#1833](https://github.com/KirkDiggler/rpg-project/issues/1833). Base: `rpg-toolkit` `docs/refs-as-built` at [`8cac31a2`](https://github.com/KirkDiggler/rpg-toolkit/commit/8cac31a2), which carries the drawing this README embeds.

## Shipped

- `core/README.md`, "Using Refs": the drawing `a-ref`, and the example rewritten to the functions `core/ref.go` declares — [rpg-toolkit#3077](https://github.com/KirkDiggler/rpg-toolkit/pull/3077).

## Decided

- "A Ref has three parts" became three fields and a string form of three or four parts: a ref's id may carry a second part to organize assets by group, and the old sentence read as if it could not · the operator: "we went through this at some point and allowed 4 for a purpose" · [the operator's word](https://github.com/KirkDiggler/rpg-project/issues/1834#issuecomment-7818447611).
- The example keeps `core:feature:rage`, the README's own ref, and changes only the calls and the output to what the code has · options: an example from `refs`, the README's own · because: the issue asks for the two false lines and no more — [the slice](https://github.com/KirkDiggler/rpg-project/issues/1834).
- The modules listed are the two the code's own comment names, `dnd5e` and `wildemount`; the types and ids the README lists are left as they are, since the grammar accepts them and the issue does not name them — [the README](../../README.md#ref-structure).
- The run record is the first in `core/knowledge/runs/`, which `core/knowledge/README.md` names as the place for a record that binds this level — [the README](../README.md).

## Found

- The README's example called `core.NewSourcedRef`, which does not exist, and `core.MustNewRef` with three strings where the code takes a `RefInput`; both corrected here — [the diff](https://github.com/KirkDiggler/rpg-toolkit/pull/3077/files).
- `core.SourcedRef`, `core.WithSourcedRef` and `core.TypedRef` have no caller in the toolkit or in rpg-api outside tests — [rpg-toolkit#3074](https://github.com/KirkDiggler/rpg-toolkit/issues/3074).

## Mistaken

- none observed
