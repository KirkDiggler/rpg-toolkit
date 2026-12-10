# Run — 2026-12-10 — A status ends a number of its holder's turns after its holder is given another

Slice: step 5 of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670), slice issue [rpg-project#1678](https://github.com/KirkDiggler/rpg-project/issues/1678). Low level only: nothing is wired through the session or rpg-api. Built on `end_when_given` (rpg-project#1675) and the duration part (rpg-project#1673).

## Shipped

- A part kind `end_after_given` (`{given: <id>, turns: <1 to 1000>}`) with three states: `waiting`, `counting`, `ended`. It is one recipe, built from what the part machine already offers; `mechanics/effects` is unchanged.
- An author's maintenance word `ends_after_given: { status: <id>, turns: <n> }`, beside `ends_on`, `ends_when_given` and a giver's count of turns. A table row holding a new place of two words (`status`, `turns`).
- Five stories under `status/testdata/stories/`: four turns after coffee, the coffee never comes, a second cup changes nothing, kept through a save and a load (waiting and counting), Drunk composed.

## Decided

- It waits on the same beat, the same selector and the same guard fact as `end_when_given`, so it hears only what is given after it is held, and only its own holder.
- A second giving while it counts changes nothing: the `counting` state has no transition on the giving beat. One giving is two events (coordinator, then recipient) and the part hears both; the second finds it already counting.
- Its count is its own: it is reported in a new `PartInfo.AfterGiven`, never in `Duration`, so `MaintenanceInfo` and its "maintainer turn ends remaining" line do not count it. Its "left" says "since its holder was given <name>".
- Its reason is `after_given_<id>`, so the ending says which count ran out.
- Part keys: the first is `after-given`, a later one `after-given-2`, and so on. When a status has two counts, `conditions.sayParts` names each left by its part key (that is pinned by an older test), so a story reads `after-given: ...` and `turns: ...`.
- The self-naming refusal is one helper for both words.

## Found

- The story bench joined several "left" texts with a space and one closing full stop; with two counts that ran two sentences together. It now joins them with a full stop and a space; no existing story has two counts.

## Mistaken

- None.
