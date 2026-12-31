# Run — 2026-12-31 — the Assassin at rogue 3

This run is [rpg-project#2065](https://github.com/KirkDiggler/rpg-project/issues/2065), part of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It starts from `rpg-toolkit` `main` at [`6275f1f91`](https://github.com/KirkDiggler/rpg-toolkit/commit/6275f1f91) and touches the `rulebooks/dnd5e` module only. The archetype was picked, with reasons, in the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2065#issuecomment-8249586697).

## Shipped

- **The Assassin's row at rogue 3:** `assassin_bonus_proficiencies` and `assassinate`, each a mark whose words begin "Not yet implemented." Because the Assassin now has a row, rogue 3 offers it, holds back the Thief and the Arcane Trickster, and requires an archetype. ([rpg-project#2065](https://github.com/KirkDiggler/rpg-project/issues/2065))
- **Advance, save and load** hold the archetype, and its two statuses are saved with the Assassin as their origin. The reloaded sheet's rows say each one is not in play yet. ([rpg-project#2065](https://github.com/KirkDiggler/rpg-project/issues/2065))

## Decided

- **The Assassin over the Thief.** None of the three archetypes has a level-3 feature that plays from existing tools alone. The Assassin's needs are the closest to built and the most reusable:
  - a "has not taken a turn" fact, which encounter's turn clock nearly holds;
  - surprise, which encounter already computes at formation;
  - a "hit is a critical" answer, which paralyzed and unconscious need too;
  - advancement applying proficiencies.

  The Thief's needs are further away: an object interaction priced in a fight, and vertical movement. ([rpg-project#2065](https://github.com/KirkDiggler/rpg-project/issues/2065#issuecomment-8249586697))
- **Marks, not a refusing feature.** Both features are passive, so there is no press to refuse. Bonus Proficiencies is a mark because the row cannot grant the two kits: Advance refuses a level whose row grants proficiencies. ([rpg-project#2068](https://github.com/KirkDiggler/rpg-project/issues/2068))

## Found

- **Encounter computes surprise and never consumes it.** It records who is surprised at formation (`FormInput.Surprised`, on the `bubble-formed` beat), and the beat's comment says a surprised creature loses its first turn. Nothing makes that happen, and no rule can read it. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **`CritRange` cannot say "a hit is a critical".** A natural roll in the range also hits, so setting the range wide would turn misses into hits. ([rpg-project#2067](https://github.com/KirkDiggler/rpg-project/issues/2067))
- **Thieves' tools already work in encounter's `Unlock`, but `Unlock` has no action price.** A bonus-action version for Fast Hands would change nothing. ([rpg-project#2065](https://github.com/KirkDiggler/rpg-project/issues/2065#issuecomment-8249586697))
- **Measured against main with replace probes:**
  - the requirement matrix (12 classes × levels 1–3, with each subclass's grants): only the rogue changes;
  - resolution's suite: identical at base and head, 1,998 pass. The 9 `TestMartialArtsDieSuite` cases that fail on main fail at both.

  ([rpg-project#2065](https://github.com/KirkDiggler/rpg-project/issues/2065))

## Mistaken

- **My first mutant runner counted a build failure as a kill.** The proficiency mutant did not compile, so its "killed" meant nothing. Rerun so that it compiles, it is killed by the row test and the two Advance tests. ([rpg-project#2065](https://github.com/KirkDiggler/rpg-project/issues/2065))
