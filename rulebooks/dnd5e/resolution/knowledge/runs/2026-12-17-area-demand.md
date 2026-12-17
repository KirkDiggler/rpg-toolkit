# Run — 2026-12-17 — Standing area reads

Slice [#1858](https://github.com/KirkDiggler/rpg-project/issues/1858) of [#879](https://github.com/KirkDiggler/rpg-project/issues/879). Toolkit main [b24034da](https://github.com/KirkDiggler/rpg-toolkit/commit/b24034da).

## Shipped

- Read the standing set once when concentration ends and never otherwise; still report openings and settle reactions — [#1858](https://github.com/KirkDiggler/rpg-project/issues/1858).

## Decided

- Guard only the read, not the interaction: the outcome can open an area with no previous concentration — [areas.go](https://github.com/KirkDiggler/rpg-toolkit/blob/b24034da/rulebooks/dnd5e/resolution/areas.go#L22-L38).

## Found

- An eight-cell movement took eight complete world snapshots in resolution despite no concentration ending on any sampled step — [paired diagnosis](https://github.com/KirkDiggler/rpg-project/issues/927#issuecomment-7821162156).

## Mistaken

- None observed — [assumptions](https://github.com/KirkDiggler/rpg-project/issues/1858#issuecomment-7821426847).
