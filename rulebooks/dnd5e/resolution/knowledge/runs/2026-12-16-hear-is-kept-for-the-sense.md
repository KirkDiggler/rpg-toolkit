# Run — 2026-12-16 — Resolution records the removals it receives

[rpg-project#1811](https://github.com/KirkDiggler/rpg-project/issues/1811), part of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at `dcc69da2d639a93f60514d1f4443f861aaf0aa93`.

## Shipped

- The interaction and boundary documentation now describe recording removals from a bus subscription. Giving tests distinguish a giving that counts from an ignored repeat, and the architecture proof rows cite the updated test names.

## Found

- `boundary.go` still uses `hearEndings` for the removal subscription; the identifier and its runtime error text are unchanged.
