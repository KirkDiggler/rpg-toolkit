# Run — 2026-12-08 — a row tests what he noted about the one a moment names

Slice S5a of the one-door plan, part of [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583), slice [rpg-project#1590](https://github.com/KirkDiggler/rpg-project/issues/1590).

## Shipped

- `When.Noted Name` (omitted when zero) and `Facts.NotedAbout []string`: a row's condition holds when a topic the host handed matches the name, literal or whole-name pattern. `Validate` counts it as one condition and checks the name as `fact`'s is checked.
- `NotedSuite` in `noted_test.go`.

## Decided

- The module carries a name and asks the facts it was handed. Who "the one the moment is about" is, and what a topic means, are the host's; nothing handed, or nobody named, holds nothing (and a `not` over it holds), as `number` does.
- `NotedAbout` is `[]string`, not `[]Name`: handed facts are plain spellings, as `Known` and `Statuses` are; `Name` is the condition's.
- `holds` reads `number` and `noted` through one helper, to stay under the complexity bound.

## Found

- The pinned "names no condition" sentence lists every condition word, so it gained `noted` (one existing test line edited, as `number` did before).
- Downstream, the castle content hash moves, as it did for `Host`.

## Mistaken

- none observed
