# A saved equipment record is judged whole

Run record for [rpg-project#2052](https://github.com/KirkDiggler/rpg-project/issues/2052): the findings from the independent review of rpg-toolkit#3216. Every one was already on main.

## Shipped

- `choices.BundleRecordRefusal` judges a bundle's whole record: the option's items exactly, then its picks through `BundlePicksRefusal`. A short record, a swapped item, or ids after a kit that takes no picks is refused naming the kit against the record. ([issue](https://github.com/KirkDiggler/rpg-project/issues/2052))
- The answered bundle (`buildEquipmentList`) and the saved one (`ValidateChoices`) both call that judge. Picks sent with a kit that takes none are now refused, where before they were dropped. ([rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2052#issuecomment-8245482526))
- `compileInventory` finds each record's requirement the way validation does (`equipmentRequirementOf`), judges the record, and returns the refusal. Three panics on saved data are gone: an unknown option, a short record, an unknown id. ([review finding 1](https://github.com/KirkDiggler/rpg-toolkit/pull/3216#pullrequestreview-6570475870))
- `validateTools` names the first tool not listed, in the order given. Each of the order fixes (tools, and the listed skills) is held by a test that asks 200 times. ([review findings 3–4](https://github.com/KirkDiggler/rpg-toolkit/pull/3216#pullrequestreview-6570475870))
- A test that an unknown skill in the expertise refusal is quoted. `refs.Rules.Untrained` is deleted, and its sample uses in tests get a ref local to the file. ([issue](https://github.com/KirkDiggler/rpg-project/issues/2052))

- A recorded answer must be asked by its OWN source (`choices.NotAskedBySource`), and this replaces the cross-source `Unasked` at creation. The refusal is in Unasked's words, and an equipment bundle is named by its items ("Your background does not ask you to choose equipment: Chain Mail"). `compileInventory` returns that refusal instead of skipping the record, and `ValidateChoices` gives it for an equipment record that no equipment requirement of its source asks. ([review 6571184550](https://github.com/KirkDiggler/rpg-toolkit/pull/3222#pullrequestreview-6571184550))
- The architecture drawing's rules row names `refs.Rules · Initiative()` in place of the deleted `Untrained()`. ([review 6571184550](https://github.com/KirkDiggler/rpg-toolkit/pull/3222#pullrequestreview-6571184550))

## Decided

- The kit check compares ids in the option's order. A kit item held several times is one id in the record, and the words count it ("Handaxe x2"). ([rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2052#issuecomment-8245482526))
- An empty record stays with `NothingChosen`: its words ("has nothing chosen") are unchanged. ([rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2052#issuecomment-8245482526))
- The panics left in `compileInventory` are on rules data only: grant ids, option item ids, pack contents, quantities. ([rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2052#issuecomment-8245482526))

- What each source asks: the class asks its level-1 ids; the subclass asks the ids it adds to them; the race and subrace ask their ids together, because the toolkit records the High Elf's subrace language under the race; the background asks its own. Any other source asks nothing. ([fix-round rests-on](https://github.com/KirkDiggler/rpg-toolkit/pull/3222#issuecomment-8247263384))

## Found

- The reviewer's saved-record probe (339 rows), run at main and at head, changes 124 rows, all in the record judge:
  - 60 records with a swapped kit item go from accepted to refused. They had finalized holding the option's items rather than the record's.
  - 57 records with one id after a pickless kit go from accepted to refused.
  - 6 records one short go from a panic to refused.
  - 1 cleric warhammer record with an extra id changes words, because the kit check comes before the proficiency check.
  ([issue](https://github.com/KirkDiggler/rpg-project/issues/2052))
- The creation table (18,605 rows) changes no row. ([issue](https://github.com/KirkDiggler/rpg-project/issues/2052))
- Outside creation, four loops over a map still pick a refusal's words: `feature_options.go`, `status_view.go`, `load.go`, `equip_price.go`. None needs an issue, because none can be reached with two bad things in one request. ([review 6571184550](https://github.com/KirkDiggler/rpg-toolkit/pull/3222#pullrequestreview-6571184550))
- A record saved under another source slipped past the judge, and its items vanished. A re-source probe at `64c17b684` covered 12 classes, 7 domains, 15 backgrounds and a high elf, re-saving every recorded choice under every other source:
  - 143 class equipment records moved to the background, and 30 background equipment records moved elsewhere, were accepted with no items. 20 of those background records also lost their tool proficiency.
  - 5 Knowledge Domain skill records moved off the subclass were accepted, and lost their expertise.
  - 1,346 other rows were accepted with the character unchanged.

  At the fix, every row is refused except the race and subrace swap (36), which is by design. ([fix-round rests-on](https://github.com/KirkDiggler/rpg-toolkit/pull/3222#issuecomment-8247263384))
- Background records (an Entertainer's instrument, a Charlatan's tools) are equipment choices too, and they reach the by-source lookup. Dropping the background branch fails the background choices suite. ([rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2052#issuecomment-8245482526))

## Mistaken

- The comment at `ValidateChoices` said a record no requirement of its source asks for was `Unasked`'s. `Unasked` reads every source's ids together, so a re-sourced record passed it. Nothing had tested a record under a source other than the one that wrote it. Tests now re-save records under other sources. ([review 6571184550](https://github.com/KirkDiggler/rpg-toolkit/pull/3222#pullrequestreview-6571184550))

- #3216 claimed "one judge" for saved bundles. That was only true for options with category choices, so the items prefix and pickless kits went unjudged. The judge's own test fed it only picks, never a whole record, so the claim had nothing to fail it. The record judge's tests now feed whole records. ([review finding 2](https://github.com/KirkDiggler/rpg-toolkit/pull/3216#pullrequestreview-6570475870))
