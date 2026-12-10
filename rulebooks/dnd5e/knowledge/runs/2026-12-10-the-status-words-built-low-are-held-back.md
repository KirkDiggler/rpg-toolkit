# Run — 2026-12-10 — The status words built low are held back from sites

Slice: rpg-project#1697 (lane [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670)).

## Shipped

- One list of what is held back (`status/held_back.go`, `HeldBackWords()`): `ends_when_given`, `ends_after_given`, `turns_halve_when_given`, the `ends_on` value `hurt`, the `cannot` values `act`, `notice`, `speak`, and the status word `kept_by`.
- `status.Compile` and `status.Say` refuse a held-back word by default, at its path, with `"<word>" is built in the rules and not yet released to sites`; `CompileInput.AllowUnreleased` and `SayInput.AllowUnreleased` (false by default) let this module's tests and the bench work below the line.
- `status.Words()` lists only released words and values and equals the table of v0.288.0 (and v0.286.8) exactly (`testdata/released_words.json`); `status.AllWords()` is the whole table for this module's own use.
- Releasing a word is deleting its line from the list, and the test that pins the list. A word added to the table without a decision fails a test that asks of every word and value which side it is on.

## Decided

- `Until.Turns` and `Until.Save` are fields a caller sets, not words a site writes, and are not held back.
- The rulebook's Poisoned stays registered; it is a condition, not an author's word.

## Found

- The words tables of v0.286.8 and v0.288.0 are byte-identical, and the compiler of both gives byte-identical output for 28 statuses in released words; the current compiler with the flag unset gives the same, byte for byte.

## Mistaken

- None.
