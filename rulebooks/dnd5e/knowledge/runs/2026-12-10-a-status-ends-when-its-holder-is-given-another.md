# Run — 2026-12-10 — A status ends when its holder is given another, by name

Slice: step 4 of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670), slice issue [rpg-project#1675](https://github.com/KirkDiggler/rpg-project/issues/1675). Low level only: nothing is wired through the session or rpg-api.

## Shipped

- A part kind `end_when_given` (`{given: <id>}`) and a beat `condition_given`, made from `ConditionAppliedTopic`; the subject is the entity the condition was given to, and the guard reads the fact `given.condition`. The ending reason is `given_<id>`.
- An author's maintenance word `ends_when_given: <id>`, beside `ends_on`; several allowed, and beside a count of rounds or turns. A status that writes only this ending has the end the compile rule asks for.
- Five stories under `status/testdata/stories/` (the curse and the blessing, the blessing first, one holder only, kept through a save and a load, a rulebook condition).

## Decided

- The identity of "which one was given" is the id on a site status's origin (`site:statuses:<id>`), because every site status lands as the same carrier condition (`linked-effects`); for any other condition it is the id of its ref, which is the id `conditions.StatusNames` lists.
- A status cannot wait for its own id: one giving is two events (coordinator, then recipient), and the ending parts sit on the coordinator, so the second event would end the status that was just given. A second giving of the same status is what `again` is for.
- The name need not exist where the status is compiled.

## Found

- The bus hands each publish a snapshot of its subscribers, and a held record's parts subscribe while the sheet handles the giving, so a status never hears the giving that holds it, and hears only what is given after it is held.

## Mistaken

- None.
