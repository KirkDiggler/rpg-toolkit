# Run — 2026-12-04 — A thing gives an effect written in place, and says what it costs to use (rulebook)

Slice [rpg-project#1546](https://github.com/KirkDiggler/rpg-project/issues/1546) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at `f1a9b6dc`.

## Shipped

- A `lets` entry writes `give: { heal: ... }` (a whole number, or dice with an optional bonus) beside `use`; `cost` gains `action: bonus | main` — [rpg-project#1546](https://github.com/KirkDiggler/rpg-project/issues/1546).
- A `give` heal is the named ability `heal` (ref `dnd5e:actions:heal`, name "Heal"), held as a `Grant` with parameters and no new field — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1546#issuecomment-7404409385).
- `healing.Declaration` accepts no dice with a bonus (a fixed heal) and rolls nothing for it — [rpg-project#1546](https://github.com/KirkDiggler/rpg-project/issues/1546).
- A stat block that writes `give` is refused under its own name — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1546#issuecomment-7404409385).

## Decided

- Held as (a), a named entry, not (b), new `Grant` fields: every road that reads a grant reads it unchanged, and `use` grants save byte for byte as before — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1546#issuecomment-7404409385).
- The entry is give-only: `use: heal` is refused and the offered list of `use` is unchanged — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1546#issuecomment-7404409385).
- A heal is always paid from a count, and `action` is written beside `charges` in `cost`; an entry with its own `uses` takes no action — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1546#issuecomment-7404413023).
- The amount is read by this module's own pattern, not `dice.ParseNotation`, which accepts forms a declaration cannot hold — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1546#issuecomment-7404409385).
- `use` and `give` are a pair in the table (`Word.OrWord`), neither Required alone — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1546#issuecomment-7404409385).

## Found

- `resolution` calls `healing.Resolve` and never reads `Declaration.Dice`, so a fixed heal needs no change there — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1546#issuecomment-7404409385).
- `session/statuses.go` reads a template's `lets` through `monster.CheckLets` and `activate:` words through `features.NamedAbility`; both leave `give` out by design — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1546#issuecomment-7404409385).

## Mistaken

- none observed — [rpg-project#1546](https://github.com/KirkDiggler/rpg-project/issues/1546).
