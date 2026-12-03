# Run — 2026-12-04 — a roll stays under the cup for a beat before it is shown

Slice [rpg-project#1523](https://github.com/KirkDiggler/rpg-project/issues/1523) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the session PR.

## Shipped

- `TableMoveShow` and `TableMoveInput.At` (the host's own clock); a roll or a show with no time is refused, never judged by an empty clock (`table_move.go`).
- `tableStepUnits` passes a step's `Told` and `RecordOnly` into the record door; the three new refusals (`ErrNoCup`, `ErrBeatNotPassed`, `ErrNotShown`) are told as `<sentinel words>: <sentence>`.
- The four table reads use `ViewFor` with the reader or the mover; the compiled game's beat is mapped into `tableplay.Game` at launch.
- The sharing rule is unchanged: a table step only a friend holds is never merged, which keeps `rolled` and `cupped` from the party; `TestACupIsNeverSharedWithAFriend` pins it.

## Found

- The standing constraint on time (rpg-project#851) is quoted where `At` is consumed: the beat is judged by this one server's clock, the shortcut to do properly before release.
- Built on pushed-commit pins of the tableplay and dungeonspec PRs; the session PR stays a draft until they are tags.
