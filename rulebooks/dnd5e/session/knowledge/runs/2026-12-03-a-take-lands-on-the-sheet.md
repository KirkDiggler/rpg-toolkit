# Run — 2026-12-03 — a row's take lands on the sheet

Slice [rpg-project#1481](https://github.com/KirkDiggler/rpg-project/issues/1481) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`0acc2c50`](https://github.com/KirkDiggler/rpg-toolkit/commit/0acc2c50).

## Shipped

- The session pins encounter `v0.298.0` (was `v0.297.0`); tidy moved only that line of `go.mod` and its two lines of `go.sum` — [rpg-project#1481](https://github.com/KirkDiggler/rpg-project/issues/1481).
- `landGiven` takes what a row handed over first, on the same pending sheets as what it gives, and saves each sheet once; the member alone reads "You hand over: ..." before "You receive: ..." (`given.go`, `takeOff`) — [Rests on, F2](https://github.com/KirkDiggler/rpg-project/issues/1481#issuecomment-7364691447).
- An item is found through the one read a line's `has` and a lock's key use (`readMemberSheet`, `holdsAuthored`, and `copyOf` for the row) and removed with `character.RemoveItem`; a sum is subtracted from the wallet's copper — [Rests on, F6](https://github.com/KirkDiggler/rpg-project/issues/1481#issuecomment-7364691447).
- `BeatHandedOver` is record-only (`act_family.go`), beside `BeatGiven` — [Rests on, F4](https://github.com/KirkDiggler/rpg-project/issues/1481#issuecomment-7364691447).
- Thirteen tests on `testdata/a-take-lands-on-the-sheet-site.yaml` — [rpg-project#1481](https://github.com/KirkDiggler/rpg-project/issues/1481).

## Decided

- `landGiven` gained the handed-over argument rather than a second function, so the take and the give share one pending map — [Rests on, F2](https://github.com/KirkDiggler/rpg-project/issues/1481#issuecomment-7364691447).
- `copyName` and the take both read `copyOf`, the one place a row's stamp is matched — [Rests on, F6](https://github.com/KirkDiggler/rpg-project/issues/1481#issuecomment-7364691447).

## Found

- A take cannot fail through any door the engine offers: the line requires what its row takes, the keys are computed in the same verb, and nothing between them changes the sheet; no test can reach "a take that cannot land" — [Rests on, F3](https://github.com/KirkDiggler/rpg-project/issues/1481#issuecomment-7364691447).
- The first face a scripted die hands out is spent by the one row of a plain giving line, so a test that scripts a d20 for a later checked line scripts a face before it — [rpg-project#1481](https://github.com/KirkDiggler/rpg-project/issues/1481).

## Mistaken

- A first edit of `member_has.go` cut the file after `copyName`, dropping `isPlayerMember` and `scopeHasKeys`; the build failed at once and the tail was restored from `HEAD` — [rpg-project#1481](https://github.com/KirkDiggler/rpg-project/issues/1481).
