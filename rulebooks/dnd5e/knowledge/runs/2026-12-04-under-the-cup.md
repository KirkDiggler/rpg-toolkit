# Run — 2026-12-04 — Table games under the cup (tableplay)

Slice [rpg-project#1523](https://github.com/KirkDiggler/rpg-project/issues/1523) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the tableplay PR. Base: `rpg-toolkit` `main` at [`cd287c23`](https://github.com/KirkDiggler/rpg-toolkit/commit/cd287c23).

## Shipped

- A player's roll is two moves: `Roll` puts the faces under the cup (a `rolled` step told to the roller, a `cupped` step told to every other seated member) and `Show` brings them up after the game's beat, as one public `shown` step, marked `Slow` after twice the beat — [https://github.com/KirkDiggler/rpg-project/issues/1523](https://github.com/KirkDiggler/rpg-project/issues/1523).
- `Game.RollBeatSeconds`, `SittingData.Cup`, `ViewFor`, `HandSeatView.UnderCup`, `Step.Told`, `Step.RecordOnly`, `Step.Slow`, and the sentinels `ErrNoCup`, `ErrBeatNotPassed`, `ErrNotShown` — [https://github.com/KirkDiggler/rpg-project/issues/1523](https://github.com/KirkDiggler/rpg-project/issues/1523).

## Decided

- Time comes from the host: `RollInput.At` and `ShowInput.At` are read from the caller and stored as `Cup.RolledAt`; no client value is read here — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1523).
- A Show at exactly the beat is accepted, and one at exactly twice the beat is not slow; slow means strictly after — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1523).
- The cup is also cleared whenever a verb leaves no hand open, because a hand can close with the cup still down (the other seat leaves) — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1523).
- `Told` for `cupped` lists every other seated member, guards included, as the issue says — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1523).

## Found

- With a beat of zero, the literal rule (slow when after twice the beat) marks any Show later than the roll as slow; the issue does not say a zero beat has no slow mark, so the code follows the literal rule — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1523).
- `RecordOnly` is added to `Step` as the issue lists it, and no tableplay step sets it — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1523).
- The existing tests pinning the one-move roll moved to the two-move roll through one `showIt` helper; only `TestLadysFavorHand`'s step list changed in content (a `cupped` step follows `rolled`) — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1523).

## Mistaken

- My first cup-closes-the-hand test used the guards' table, where the hand cannot close because guards stay in it; it now builds a hand of two players alone — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1523).
