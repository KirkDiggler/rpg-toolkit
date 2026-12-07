# Run — 2026-12-08 — a row names no way of playing

One-door cleanup slice, [rpg-project#1596](https://github.com/KirkDiggler/rpg-project/issues/1596), story [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583). A sender's answer is carried whole as `Host`; the table holds no table word.

## Shipped

- `Answer.Play` and its doc leave `answer.go`; the `play` entries leave the word lists in `words()` and `checkCompositionRows`; the temper note about `play` rows leaves `table.go`; the README word list drops `Play`. `play_test.go` is deleted.

## Decided

- The 2026-12-05 decision that a row says `play: <way>` is superseded: a game table's answer is a sender's `Host` row now. The old decision line and run record stay as history.

## Found

- Nothing in this module read `Play`: `Pick` carried it and a temperament loaded it at 100, which is the default every unnamed word already gets.
- The encounter still names `Answer.Play` in its refusals of the retired word; its repin must change them (see the PR).

## Mistaken

- none observed
