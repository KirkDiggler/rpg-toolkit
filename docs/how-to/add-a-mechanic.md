---
name: how to add a mechanic
description: Where a new D&D 5e mechanic goes - a status, a feature, or a combat ability - and how each is proved
updated: 2026-12-27
---

# How to add a mechanic

All work is in `rulebooks/dnd5e`. First decide what the mechanic is:

- **Something a creature is, for a while or until something ends it**
  (prone, blessed, raging, a monster's trait): a **status**. There is no
  conditions package and no `Apply(ctx, bus)`: a status is data.
- **Something a player or DM triggers** (Rage, Second Wind, Dash): a
  **feature** in `features/` or a **combat ability** in
  `combatabilities/`. If its use leaves the owner changed, it gives a
  status, returned as a value (`GivingAbility.ActivateGiving`).

## A rulebook status

1. **Write it as a Go value** in the family file it belongs to,
   `status/rulebook_<family>.go`, and add it to that family's list
   (`standardStatuses()`, `martialStatuses()`, ...), which `Rulebook()`
   concatenates. Its godoc names every way it departs from the 5e text.
2. **Name it** in `refs/statuses.go`: one accessor per status, minting
   `dnd5e:statuses:<id>`. `TestEveryRefNamesARulebookStatus` fails until
   the accessor and the status agree.
3. **Test it** with a suite beside the family
   (`status/rulebook_<family>_..._test.go`): give it through
   `status.RulebookGame()`, ask it what a roll asks, and assert the answer.
   Every claim in its godoc has a test.

A world's own status is not code: an author writes it in words on the
world's list, and `CompileStatus` compiles it. The words, the four agains
and worked examples are in
[the status README](../../rulebooks/dnd5e/status/README.md).

## Run tests and lint

From the repository root:

```bash
(
  cd rulebooks/dnd5e
  go test -race ./status/... ./refs/...
  golangci-lint run ./status/... ./refs/...
)
```

## When the mechanic affects an interaction

The courier (`rulebooks/dnd5e/resolution`) asks the statuses while it
resolves an attack, save or move. A status's own suite proves its answers;
a real-path scene in `resolution/` proves the courier asks. That module is
its own pull request.
