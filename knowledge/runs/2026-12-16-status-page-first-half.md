# Run — 2026-12-16 — Statuses and effects, first half as built

Slice [rpg-project#1806](https://github.com/KirkDiggler/rpg-project/issues/1806) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`09a54e6a`](https://github.com/KirkDiggler/rpg-toolkit/commit/09a54e6a451f539c43f8e35dc73a680ed8621d84).

## Shipped

- Four source-checked drawings and a first half built around purpose, shapes, one filled-in part, names, giving and clocks; the second half is preserved — [component guide](../../docs/architecture/components/rulebook-dnd5e-status-effects.md).
- Constants boxes render a named scalar and its selected typed constants from source, including explicit and conversion-typed declarations and omitted expressions; code-backed headers identify their types and examples mark their values — [draw guide](../../docs/architecture/draw/README.md).

## Decided

- The lead authorized a separate constants-box change so a named scalar with typed constants can be shown as code without inventing fields; the rejected option was to make `effects.Taken` a dashed note — [rpg-project#1806](https://github.com/KirkDiggler/rpg-project/issues/1806).

## Found

- A hit's concentration follow-up cannot suspend the hit: the contest request does not opt into nested pauses — [base request](https://github.com/KirkDiggler/rpg-toolkit/blob/09a54e6a451f539c43f8e35dc73a680ed8621d84/rulebooks/dnd5e/resolution/strike.go#L1103-L1116).
- Twelve standard condition refs have no descriptor; Warding Flare and Wrath of the Storm nevertheless check Incapacitated — [base refs](https://github.com/KirkDiggler/rpg-toolkit/blob/09a54e6a451f539c43f8e35dc73a680ed8621d84/rulebooks/dnd5e/refs/conditions.go#L90-L103).
- Two givers of one kept status produce independent givings and their maximum-hit-point bonuses add — [existing behavior test](https://github.com/KirkDiggler/rpg-toolkit/blob/09a54e6a451f539c43f8e35dc73a680ed8621d84/rulebooks/dnd5e/session/kept_status_test.go#L493-L526).
- Remaking a giving for a changed set can cap a retained character's hit points between removal and redelivery — [base condition removal](https://github.com/KirkDiggler/rpg-toolkit/blob/09a54e6a451f539c43f8e35dc73a680ed8621d84/rulebooks/dnd5e/character/character.go#L1772-L1785).
- Adjacent grants from one creature and state can group across state entries with disjoint receivers because the grouping has no entry identifier — [base grouping](https://github.com/KirkDiggler/rpg-toolkit/blob/09a54e6a451f539c43f8e35dc73a680ed8621d84/rulebooks/dnd5e/session/statuses.go#L957-L995).
- The site loader's top-level `statusWords` list is separate from the status compiler table — [base loader](https://github.com/KirkDiggler/rpg-toolkit/blob/09a54e6a451f539c43f8e35dc73a680ed8621d84/rulebooks/dnd5e/encounter/dungeonspec/statuses.go#L73).
- Free roam does not announce the holder's turn; next-turn endings and turn-end saves cannot happen there — [rpg-project#1803](https://github.com/KirkDiggler/rpg-project/issues/1803).
- The retained half misses `ConditionGivenEvent` for attachment-free givings/restarts and the two released round-count words; it still describes giving as an applied-record-only path — [base giving output](https://github.com/KirkDiggler/rpg-toolkit/blob/09a54e6a451f539c43f8e35dc73a680ed8621d84/rulebooks/dnd5e/resolution/give_status.go#L216-L240).
- The retained half says ordinary hit saves and resulting endings are not told; the base has both the saved and ended handoffs — [session regression](https://github.com/KirkDiggler/rpg-toolkit/blob/09a54e6a451f539c43f8e35dc73a680ed8621d84/rulebooks/dnd5e/session/a_song_a_hit_may_break_test.go#L111-L146).

## Mistaken

- Review caught two edges that claimed the wrong source: the `Taken` values are carried in the part's parameters, and sheet holding readers ask the holding provider; both anchors are corrected and the page keeps its proofs with the relevant sections — [component guide](../../docs/architecture/components/rulebook-dnd5e-status-effects.md).
- The first port used the turn-count reason for the round count; the source distinguishes `rounds_after_given_` from `after_given_` — [base recipe](https://github.com/KirkDiggler/rpg-toolkit/blob/09a54e6a451f539c43f8e35dc73a680ed8621d84/rulebooks/dnd5e/effects/end_after_given_part.go#L70-L106).
