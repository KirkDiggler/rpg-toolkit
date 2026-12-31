# Run — 2026-12-31 — A step is told to who sees it land

PR 1 of [rpg-project#2076](https://github.com/KirkDiggler/rpg-project/issues/2076): the encounter rule. It is the use case of [rpg-toolkit#940](https://github.com/KirkDiggler/rpg-toolkit/issues/940), which was ruled "do it". Base: `main` at [`b2f76fa69`](https://github.com/KirkDiggler/rpg-toolkit/commit/b2f76fa69).

## Shipped

- `Encounter.stepWitnesses`: the `moved` beat goes to the mover and to each member whose sight reaches the mover at the step's destination. It reads `placedSightReach`, the one sight answer that deeds, relocations and prop sightings already read. So a sight area, a blinded member (sight 0) and a won sneak verdict all screen a step the way they screen a sighting. `frontierAudience` then narrows what is left, as before.
- `crossesInto` is the one crossing test. The sneak judgement rolls on it. `undecidedWatchers` reads it, read-only, so a step that carries a sneaker into a watcher's zone is not told to that watcher before the roll that decides it. If the sneaker won, the watcher was never a witness. If the sneaker lost, the watcher's own `sighted` beat tells it where the sneaker stands.

## Decided

The operator may overturn these. They are the lead's picks on the [issue](https://github.com/KirkDiggler/rpg-project/issues/2076#issuecomment-8255451359):

- **The beat is narrowed now.**
- **Witnesses are taken at the destination.** A "before" audience would leak the cell the mover vanished into.
- **A non-witness gets nothing.** Telling it "something moved" belongs to hearing.
- **Testimony is not this audience.** You do not hide from anyone who can see you, so a watcher that sees gets the full beat. A guard who tells the others is giving testimony, not widening this audience.

## Found

- **Audit:** an in-process hook compared each `moved` beat's old audience (frontier only) with its new one, across the whole module suite.
  - 1,866 beats were the same and 14,257 were narrowed. Every new audience was a subset of the old one.
  - 594 tests write a `moved` beat. In 303 of them every beat is byte-identical: these are the scenes where everyone sees everyone. In the other 291, someone could not see a step.
  - Four tests asserted a beat a non-witness had been told, and now pin what a witness is told:
    - `TestVaultChase`: the goblin's ten steps; alice in the vault sees two of them, and the record keeps all ten.
    - `TestConcealLawSuite/TestAWitnessedCrossingKeepsTheWatcherReceiving`: the watchers first walk to where their sight reaches the vault door, so the frontier is the only thing left screening.
    - `TestRetentionSuite/TestVerbBeatsSurviveTheVerb`: a sealed watcher is told no step.
    - `TestMadKingTheReservesComeIntoTheGatehouse`: reads the run from the record, not the hero's story.
- **Monster minds are unchanged.** Deciders read perception holdings, never the per-viewer story; `Story()` is the host's read alone. The MonsterTurn suite is green, including six of its tests whose audiences narrowed.
- **Cost:** one sight reach per moved beat. Interleaved against main (`-benchtime 3x -count 3`, twice): `GarrisonWalkLine/open` is about 5% slower (main 445/410 ms, head 468/430 ms per round) and allocates 2.5% more bytes. `GarrisonMove` is unchanged within noise.
- **Mutants, each tried and restored:**
  - reach ignored: killed;
  - undecided ignored: killed;
  - the no-passive skip dropped: killed;
  - the frontier dropped: killed;
  - **the mover clause dropped: survives.** It is equivalent today, because sight reaches the observer's own cell at distance 0, even blind, and no veil blocks a zero-length lane. The clause stays as the stated law ("the actor hears its own", #940), so it does not hang on geometry. `TestABlindedMoverHearsItsOwnSteps` pins the behaviour.

## Integration list (not in this PR)

- PR 2, `session`: the act a recipient folds from its own story now lacks the steps it did not see. The projection that keeps a ghost at the last cell seen comes from testimony and is unchanged; confirm the session suite at the bump.
- PR 3, rpg-api and web: a client that animates a walk from `moved` beats animates only the steps its player saw.
