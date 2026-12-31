# Run — 2026-12-31 — a subclass with no row is not offered

Base: `main` at `80a7d5d10`. Issue [rpg-project#2062](https://github.com/KirkDiggler/rpg-project/issues/2062). The table of every class and subclass is in the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2062#issuecomment-8248782909).

## Shipped

- `choices.SubclassPlays(sub, level)` is the one definition: a row at the level that asks, or creation modifications when the class asks at level 1. `GetClassRequirementsGainedAtLevel` narrows the subclass choice by it, so creation, `NextLevelRequirements` and `Advance` read one answer. `classes.SubclassHasGrants` and advance's own narrowing are deleted.
- `SubclassRequirement.HeldBack` lists what is held back. An answer naming one is refused "<name> is not available yet" by the validator that refuses any answer not offered.
- A class with nothing offered (bard, druid, rogue, wizard) is not asked: the requirement stays on the row only to say "Choosing your <label> is not available yet." (`NotAvailable`), and `ChoiceIDs` leaves it out. `Advance` takes the level; `Character.SubclassNotAvailable` says the line on the sheet.

## Decided

- The level is taken, not refused. A refused level would not be caught up either (characters are created new until beta). It would only stop four classes short of level 3.
- The held-back set is derived. The class's subclass catalogue is still `ClassData.Subclasses`, curated by hand: a subclass off it (Wild Magic) is "not offered", not "not available yet".

## Found

- Advance already narrowed to subclasses with rows. The class table (and so creation and rpg-api's creation converter) did not. Only the level-1 choosers read it at creation, and all of theirs play, so nothing was visibly pickable at creation.
- Requirement matrix, 12 classes × levels 1–3, main against this branch: only the subclass lines change (barbarian, fighter, monk 3 narrowed; bard 3, druid 2, rogue 3, wizard 2 no longer ask).
- rpg-api dev: level-up reads the offered list from session; creation lists `classes.Data.Subclasses` itself (`converters.go:937`); `classesWithNoOfferableLevelTwo` names druid and wizard. Both are for the integration sprint.

## Mistaken

- My mutant runner counted a mutant as surviving when either of two packages passed. Fixed to look for any FAIL; the four it misreported are killed.
