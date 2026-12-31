# Run — 2026-12-30 — classes to level 3: a choice takes one answer

Issue [rpg-toolkit#3147](https://github.com/KirkDiggler/rpg-toolkit/issues/3147) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`5a752508d`](https://github.com/KirkDiggler/rpg-toolkit/commit/5a752508d).

## Shipped

- `Validate` and `ValidateCharacterCreation` refuse two submissions that carry one choice id, for every category. (`ValidateCharacterCreation` and `validatePerSource` were later deleted as uncalled, in [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192); `Validate` holds the refusal, and creation reaches it through `Draft.ValidateChoices`.) The refusal names the id and comes before any requirement is read. See [rpg-toolkit#3157](https://github.com/KirkDiggler/rpg-toolkit/pull/3157).
- A table test covers nine categories in both orders, with the same answer twice and with an unoffered answer first and second. An `Advance` test covers the fighter's level 3 archetype. See [rpg-toolkit#3157](https://github.com/KirkDiggler/rpg-toolkit/pull/3157).

## Decided

- The duplicate is keyed on the choice id alone, not on source and id, as the lead's brief on #3147 asks. See [lead comment on #3147](https://github.com/KirkDiggler/rpg-toolkit/issues/3147).
- A submission with no choice id is never counted. Race choices can carry none (a high elf's cantrip, a non-half-elf's skills), and two such submissions are two answers to nothing. See [rpg-toolkit#3157](https://github.com/KirkDiggler/rpg-toolkit/pull/3157).
- When a duplicate is found, only the duplicate refusals are returned and no requirement is read. Which of the two answers a requirement would read is exactly what cannot be known. See [rpg-toolkit#3157](https://github.com/KirkDiggler/rpg-toolkit/pull/3157).
- `validatePerSource` (deleted since, in [rpg-toolkit#3192](https://github.com/KirkDiggler/rpg-toolkit/pull/3192)) checked the pool once, so it reported a duplicate once, not once per source. `Draft.ValidateChoices` calls `Validate` per source and would repeat it, but a draft never holds a duplicate. See [rpg-toolkit#3157](https://github.com/KirkDiggler/rpg-toolkit/pull/3157).

## Found

- Across the module's whole test suite, the only submissions that repeat a non-empty choice id are a hand-built duplicate in `TestSpellChoicesCannotRepeatAcrossSubmissions`. That test calls `validateSpellbook` directly. `Draft.recordChoice` replaces an earlier answer with the same id, or with the same category and source, so creation never submits one twice. See [rpg-toolkit#3157](https://github.com/KirkDiggler/rpg-toolkit/pull/3157).
- The skills, expertise, spellbook, language and tool validators add up values across submissions that share an id. An answer split across submissions is now refused, and no producer in this module splits one. See [rpg-toolkit#3157](https://github.com/KirkDiggler/rpg-toolkit/pull/3157).
- The fighting-style case cannot be shown through `Advance` on `main` until rpg-toolkit#3156 merges. The validator table covers the category. See [rpg-toolkit#3156](https://github.com/KirkDiggler/rpg-toolkit/pull/3156).

## Mistaken

- none observed
