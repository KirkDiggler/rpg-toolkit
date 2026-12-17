# Run — 2026-12-17 — Loot is the one call: look before you loot

Slice [rpg-project#1850](https://github.com/KirkDiggler/rpg-project/issues/1850) of story [rpg-project#1824](https://github.com/KirkDiggler/rpg-project/issues/1824). Base: `rpg-toolkit` `main` at [`1bea9787e`](https://github.com/KirkDiggler/rpg-toolkit/commit/1bea9787e7ace688141b015103de73d73c4e1c6d).

## Shipped

- `Encounter.LootPreview` reads the target's eligible grants and held prop labels without taking or telling; the module README describes the contract — [encounter PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Flook-before-you-loot).
- Focused tests cover the shared refusals, both target paths, `Leave`, repeatability, persistence, the off-turn exception and private intel — [encounter PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Flook-before-you-loot).

## Decided

- Share the gate and selection with `Loot`; only the act checks the turn and moves holdings, and only the act processes intel — [slice outcome and path](https://github.com/KirkDiggler/rpg-project/issues/1850).

## Found

- The five base facts hold, including the `v0.343.1` encounter tag — [Rests on](https://github.com/KirkDiggler/rpg-project/issues/1850#issuecomment-7799219373).
- All seven preview test groups fail against the missing-read stub; the restored implementation passes them and the existing loot controls. The four mutants fail `TestPreviewDoesNotWriteOrSpend`, `TestCreaturePreviewsNoEquipment`, `TestProbeRefusalPrecedesCannotAct`, and `TestPreviewIsAvailableOffTurnButLootIsNot`, respectively — [encounter PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Flook-before-you-loot).
- The workspace doc-genre scan reports 44 advisory findings in unchanged `rpg-project` files; it does not scan this module's README — [encounter PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Flook-before-you-loot).

## Mistaken

- The pre-commit linter caught a test helper returning an error it already asserted; the helper now asserts both sentinels where required and returns only the refusal text — [encounter PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Flook-before-you-loot).
