# Run — 2026-12-31 — resolution takes rulebook v0.340.2

This run moves `resolution` from rulebook `v0.339.32` to [`rulebooks/dnd5e/v0.340.2`](https://github.com/KirkDiggler/rpg-toolkit/releases/tag/rulebooks/dnd5e/v0.340.2), the tag Auto Tag minted for `31213d340`. It starts from `main` at `31213d340`. `encounter` stays at `v0.349.9`.

The bump crosses three rulebook changes:

- [rpg-toolkit#3286](https://github.com/KirkDiggler/rpg-toolkit/pull/3286): gear she cannot take is offered as unavailable;
- [rpg-toolkit#3287](https://github.com/KirkDiggler/rpg-toolkit/pull/3287): a price that only spends its own grant is refused;
- [rpg-toolkit#3288](https://github.com/KirkDiggler/rpg-toolkit/pull/3288): subrace increases and speed reach the sheet.

## Shipped

- **The pin.** `go get rulebooks/dnd5e@v0.340.2`, then tidy. The bump itself was the failing test.
- **One red, fixed in the fixture.** `TestOfferPoolCostSuite` (11 tests) built its Light and Tempest clerics in chain mail. Creation now refuses chain mail for the Light domain ("Chain mail needs Heavy Armor proficiency"), because that domain gives no heavy armour.
  - The fixture now takes scale mail, which every cleric may wear.
  - The suite is about the domain's reaction pool and its price. Armour plays no part in it, so nothing it asserts moves.

## Found

- **The rest of the family is clean.** These are fixtures that build a character by hand, or through creation, with gear, proficiencies or a race that creation would now refuse or give differently.
  - Every fixture's race is Human, so no subrace increase or speed reaches any of them.
  - The five fixtures built through the draft (`NewDraft`) all pass. The dueling fighter takes chain mail and a warhammer, and the fighter is proficient with both.
  - The only cleric built with gear is the one fixed above.
  - Several hand-built sheets wear armour they are not proficient in: the barbarian in chain mail (`courier_armor_test.go`), the plate in `check_worn_gear_test.go` and `effect_check_test.go`, and the hero in `status_facts_test.go`. All of them put it on after creation. The rulebook does not refuse wearing armour without proficiency; only starting gear is governed. None of them moves.
  - No resolution test relied on the self-covered price #3287 refuses: the whole suite passes.
- **Session at rpg-toolkit#3211's head (`01e12d1a2`) is green,** with a local replace to this resolution and rulebook `v0.340.2`. That covers `session` and `session-workbench`.
  - No red appears, the `shortfallForPay` note included.
  - The six failures #3211 carried earlier at `55738e2f8` no longer fail at its new head.

## Gates

- `go fmt` and `go mod tidy` are clean.
- `golangci-lint` reports 0 issues.
- `go test -race ./...` passes.
