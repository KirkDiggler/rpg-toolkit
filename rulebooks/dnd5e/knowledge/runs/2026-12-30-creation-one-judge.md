# Run — 2026-12-30 — classes to level 3 s56: one judge of a category pick, and the creation review's findings

Slice [rpg-project#2046](https://github.com/KirkDiggler/rpg-project/issues/2046) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), from the [review of rpg-toolkit#3208](https://github.com/KirkDiggler/rpg-toolkit/pull/3208#pullrequestreview-6569933803). Base: `rpg-toolkit` `main` at [`836ef7035`](https://github.com/KirkDiggler/rpg-toolkit/commit/836ef7035).

## Shipped

- The top-level category requirement is deleted: the type, its `Requirements` field, the validator's judge of it, the draft's recorder for it, its id in `ChoiceIDs` and its term in `Advance`'s equipment case. See [rpg-project#2046 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2046#issuecomment-8243976560).
- `choices.BundlePicksRefusal` judges a bundle option's category picks, the count and then each category choice through `CategoryPickRefusal`, for an answer as set (`SetClass`) and a bundle as saved (`ValidateChoices`). The saved bundle's id words are gone. See [rpg-project#2046 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2046#issuecomment-8243976560).
- Expertise in a skill the character lacks is refused at finalize in player words, the skill by its name; the comment says why it cannot be earlier. See [rpg-project#2046 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2046#issuecomment-8243976560).
- An open skill pick (the half-elf's) is held to the skill catalogue, as the open language pick is, in the order chosen. See [rpg-project#2046 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2046#issuecomment-8243976560).
- The unasked check reads every recorded answer, an empty one included (`choices.AnswersFrom`), before the nothing-chosen check. "1 was chosen". The equipment record with an option and no items and the "This option" fallback are pinned. See [rpg-project#2046 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2046#issuecomment-8243976560).
- From the [review of rpg-toolkit#3213](https://github.com/KirkDiggler/rpg-toolkit/pull/3213), as its own commit: `SkillProficiency`'s comment cites the standing principle (rules stay in resolution; the sheet answers only questions about itself) instead of the deleted #457 R2; `CheckImposed` and `checks.Check` say the question can carry an ability-only case and leave the rule-or-fact call to the slice that builds it, and that the skill decides; a skill row's modifier is pinned for a trained and an expert skill. See [rpg-toolkit#3213](https://github.com/KirkDiggler/rpg-toolkit/pull/3213).
- A named waiting test pins today's acceptance of an elf, dwarf, gnome or halfling with no subrace, for the integration sprint. See [rpg-project#2046](https://github.com/KirkDiggler/rpg-project/issues/2046).

## Decided

- The top-level category path is deleted, not routed: no class, race, subrace or background produces one, and a one-option bundle says everything it would. A use case brings the mechanism. See [rpg-project#2046 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2046#issuecomment-8243976560).
- A saved bundle's picks are the record after the option's own items, so a record that lost a pick reads as a wrong count in the bundle's words. See [rpg-project#2046 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2046#issuecomment-8243976560).

## Found

- `session/next_level.go` loops over `reqs.EquipmentCategories`. Session pins dnd5e `v0.337.4`, so nothing breaks now. Its next dnd5e bump fails to compile until that loop is deleted. See [rpg-project#2046 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2046#issuecomment-8243976560).
- The accept/refuse table at main and at head, 18,605 rows (every class × race × subrace or none × background, every bundle option, and the hole rows), changes 66 rows, all of them this issue's items. No base-grid verdict changed. See [rpg-project#2046](https://github.com/KirkDiggler/rpg-project/issues/2046).
- The open skill pick's options check iterated a map, so with two picks not offered the one named could change from run to run. It now reads the picks in order. See [rpg-project#2046 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2046#issuecomment-8243976560).

- `refs.Rules.Untrained` still documents the deleted untrained-disadvantage house rule as live, and nothing in this module, resolution, session or encounter uses it; `session/speak.go:152` cites #457 R2 too. Not changed here (outside the review's points; session is its own module). See [rpg-toolkit#3213](https://github.com/KirkDiggler/rpg-toolkit/pull/3213).

## Mistaken

- #2038 decided that the nothing-chosen check runs before the unasked check. An empty answer nothing asks then read "…has nothing chosen", as if the choice existed. The decision weighed which check runs first, not what each sentence claims. The unasked check now reads empty answers too. See [review of rpg-toolkit#3208, Nit 6](https://github.com/KirkDiggler/rpg-toolkit/pull/3208#pullrequestreview-6569933803).
- #2038's doc comment on `CategoryPickRefusal` said "the one place" while a second loop judged saved bundles. A grep for the eligibility check before writing the claim would have found it. Now the claim names its one caller, and a mutant of the judge fails a test at the live bundle, the saved bundle and the expansion test. See [review of rpg-toolkit#3208, Minor 2](https://github.com/KirkDiggler/rpg-toolkit/pull/3208#pullrequestreview-6569933803).
