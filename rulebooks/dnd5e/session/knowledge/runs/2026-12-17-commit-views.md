# Run — 2026-12-17 — Commit without world snapshots

Slice [#1858](https://github.com/KirkDiggler/rpg-project/issues/1858) of [#879](https://github.com/KirkDiggler/rpg-project/issues/879). Toolkit main [b24034da](https://github.com/KirkDiggler/rpg-toolkit/commit/b24034da).

## Shipped

- Settlement reads the placed roster only for fights ending or monsters falling. Delivery reads fresh current and ever members before persistence — [#1858](https://github.com/KirkDiggler/rpg-project/issues/1858).

## Decided

- Do not cache the settlement view across departures. Delivery must reflect membership after closing the run without trimming the verb's own beats — [commit ordering](https://github.com/KirkDiggler/rpg-toolkit/blob/b24034da/rulebooks/dnd5e/session/write.go#L1622-L1661).

## Found

- Three complete snapshots remained per eight-cell commit after removing the redundant standing-area reads — [paired profile](https://github.com/KirkDiggler/rpg-project/issues/927#issuecomment-7821162156).

## Mistaken

- None observed — [assumptions](https://github.com/KirkDiggler/rpg-project/issues/1858#issuecomment-7821426847).
