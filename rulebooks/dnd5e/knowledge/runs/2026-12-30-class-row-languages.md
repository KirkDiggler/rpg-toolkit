# Run — 2026-12-30 — classes to level 3 s29: class row languages

Slice [rpg-project#2003](https://github.com/KirkDiggler/rpg-project/issues/2003) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`08ebe4d46`](https://github.com/KirkDiggler/rpg-toolkit/commit/08ebe4d46).

## Shipped

- Creation reads the class's level 1 row languages, through the same `GetGrantsForLevel` read as proficiencies and kit, and holds each language once. See [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192).
- `languages.Druidic` is a secret language, in `All` and in neither pick list. The druid's level 1 row gives it. See [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192).
- The wire follow-on is filed: the api sends `LANGUAGE_UNSPECIFIED` for both secret languages. See [rpg-project#2006](https://github.com/KirkDiggler/rpg-project/issues/2006).

## Decided

- A class row's language is a grant like its proficiencies, so creation reads it in the same loop shape. There is no second path. See [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192).
- `refs.Languages` gains no Druidic, because it has no Thieves' Cant either. Creation and the sheet use `languages.Language`. See [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192).

## Found

- Half-Elf and High Elf language picks offer "any language" (`Options: nil`), and validation then accepts all of `languages.All`. So those picks can name Thieves' Cant today, and Druidic once it is in `All`. See [rpg-project#2003 gap](https://github.com/KirkDiggler/rpg-project/issues/2003#issuecomment-8238579723).
- `backgrounds.Grant.Languages` exists, but no background fills it and creation does not read it. See [rpg-project#2003 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2003#issuecomment-8238570364).
- The api converter maps an unknown language to UNSPECIFIED. It does not drop it and does not error. See [rpg-project#2006](https://github.com/KirkDiggler/rpg-project/issues/2006).

## Mistaken

- My rests-on comment said a language pick cannot name a secret language. I had read only the lists that name their options, and not the validator's fallback when there are none. The gap comment corrects it. See [rpg-project#2003 gap](https://github.com/KirkDiggler/rpg-project/issues/2003#issuecomment-8238579723).
