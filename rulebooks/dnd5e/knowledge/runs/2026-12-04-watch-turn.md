# Run — 2026-12-04 — Table games watch, turn, and who beat the cheat (tableplay)

Slice [rpg-project#1524](https://github.com/KirkDiggler/rpg-project/issues/1524) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the tableplay PR. Base: `rpg-toolkit` `main` at [`70ad8fea`](https://github.com/KirkDiggler/rpg-toolkit/commit/70ad8fea).

## Shipped

- `Watch` and `Turn`, the `Checker` seam, `Game.Cheats`, `Settings.Cheats`, `Settings.Sharing`, `SittingData.Watch` and `Turned`, four step kinds (`watched`, `turned`, `compared`, `spotted`) and three sentinels — [https://github.com/KirkDiggler/rpg-project/issues/1524](https://github.com/KirkDiggler/rpg-project/issues/1524).

## Decided

- The check seam speaks tableplay's own types, so tableplay imports no resolution and needs no new pin; the session maps them — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1524).
- A cheat with no skill is rolled as sleight of hand inside tableplay as well as at compile, so a sitting that arrives with the field empty still rolls — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1524).
- Only a `spotted` step is ever shareable, and only when `sharing` is unwritten; the cup, `turned` and `watched` stay private — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1524).
- Every other seated member is scored at a compare, whether or not it is in the hand, as the issue words it — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1524).
- `Situation.Ref` is left for the host to fill — [gap](https://github.com/KirkDiggler/rpg-project/issues/1524#issuecomment-7394608581).
- A watch by a seat not in the open hand is `ErrNotSeated` — [gap](https://github.com/KirkDiggler/rpg-project/issues/1524#issuecomment-7394609150).

## Found

- A seat meeting the cheat total is not in `Beaten`; only a higher score is — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1524).

## Mistaken

- My first `no-cheat-check` mutant did not compile (an unused variable), so it proved nothing until I rewrote it; it now fails two tests — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1524).
