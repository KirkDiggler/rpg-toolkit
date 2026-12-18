# Run — 2026-12-17 — Conditions as built, second half

Slice [rpg-project#1865](https://github.com/KirkDiggler/rpg-project/issues/1865) of [rpg-project#1859](https://github.com/KirkDiggler/rpg-project/issues/1859). Base: `rpg-toolkit` `main` at [`1a0489b7`](https://github.com/KirkDiggler/rpg-toolkit/blob/1a0489b73f0595e3883f34ae9effafcbce8b8297).

## Shipped

- Three source-checked drawings and sections: how a condition is told before a roll and applied at it, how a spell names the condition it gives (with a table of the fourteen spells that give one), and a condition as data with the six wished files as the worked example; the page is whole — [component guide](../../docs/architecture/components/rulebook-dnd5e-conditions.md).
- The first half's lines about its drawings and tables, its header, and its list of words follow the second half — [what this is for](../../docs/architecture/components/rulebook-dnd5e-conditions.md#what-this-is-for).

## Found

- A yes-or-no answer is spelled three ways: a guard's `machine.Verdict`, a rule's `Applicability`, a row's `EffectState` — [verdict](https://github.com/KirkDiggler/rpg-toolkit/blob/1a0489b73f0595e3883f34ae9effafcbce8b8297/mechanics/effects/machine/guard.go#L9-L19), [applicability](https://github.com/KirkDiggler/rpg-toolkit/blob/1a0489b73f0595e3883f34ae9effafcbce8b8297/rulebooks/dnd5e/contributions/decision.go#L13-L23), [state](https://github.com/KirkDiggler/rpg-toolkit/blob/1a0489b73f0595e3883f34ae9effafcbce8b8297/rulebooks/dnd5e/contributions/effect.go#L81-L93).
- Only an attack is told before its roll; a save, an ability check, a move and Armor Class are never told — [attachEffects](https://github.com/KirkDiggler/rpg-toolkit/blob/1a0489b73f0595e3883f34ae9effafcbce8b8297/rulebooks/dnd5e/session/effects.go#L125-L146).
- Pack Tactics and Protection change an attack in their own handlers with no rule the telling can ask — [Pack Tactics](https://github.com/KirkDiggler/rpg-toolkit/blob/1a0489b73f0595e3883f34ae9effafcbce8b8297/rulebooks/dnd5e/conditions/trait_pack_tactics.go#L153), [Protection](https://github.com/KirkDiggler/rpg-toolkit/blob/1a0489b73f0595e3883f34ae9effafcbce8b8297/rulebooks/dnd5e/conditions/fighting_style_protection.go#L239).
- Shillelagh's effect is added by `CastDefinition` naming the spell, not by its table entry — [CastDefinition](https://github.com/KirkDiggler/rpg-toolkit/blob/1a0489b73f0595e3883f34ae9effafcbce8b8297/rulebooks/dnd5e/spells/cast.go#L977).
- A cast with a save gives at most one condition, only to the target — [newGatedCast](https://github.com/KirkDiggler/rpg-toolkit/blob/1a0489b73f0595e3883f34ae9effafcbce8b8297/rulebooks/dnd5e/resolution/action.go#L890-L922).
- The parameter that carries a cast's other party is named per condition: `source_id`, `target_id`, `caster_id` — [cast table](https://github.com/KirkDiggler/rpg-toolkit/blob/1a0489b73f0595e3883f34ae9effafcbce8b8297/rulebooks/dnd5e/spells/cast.go#L152-L248).
- The test that every cast condition has a display reads `Effects` only, so Guiding Bolt's on-hit condition is not checked by it — [test](https://github.com/KirkDiggler/rpg-toolkit/blob/1a0489b73f0595e3883f34ae9effafcbce8b8297/rulebooks/dnd5e/spells/catalog_coverage_test.go#L140-L152).
- A definition has no ref of its own; every one lands under the generic linked-effects ref — [BindDefinition](https://github.com/KirkDiggler/rpg-toolkit/blob/1a0489b73f0595e3883f34ae9effafcbce8b8297/rulebooks/dnd5e/conditions/definition_bind.go#L44).
- The authored format has no part kind for Armor Class or for ending on another part's use, no fact about two members, no dice amount by class level, and no word for whose turns a duration counts — [report](https://github.com/KirkDiggler/rpg-toolkit/blob/1a0489b73f0595e3883f34ae9effafcbce8b8297/rulebooks/dnd5e/conditions/testdata/wished/report.txt).
