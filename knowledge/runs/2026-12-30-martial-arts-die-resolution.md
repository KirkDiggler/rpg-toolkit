# Run — 2026-12-30 — the Martial Arts die, resolution half

Base: `main` at `d88492b38`, with `e72302b06` (#3220, `rulebooks/dnd5e` only) merged in.

Issue [rpg-project#2036](https://github.com/KirkDiggler/rpg-project/issues/2036) (and [rpg-project#2053](https://github.com/KirkDiggler/rpg-project/issues/2053)). The rulebook half is [#3219](https://github.com/KirkDiggler/rpg-toolkit/pull/3219) (`rulebooks/dnd5e` v0.337.22).

## Shipped

- `wieldedAttack` sets the primary damage to `use.DamageDice(own)`. A monk weapon rolls the Martial Arts die or its own, whichever is higher, in both the projection and the strike.
- `status_facts.go` reads `weapons.IsMonkWeapon` and no longer works the rule out inline.
- A status that reads a number its holder does not have (`status.ErrNoNumber`) refuses only the attack it answers. The refusal is in the player's words and is the same for the projection and the strike.
- The projection's main-hand equipment line comes from the wielded attacks (#2053).
- The pin moves to v0.337.22, and the `become` row is dropped.

## Decided

- The player's words keep the rulebook's own words for the number (`no number called "monk_level"`). The rulebook's sentinel does not carry the number's name as a field, so "needs a monk level" would mean parsing text from another module.
- A hand whose attack is refused shows no damage line.
- An empty hand still shows no line, as on the sheet.

## Found

- The resolution suite has two `heavy_hand` sites, and the new suite adds a third. They are test fixtures, not a shared shape.
- The narrow mutant the closure review named belongs to the rulebook: two statuses agree on `Dice` and the second also carries an at-least die, which can be refused as a conflict. It is not fixed here.

## Mistaken

- I expected the monk's Dexterity modifier to be +2 from DEX 15. The human +1 makes it 16, so the modifier is +3. The first run caught it.
