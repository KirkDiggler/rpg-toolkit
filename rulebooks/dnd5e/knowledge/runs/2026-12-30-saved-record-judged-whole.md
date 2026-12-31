# A saved equipment record is judged whole

Run record for [rpg-project#2052](https://github.com/KirkDiggler/rpg-project/issues/2052): the findings from the independent review of rpg-toolkit#3216. Every one was already on main.

## Shipped

- `choices.BundleRecordRefusal` judges a bundle's whole record: the option's items exactly, then its picks through `BundlePicksRefusal`. A short record, a swapped item, or ids after a kit that takes no picks is refused naming the kit against the record. ([issue](https://github.com/KirkDiggler/rpg-project/issues/2052))
- The answered bundle (`buildEquipmentList`) and the saved one (`ValidateChoices`) both call that judge. Picks sent with a kit that takes none are now refused, where before they were dropped. ([rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2052#issuecomment-8245482526))
- `compileInventory` finds each record's requirement the way validation does (`equipmentRequirementOf`), judges the record, and returns the refusal. Three panics on saved data are gone: an unknown option, a short record, an unknown id. ([review finding 1](https://github.com/KirkDiggler/rpg-toolkit/pull/3216#pullrequestreview-6570475870))
- `validateTools` names the first tool not listed, in the order given. Each of the order fixes (tools, and the listed skills) is held by a test that asks 200 times. ([review findings 3–4](https://github.com/KirkDiggler/rpg-toolkit/pull/3216#pullrequestreview-6570475870))
- A test that an unknown skill in the expertise refusal is quoted. `refs.Rules.Untrained` is deleted, and its sample uses in tests get a ref local to the file. ([issue](https://github.com/KirkDiggler/rpg-project/issues/2052))

## Decided

- The kit check compares ids in the option's order. A kit item held several times is one id in the record, and the words count it ("Handaxe x2"). ([rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2052#issuecomment-8245482526))
- An empty record stays with `NothingChosen`: its words ("has nothing chosen") are unchanged. ([rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2052#issuecomment-8245482526))
- The panics left in `compileInventory` are on rules data only: grant ids, option item ids, pack contents, quantities. ([rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2052#issuecomment-8245482526))

## Found

- The reviewer's saved-record probe (339 rows), run at main and at head, changes 124 rows, all in the record judge:
  - 60 records with a swapped kit item go from accepted to refused. They had finalized holding the option's items rather than the record's.
  - 57 records with one id after a pickless kit go from accepted to refused.
  - 6 records one short go from a panic to refused.
  - 1 cleric warhammer record with an extra id changes words, because the kit check comes before the proficiency check.
  ([issue](https://github.com/KirkDiggler/rpg-project/issues/2052))
- The creation table (18,605 rows) changes no row. ([issue](https://github.com/KirkDiggler/rpg-project/issues/2052))
- Outside creation, four loops over a map still pick a refusal's words. They are listed in `docs/status.md`, not fixed: `feature_options.go`, `status_view.go`, `load.go`, `equip_price.go`. ([status](../../../../docs/status.md))
- Background records (an Entertainer's instrument, a Charlatan's tools) are equipment choices too, and they reach the by-source lookup. Dropping the background branch fails the background choices suite. ([rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2052#issuecomment-8245482526))

## Mistaken

- #3216 claimed "one judge" for saved bundles. That was only true for options with category choices, so the items prefix and pickless kits went unjudged. The judge's own test fed it only picks, never a whole record, so the claim had nothing to fail it. The record judge's tests now feed whole records. ([review finding 2](https://github.com/KirkDiggler/rpg-toolkit/pull/3216#pullrequestreview-6570475870))
