# Run — 2026-12-08 — a state names no list

One-door cleanup slice, [rpg-project#1596](https://github.com/KirkDiggler/rpg-project/issues/1596), story [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583). The machine holds no sender's word.

## Shipped

- `State.Answers` and its compile refusal leave `mind/machine`; `answers_test.go` is deleted. A state is its transitions and whether it is terminal.

## Decided

- The 2026-12-05 run record of `State.Answers` stays as history.
- A recipe that still carries `answers` is the consumer's to refuse by name; this module reads the key no more.

## Found

- Nothing in `mind/machine` read the field: its only reader was the compile check that removed it.

## Mistaken

- none observed
