# Run — 2027-01-01 — Personal Story: keyed-door view

Slice [rpg-toolkit#3298](https://github.com/KirkDiggler/rpg-toolkit/issues/3298) of [rpg-project#1924](https://github.com/KirkDiggler/rpg-project/issues/1924). Base: toolkit `main` at [`29e8b9e44`](https://github.com/KirkDiggler/rpg-toolkit/commit/29e8b9e44ebdff85c2ddc37a68ff7021b8dd9e22).

## Shipped

- Encounter retains each opening observer's seen-now set and held target-door state, with a separate synchronous paid-wake cut, as developer-Record receipts — [rpg-toolkit#3299](https://github.com/KirkDiggler/rpg-toolkit/pull/3299).
- Tests compare both cuts to encounter reads, change the scene before save/reload, verify seat and door masking, exercise skipped floor sweeps, and pin the ordinary Record window — [rpg-toolkit#3299](https://github.com/KirkDiggler/rpg-toolkit/pull/3299).

## Decided

- Reuse the gameplay sweep and held testimony; retain neither fixed atlas data nor the actor/key/approaches, and leave the existing alpha2 action and player Story routing alone — [slice scope](https://github.com/KirkDiggler/rpg-toolkit/issues/3298).

## Found

- The key changes opacity before payment; an unchanged paid wake can run notice without selecting an observer, and an unchanged floor sweep can skip even when its seat actually looks — [rpg-toolkit#3299](https://github.com/KirkDiggler/rpg-toolkit/pull/3299).
- A paused wake's continuation holds no opening-entry provenance; the encounter slice does not add persisted continuation state or infer it from the act — [gap report](https://github.com/KirkDiggler/rpg-toolkit/issues/3298#issuecomment-8268792374).
- The root Make target stops on Core coverage extraction (`bc` parse errors at 78.0%); the owning module's race suite and actual staged pre-commit hook pass — [known gate defect](https://github.com/KirkDiggler/rpg-toolkit/issues/769).
- The optional transcript wrapper passes build, tests and vet but flags `cast_landing_test.go` as unformatted with Go 1.27.3 on the unchanged base; changed Go files are formatted — [base file](https://github.com/KirkDiggler/rpg-toolkit/blob/29e8b9e44ebdff85c2ddc37a68ff7021b8dd9e22/rulebooks/dnd5e/encounter/cast_landing_test.go#L126).

## Mistaken

- The initial zero-time fixture tried to seed a party member's prop from site content; encounter correctly refused it. A real `Hold` does not spend a world round and is the fixture's key acquisition — [rpg-toolkit#3299](https://github.com/KirkDiggler/rpg-toolkit/pull/3299).
