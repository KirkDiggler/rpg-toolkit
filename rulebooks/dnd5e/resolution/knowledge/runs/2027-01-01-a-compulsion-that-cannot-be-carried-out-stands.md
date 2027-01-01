# Run: 2027-01-01: A compulsion that cannot be carried out stands

This run follows review 6586488666 on rpg-toolkit#3327 (m1 and item 7), on story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It touches the `rulebooks/dnd5e/resolution` module only.

## The wedge

Before this change, `Obey` returned a refused compulsion as an error. Session's compelled driver returns that error from `Driver.Act`, the encounter's `selectDecision` passes it up, and the verb fails.
- Every retry fails the same way, because the refusal is deterministic.
- The turn never ends, so the status never drains on its count. One bad status wedges the fight.
- `TestAFightWithACreatureWhoseCompulsionCannotBeCarriedOutGoesOn` reproduces it when the stand is turned back into an error: `end turn "hero": ... drive monster turns "wolf": act: resolution: invalid action definition: its compulsion is not filled ...`.

## The answer is resolution's

What a creature does when its compulsion cannot be carried out is part of what a compulsion means, so this package answers it.
- **The creature STANDS, told why.** `ObeyOutput.Refused` is an `ObeyRefusal{Cause, Why}`:
  - `Cause` is the held status (`ObeyInput.Source`);
  - `Why` is the refusal in words;
  - `Effects` is empty, no sheet changes, and `Resolved` is there to save as any verb's.
- **It follows the module's existing refusal idea:** `RefusedStep.Why` on check and death-save outputs. A refusal is data on the output, in words, for a reader to show and not to branch on. It is not a new sentinel.
- **A driver carries it** as `encounter.Pass{Cause: out.Refused.Cause, Why: out.Refused.Why}`. The encounter turns a Pass that names its cause into a stayed beat and ends the turn.
- **The arms are a map now** (`compelArms`), one per act. `TestEveryArmIsAnActTheRulebookNames` holds the map against the rulebook's set from the other side. The map is a variable, so a test can stand in for a rulebook act added before its arm.

## The line between a refusal and an error

**A refusal of the compulsion's SHAPE stands.** Each case is deterministic, so an error would wedge:
- a hole never filled (`refuseHoles`);
- a shape `status.Compelled.Check` refuses;
- an act with no arm here.

**A caller's mistake still fails the verb**, before any interaction opens:
- no input;
- no interaction;
- a machine already chosen;
- no Member;
- no Source, or a Source that is not a ref. A stand is told under its Source, and the encounter refuses a Pass whose cause is not a ref (`ErrNoCause`), so an invalid Source is now refused here by name. Before, only an empty `Source.ID` was.

Anything the act itself returns (the grovel's giving) also still fails the verb.

Both sides are tested: `TestACompulsionThatCannotBeObeyedIsRefusedInWords` and `TestACompulsionThatCannotBeCarriedOutStandsToldWhy` cover the stands, and `TestAnOrderNothingKnowsHowToObeyIsRefused` covers the errors.

## Where the refusal is told, and to whom

- **The host, always:** `ObeyOutput.Refused` is on the output every time, so the host can log the bad status and find it.
- **The story:** the stayed beat carries the member, the cause (the held status's ref) and the why.
  - Its audience is `audienceFor(subjectBeat, member)`. Today that is EVERY member: v1 sends a subject beat to everyone, and narrowing it to who perceives the member is #940.
  - So a player who cannot see the creature IS told today, like every stayed beat. That is the encounter's audience gap and is not changed here.
  - The test checks only that the hero, who sees the wolf, is told.
- **The creature's player:** a driven creature has none. A compelled player character's turn is not driven through `Driver.Act`. How it is told is session's item "a compelled player told why", and it is not verified here.

## No shipped compulsion moved

Every rulebook status's compulsion is still obeyed, and `obeyed` now also asserts `Refused` is nil. The data tests for Turned, Command's approach, flee and grovel are unchanged, and no record moves. The refusal table and the shape-space guard now assert a stand told why where they asserted an error.

## Other drivers that return an error from `Act`

I traced each one to where it returns an error. None is changed here; only the compulsion is fixed.
- **`session.compelledDriver`** (both turned and commanded come through it):
  - Obey's shape refusals are this change, once session reads `Refused`.
  - Its `compelledIntent` still errors (`ErrBadTurnOutcome`) on an imposed kind it cannot translate, two moves, a move with no directive, or a policy it does not walk. Each is deterministic for one Obey output, so it shares the hole. No shipped output reaches it.
  - Its `compulsionOn` errors are record, game and status reads: infrastructure, a real error.
- **`session.turnDriverSeam`** (a host's `TurnDriver`): the host's own error, or an intent type it does not know (`ErrBadTurnOutcome`). It shares the hole for a host bug, and the host owns it.
- **`encounter.TableDriver`** (a monster's authored table): `behavior.Pick` errors, `ErrBadAnswer`, and `IntentForAnswer` errors. An authored table that passes its compile and cannot be translated would share the hole. Not traced further here.
- **`encounter.BehaviorDriver`:** it delegates, and the encounter's behavior composition can error inside `selectDecision`. It shares the hole if such an error is deterministic. Not traced further here.
- **A search** has no driver of its own: it is an answer on a table or a behavior, so it is covered by the two above.
- **`session.behaviorDriver`** always errors, but it is a marker resolved to `BehaviorDriver` before wiring, and is never reached. **`encounter.RefusingDriver`** is the read path's driver and never drives a turn.

## Mutants

All 11 were killed (S1–S11):
- the stand returned as an error (the driven fight fails);
- Refused not carried to the output;
- the Source's validity skipped;
- holes not checked;
- Check not called;
- a missing arm not stood;
- a stand told under no cause;
- a stand told with no why;
- Member not required;
- the grovel arm gone;
- a good shape stood.
