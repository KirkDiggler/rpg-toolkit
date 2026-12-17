# Run — 2026-12-17 — Six conditions written as we wish they read

Slice [rpg-project#1860](https://github.com/KirkDiggler/rpg-project/issues/1860) of [rpg-project#1859](https://github.com/KirkDiggler/rpg-project/issues/1859) (lane [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670)). Base: `rpg-toolkit` `main` at [`643772499f996bc25de19dbf0b67532533f7420f`](https://github.com/KirkDiggler/rpg-toolkit/commit/643772499f996bc25de19dbf0b67532533f7420f).

## Shipped

- Six hand-written conditions as `DefinitionLibrary` files under `conditions/testdata/wished/`: `dodging` and `reckless_attack` load; `prone` (fact `pair.actor_adjacent`), `shield_of_faith` (kind `armor_class`), `guiding_bolt` (kind `end_when_used`, param `of`) and `sneak_attack` (amount `dice_by_class_level`) are refused — [rpg-project#1860](https://github.com/KirkDiggler/rpg-project/issues/1860).
- `TestWishedConditionsReport` writes `testdata/wished/report.txt` with `-update`: per part the validator's words, then the compiler's; `TestWishedReportRefusesAnUnknownKind` is its control — [rpg-project#1860](https://github.com/KirkDiggler/rpg-project/issues/1860).
- `Example_wishedDodging` and `Example_wishedRecklessAttack` play each loading definition beside its hand-written condition, one line per step — [rpg-project#1860](https://github.com/KirkDiggler/rpg-project/issues/1860).

## Found

- F2: to load, the two files needed what the wish rows did not say: a definition `name`, a `coordinator` (`recipient` chosen, as the holder keeps it up), a local `key` per selection, and an explicit `reason` on each `end_on` (`turn_start`, `rest`, the hand-written reasons); neither needed `until_empty`, both played to "gone" without it — [rpg-project#1860](https://github.com/KirkDiggler/rpg-project/issues/1860).
- F3: no step differs; Dodging and Reckless Attack answer the same in both worlds on all five steps each — [rpg-project#1860](https://github.com/KirkDiggler/rpg-project/issues/1860).
- F4: "nothing ends it" (Sneak Attack) has no place: a definition's `maintenance` must be non-empty (`requires nonempty selections`), unseen in the report because the part's JSON is refused first at its unknown amount, which also hides its wished facts and `once_per` param; every step was played — [`definition_compile.go:81–83`](https://github.com/KirkDiggler/rpg-toolkit/blob/643772499f996bc25de19dbf0b67532533f7420f/rulebooks/dnd5e/conditions/definition_compile.go#L81-L83).
- The report first pinned the JSON decoder's wording, which varies per process ("cannot unmarshal" in one, "unable to unmarshal" in another); it now pins only our own words, and a decoder refusal reads `unknown word "<name>"`, taken from the error's `SemanticError` — as [`91cd10321`](https://github.com/KirkDiggler/rpg-toolkit/commit/91cd10321d2d55199c0016ae3bb27d47ad0f544c) did for a refusal test — [rpg-project#1860](https://github.com/KirkDiggler/rpg-project/issues/1860).

## Mistaken

- None observed — [rpg-project#1860](https://github.com/KirkDiggler/rpg-project/issues/1860).
