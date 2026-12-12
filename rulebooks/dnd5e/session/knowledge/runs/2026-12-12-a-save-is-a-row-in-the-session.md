# Run — 2026-12-12 — a save is a row in the session

Slice [rpg-project#1751](https://github.com/KirkDiggler/rpg-project/issues/1751) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`6254ed71c0c3039e656246246aefc8b3cf16035b`](https://github.com/KirkDiggler/rpg-toolkit/commit/6254ed71c0c3039e656246246aefc8b3cf16035b).

## Shipped

- Pin encounter v0.334.0 and resolution v0.108.0 separately, then tell ready-to-tell saves, fold saves by source without losing continuation headers, and pin both sharing layers in played `Acts` reads — [slice PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3022).

## Decided

- 2026-12-12 · Resolution hands the landing a ready-to-tell list for each interaction or boundary, excluding concentration rolls · options: export its converter or reconvert and traverse outcomes in session · because: the provider sees the roll once before it can be nested or flattened, and owns conversion · [lead ruling and provider tag](https://github.com/KirkDiggler/rpg-project/issues/1751#issuecomment-7639304630)
- 2026-12-12 · The one landing tells saves after recording the cause and before endings, only while the run is open · options: tell per verb, before the cause, or after endings · because: a reader gets the cause, save, and ending in order from one path, and a closed encounter refuses a telling · [slice order](https://github.com/KirkDiggler/rpg-project/issues/1751)
- 2026-12-12 · An open cast or activation absorbs a save only when its source is the cast's spell or the activation's ability: compare refs when both are present, otherwise compare exact non-empty names; any other save has its own `SaveResult` row under the beat's act ID · options: absorb any save with the same act ID or issue a second row for a nested save · because: the source that asked gets one account, not another source's roll · [review Rule 1](https://github.com/KirkDiggler/rpg-toolkit/pull/3022#issuecomment-7640128731), [third ruling](https://github.com/KirkDiggler/rpg-project/issues/1751#issuecomment-7640243803)
- 2026-12-12 · The named walk keeps shared view and the test-only own variant pins direct witness delivery · options: change the named walk or alter production audience policy · because: both layers are intentional; the wall does not cut off testimony shared by party friends · [audience ruling](https://github.com/KirkDiggler/rpg-project/issues/1751#issuecomment-7639448670)
- 2026-12-12 · A standalone save does not replace the act's remembered body, and a continuation that cannot use its prior retains its new body · options: remember every act row, continue only from the same kind, or blank an unrecognized header · because: the save is a completed roll, not the action being resumed, and a spell result can intentionally take its identity from the cast · [review Rule 2](https://github.com/KirkDiggler/rpg-toolkit/pull/3022#issuecomment-7640128731), [narrowed ruling](https://github.com/KirkDiggler/rpg-project/issues/1751#issuecomment-7640243803)

## Found

- Carol reads a witnessed save and ending through the shared-view `Acts` merge, but only hears the direct concentration broadcast in the own-view variant; encounter `sharing.go:51–52` supplies the default, session `acts_read.go:112–119` selects the party view, and `sharing.go:390–425` merges present friends' entries · [audience ruling with red evidence](https://github.com/KirkDiggler/rpg-project/issues/1751#issuecomment-7639448670).
- A driven strike's save is a distinct row, `FamilyAct` with `Verb: attack`, using the strike's correlation stamped at append (`encounter.go:679–690`); `fold.add` in `act.go:294–350` cannot absorb it into a strike · [slice fold proof](https://github.com/KirkDiggler/rpg-project/issues/1751#issuecomment-7638827861).
- Wrath of the Storm's save remains in `ActivateAct.Saves`; the review reproduced the old blank header when `restartActivation` received a strike, and declining that prior preserves the decoded header · [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3022#issuecomment-7640128731).
- A walk resumed after an opportunity attack and a save lost the origin of its resumed segment; this already happened for a concentration check before the new status saves were told · [review reproduction](https://github.com/KirkDiggler/rpg-toolkit/pull/3022#issuecomment-7640128731).

## Mistaken

- The initial audience expectation used per-member story isolation as a proxy for `Acts`; the first red run exposed Carol's shared endings, so the ruled tests now read both settings through `Acts` · [correction](https://github.com/KirkDiggler/rpg-project/issues/1751#issuecomment-7639448670).
- The review's first wording of Rule 2 would have broken `TestCastActivationCarriesItsSpell`'s cast-result pin; the builder's check of the existing tests caught it · [third ruling](https://github.com/KirkDiggler/rpg-project/issues/1751#issuecomment-7640243803).
