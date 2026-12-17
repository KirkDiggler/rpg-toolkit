# Run — 2026-12-17 — Loot is the one call: creature weapons (encounter)

Slice [rpg-project#1845](https://github.com/KirkDiggler/rpg-project/issues/1845) of [rpg-project#1824](https://github.com/KirkDiggler/rpg-project/issues/1824). Base: `rpg-toolkit` `main` at [`5cd7cd624`](https://github.com/KirkDiggler/rpg-toolkit/commit/5cd7cd624).

## Shipped

- Renamed the authored weapon lists, compiled carriers, validation, and read-back vocabulary without modifying weapon selection, session assembly, or loot — [encounter change](https://github.com/KirkDiggler/rpg-toolkit/compare/main...feat/weapons-not-actions).
- Migrated authored fixtures and re-pinned the castle content hash, six compiled pictures, and two keepgen output hashes after byte comparisons — [slice gates](https://github.com/KirkDiggler/rpg-project/issues/1845#6-done-means).

## Decided

- `weapons`, `addWeapons`, and `removeWeapons` are weapon refs only; `drop` names what loot yields, not a loadout removal. The old spellings have no alias — [slice outcome](https://github.com/KirkDiggler/rpg-project/issues/1845#2-outcome-the-shapes).
- The lead clarified that older `place:` entries stay replacement-only and binding lists stay Not Yet Said in read-back; only the existing template statement changes — [legacy scope question](https://github.com/KirkDiggler/rpg-project/issues/1845#issuecomment-7793392226).

## Found

- Castle canonical bytes differ only in 78 field names; the six changed pictures differ only in JSON key spellings; each keepgen output differs only in its four template keys — [pin requirement](https://github.com/KirkDiggler/rpg-project/issues/1845#5-tests).
- The old YAML alias and misrouted removal mutants fail the targeted refusal and ordered carrier tests, respectively — [test contract](https://github.com/KirkDiggler/rpg-project/issues/1845#5-tests).

## Mistaken

- The scratch byte-comparison probe initially dereferenced `Load`'s struct value; fixing the probe before collecting the base artifacts recovered the expected pinned digest — [base hash test](https://github.com/KirkDiggler/rpg-toolkit/blob/5cd7cd624/rulebooks/dnd5e/encounter/dungeonspec/contenthash_test.go#L172).
