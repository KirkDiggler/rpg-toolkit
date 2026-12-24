# Run — 2026-12-23 — One representation in the architecture docs

Base: `main` at `cb8c98ef`.

## Shipped

- `data-model.md` says one tagged type is stored directly, citing `BehaviorData`. `overview.md` lists the known hand-copied twins in `rulebooks/dnd5e/encounter` as violations — [#3124](https://github.com/KirkDiggler/rpg-toolkit/pull/3124), [#3119](https://github.com/KirkDiggler/rpg-toolkit/issues/3119).

## Decided

- The `ToData()` / `LoadFromData()` split for live types that hold unstorable state is named as an open question, not ruled on and not listed as a twin — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3124#discussion_r5040029755), [rpg-project#1932](https://github.com/KirkDiggler/rpg-project/issues/1932).
- `TriggerData` is not a twin: `Trigger` is an interface, so the stored form must name its kind — [#3124](https://github.com/KirkDiggler/rpg-toolkit/pull/3124).

## Found

- `AnswerData` has already drifted from `behavior.Answer`: it has no `Host` field — [#3119](https://github.com/KirkDiggler/rpg-toolkit/issues/3119).
- Twins outside `data.go` (`ActivityCueData`, `DwellData`, `SightAreaData`, `BehaviorWorkData`, `PostData`) and inside it (`NumberData`, `HitPointsData`, `HeardData`, `PositionData`) were missed by the first list — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3124#discussion_r5040029762).

## Mistaken

- The first correction called `UndealtTemperData` a second state, not a twin. `behavior.Temper` already carries the same four fields under the same tags, so it is a twin — [#3124](https://github.com/KirkDiggler/rpg-toolkit/pull/3124).
