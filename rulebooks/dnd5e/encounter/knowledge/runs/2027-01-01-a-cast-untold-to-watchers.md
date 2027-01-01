# Run — 2027-01-01 — a cast's untold target

This run builds Kirk's ruling 22a for story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949): when a cast catches a creature the caster cannot perceive, the deed lands and the telling leaves it out. It is the first slice of rpg-toolkit#940 (per-watcher telling). It starts from `main` at `fd1c94e98` and touches the `rulebooks/dnd5e/encounter` module only.

## Shipped

- **`CastTargetResult.Untold`.** The caller's word for "the caster did not perceive this target". Resolution's `Unperceived` is sampled for the caster when it casts.
- **The deed lands as for any target.** `landAttack` gains `untold`.
  - The aggression law turns the pair.
  - The blow lands.
  - `struckBy` is set.
  - The `attacked` testimony lands on the target alone, and only when it is a witness, which is the same rule any target has.
  - Every other witness is left out, the caster included, because holding "alice attacked the ghoul" names a creature nobody is told of.
- **The telling leaves it out.**
  - The cast beat names and counts the told targets only. With every target untold, it is the beat of a cast that caught nobody, the shape an empty area cast already has: the caster still cast.
  - An untold target's save and results are appended after every told beat (concentration's included), with a fixed audience of the target alone. So what anyone else is told keeps the seqs, order, payloads and audiences of a cast without it.
- **The record keeps the truth.** The untold train is in the record and loads with it. It is a telling, not a deletion.
- **Untold carries only a save and results.** A miss, a ward or an attack roll is the caster's own roll against the target, and is refused together with `Untold` before anything is appended.

## The untold target itself

- It is told its own save and damage.
- Those beats name the caster and the spell, as every beat does pre-v1.
- It is told the public cast beat, which does not name it.
- Its mind holds the attack when it saw the caster.
- A player target's controller reads this in its own story. A monster has no controller, so its train is read by nobody but the record.
- Per-watcher telling would also narrow the caster's name for a target that does not perceive her.

## Tests

`untold_test.go`, red at `main` for the stated reasons:

1. A neutral ghoul caught untold:
   - its faction turns;
   - it holds the attack;
   - no watcher holds a deed of the cast;
   - every watcher is told the cast beat alone, naming nobody;
   - its own train is told to it alone, and the record keeps all three beats.
2. A cast with an untold ghoul and a told scout reads, to alice, bob and the scout, exactly as a cast on the scout alone: seqs, at, audiences, tags and payloads, with only the fresh entry id differing.
3. Every target untold reads, to every watcher, exactly as a cast that caught nobody.
4. The untold target is told the cast beat naming the told target, the told target's train, and then its own train.
5. The record keeps the untold train across a save and load.
6. Untold with a miss, a ward or an attack is refused, and nothing is appended.
7. A told target's deed lands on every witness, the caster included, as before.

Existing tests: one shape pin moved. `TestRecordCastClosedShapes` lists `CastTargetResult`'s fields, and now includes `Untold`. Every other test in the module, the replay record tests and the cast payload pins included, is unchanged and green. A cast with no untold target takes the same path: the untold list is empty, and no beat has a fixed audience.

## Leaks found, not fixed (what rpg-toolkit#940 owes after this slice)

A probe of test 1's scene shows bob's story after the cast as cast, stance, bubble-formed and tick:

1. **The stance beat.** `{"between":["ghouls","party"],"cause":"attacked by alice"}` is told to everyone, publicly, by R3's own words. It names the faction, not the creature.
2. **The fight a hostile cast forms.** `bubble-formed` lists `["alice","bob","ghoul"]`, which names the untold ghoul in the same verb. After that, every turn beat of the ghoul tells it.
3. **The seq gap.** The told beats run 11, then 14: the untold train sits in 12–13. Gaps already happen (unseen steps, record-only table steps), but one right after a cast is an inference. A per-viewer sequence is #940's.
4. **The boom.** A damaging cast makes one sound at the caster's cell however many it hurt. With every target untold, the boom comes with a cast told as catching nobody.
5. **A drop.** `noticeDown` after the cast tells a target dropped to zero to everyone.
6. **Later beats.** These come from session and resolution, not this verb:
   - its status ending (a status-ended result or a lapse);
   - its flight under a compulsion cause (moved beats naming the spell, to those who see the step);
   - its death.
7. **Concentration.** An untold target's concentration check or break, carried on the cast, is told to everyone and names it.
8. **`RecordCastOutput.Seqs`.** It lists the untold train's seqs. Session discards it today.
9. **Pre-existing.** A witness keeps an actor's latest deed only. On a multi-target cast, a later target's landing replaces a witness's earlier one, so a caught witness may hold "attacked the scout" rather than its own attack. This is true at `main`.

## How per-watcher telling keeps this

`Untold` stays the caller's word for "the caster did not perceive it". #940 changes `audienceFor` and this verb's two audiences:

- the untold train goes from the target alone to the target and those who perceive it;
- the cast beat goes from told-only to per watcher.

The split of told from untold, the train's place at the end, and the deed's landing are what that change reads. None of it is thrown away.

## What resolution and session must do

- **Resolution** already gives each target `Unperceived` (v0.118.2+) for casts that declare affects. Its record input must carry it through as the target's untold word. Follow-up 4 of rpg-toolkit#3311 stands: `Unperceived` is sampled only for affects casts.
- **Session** builds `RecordCast` from the truth, `Targets`, never `CasterTold()`: `CastTargetResult{..., Untold: target.Unperceived}`, at `cast.go:562` and `:754`. With that, #3311's hard condition is met.
