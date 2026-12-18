# Run — 2026-12-17 — Conditions as built, first half

Slice [rpg-project#1862](https://github.com/KirkDiggler/rpg-project/issues/1862) of [rpg-project#1859](https://github.com/KirkDiggler/rpg-project/issues/1859). Base: `rpg-toolkit` `main` at [`23999e9c`](https://github.com/KirkDiggler/rpg-toolkit/commit/23999e9cf35dce9f11c889ba849b8dc32a356453).

## Shipped

- Three source-checked drawings of how a condition is written, where it hooks into the rolls, and what a roll carries, with a table of all 42 registry entries — [component guide](../../docs/architecture/components/rulebook-dnd5e-conditions.md).
- The statuses guide links to the conditions guide — [statuses and effects](../../docs/architecture/components/rulebook-dnd5e-status-effects.md#further-reading).

## Found

- The stage constants are typed by `chain.Stage` from `core/chain` and the part kinds by `generic.KindName` from `mechanics/effects`; the draw tool's constants box reads only constants declared beside their type, so both are drawn as notes — [stages](https://github.com/KirkDiggler/rpg-toolkit/blob/23999e9cf35dce9f11c889ba849b8dc32a356453/rulebooks/dnd5e/combat/stages.go#L17-L32).
- Combat ending is spelled three ways: `combat ended` in the hand-written types, `combat_ended` in Raging's recipe, `combat_end` for concentration — [Raging](https://github.com/KirkDiggler/rpg-toolkit/blob/23999e9cf35dce9f11c889ba849b8dc32a356453/rulebooks/dnd5e/conditions/raging_definition.go#L99), [Shillelagh](https://github.com/KirkDiggler/rpg-toolkit/blob/23999e9cf35dce9f11c889ba849b8dc32a356453/rulebooks/dnd5e/conditions/shillelagh.go#L127), [concentration](https://github.com/KirkDiggler/rpg-toolkit/blob/23999e9cf35dce9f11c889ba849b8dc32a356453/rulebooks/dnd5e/conditions/end_reasons.go#L16).
- A part adds attack advantage at `StageFeatures`; a hand-written condition adds its attack advantage or disadvantage at `StageConditions` — [part](https://github.com/KirkDiggler/rpg-toolkit/blob/23999e9cf35dce9f11c889ba849b8dc32a356453/rulebooks/dnd5e/effects/attack_advantage.go#L161), [hand-written](https://github.com/KirkDiggler/rpg-toolkit/blob/23999e9cf35dce9f11c889ba849b8dc32a356453/rulebooks/dnd5e/conditions/target_held.go#L454).
- The comment on `PostAttackRollChain` names a Shield spell condition as its subscriber; no registered condition subscribes to it — [comment](https://github.com/KirkDiggler/rpg-toolkit/blob/23999e9cf35dce9f11c889ba849b8dc32a356453/rulebooks/dnd5e/events/events.go#L1239-L1253).
- Undead Fortitude rolls its saving throw and discards the result; no code in `rulebooks/` outside tests publishes the `DamageReceivedTopic` it waits for, and its tests publish on `DamageChain`, which it does not subscribe to, so they never reach the save — [handler](https://github.com/KirkDiggler/rpg-toolkit/blob/23999e9cf35dce9f11c889ba849b8dc32a356453/rulebooks/dnd5e/conditions/trait_undead_fortitude.go#L136-L176), [tests](https://github.com/KirkDiggler/rpg-toolkit/blob/23999e9cf35dce9f11c889ba849b8dc32a356453/rulebooks/dnd5e/conditions/trait_undead_fortitude_test.go#L62-L104).
- No part kind attaches to seven of the twelve chains, and `PostHitChain` has no condition subscriber at all — [kind table](https://github.com/KirkDiggler/rpg-toolkit/blob/23999e9cf35dce9f11c889ba849b8dc32a356453/rulebooks/dnd5e/effects/kinds.go#L63-L86).
