# Run — 2026-12-10 — Two counts and an ending say themselves in plain words

Slice: step 7 of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670), slice issue [rpg-project#1689](https://github.com/KirkDiggler/rpg-project/issues/1689). Low level only: the reason carried on the ended event and `Display.Detail`'s sentences are unchanged.

## Shipped

- `effects.SayEndReason` beside `SayPart`: an ending's reason in plain words (`Words`), and whether a part declares it (`Declared`). A reason no part declares is an author's own, said as written with spaces for underscores.
- The read-back (`conditions.DescribeCondition`) no longer puts a part key before a count when a status has two: each "left" stands as its part says it.
- The story bench prints an ending through `SayEndReason`. Story files changed only in ending lines and two-count lines.
- A walk test: every reason a part's recipe can end with, and every reason the rules give outside a recipe, has words of its own.

## Decided

- `end_on`'s reason is a parameter: the author's own, said as written, so the walk test skips that kind.
- `recast` (a replaced giving) and `damage` (a failed concentration save) are given outside a recipe; they are listed in the walk test by hand (`reasonsBeyondRecipes`).
- An id is said as it is written; the page may say the other status's name in the wiring pass.

## Found

- The part key before a count was in `sayParts` only; `Display.Detail` has its own key-prefixed sentence for several counts, unchanged here.

## Mistaken

- None.
