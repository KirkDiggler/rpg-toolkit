---
name: rulebooks/dnd5e conditions
description: Where the conditions went
updated: 2026-12-27
confidence: a pointer; the statuses page carries the proof
---

# Conditions

There is no conditions package. A condition of the rules (prone, poisoned,
blinded) is a rulebook status: a Go value in `rulebooks/dnd5e/status/`,
named `dnd5e:statuses:<id>` by `refs.Statuses`, given, held, saved and
loaded like every other status. The `conditions`, `effects` and
`monstertraits` packages, their registry, descriptors and part library, and
the condition events (`ConditionApplied`, `ConditionRemoved` and the rest)
were deleted with
[#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136).

A saved sheet that still carries the old `conditions` key is refused by a
strict load, naming the first entry, and dropped with a warning by a
lenient one.

Read [Statuses](rulebook-dnd5e-status-effects.md) for what a status is,
where one lives and what a giving is.
