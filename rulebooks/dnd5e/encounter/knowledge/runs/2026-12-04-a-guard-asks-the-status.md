# Run — 2026-12-04 — a routine's guard asks whether the creature holds a status

Slice, rest of [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561) (the machine guard vocabulary), of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458).

## What evaluates a guard

A routine's `when` is a `machine.Guard` judged by `mind/machine`, a separate module; its leaves are fact names read through a vocabulary the ENCOUNTER builds (`machineVocabulary`, `addGuardFacts`) and a word table the encounter owns (`MachineWords`). So a new guard word is an encounter change: no second way of knowing a creature's statuses was added, the reader asks `factsFor`, the facts a table's `status` condition reads (the sheet seam).

## Shipped

- Guard word `status:<id>` (a prefix fact, spelt as its neighbours `fact:`, `noted:` are, `{ fact: { name: status:drunk, op: eq, value: true } }`): `statusPrefix`, `SlotStatus`, the `machineConditionWords` entry, `MachineStatus`, and its reader in `addGuardFacts` — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- An id the site does not declare is refused at the transition's `when` path with the ids that exist (`statusGuards`), case-exact.
- The machine's raw JSON refusal for a word a guard does not read is now an author's sentence naming the word and the words that exist (`unknownGuardWordSentence`), with a hint for `status`.
- The read-back says it ("X has the status `drunk`", and "does not have" when asked false).

## Decided

- The compact `states:` block is not a live surface for bindings (refused as "not imported"), so `guardOf` was left alone.
- The label says "has the status" rather than "holds": the words table's own test forbids the jargon "hold" in labels.
- Existing pins edited because a new word enters the table, each a mechanical entry for the new word: the fixed-arguments list, the one-sample-per-word maps (two), and the labels map.

## Found

- No new field on any compiled type, so `castleContentHash` and the committed pictures did not move.

## Mistaken

- none observed
