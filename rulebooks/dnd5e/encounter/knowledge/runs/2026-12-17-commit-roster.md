# Run — 2026-12-17 — Detached roster view

Slice [#1858](https://github.com/KirkDiggler/rpg-project/issues/1858) of [#879](https://github.com/KirkDiggler/rpg-project/issues/879). Toolkit main [b24034da](https://github.com/KirkDiggler/rpg-toolkit/commit/b24034da).

## Shipped

- RosterView gives placed IDs and kinds plus the full sorted membership history without copying the log — [#1858](https://github.com/KirkDiggler/rpg-project/issues/1858).

## Decided

- Keep separate current and ever-member lists because a member leaving during a commit must still receive their own departure, but cannot share as a current player — [sharing](https://github.com/KirkDiggler/rpg-toolkit/blob/b24034da/rulebooks/dnd5e/session/sharing.go#L88-L105).

## Found

- WorldView omits an unplaced member from Members even when the member map still names it. The projection follows the same placement check — [snapshot](https://github.com/KirkDiggler/rpg-toolkit/blob/b24034da/rulebooks/dnd5e/encounter/data.go#L2607-L2623).

## Mistaken

- None observed — [assumptions](https://github.com/KirkDiggler/rpg-project/issues/1858#issuecomment-7821426847).
