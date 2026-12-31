# Run — 2026-12-31 — Classes to level 3: `become` is deleted

Slice [rpg-project#2045](https://github.com/KirkDiggler/rpg-project/issues/2045) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`abf98de39`](https://github.com/KirkDiggler/rpg-toolkit/commit/abf98de39). Module `rulebooks/dnd5e` only.

## Shipped

- `status.Become`, its kinds row, its `homes` row and its row wording are deleted. `Sheet`'s doc names `Compelled`, which is what answers it now.
- A status written `{"kind": "become"}` is refused as an unknown kind (`TestBadData`, written failing-first).
- `TestTheKindsThatAnswerAQuestionAreUnchanged`'s pinned set loses `become`, and its doc says so.

## Found

- Nothing writes it in any repository: no rulebook status, no authored status, castle, world fixture or seed. The search is on [the issue](https://github.com/KirkDiggler/rpg-project/issues/2045#issuecomment-8245759003).
- `resolution/kinds_placed_test.go` names `status.Become{}`. Resolution pins an older rulebook, so this does not break it. The first resolution PR that bumps its pin past this tag drops the row.

— platform agent, on behalf of KirkDiggler
