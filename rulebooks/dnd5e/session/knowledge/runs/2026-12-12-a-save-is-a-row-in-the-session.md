# Run — 2026-12-12 — a save is a row in the session

Slice [rpg-project#1751](https://github.com/KirkDiggler/rpg-project/issues/1751) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`6254ed71c0c3039e656246246aefc8b3cf16035b`](https://github.com/KirkDiggler/rpg-toolkit/commit/6254ed71c0c3039e656246246aefc8b3cf16035b).

## Shipped

- Pin encounter v0.334.0 and resolution v0.108.0 separately, then tell ready-to-tell saves, project standalone save rows and pin both sharing layers in played `Acts` reads — [slice PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Fa-save-is-a-row-in-the-session).

## Decided

- 2026-12-12 · Resolution hands the landing a ready-to-tell list for each interaction or boundary, excluding concentration rolls · options: export its converter or reconvert and traverse outcomes in session · because: the provider sees the roll once before it can be nested or flattened, and owns conversion · [lead ruling and provider tag](https://github.com/KirkDiggler/rpg-project/issues/1751#issuecomment-7639304630)
- 2026-12-12 · The one landing tells saves after recording the cause and before endings, only while the run is open · options: tell per verb, before the cause, or after endings · because: a reader gets the cause, save, and ending in order from one path, and a closed encounter refuses a telling · [slice order](https://github.com/KirkDiggler/rpg-project/issues/1751)
- 2026-12-12 · A save no open cast or activation absorbs is a `SaveResult` under the beat's act ID; a nested save stays only inside its parent row · options: a caster-less cast or a second row for a nested save · because: the roll keeps its account and names the saver without inventing a caster · [slice row contract](https://github.com/KirkDiggler/rpg-project/issues/1751)
- 2026-12-12 · The named walk keeps shared view and the test-only own variant pins direct witness delivery · options: change the named walk or alter production audience policy · because: both layers are intentional; the wall does not cut off testimony shared by party friends · [audience ruling](https://github.com/KirkDiggler/rpg-project/issues/1751#issuecomment-7639448670)

## Found

- Carol reads a witnessed save and ending through the shared-view `Acts` merge, but only hears the direct concentration broadcast in the own-view variant; encounter `sharing.go:51–52` supplies the default, session `acts_read.go:112–119` selects the party view, and `sharing.go:390–425` merges present friends' entries · [audience ruling with red evidence](https://github.com/KirkDiggler/rpg-project/issues/1751#issuecomment-7639448670).
- A driven strike's save is a distinct row, `FamilyAct` with `Verb: attack`, using the strike's correlation stamped at append (`encounter.go:679–690`); `fold.add` in `act.go:294–350` cannot absorb it into a strike · [slice fold proof](https://github.com/KirkDiggler/rpg-project/issues/1751#issuecomment-7638827861).
- Wrath of the Storm's save remains in `ActivateAct.Saves`; an existing activation-header loss on a resumed strike is separate: `activatedPiece` uses `restartActivation`, which returns a zero body on an `AttackAct` prior, and `act.go:333–336` replaces the new body with the continuation. This slice does not change that header · [baseline fold](https://github.com/KirkDiggler/rpg-toolkit/blob/6254ed71c0c3039e656246246aefc8b3cf16035b/rulebooks/dnd5e/session/act_family.go#L667-L689).

## Mistaken

- The initial audience expectation used per-member story isolation as a proxy for `Acts`; the first red run exposed Carol's shared endings, so the ruled tests now read both settings through `Acts` · [correction](https://github.com/KirkDiggler/rpg-project/issues/1751#issuecomment-7639448670).
