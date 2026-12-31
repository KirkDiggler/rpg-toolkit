# Run — 2026-12-31 — the subclass offer's owed pins

These pins are what [rpg-toolkit#3255](https://github.com/KirkDiggler/rpg-toolkit/pull/3255)'s review left. The full list is in [the review comment on rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081). This run starts from `main` at [`624566e18`](https://github.com/KirkDiggler/rpg-toolkit/commit/624566e18) and touches the `rulebooks/dnd5e` module only.

## Shipped

- **`givenByCode` can only shrink, and a test says so.** `TestGivenByCodeOnlyShrinks` holds every entry to a fixed ceiling of five parts. An added entry fails the test. ([rpg-project#2083](https://github.com/KirkDiggler/rpg-project/issues/2083))
- **`Gives` says a row's languages**, as `GivenLanguage`, by name (Thieves' Cant). The skills branch, of rows and of modifications, is pinned by test. ([rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081))
- **The sweep holds the sheet to the offer for skills, languages and spells as well.** For each subclass, nothing held beyond the class's own may go unsaid. The base is:
  - the sheet before the level, plus the class's rows at that level;
  - or, for a subclass chosen at 1, what every sibling's sheet holds;
  - in both cases, the answers given to the class's and the subclass's questions.

  ([rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081))
- **Proficiency titles are in Title Case,** like the parts beside them ("Heavy Armor", "Martial Weapons"). ([rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081))
- **The Death Domain's weapon proficiency says `martial`,** as War and Tempest do. Death is not offered. ([rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081))

- **The gate's order between kinds is pinned.** `TestTheOrderBetweenKindsIsFixed` makes a price short of every kind name the slot, then the capacity, then the pool, then the requirement. A requirement partly met says what is present (`Left`). Before this, moving pools before capacities, or requirements before pools, failed no test. ([rpg-project#2082](https://github.com/KirkDiggler/rpg-project/issues/2082))
- **Each `Granted*` constant is pinned to the capacity its name says.** A new key must say which capacity its name means. Before this, swapping off-hand and flurry passed `./character` and `./combat`. ([rpg-project#2082](https://github.com/KirkDiggler/rpg-project/issues/2082))
- **A requirement's plural reads as English:** "needs 2 Attack actions taken this turn, 0 so far". ([rpg-project#2082](https://github.com/KirkDiggler/rpg-project/issues/2082))

## Decided

- **The gate is the one voice once Flurry is priced with `Requires`.** `canPress` goes, both its ki check and its record check. If the record's words are too thin, the fix is a sentence the record carries in `capacity`, never one the feature writes. Written on #2060; nothing built. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060#issuecomment-8254656521))

## Found

- **A domain's spell moves the cleric's other picks.** A domain spell is taken out of the prepare list, so "the first four options" picks different spells per domain (Life holds Healing Word and Sanctuary where War does not). The sweep counts the class's own picks as answers. ([rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081))
- **The domains' heavy armour and martial weapons are given by a switch in `draft.go`** (`compileProficiencies`), a second hand beside the modifications the offer reads. The offer is true because the sweep holds the sheet to it. Moving the switch onto the modifications is for after rpg-toolkit#3251. ([rpg-project#2083](https://github.com/KirkDiggler/rpg-project/issues/2083))
- **For a subclass chosen at 1 that is the only one offered** (Draconic), the sibling base is its own sheet. Its skills, languages and spells check proves nothing until a second sorcerous origin is offered. ([rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081))

## Mistaken

- **"The order is session's own" was true only in combat.** Session has no turn step, so out of combat the gate answers `ShortTurn` first. This is corrected in that run record. ([rpg-project#2082](https://github.com/KirkDiggler/rpg-project/issues/2082))

- **The run record of rpg-toolkit#3255 put Deflect Missiles at monk 2.** It is a monk 3 row; corrected there. ([rpg-project#2081](https://github.com/KirkDiggler/rpg-project/issues/2081))
