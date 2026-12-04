# Run — 2026-12-06 — a game defines ways of playing, keep only (tableplay)

Slice [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562) part 1, the tableplay half, of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at `ca5041c5`.

## Shipped

- `Game.Ways map[Way]WayDef`, omitted when empty, and `WayDef{Keep, KeepFaces}`; `Game.picksFor` resolves an authored way, `Game.knowsWay` replaces the decider's built-in-only check; `checkWays` refuses a bad definition at `NewSitting` with `ErrBadSettings` and a reason — [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562).

## Decided

- Two fields, exactly one set (`Keep` names a built-in rule, `KeepFaces` lists the author's faces): a rule named by word and a rule made of faces are different kinds of thing, and one field would have to parse a word out of a list. Faces are faces of the die, never scores — [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562).
- A roll with fewer matching dice than the game requires KEEPS NOTHING NEVER HAPPENS: a player cannot keep nothing (`tablegame.Keep` refuses fewer than min(KeepAtLeast, dice showing)), so a guard cannot either. The guard tops up exactly as every built-in does, the best-scoring dice not yet kept, ties to the lower index; no new rule was invented, the forced one is the existing top-up — lead accepted.
- An authored way may not reuse a built-in's name, and a `keep` rule must be a built-in; an authored way cannot name another authored way — [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562).
- `waysPicks` stays as it was; the game's own resolution wraps it, so its tests stand.

## Found

- On Lady's Favor's scores face 3 is also the best score, so a test that proves faces are matched by face and not by score needs a high game.
- No golden hand or digest moved; a sitting with ways loads and saves again byte for byte.

## Mistaken

- A shell `echo` with `->` wrote a stray file named `best-two` into the package for one run; removed before the commit.
