# Run — 2026-12-10 — A site names the built-in contest (encounter, part 2 of 3)

Slice: S22b of [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605), slice issue [rpg-project#1658](https://github.com/KirkDiggler/rpg-project/issues/1658). Base: `rpg-toolkit` `main` at [`1885a49e`](https://github.com/KirkDiggler/rpg-toolkit/commit/1885a49e). Part 1 shipped `tableplay.BuiltinGame`; part 3 is the session launch.

## Shipped

- `GameSpec.Builtin` (`builtin:`) and `GameSpec.Gives` (`gives:`) on a site's `games:` entry; `CompiledGame.Builtin` and `CompiledGame.Gives` (`*CompiledGives{ID, Status}`), both omitted when empty — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1658).
- `encounter.SetupInput.GameStatuses` and `EncounterData.GameStatuses` (`game_statuses`, on the head piece), omitted when empty: the statuses only a game gives, as the same `StatusGrant` a row carries, without a receiver or a time. THIS TOUCHES THE ENCOUNTER'S SAVED SHAPE, because a status that no row or state gives has nowhere else to be found: the session finds a status to give by walking the run's saved data, and the site is saved apart by hash.

## Decided

- EVERY AUTHOR-FACING WORD HERE IS A PLACEHOLDER OF OURS, not the author's spelling ([spelling.md](https://github.com/KirkDiggler/rpg-project/blob/main/ideas/base-game/spelling.md) is open), removed when an author can write a game:
  - the keys `builtin:` and `gives:`;
  - the word `drinking-contest`;
  - the built-in's score names `kitty`, `dc` and `drinks` and its move name `drink`, which a screen draws as given;
  - its name "The drinking contest (placeholder)", the bar's start (12) and the refusal sentences below.
- Refusals, at `games.<id>.<key>`: an unknown word (`"x" is not a built-in game: the built-in games are drinking-contest`), a dice key beside `builtin` (`` `dice` is a dice game's key, and this game is `builtin: drinking-contest`: a built-in game brings its own rules``), a `gives` naming a status the site does not declare, and a `gives` without `builtin`.
- `gives` counts as the status's use: the site declares the status and no dialogue line need give it. The status keeps the id rule of every site status (it may not take a rulebook condition's id).
- The words of the built-in games are listed in `dungeonspec` (`builtinGames`) because the encounter module imports no rulebook; the session pins that the toolkit knows each.

## Found

- The unknown-key sentence lists a struct's tags, so adding the two keys changed one existing assertion, `TestTableGames_AnUnknownKeyInsideIsNamed`: its expected list now includes `builtin` and `gives`. No other existing assertion moved.
- No content-hash pin moved: the compiled tables are reached only by a site that declares tables, and none of the pinned sites does with a built-in game.
