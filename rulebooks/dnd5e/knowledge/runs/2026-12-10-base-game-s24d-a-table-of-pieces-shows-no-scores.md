# Run — 2026-12-10 — S24d fix: a table of pieces shows no scores

Found by the session's own test of ruling 18 ("a guard who turns looks like one who does not") while moving its site to the written Lady's Favor, slice [rpg-project#1681](https://github.com/KirkDiggler/rpg-project/issues/1681). Base: `rpg-toolkit` `main` at `4cf9201a`. Module `rulebooks/dnd5e` (`tableplay`).

## Shipped

- A written game of pieces (`Game.Cup`) lists no scores in its views or its hand results, as the dice settings listed none; a game played by its own steps (the contest) keeps listing the ones it writes — [rpg-project#1681](https://github.com/KirkDiggler/rpg-project/issues/1681).

## Found

- S24d (rpg-toolkit#2947) let a written game of pieces carry its scores in every view and hand result, because a game that is authored did. The table's own bookkeeping (`<move>-made`, `<move>-uses`, the watch's total, `rolls`) was then visible to every viewer: the others could tell a guard had turned a die. The differential of #2947 stripped `scores` from both sides and so did not see it; the session's `TestAGuardWhoTurnsLooksLikeOneWhoDoesNot` did.
- The differential no longer strips scores: only the view's saved `game` differs.

## Mistaken

- Calling the scores a "meant difference" in #2947. They were a leak.
