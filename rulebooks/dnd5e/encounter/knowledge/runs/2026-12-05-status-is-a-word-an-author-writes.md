# Run — 2026-12-05 — an author can write `status:` in a site file

Slice [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the last encounter piece. Base: `rpg-toolkit` `main` at `ca5041c5`.

## Shipped

- `status: <id>` in a row's `when` (and inside `not:`), in every key whose rows take a `when`, `table` included: `WhenSpec.Status`, decode in `WhenSpec.UnmarshalYAML`, compile in `oneWhenOf` — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- Refusals, each with its path: a blank or non-scalar id at decode; an id the site's `statuses:` does not declare at `<rows path>.when`, listing the ids that are, or saying the site declares none (`grammar.whenStatuses`) — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- Two sentences that list a `when`'s words gain `status`: "a `when` is one of …" and "… (and `enemy`, `heard`, `fact`, `threat`, `hit_points`, `status`, `not`)". Their pinned copies in `hit_points_test.go` follow — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).

## Decided

- `status` beside another word in one entry needs no rule of its own: the dialect already refuses a second word in one `when` entry, and the test shows it covers this — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- The declared ids are known to the grammar before the routine and root tables are judged (set silently, early), so a row's `status:` is judged against them; the statuses' own defects are still reported once, where they were — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- A dialect with no `statuses:` (the version 2 file, a kind's default table) declares none, so any `status:` there is refused saying so — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- No machine-condition (`behaviorDefinitions` recipe guard) word is added here: that is a separate vocabulary (`machinewords.go`), and the issue's engine half was already shipped in 2792 — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).

## Found

- `castleContentHash` did not move: the new field lives on the spec, and the compiled `When.Status` already entered every row's encoding with the v0.30.0 pin. No picture moved either.
- The read-back and the studio's shorthand already said "holds the status `x`" from 2792; a compiled site carrying the authored word reaches them (`readback/status_word_test.go`).
- A creature picks its `time` row as it is seated, so a test that wants a status to change a time pick sets the sheet before the run opens.
- No knowledge-map entry: nothing here crosses a module seam.

## Mistaken

- none observed
