# Run — 2026-12-31 — an any-list stays any beside a note

These are the leftovers of [review 6575478970](https://github.com/KirkDiggler/rpg-toolkit/pull/3268#pullrequestreview-6575478970) on rpg-toolkit#3268 that are not already on [rpg-toolkit#3270](https://github.com/KirkDiggler/rpg-toolkit/pull/3270) (see [rpg-project#2077](https://github.com/KirkDiggler/rpg-project/issues/2077)). This run starts from `main` at [`10e62c3c1`](https://github.com/KirkDiggler/rpg-toolkit/commit/10e62c3c1) and touches the `rulebooks/dnd5e` module only.

## Shipped

- **A nil "any skill" or "any language" list stays nil when the offer only adds a note.** `OfferAnyListSuite` hands `offerHeld` a question with no list, holds nothing, and names a later step's pick. The label gains the note ("Choose 1 language (Dwarvish is your Knowledge Domain pick)") and the list stays nil. Always writing `left` back fails one test per kind. ([rpg-project#2077](https://github.com/KirkDiggler/rpg-project/issues/2077))

## Found

- **The answer helper's two refusals are gaps in the content, not in the helper.** `firstAnswers` refuses Ranger 2 and Sorcerer 3 (Draconic Bloodline) because each asks for a spell from an empty list: the ranger's first 1st-level spells (two asked) and the sorcerer's first 2nd-level spell (one asked). This build has no ranger 1st-level spells and no 2nd-level spells at all. `Advance` refuses the same levels in its own words, "ranger level 2 requires choosing from the 1st-level spells ranger knows, and this build has none" (`checkRequirementsAnswerable`), which is the deliberate gap behind bard 3 in `docs/status.md`. The helper is unchanged; the spells are what is missing. ([rpg-project#2077](https://github.com/KirkDiggler/rpg-project/issues/2077))
