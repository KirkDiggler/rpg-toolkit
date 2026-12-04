# Run — 2026-12-05 — the status pass, authoring: a site's thing names a status and carries it

Slice [rpg-project#1551](https://github.com/KirkDiggler/rpg-project/issues/1551) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at `6af5b160`.

One line per entry.

## Shipped

- A custom item whose `lets` entry says `give: { status: <id>, until: { rounds: N } }` compiles with the named status's block under `give.defined`, the same bytes a line's `apply_status` carries — [rpg-project#1551](https://github.com/KirkDiggler/rpg-project/issues/1551).

## Decided

- The copy is made once, in `customItemsOf`, from the site's compiled statuses; every place a thing is carried reads that one output, so no place has its own way — [rpg-project#1551](https://github.com/KirkDiggler/rpg-project/issues/1551).
- A thing's `until` is judged by `untilDefects`, which `(*grammar).until` now calls too, so a line and a thing are told one sentence per mistake — [rpg-project#1551](https://github.com/KirkDiggler/rpg-project/issues/1551).
- `defined` is refused whether or not the `give` names a status, in one sentence true of both — [rpg-project#1551](https://github.com/KirkDiggler/rpg-project/issues/1551).
- A `give` with no `status` is not read: its `until` and every other word stay the rules' to judge — [rpg-project#1551](https://github.com/KirkDiggler/rpg-project/issues/1551).

## Found

- Nothing in this module lists or complains of a declared status that no line gives, so the test for "a thing-only status is not listed as unused" has no reader and is left out — [rpg-project#1551](https://github.com/KirkDiggler/rpg-project/issues/1551).
- The read-back never reads inside `lets`, so no sentence says what a thing gives or for how long; that test is left out — [rpg-project#1551](https://github.com/KirkDiggler/rpg-project/issues/1551).
- `readback/statuses.go` says a status is "a status effect a line's row can give", which a thing naming it makes incomplete; left alone, outside the issue's files — [rpg-project#1551](https://github.com/KirkDiggler/rpg-project/issues/1551).

## Mistaken

- The code was written before the tests were run against it; the tests were seen to fail by setting the four source files back to `origin/main` and running them, then re-applying — [rpg-project#1551](https://github.com/KirkDiggler/rpg-project/issues/1551).
