# Run — 2026-12-05 — Table games a row can name a way of playing

Slice: the `mind/behavior` prerequisite of [rpg-project#1560](https://github.com/KirkDiggler/rpg-project/issues/1560), story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`806d479e`](https://github.com/KirkDiggler/rpg-toolkit/commit/806d479e). Mirrors [rpg-toolkit#2602](https://github.com/KirkDiggler/rpg-toolkit/pull/2602).

## Shipped

- `Answer.Play`, in `words()` and in `checkCompositionRows`, with `play_test.go` — [https://github.com/KirkDiggler/rpg-project/issues/1560](https://github.com/KirkDiggler/rpg-project/issues/1560).

## Decided

- The word is carried and never read, never gated by a fact, and a temperament loads it at 100, because a way of playing a game is neither moving nor striking nor standing still — [slice gap comment](https://github.com/KirkDiggler/rpg-project/issues/1560#issuecomment-7423674177).
- Where a way may be used (only under the `table` key) is the dialect's, not this module's — [slice gap comment](https://github.com/KirkDiggler/rpg-project/issues/1560#issuecomment-7423674177).

## Found

- No existing test pins a row's words list or whole JSON in a way the new field moves; none was edited, and the table digest tests hold — [slice gap comment](https://github.com/KirkDiggler/rpg-project/issues/1560#issuecomment-7423674177).

## Mistaken

- My first pick test used faces 1 to 4, but the die is over the loaded weights (300 and 100), so face 4 landed on the first row; the faces are now 300 and 301 — [slice gap comment](https://github.com/KirkDiggler/rpg-project/issues/1560#issuecomment-7423674177).
