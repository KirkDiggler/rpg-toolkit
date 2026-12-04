# Run — 2026-12-06 — the table door carries handed numbers, and an author can write `number:`

Slice [rpg-project#1569](https://github.com/KirkDiggler/rpg-project/issues/1569) (ruling 19 on [rpg-project#851](https://github.com/KirkDiggler/rpg-project/issues/851)), PR 2 of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Rests on `mind/behavior` v0.31.0 (`Facts.Numbers`, `When.Number`).

## Shipped

- `AnswerNowInput.Numbers map[string]int`, passed into that pick's `Facts` and nowhere else; a blank name is refused (`ErrBadAnswer`); the `answered` beat says the numbers handed as a list sorted by name, left out when none, still told to nobody.
- The dialect word `number: { name, at_least, at_most }` in a row's `when`, inside `not:`, group rows and every key; refusals at decode with a line: blank or missing name, no bound, `at_least` above `at_most`, a bound that is not a whole number written in digits, an unknown key; the two listing sentences gain `number`.
- Everywhere `Status` travels, `Number` travels: `WhenData.Number` (`NumberData`, save and load), `cloneWhen` (deep: the bounds are pointers), the studio shorthand ("pot at least 200"), `validateWhenWords`, and the read-back ("the asker's `pot` is at least 200") — [rpg-project#1569](https://github.com/KirkDiggler/rpg-project/issues/1569).

## Decided

- Bounds are written in digits like `hit_points`' (`at_most: 8`), so a negative or decimal bound is refused; a zero bound is a bound.
- Any non-blank name is carried: which names an asker hands is the table's to say in a later PR (known gap).
- A `time` pick or a spoken answer hands no numbers, so a `number` row is false there.
- The castle content hash const moved because the v0.31.0 pin alone adds `When.Number` to every compiled row's encoding: `f20dfcb0…bc09` to `ef5cb3f7…746e`, proven on clean main with only `go.mod` changed.

## Found

- The dialect word moved nothing else: no committed picture changed.

## Mistaken

- none observed
