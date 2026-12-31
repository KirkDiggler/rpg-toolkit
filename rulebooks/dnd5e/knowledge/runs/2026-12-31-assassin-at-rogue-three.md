# Run — 2026-12-31 — the Assassin at rogue 3

This run is [rpg-project#2065](https://github.com/KirkDiggler/rpg-project/issues/2065), part of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It starts from `rpg-toolkit` `main` at [`6275f1f91`](https://github.com/KirkDiggler/rpg-toolkit/commit/6275f1f91) and touches the `rulebooks/dnd5e` module only. The archetype was picked, with reasons, in the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2065#issuecomment-8249586697).

## Shipped

- **The Assassin's row at rogue 3:** the disguise kit and the poisoner's kit (Bonus Proficiencies, applied by Advance), and `assassinate`, a mark whose words begin "Not yet implemented." Because the Assassin now has a row, rogue 3 offers it, holds back the Thief and the Arcane Trickster, and requires an archetype. ([rpg-project#2065](https://github.com/KirkDiggler/rpg-project/issues/2065))
- **Advance, save and load** hold the archetype and both kits, and `assassinate` is saved with the Assassin as its origin. The reloaded sheet's row says it is not in play yet. The proficiency matrix (every class made new, saved, loaded and advanced to 3) moves only at rogue 3, by the two kits. ([rpg-project#2065](https://github.com/KirkDiggler/rpg-project/issues/2065))

## Decided

- **The Assassin over the Thief.** None of the three archetypes has a level-3 feature that plays from existing tools alone. The Assassin's needs are the closest to built and the most reusable:
  - a "has not taken a turn" fact, which encounter's turn clock nearly holds;
  - surprise, which encounter already computes at formation;
  - advancement applying proficiencies.

  The Thief's needs are further away: a Use an Object action (an object interaction itself is priced: a weapon draw spends the turn's free interaction, a further draw the action, `character/equip_price.go`), a price on `Unlock`, and vertical movement. ([rpg-project#2065](https://github.com/KirkDiggler/rpg-project/issues/2065#issuecomment-8249586697))
- **A mark, not a refusing feature.** Assassinate is passive, so there is no press to refuse. ([rpg-project#2065](https://github.com/KirkDiggler/rpg-project/issues/2065))
- **Bonus Proficiencies is the row's two kits, not a mark.** The branch first made it a mark, because Advance refused a level whose row granted proficiencies. Once rpg-toolkit#3246 had Advance apply a row's proficiencies, the row grants the disguise kit and the poisoner's kit, and the `assassin_bonus_proficiencies` status is deleted. No saved fixture held it, and characters are made new until beta. ([rpg-project#2068](https://github.com/KirkDiggler/rpg-project/issues/2068))
- **A kit already held is held once, said rather than built.** A Charlatan Assassin (the background gives the disguise kit) gains only the poisoner's kit, and the level is not refused. 2014's "choose another" is not offered; `TestACharlatanAssassinHoldsTheDisguiseKitOnce` pins what happens today. ([rpg-project#2077](https://github.com/KirkDiggler/rpg-project/issues/2077))

## Found

- **Encounter computes surprise and never consumes it.** It records who is surprised at formation (`FormInput.Surprised`, on the `bubble-formed` beat), and the beat's comment says a surprised creature loses its first turn. Nothing makes that happen, and no rule can read it. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **"A hit is a critical" already exists:** resolution settles `Critical = Hit && face >= CritFrom` (`resolution/strike_status.go:501`), and only a natural 20 always hits, so a crit range from 2 makes every hit a critical without turning a miss into a hit. Assassinate's critical half needs only surprise a rule can read. ([rpg-project#2067](https://github.com/KirkDiggler/rpg-project/issues/2067))
- **Thieves' tools already work in encounter's `Unlock`, but `Unlock` has no action price.** A bonus-action version for Fast Hands would change nothing. ([rpg-project#2065](https://github.com/KirkDiggler/rpg-project/issues/2065#issuecomment-8249586697))
- **Main's proficiency tests advanced a rogue to 3 with no archetype, and the merge broke them.** rpg-toolkit#3246 landed while no archetype was offered, and its tests put a test-only Assassin row on the class. Merged here, rogue 3 requires an archetype, so they failed. They now take the Assassin and use its real row. ([rpg-project#2068](https://github.com/KirkDiggler/rpg-project/issues/2068))
- **Measured against main with replace probes:**
  - the requirement matrix (12 classes × levels 1–3, with each subclass's grants): only the rogue changes;
  - resolution's suite, with a replace to rulebook main at `024163c28` and then to this branch: identical, 1,996 pass. The 11 that fail on main (`TestMartialArtsDieSuite` and `TestFailClosedStepSuite`) fail at both.

  ([rpg-project#2065](https://github.com/KirkDiggler/rpg-project/issues/2065))

## Mistaken

- **The survey wrote "`CritRange` cannot say a hit is a critical" from a read, not a run.** It was false: the review ran `crit_from: 2` against AC 12 (faces 2 and 5 miss with no crit, 9, 12 and 15 hit and crit). The claim had gone into a code comment, `docs/status.md` and this record. The mechanism: a survey claim that says "X cannot" gets one probe before it is written anywhere. ([rpg-toolkit#3241](https://github.com/KirkDiggler/rpg-toolkit/pull/3241))
- **My first mutant runner counted a build failure as a kill.** The proficiency mutant did not compile, so its "killed" meant nothing. Rerun so that it compiles, it is killed by the row test and the two Advance tests. ([rpg-project#2065](https://github.com/KirkDiggler/rpg-project/issues/2065))
