# Run — 2027-01-01 — Personal Story: keyed-door view

Slice [rpg-toolkit#3298](https://github.com/KirkDiggler/rpg-toolkit/issues/3298) of [rpg-project#1924](https://github.com/KirkDiggler/rpg-project/issues/1924). Base: toolkit `main` at [`29e8b9e44`](https://github.com/KirkDiggler/rpg-toolkit/commit/29e8b9e44ebdff85c2ddc37a68ff7021b8dd9e22).

## Shipped

- Encounter retains each opening observer's seen-now set and held target-door state, including an ordered receipt from that door's existing reveal look and a separate synchronous paid-wake cut — [rpg-toolkit#3299](https://github.com/KirkDiggler/rpg-toolkit/pull/3299).
- Tests compare both cuts to encounter reads, change the scene before save/reload, verify seat and door masking, exercise skipped floor sweeps, and pin the ordinary Record window — [rpg-toolkit#3299](https://github.com/KirkDiggler/rpg-toolkit/pull/3299).

## Decided

- Retain the actual gameplay sweep and held testimony because a fresh read of the door would substitute current truth for what the seat held, and `cells_revealed` describes learned layout, not previously known cells returning to sight. Keep the attributed alpha2 action and player Story routing separate so a member who sees the door does not learn an unseen actor, key, or approaches — [slice scope](https://github.com/KirkDiggler/rpg-toolkit/issues/3298).
- Keep the first, still-masked cut and append a separate receipt after the existing same-door reveal, rather than overwriting the first cut with what the seat learns next. The order preserves the actual authorization boundary and the next look's own testimony without charging another sweep or correlating unrelated reveals — [review closure scope](https://github.com/KirkDiggler/rpg-toolkit/issues/3298#issuecomment-8269262632).

## Found

- The key changes opacity before payment; an unchanged paid wake can run notice without selecting an observer, and an unchanged floor sweep can skip even when its seat actually looks — [rpg-toolkit#3299](https://github.com/KirkDiggler/rpg-toolkit/pull/3299).
- A paused wake's continuation holds no opening-entry provenance; the encounter slice does not add persisted continuation state or infer it from the act — [gap report](https://github.com/KirkDiggler/rpg-toolkit/issues/3298#issuecomment-8268792374).
- The root Make target stops on Core coverage extraction (`bc` parse errors at 78.0%); the owning module's race suite and actual staged pre-commit hook pass — [known gate defect](https://github.com/KirkDiggler/rpg-toolkit/issues/769).
- The optional transcript wrapper passes build, tests and vet but flags `cast_landing_test.go` as unformatted with Go 1.27.3 on the unchanged base; changed Go files are formatted — [base file](https://github.com/KirkDiggler/rpg-toolkit/blob/29e8b9e44ebdff85c2ddc37a68ff7021b8dd9e22/rulebooks/dnd5e/encounter/cast_landing_test.go#L126).

## Mistaken

- The initial zero-time fixture tried to seed a party member's prop from site content; encounter correctly refused it. A real `Hold` does not spend a world round and is the fixture's key acquisition — [rpg-toolkit#3299](https://github.com/KirkDiggler/rpg-toolkit/pull/3299).
- The first review head saved only the pre-concealment opening cut; the privacy fixture used a witness that found nobody. The regression now supplies a perceiver and an unrelated reveal, checks real boundaries and final receipt order after reload, and fails when the target re-look is not retained — [Important review finding](https://github.com/KirkDiggler/rpg-toolkit/pull/3299#discussion_r5113806799).
