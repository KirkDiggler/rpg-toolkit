# Run — 2026-12-05 — a when compares a number the asker hands

Slice, PR 1 of [rpg-project#1569](https://github.com/KirkDiggler/rpg-project/issues/1569) (ruling 19 on [rpg-project#851](https://github.com/KirkDiggler/rpg-project/issues/851)), story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Mirrors [#2787](https://github.com/KirkDiggler/rpg-toolkit/pull/2787).

## Shipped

- `Facts.Numbers map[string]int` and `When.Number *NumberWhen{Name, AtLeast, AtMost *int}`; `conditions()` counts it, `Validate` refuses a blank name, no bound, and at least above at most; `holds` is true when the name was handed and sits within the inclusive bounds — [rpg-project#1569](https://github.com/KirkDiggler/rpg-project/issues/1569).
- `NumberSuite` in `number_test.go` and a README example.

## Decided

- Names: `Numbers` beside `Statuses`/`Known` as the caller's own handed values, and `Number` beside `Status`; bounds are pointers so "no bound" and "a bound of 0" differ, and the words are `at_least`/`at_most`, `hit_points`' `at_most` extended by its twin — [rpg-project#1569](https://github.com/KirkDiggler/rpg-project/issues/1569).
- A number not handed holds nothing, so `not:` of it holds; the name is compared whole and case-exactly; the module knows no name's meaning — [rpg-project#1569](https://github.com/KirkDiggler/rpg-project/issues/1569).
- The sentence listing a `When`'s words gains `number`; its one pinned copy (`table_test.go`, "no condition") is edited with it — [rpg-project#1569](https://github.com/KirkDiggler/rpg-project/issues/1569).

## Found

- Every new field is omitted when nil or empty, so no digest or golden moved.

## Mistaken

- none observed
