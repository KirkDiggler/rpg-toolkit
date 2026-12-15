# Run — 2026-12-16 — keep cast S7 tool is the word, needs is withdrawn (site and encounter)

Slice [rpg-project#1821](https://github.com/KirkDiggler/rpg-project/issues/1821) of story [rpg-project#1531](https://github.com/KirkDiggler/rpg-project/issues/1531). Base: `rpg-toolkit` `main` at [`f1c60bb77`](https://github.com/KirkDiggler/rpg-toolkit/commit/f1c60bb77).

One line per entry.

## Shipped

- A rolled way's `tool:` is judged where the lock is compiled: an item the site declares under `customItems`, or a tool of the rulebook by its own id; anything else is refused at `<path>.tool` by name, and a name that is both is refused as ambiguous — [rpg-project#1821](https://github.com/KirkDiggler/rpg-project/issues/1821).
- `dungeonspec.ToolNames` (id to the tool's own name) is handed in beside `ConditionNames` on `LoadInput`, `SingleRoomDecodeInput`, `CompileSingleRoomInput` and `readback.OfInput`; nil judges nothing, as today — [rpg-project#1821](https://github.com/KirkDiggler/rpg-project/issues/1821).
- The read-back says a way's tool by its name (the custom item's `name`, or the `ToolNames` name; the raw id when neither is known) — [rpg-project#1821](https://github.com/KirkDiggler/rpg-project/issues/1821).

## Decided

- The word `needs:` (`CheckApproach.Needs`, `LockWaysFor`, [rpg-project#1812](https://github.com/KirkDiggler/rpg-project/issues/1812)) was withdrawn: Kirk, 2026-12-16, "we have tool and already can have a key. I do not know if needs adds any value." The 2026-12-16 `a-locks-rolled-way-can-need-a-thing` run record is kept as it was; this line is the correction — [rpg-project#1821](https://github.com/KirkDiggler/rpg-project/issues/1821).
- An authored `needs:` is an unknown key on a way, refused like any other: `"needs" is not a key this build reads: they are ability, dc, key, tool` — [rpg-project#1821](https://github.com/KirkDiggler/rpg-project/issues/1821).
- The spelling `dnd5e:item:<tool>` in this module's comments, fixtures and testdata is now the tool's own id (`thieves-tools`, `magnifying-glass`, `crowbar`) — [rpg-project#1821](https://github.com/KirkDiggler/rpg-project/issues/1821).
- `castleContentHash` is re-pinned from `43d39313…55b6` to `1faea27f…dbac`: the walk writes every field by name (`Needs` is gone) and the castle's two thieves'-tools ways now write the id — [rpg-project#1821](https://github.com/KirkDiggler/rpg-project/issues/1821).

## Found

- Outside this module, `session/doors.go` and `rpg-api` `convert.go` still carry what #1812 found; the next slice, the session half, owns them — [rpg-project#1821](https://github.com/KirkDiggler/rpg-project/issues/1821).

## Mistaken

- none observed
