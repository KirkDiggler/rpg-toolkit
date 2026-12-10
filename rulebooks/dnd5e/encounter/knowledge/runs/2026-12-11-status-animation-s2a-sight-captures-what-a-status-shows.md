# Run — 2026-12-11 — A status carries an animation S2a sight captures what a held status shows

Slice [rpg-project#1719](https://github.com/KirkDiggler/rpg-project/issues/1719) of story [rpg-project#1715](https://github.com/KirkDiggler/rpg-project/issues/1715). Base: `rpg-toolkit` `main` at [`7f8790ad3`](https://github.com/KirkDiggler/rpg-toolkit/commit/7f8790ad3). Module `rulebooks/dnd5e/encounter`.

## Shipped

- `StatusShown` and the optional `StatusShows` question a host's `Conditions` may answer; sight captures its answer once per pass into `SightTestimony.StatusActivityRef` and `StatusVisualRefs`, delivered, with wire keys `status_activity_ref` and `status_visual_refs` — [rpg-project#1719](https://github.com/KirkDiggler/rpg-project/issues/1719).

## Decided

- The question is asked by a type assertion on the installed `Conditions`, as `RetiredNumbers` is asked of a sender, so no host compiles differently — [rpg-project#1719](https://github.com/KirkDiggler/rpg-project/issues/1719).
- A member the host leaves out of its answer shows nothing (unlike `Conditions`, whose skipped member is refused), because "shows nothing" is the common answer and a sparse map says it — [rpg-project#1719](https://github.com/KirkDiggler/rpg-project/issues/1719).
- Duplicate visual ids are not refused: the host chose the list and the encounter checks shape only — [rpg-project#1719](https://github.com/KirkDiggler/rpg-project/issues/1719).

## Found

- A `Recheck` of one member re-looks every observer within sight of that member's cell, and each re-captures everything it sees, so naming carol re-captures what alice holds of bob when alice sees carol — [rpg-project#1719](https://github.com/KirkDiggler/rpg-project/issues/1719).
- No capability seam is asked optionally today; the module's optional-answer precedent is the type assertion on a sender (`behavior.go`) — [rpg-project#1719](https://github.com/KirkDiggler/rpg-project/issues/1719).

## Mistaken

- none observed.
