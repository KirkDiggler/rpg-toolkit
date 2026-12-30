# Run — 2026-12-30 — One resource pool, the resolution adopts the engine pool

Slice [rpg-project#1992](https://github.com/KirkDiggler/rpg-project/issues/1992) of story [rpg-project#1947](https://github.com/KirkDiggler/rpg-project/issues/1947). Base: `rpg-toolkit` `main` at [`6f535276e`](https://github.com/KirkDiggler/rpg-toolkit/commit/6f535276e). PR [rpg-toolkit#3178](https://github.com/KirkDiggler/rpg-toolkit/pull/3178).

## Shipped

- The module pins `rulebooks/dnd5e` v0.335.1 (from v0.326.0) and `mechanics/effects` v0.10.1 (from v0.10.0); `mechanics/resources` leaves the indirect list — [commit 90bb49cad](https://github.com/KirkDiggler/rpg-toolkit/commit/90bb49cad).
- Tests stop writing the deleted `RecoverableResourceData.ResetType`: 19 literals in 9 files, no production file changed — [commit 90bb49cad](https://github.com/KirkDiggler/rpg-toolkit/commit/90bb49cad).

## Decided

- The bard fixture's CHA is 14, so the rulebook's row sizes her inspiration at the 2 the test saves; issue Path 3 allows a fixture the rulebook gives the pool to — [rpg-toolkit#3178](https://github.com/KirkDiggler/rpg-toolkit/pull/3178).
- The short rester's made-up short-rest pool is her level 1 row's Second Wind, numbers unchanged, by the same step — [rpg-toolkit#3178](https://github.com/KirkDiggler/rpg-toolkit/pull/3178).
- The made-up rest pools leave both long rest tests and their lengths follow (4→3, 3→2); the fighter's spent Second Wind reading full carries "a short-rest pool also fills on a long one", and nothing replaces it for the barbarian — [ruling](https://github.com/KirkDiggler/rpg-project/issues/1992#issuecomment-8235864296).
- The ring test asserts the wizard's saved pools (one hit die) are what the sheet holds after the use, in place of "no pools" — [ruling](https://github.com/KirkDiggler/rpg-project/issues/1992#issuecomment-8235864764).
- The short rest test's made-up long-rest pool is deleted; the spent hit dice staying spent carry the claim, and no rage is to hand on a fighter — [ruling](https://github.com/KirkDiggler/rpg-project/issues/1992#issuecomment-8235865178).

## Found

- Two long rest tests assert a refill of a made-up pool that only an unexported rulebook helper can give lines; every port changes a number — [gap 1](https://github.com/KirkDiggler/rpg-project/issues/1992#issuecomment-8235864296).
- Since `rulebooks/dnd5e` v0.333.0 (rpg-toolkit#3154) a load adds hit dice to every class, so no sheet loads with no pools; bisected v0.332.2 passing, v0.333.0 failing — [gap 2](https://github.com/KirkDiggler/rpg-project/issues/1992#issuecomment-8235864764).
- The bard fixture's clamp also comes from v0.333.0: a saved inspiration is sized from Charisma on load — [rpg-toolkit#3178](https://github.com/KirkDiggler/rpg-toolkit/pull/3178).
- A saved key no row gives fills on no rest, so "a long-rest pool did not refill" on such a key holds without proving it — [gap 3](https://github.com/KirkDiggler/rpg-project/issues/1992#issuecomment-8235865178).

## Mistaken

- none observed — [rpg-toolkit#3178](https://github.com/KirkDiggler/rpg-toolkit/pull/3178).
