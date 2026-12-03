# Run — 2026-12-03 — a thing is given, carried, checked for S3 a lock opens to a key: the site grammar and the encounter

Slice [rpg-project#1476](https://github.com/KirkDiggler/rpg-project/issues/1476) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`78c57f8f`](https://github.com/KirkDiggler/rpg-toolkit/commit/78c57f8f).

One line per entry.

## Shipped

- A lock's list of ways through takes a key way, `- { key: brass-key }`, compiled and saved on the lock (`CheckApproach.Key`, `CheckApproachData.Key`); `Lock.Keys()` and `Lock.Checks()` let a host read them apart — [rpg-project#1476](https://github.com/KirkDiggler/rpg-project/issues/1476).
- Told that a member opened a door by a listed key (`Unlock` with the key way and `Beaten: true`), the encounter opens it quietly with no roll; the read-back says the key in plain words — [rpg-project#1476](https://github.com/KirkDiggler/rpg-project/issues/1476).

## Decided

- A key way with `Beaten: false`, a `Total` or a `Calculation` is refused: a key opens or it is not used, and nothing was rolled — [rpg-project#1476](https://github.com/KirkDiggler/rpg-project/issues/1476).
- A key way is refused on a line's check, a concealment's checks and a door's `concealed`, at the grammar and at the engine's own validators — [rpg-project#1476](https://github.com/KirkDiggler/rpg-project/issues/1476).
- The roll window does not know the applied way when it is recorded, so nothing is refused there; a key way landed in a window is a verdict like any other — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1476#issuecomment-7363446061).

## Found

- A mistyped approach key's sentence lists the keys an approach takes, so the new word moved `TestATypoInsideTheNewKeysIsNamedAtItsV4Path` — [failing-test comment](https://github.com/KirkDiggler/rpg-project/issues/1476#issuecomment-7363617650).

## Mistaken

- none observed — [rpg-project#1476](https://github.com/KirkDiggler/rpg-project/issues/1476).
