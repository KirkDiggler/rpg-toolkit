# Run — 2026-12-30 — classes to level 3 S8 the session offers and takes a paladin's fighting style

Slice [rpg-project#1967](https://github.com/KirkDiggler/rpg-project/issues/1967) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`7d88c6d3b`](https://github.com/KirkDiggler/rpg-toolkit/commit/7d88c6d3b). Provider: `rulebooks/dnd5e` [`v0.331.0`](https://github.com/KirkDiggler/rpg-toolkit/releases/tag/rulebooks/dnd5e/v0.331.0), which the rulebook slice rpg-project#1966 produced.

## Shipped

- `LevelChoiceFightingStyle` ("fighting_style"): `NextLevel` offers a level 1 paladin with 300 experience the `paladin-fighting-style` choice, count 1, with the rulebook's four styles as `dnd5e:fighting_styles:<id>` refs — [rpg-project#1967](https://github.com/KirkDiggler/rpg-project/issues/1967).
- `LevelUp` takes one fighting style ref (`selectedFightingStyle`), sends it down as `FightingStyleSelection`, and saves a level 2 paladin holding `fighting_style_defense` — [rpg-project#1967](https://github.com/KirkDiggler/rpg-project/issues/1967).

## Decided

- `selectedSubclass` and `selectedFightingStyle` share one private shape check, `selectedOneRef(submission, type, noun)`, so the two one-pick kinds cannot drift; the subclass refusal sentences are unchanged and its table test passes untouched — [rpg-project#1967](https://github.com/KirkDiggler/rpg-project/issues/1967).
- A fighting style row is translated whatever its option count, as the issue's path writes it; a row with no option would then be refused by the existing count check ("asks for 1 fighting style and this build offers 0"), unlike a subclass row with none, which stays untranslated — [rpg-project#1967](https://github.com/KirkDiggler/rpg-project/issues/1967).
- The new options are composed from `refs.TypeFightingStyles`; the held status records the class (`dnd5e:classes:paladin`) as its source, which is the rulebook's choice and not asserted here — [rpg-project#1967](https://github.com/KirkDiggler/rpg-project/issues/1967).

## Found

- Moving the pin from `v0.327.0` to `v0.331.0` broke no existing session test: nothing in the package advances a monk, barbarian or paladin across level 2 — [rpg-project#1967](https://github.com/KirkDiggler/rpg-project/issues/1967).
- Six mutants were each killed by the new tests: the exactly-one guard, the module check and the type check deleted; a seam-side offer check; options composed as subclass refs; `FightingStyleSelection` never set — [rpg-project#1967](https://github.com/KirkDiggler/rpg-project/issues/1967).

## Mistaken

- none observed — [rpg-project#1967](https://github.com/KirkDiggler/rpg-project/issues/1967).
