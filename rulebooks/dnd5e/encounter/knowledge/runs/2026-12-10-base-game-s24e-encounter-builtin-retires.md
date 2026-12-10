# Run — 2026-12-10 — S24e (encounter) `builtin:` and `gives:` retire

Slice [rpg-project#1682](https://github.com/KirkDiggler/rpg-project/issues/1682), ruling 39 on [rpg-project#851](https://github.com/KirkDiggler/rpg-project/issues/851#issuecomment-7575195911). Base: `rpg-toolkit` `main` at `94dd239f`. Module `rulebooks/dnd5e/encounter`.

## Shipped

- `builtin:` and `gives:` of a game are refused at their path, by name, saying to write the game (and, for `gives`, the `on:` effect that gives a status); `CompiledGame` loses `Builtin` and `Gives`, `CompiledGives` and the built-in word list go — [rpg-project#1682](https://github.com/KirkDiggler/rpg-project/issues/1682).
- A score named `<move>-made` for a move that turns a face is refused by name: the table counts it ([rpg-project#1681](https://github.com/KirkDiggler/rpg-project/issues/1681)).
- `RetiredNumbers`, the optional hook of a sender: a row that asks a number the sender used to hand is told what to write, before the generic "does not hand" refusal.

## Decided

- The reserved names are refused for any game with a face-turning move (the compiler knows the move); the other three (`rolls`, `watch-next`, `watch-marked`) were refused since S24c.

## Found

- `builtin_game_test.go` is deleted: its compile cases are the built-in's, which is gone; what proved the same is `written_game_test.go` (the contest and Lady's Favor written compile whole), `written_game_retired_builtin_test.go` (the refusals by name and the status carried whole) and `written_game_refusals_test.go` (every name that does not agree, the status included).

## Mistaken

- none observed.
