# Run — 2026-12-04 — a game defines its cheats, a table allows them

Slice [rpg-project#1524](https://github.com/KirkDiggler/rpg-project/issues/1524) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the `dungeonspec` PR.

## Shipped

- `games.<id>.cheats`: `CheatSpec{name, kind, skill}` compiled to `CompiledGame.Cheats` (`cheats`, each `name`, `kind`, `skill`), omitted when empty — [rpg-project#1524](https://github.com/KirkDiggler/rpg-project/issues/1524).
- `gameTables[].cheats`: names of the game's cheats the table allows, compiled to `CompiledGameTable.Cheats` (`cheats`), omitted when empty; none listed means none allowed — [rpg-project#1524](https://github.com/KirkDiggler/rpg-project/issues/1524).
- `gameTables[].sharing`: `own` or left out, compiled to `CompiledGameTable.Sharing` (`sharing`), omitted when empty — [rpg-project#1524](https://github.com/KirkDiggler/rpg-project/issues/1524).
- Refusals at their paths: a cheat with no name, a repeated name, a kind other than `turn`, a skill that is not one of the rulebook's; a table listing a cheat its game does not define; a sharing word other than `own` — [rpg-project#1524](https://github.com/KirkDiggler/rpg-project/issues/1524).

## Decided

- A cheat left without a skill compiles to `sleight-of-hand`, so the compiled skill is never empty and the session reads it without a default — [rpg-project#1524](https://github.com/KirkDiggler/rpg-project/issues/1524).
- The skill is judged against the eighteen rulebook skill ids written out in `game_tables.go`, as `abilityKeys` is: the encounter module cannot import the rulebook's skills package, and a shape pattern would not refuse an unknown skill — [rpg-project#1524](https://github.com/KirkDiggler/rpg-project/issues/1524).
- A cheat's kind is required and is only `turn`; an empty kind is refused, not defaulted — [rpg-project#1524](https://github.com/KirkDiggler/rpg-project/issues/1524).

## Found

- No hash pin moved: no committed site writes a game, a cheat or a sharing word, and every new key is omitted when empty; the castle's content hash and the committed compiled pictures pass unchanged — [rpg-project#1524](https://github.com/KirkDiggler/rpg-project/issues/1524).
- The unknown-key sentence for a game now lists `cheats`; the one test that pins its text moved — [rpg-project#1524](https://github.com/KirkDiggler/rpg-project/issues/1524).
- The cheat names, the `turn` kind and the `own` word in the tests are the lead's placeholders on test fixtures only; no authored site names a cheat — [rpg-project#1524](https://github.com/KirkDiggler/rpg-project/issues/1524).

## Mistaken

- none observed
