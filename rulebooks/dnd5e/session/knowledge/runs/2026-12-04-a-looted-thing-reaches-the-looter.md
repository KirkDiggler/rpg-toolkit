# Run — 2026-12-04 — a held thing taken by loot reaches everyone who saw it

Slice [rpg-project#1518](https://github.com/KirkDiggler/rpg-project/issues/1518) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`b6d87c26`](https://github.com/KirkDiggler/rpg-toolkit/commit/b6d87c26).

## Shipped

- The session pins encounter `v0.304.0` (was `v0.303.0`); tidy moved only that line of `go.mod` and its two lines of `go.sum` — [facts](https://github.com/KirkDiggler/rpg-project/issues/1518#issuecomment-7389112727).
- Three tests on the lieutenants' cloak scene with a holdable key in the guard's hands: the looter and a witness each receive a hold act (the looter, the key, from the guard), the looter's holdings list the key, and a loot of a body holding nothing gives no hold act — [rpg-project#1518](https://github.com/KirkDiggler/rpg-project/issues/1518).

## Decided

- No production change: the module already folds a `held` beat's `from` into `HoldAct.From`; the pin brings the beat — [facts](https://github.com/KirkDiggler/rpg-project/issues/1518#issuecomment-7389112727).

## Found

- Only the witness test fails at the old pin (a witness is told nothing of a looted key); the looter's holdings and the empty-body test pass at both pins and pin what stays — [rpg-project#1518](https://github.com/KirkDiggler/rpg-project/issues/1518).
- The loot scene of the earlier slices fells and loots in about thirty milliseconds, so a wire test can fell and loot a creature cheaply by the same door — [rpg-project#1518](https://github.com/KirkDiggler/rpg-project/issues/1518).

## Mistaken

- The first version of the witness test iterated a map, so the member named in a failure depended on map order; it now iterates a list — [rpg-project#1518](https://github.com/KirkDiggler/rpg-project/issues/1518).
