# Run — 2026-12-10 — S24c the compiler reads a written game, and refuses the old words by name

Slice [rpg-project#1680](https://github.com/KirkDiggler/rpg-project/issues/1680) of story [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605). Ruling 39 on [rpg-project#851](https://github.com/KirkDiggler/rpg-project/issues/851#issuecomment-7575195911), the go on [rpg-project#851](https://github.com/KirkDiggler/rpg-project/issues/851#issuecomment-7577287191). Base: `rpg-toolkit` `main` at `cca24574`.

## Shipped

- A `games:` entry is a game written in the author's keys (`pieces`, `places`, `eachPlayerStarts`, `scores`, `steps`, `moves`, `on`, `winner`, `tie`, `showBeatSeconds`) and compiles to `CompiledWrittenGame` under `CompiledGame.Written`, in the same keys; an effect's status carries the site's block — [rpg-project#1680](https://github.com/KirkDiggler/rpg-project/issues/1680).
- The compiler judges it: every closed list refuses a word outside it by name, saying what may be written; every name a game uses (place, move, score, status) must be one it declares; the table's own scores (`rolls`, `watch-next`, `watch-marked`) are refused by name.
- Each old word is refused by name with what to write instead: in a game `dice`, `sides`, `keepAtLeast`, `faceScores`, `wins`, `rollBeatSeconds`, `slots`, `cheats` (and a cheat's `kind` and `usesPerHand`); in a table `pay` and `cheats`. A table says `payout: pot` and plays its game as written. `builtin:` and `gives:` still read until S24e; a written key beside `builtin:` is refused by name.
- `CompiledGame` loses `dice`, `sides`, `keepAtLeast`, `faceScores`, `wins`, `slots`, `rollBeatSeconds` and `cheats`; `CompiledGameTable` loses `cheats` and its `pay` is `payout`.
- Production files changed: `dungeonspec/game_tables.go`, `written_game.go`, `written_game_check.go`, `written_game_retired.go`, `unknown_key.go`.

## Decided

- The written keys sit flat on `GameSpec` and in `CompiledWrittenGame`, one Go struct per shape of the spelling page, YAML and JSON keys the same; a closed list is a field per word, so a word outside it is the decoder's unknown-key refusal with the words that may be written.
- A retired word is a bare `yaml.Node` field, refused by presence; an unknown key's list no longer offers a retired word (it offered `ways`).
- The status block an effect gives is carried in the compiled effect (`give.block`), as `CompiledGives.Status` is for a built-in game, so the host finds the status with the effect.
- A game must write `steps` and `moves`, and `winner` and `tie` only when it settles; a `turn` must write `pick`; a `move` and `roll` and `reveal` must write `into`. Our calls, listed on the PR.

## Found

- No site in this repository other than the one that writes a game moves: every other testdata site's content hash is the same before and after (the castle's pin is unchanged).
- The session (`launch.go` `gameOf`, `gameStatusesOf`) reads the dice fields and `Gives` of `CompiledGame`; it pins this module at a tag, so it is unchanged until S24d re-pins and reads `Written`.
- `rpg-api` `content/reference-keep.yaml` and the session test sites there write the old words and are refused after a re-pin.

## Mistaken

- none observed.
