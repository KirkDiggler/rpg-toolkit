# Run — 2026-12-03 — A thing is given, carried S2b a sheet loaded past an unreadable row can never be saved

Issue [rpg-project#1453](https://github.com/KirkDiggler/rpg-project/issues/1453) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`418ea774`](https://github.com/KirkDiggler/rpg-toolkit/commit/418ea774).

## Shipped

- A lenient load passes over an inventory row that owns something this build cannot read, with a warning naming it, and the character that did so remembers and its `ToData` refuses, naming the rows; the strict load is unchanged — [rpg-project#1453](https://github.com/KirkDiggler/rpg-project/issues/1453).

## Decided

- Passing over is for reading and what was passed over can never be saved, because `resolution.Participation` loads every cast member leniently to read targets and never saves — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1453#issuecomment-7360511023).
- The mark lives on the loaded character only and no field is added to the saved shape, because a character is saved through one door, `ToData` — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1453#issuecomment-7360355248).
- A row that owns nothing is still dropped and sets no mark, because there is no thing to lose — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1453#issuecomment-7360355248).

## Found

- The lenient load has two callers: `resolution/participation.go:91` (reads, never saves) and `rpg-api` draft finalize (saves first, then loads and returns the character, which the handler serializes for display through `ToData`) — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1453#issuecomment-7360511023).
- A lenient load also dropped a rulebook row whose catalogue id it did not know, and a later copy of a repeated authored id, before this change — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1453#issuecomment-7360355248).

## Mistaken

- The first version of this pull request made the lenient load refuse; it missed the read-only projection that loads every member leniently, and the review caught it. The facts comment listed one caller where there are two — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull/2712).
