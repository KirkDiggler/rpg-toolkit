# Run — 2026-12-10 — The rulebook's Poisoned, in code, from the parts a status is made of

Slice: step 10 of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670), slice issue [rpg-project#1693](https://github.com/KirkDiggler/rpg-project/issues/1693). Low level only.

## Shipped

- `conditions/poisoned.go`: Poisoned as a `namedLinkedDescriptor`, registered, from three fixed parts: disadvantage on its holder's attacks (`attack`, `by_holder`), disadvantage on its holder's ability checks, and `end_when_given` `antidote` ending its own attachment. It holds no length and no rest ending; its giver's coordinator parts say how long.
- The bench gives a rulebook condition BY ITS REF through a real application (`givesCondition`, with `forTurns` and `untilARest` as the giver's length).
- Stories: `poisoned_and_its_turns_run_out`, `poisoned_and_its_cure`, `poisoned_kept_through_save`.

## Decided

- The cure ends only the recipient's attachment (`EndAttachment`), as Blessed's rest does: a cure given to one member of a shared giving must not cure the others. The giving's coordinator therefore carries `until_empty` (as a spell's maintenance does), so the giving ends when its last member has left; the story tells that as its own ending line.
- Poisoned is retained across a long rest by itself: the registry's long-rest table says so.

## Found

- Registering it moved five registry-wide tables (a fixture per registered ref): `action_bearing_test`, `applied_twice_test`, `ref_contract_test`, `long_rest_registry_test`; each gained a Poisoned row. Nothing outside this module reads or counts the registry in a way registration changes.

## Mistaken

- None.
