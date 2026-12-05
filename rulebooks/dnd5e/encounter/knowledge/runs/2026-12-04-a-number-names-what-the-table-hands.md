# Run — 2026-12-04 — a `number:` row under `table` names a number the table hands

Slice [rpg-project#1569](https://github.com/KirkDiggler/rpg-project/issues/1569), closing the gap the numbers PR left: any non-blank name compiled, so a misspelt `pott` was simply never true.

## Shipped

- `dungeonspec.TableNumbers` (`pot`, `stake`, sorted), mirroring tableplay's `HandedNumbers()` the way `BuiltInWays` mirrors its ways.
- A `number:` under the `table` key, in a row, a group row's own `when`, a bundle's rows and inside `not:`, whose name is not in the list is refused at the row's `when` path, case-exact, listing the names. Beside `whenStatuses` in `grammar.go`.

## Decided

- Rows under other keys are NOT judged by name: nothing hands them numbers today, a `number:` row there compiles and is never true, and refusing it would close a door a later asker may open. Existing tests in `number_word_test.go` write `number:` under `time` and stay as they were.

## Known gaps

- The session test that ties `TableNumbers` to `tableplay.HandedNumbers()` is owed to the session PR; this module cannot import tableplay.
- A `number:` row outside `table` compiles and is never true.

## Found

- The castle content hash and the committed pictures did not move.

## Mistaken

- My first reading of the brief refused `number:` under every other key; the existing `time` tests showed the door should stay open, and the lead took that call.
