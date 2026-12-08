# Run — 2026-12-08 — base game S3 coin is a pool the payer's own sheet answers

Slice [rpg-project#1611](https://github.com/KirkDiggler/rpg-project/issues/1611) of story [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605). Base: `rpg-toolkit` `main` at [`8eee528a`](https://github.com/KirkDiggler/rpg-toolkit/commit/8eee528a).

## Shipped

- `combat.CoinPool` names coin as a keyed pool in copper, with no new `SpendProfile` field — [rpg-project#1611](https://github.com/KirkDiggler/rpg-project/issues/1611).
- A character answers `CoinPool` from its wallet and spends it with the sheet marked dirty, checked before the item-pool and own-resource lookups — [rpg-project#1611](https://github.com/KirkDiggler/rpg-project/issues/1611).
- `monster.Data.Wallet` is loaded and saved by the live monster, answers `CoinPool`, and marks the sheet on a spend — [rpg-project#1611](https://github.com/KirkDiggler/rpg-project/issues/1611).
- `monster.poolLeftIn` is the one answer over kit, left and wallet; the live creature and the stored sheet's `sheetLedger` (`AbilitiesOf`) both call it, so they agree on coin — [rpg-project#1611](https://github.com/KirkDiggler/rpg-project/issues/1611).

## Decided

- The `Wallet` tag is `omitzero`, not the issue's `omitempty`, because `omitempty` does not omit a struct and the issue's own test requires a zero wallet to be omitted — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1611#issuecomment-7504938543).
- A character's coin spend that its wallet cannot cover leaves the wallet untouched instead of going negative, as the gate's check already guarantees it never happens — [rpg-project#1611](https://github.com/KirkDiggler/rpg-project/issues/1611).

## Found

- `monster.Data` is constructed, copied and compared in tests across `monster`, `monstertraits` and `resolution` (all in the `rulebooks/dnd5e` module) and nowhere in another module; `resolution.cloneMonsterData` copies by JSON, so it carries the wallet with no change — [rpg-project#1611](https://github.com/KirkDiggler/rpg-project/issues/1611).
- No golden file or hash pin moved: `goblinBeforeTheSlice` in `monster/ledger_test.go` is unchanged because a zero wallet is omitted, and the hash pin in `encounter/data_test.go` does not hold monster data — [rpg-project#1611](https://github.com/KirkDiggler/rpg-project/issues/1611).
- The issue's line numbers for F1 to F3 are one or two lines off at base; every fact holds — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1611#issuecomment-7504829062).
- The character has no sheet-level ledger beside the live one: `git grep -n '^func (.*) PoolLeft(' -- '*.go'` lists only `Character`, `ActionEconomy`, `pooledLedger`, the monster's `sheetLedger` and an example `Budget`, so the character cannot split — [rpg-project#1611](https://github.com/KirkDiggler/rpg-project/issues/1611).
- Spending past the wallet changing nothing is pinned directly on both sheets; a mutant that subtracts unchecked fails `TestSpendingCoinPastTheWalletChangesNothing` on each — [rpg-project#1611](https://github.com/KirkDiggler/rpg-project/issues/1611).

## Mistaken

- A stray `cat > /dev/null` in one shell command hung it until the timeout; nothing was lost, the tests were rerun — [rpg-project#1611](https://github.com/KirkDiggler/rpg-project/issues/1611).
- The first build gave the live creature coin but not the stored sheet's read-only ledger, so `AbilitiesOf` could list payable as unpayable; nothing tested the two against each other until the review — [rpg-project#1611](https://github.com/KirkDiggler/rpg-project/issues/1611).
