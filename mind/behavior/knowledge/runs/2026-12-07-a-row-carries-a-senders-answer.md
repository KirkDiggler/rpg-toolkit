# Run — 2026-12-07 — a row carries a sender's answer it never reads

Slice S2 of the one-door plan, part of [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583); replaces [rpg-toolkit#2831](https://github.com/KirkDiggler/rpg-toolkit/pull/2831) per [rpg-project#851](https://github.com/KirkDiggler/rpg-project/issues/851) rulings 22-24.

## Shipped

- `Answer.Host json.RawMessage` (omitted when empty), `ErrBadHost`: `Validate` refuses a `Host` that is not valid JSON, is `null`, or sits on a group. It counts as one outcome word.
- `RowJudge{Open(row, facts) bool; Kind(row) string}` in `judge.go`, `PickInput.Judge`, `DecideInput.Judge`: a host row is a candidate when its `when` holds and the judge calls it open, and loads `Weight` times the percent of the kind it names. Typed rows never ask.
- `DecideInput.CommitWithoutRow`: the selected instance's step commits on a pick that found no row (`Pick.Entry == -1`).
- Deleted `Move`, `Keep`, `ErrBadMove` and `move_test.go`, the table-move words of the earlier slice, which no module pinned.
- `HostSuite` in `host_test.go` and two cases in `composer_test.go`.

## Decided

- The module carries the sender's answer whole and reads none of it; no word of any game, table or rulebook is in this module.
- With no judge nothing changes for a host row: open when its `when` holds, loads at 100.

## Found

- Every existing test and the digest pin pass unedited: `Host` is omitted when empty, so no marshalled row moved.

## Mistaken

- The table-move record of 2026-12-06 put a use-specific word in a generic module; it stays as history.

## Review round

- The judge is asked only about a host row whose `when` all hold; a host answer survives `NewComposer` and `Decide` byte for byte (the copy's encoder tidied its whitespace, so the original bytes are put back); `Validate` refuses a repeated member name by `ErrBadHost`, with the strict decoder the copy uses; `NewComposer` checks rows before it copies them, so that refusal wins over a raw decoder error.
- `Validate` does not count outcome words for any pair of words; `NewComposer` refuses a host row that also carries a typed word.
- A host row whose `when` fails reads as a typed row's does (held false, affordable true: never asked of the sender). The stored host bytes are detached from the caller's, from a judge's writes and through nested groups.
