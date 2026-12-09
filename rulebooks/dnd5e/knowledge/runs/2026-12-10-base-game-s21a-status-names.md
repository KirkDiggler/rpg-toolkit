# Run — 2026-12-10 — S21a the names (rules half)

Slice [rpg-project#1654](https://github.com/KirkDiggler/rpg-project/issues/1654). Base: `rpg-toolkit` `main` at `4277e9b8`.

## Shipped

- `conditions.StatusNames()`: every registered condition's id and display name, sorted, minus the `linked-effects` carrier — a read of the registry, not a second list. Production files changed: 1, `conditions/registry.go`.

## Found

- 39 names are readable: baned, blade_ward, blessed, brutal_critical, commanded, disengaging, divine_favor, dodging, faerie_fire, fighting_style_* (six), guided, guiding_bolt, helped, hidden, immunity, improved_critical, inspired, martial_arts, nimble_escape, opportunity_attack, pack_tactics, prone, raging, reckless_attack, resistance, sanctuary, sanctuary_immune, shield_of_faith, shillelagh, sneak_attack, true_strike, unarmored_defense, undead_fortitude, vicious_mockery, vulnerability.
- `poisoned`, `frightened` and the other standard conditions (blinded, charmed, deafened, grappled, incapacitated, invisible, paralyzed, petrified, restrained, stunned, exhaustion) are refs only and are not in the list.

## Mistaken

- none observed.
