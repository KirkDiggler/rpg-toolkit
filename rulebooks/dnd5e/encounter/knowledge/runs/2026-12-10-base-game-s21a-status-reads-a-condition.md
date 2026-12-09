# Run — 2026-12-10 — S21a the status word reads a rulebook condition (encounter half)

Slice [rpg-project#1654](https://github.com/KirkDiggler/rpg-project/issues/1654), ruling 37 on rpg-project#851. Base: `rpg-toolkit` `main` at `4277e9b8`.

## Shipped

- `dungeonspec.ConditionNames` (id to display name) reaches `LoadInput`, `SingleRoomDecodeInput`, `CompileSingleRoomInput` and `readback.OfInput` as an input; nil is today — [rpg-project#1654](https://github.com/KirkDiggler/rpg-project/issues/1654).
- A guard's `status:<id>` and a row's `status: <id>` read a condition by id; a misspelt id is refused with the nearest names (edit distance at most 2, at most three); a site status may not take a condition's id; `apply_status` and `give` still name only the site's own statuses.
- The read-back says a condition by its name with its id beside it.
- Production files changed: 8.

## Decided

- The nearest-names helper is one small Levenshtein in `statuses.go`; with no near name the sentence says the rules' conditions are readable by id too — our wording.
- The read-back says "has the status “Blessed” (`blessed`)", name plus id; a site's own status is still said by its id (pinned). Our wording; the brief wrote the name alone.
- The v2 dialect (`Decode`/`Validate`) is not given the names: single-room documents only (version 3 and up), where the status word lives.

## Found

- Every pinned test the brief names passes unchanged (they load with no names). The castle's content hash and the reference sites' goldens do not move, with the names given or not (`TestTheNamesChangeNothingForASiteThatReadsNone`).
- The builder of the read-back is built with a nil spec in internal tests; the new lookup tolerates it.

## Mistaken

- none observed.
