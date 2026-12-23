# Run — 2026-12-23 — Delete the table mirror nothing can reach

Base: `main` at `cb8c98ef`.

[Issue #3120](https://github.com/KirkDiggler/rpg-toolkit/issues/3120), from the tech debt survey [rpg-project#1931](https://github.com/KirkDiggler/rpg-project/issues/1931).

## Shipped

- Deleted `tableDataFrom`, `tableFromData` and their five call sites, `memberRecord.Table`, `Member.Table`, the `appendPickBeat` read and the `MonsterView` copy, and `cloneTable` (its clone tests now exercise `cloneAnswer`). `table_retired_internal_test.go` pins every refusal — [#3131](https://github.com/KirkDiggler/rpg-toolkit/pull/3131).

## Decided

- The stored `table` keys on `MemberData` and `ReserveData` stay as refuse-only raw JSON (`map[string]json.RawMessage`): never written, read only so a blob carrying a non-empty table is refused, not dropped — [#3131](https://github.com/KirkDiggler/rpg-toolkit/pull/3131).
- `MemberInput.Table`, `JoinInput.Table` and `memberFacts.Table` stay: the Setup/Join door refusal reads them, beside the also-retired `Machine` — [#3131](https://github.com/KirkDiggler/rpg-toolkit/pull/3131).

## Found

- `memberRecord.Table` was always empty: Setup, Join/Board, seated load and reserve load each refuse a table before a record exists — [#3131](https://github.com/KirkDiggler/rpg-toolkit/pull/3131).
- `MonsterView.Table` is declared and read by `TableDriver`, but nothing fills it, and `TableDriver.Act` has no production caller; removing both is a separate decision — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3131#discussion_r5040033070).
- Session's drift test keeps an `encounter.Member.Table` omission and a `Member.Temper` reason citing it, both dead text once session re-pins — [#3120 comment](https://github.com/KirkDiggler/rpg-toolkit/issues/3120#issuecomment-8012936978).

## Mistaken

- The first pass dropped `Table:` from the Setup and Join `memberFacts` literals, removing the door refusal; `TestOldMachineTableInputRefusesInsteadOfInstallingAnotherRunner` caught it before push — [#3131](https://github.com/KirkDiggler/rpg-toolkit/pull/3131).
