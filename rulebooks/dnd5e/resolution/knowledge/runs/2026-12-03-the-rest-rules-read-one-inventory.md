# Run — 2026-12-03 — one inventory the rest rules read

Slice [rpg-project#1454](https://github.com/KirkDiggler/rpg-project/issues/1454) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`36d54a73`](https://github.com/KirkDiggler/rpg-toolkit/commit/36d54a73).

## Shipped

- `rulebooks/dnd5e` pinned from `v0.257.0` to `v0.260.0`; `cloneCharacterData` copies `Inventory` with `cloneInventory`, which gives every authored row its own item — [rpg-project#1454](https://github.com/KirkDiggler/rpg-project/issues/1454).

## Decided

- The deep copy is `magicitems.Data.Clone()` behind a new pointer per authored row, because the item holds slices, maps and a worth pointer — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1454#issuecomment-7358884797).
- `long_rest_clone_test.go`'s charges fixture moves from `Items` to an authored `Inventory` row and its nil test is renamed to say inventory — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1454#issuecomment-7358884797).

## Found

- Tidy moved only the `rulebooks/dnd5e` line in `go.mod` and two lines in `go.sum` — [rpg-project#1454](https://github.com/KirkDiggler/rpg-project/issues/1454).
- Resting a copy with a shallow inventory copy did NOT change the original: loading a sheet already copies its authored rows, so the shared pointer is reachable only through the record copy, which the structural guard `TestCloneCharacterDataOwnsEveryMutableField` catches — [rpg-project#1454](https://github.com/KirkDiggler/rpg-project/issues/1454).

## Mistaken

- none observed — [rpg-project#1454](https://github.com/KirkDiggler/rpg-project/issues/1454).
