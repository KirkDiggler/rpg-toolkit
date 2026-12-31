# Run — 2026-12-30 — classes to level 3 s29: class row languages

Slice [rpg-project#2003](https://github.com/KirkDiggler/rpg-project/issues/2003) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`08ebe4d46`](https://github.com/KirkDiggler/rpg-toolkit/commit/08ebe4d46).

## Shipped

- Creation reads the class's level 1 row languages, through the same `GetGrantsForLevel` read as proficiencies and kit, and holds each language once. See [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192).
- `languages.Druidic` is a secret language, in `All` and in neither pick list. The druid's level 1 row gives it. See [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192).
- The wire follow-on is filed: the api sends `LANGUAGE_UNSPECIFIED` for both secret languages. See [rpg-project#2006](https://github.com/KirkDiggler/rpg-project/issues/2006).

- A secret language is given, never picked. `languages.Pickable` is what a pick may choose, `validateLanguages` refuses a secret language whether the pick is open or lists it, and creation checks a subrace's own choices. See [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192).
- `choices.RaceRequirementsFor(race, subrace)` is the one place that says which race requirements apply. Validation and `IsRaceComplete` read it, and its language requirements carry `Known`. `ValidateCharacterCreation` had no caller in the toolkit or in rpg-api `origin/dev`, so it is deleted. See [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192).

## Decided

- A class row's language is a grant like its proficiencies, so creation reads it in the same loop shape. There is no second path. See [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192).
- `refs.Languages` gains no Druidic, because it has no Thieves' Cant either. Creation and the sheet use `languages.Language`. See [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192).

- The fix sits where "any language" is decided, in the validator's open case, and not on the two open picks. That closes every later open pick too. Ruled by the lead. See [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192).
- A race pick of a language the race already speaks is refused, not silently deduplicated, as a Knowledge Domain pick of a known language already is. A silent dedupe would leave the player's pick worth nothing. See [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192).

## Found

- Half-Elf and High Elf language picks offer "any language" (`Options: nil`), and validation then accepts all of `languages.All`. So those picks can name Thieves' Cant today, and Druidic once it is in `All`. See [rpg-project#2003 gap](https://github.com/KirkDiggler/rpg-project/issues/2003#issuecomment-8238579723).
- `backgrounds.Grant.Languages` exists, but no background fills it and creation does not read it. See [rpg-project#2003 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2003#issuecomment-8238570364).
- The api converter maps an unknown language to UNSPECIFIED. It does not drop it and does not error. See [rpg-project#2006](https://github.com/KirkDiggler/rpg-project/issues/2006).

- A High Elf's language pick was never validated: `ValidateChoices` read the race's requirements (Elf), never the subrace's (HighElf), so a High Elf accepted `not-a-language`. Found by a run, not a read. See [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192).
- rpg-api offers no secret language today. An open race-info pick is expanded to a hand-copied standard+exotic list (`converters.go:683-707`), and an open requirement renders an empty list (`:2464-2470`). Both are consumer copies of what `languages.Pickable` now says. See [rpg-project#2006](https://github.com/KirkDiggler/rpg-project/issues/2006).
- Answers to choices nobody asked are accepted and kept (a Wood Elf keeps a picked language and skill). Filed, not fixed here. See [rpg-project#2008](https://github.com/KirkDiggler/rpg-project/issues/2008).
- Three fixtures picked Elvish for a Half-Elf, so they held Elvish twice. They now pick Dwarvish. See [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192).

## Mistaken

- My rests-on comment said a language pick cannot name a secret language. I had read only the lists that name their options, and not the validator's fallback when there are none. The gap comment corrects it. See [rpg-project#2003 gap](https://github.com/KirkDiggler/rpg-project/issues/2003#issuecomment-8238579723).
- The `languages.Pickable` test and its implementation landed in one step, so that test was not seen failing on its own. The validator and Draft tests that use it were seen failing. See [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192).
- I made validation read the subrace without changing the progress check, so the draft reported "race done" for a High Elf that creation then refused. The review caught it. What let it through was two readers of race requirements; there is now one. See [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192).
