# Run — 2026-12-03 — a held thing handed over says who it came from

Slice [rpg-project#1499](https://github.com/KirkDiggler/rpg-project/issues/1499) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`f69210d6`](https://github.com/KirkDiggler/rpg-toolkit/commit/f69210d6).

## Shipped

- The session pins encounter `v0.302.0` (was `v0.301.0`); tidy moved only that line of `go.mod` and its two lines of `go.sum` — [pin facts](https://github.com/KirkDiggler/rpg-project/issues/1499#issuecomment-7371063011).
- `HoldAct` gains `From Party` (`json:"From,omitzero"`), set from the `held` beat's `from`, so a host can tell a hand-over from a pick-up — [facts](https://github.com/KirkDiggler/rpg-project/issues/1499#issuecomment-7370541007).
- Seven tests on `testdata/a-held-thing-is-handed-over-site.yaml` — [rpg-project#1499](https://github.com/KirkDiggler/rpg-project/issues/1499).

## Decided

- The tag is `omitzero`, not `omitempty`: a `Party` is a struct and `omitempty` never omits a struct, so a pick-up would carry a zero `From` — [facts](https://github.com/KirkDiggler/rpg-project/issues/1499#issuecomment-7370541007).
- A member whose waiting verdict cannot land is told nothing in words: no act, their question is gone and the window is closed as withdrawn; words would be a new rule for the page — [facts](https://github.com/KirkDiggler/rpg-project/issues/1499#issuecomment-7370541007).

## Found

- At the new pin every test except the two that read `From` passed before the production change: the hand-over, the purse, the purchase and the waiting verdict are the encounter's, so those tests pin what the pin brings — [rpg-project#1499](https://github.com/KirkDiggler/rpg-project/issues/1499).
- The first starting point carried a table-games beat the module had not classified; the table-games merge closed it before this slice built — [gap](https://github.com/KirkDiggler/rpg-project/issues/1499#issuecomment-7370541403).

## Mistaken

- none observed
