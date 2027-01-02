# Run — 2027-01-02 — a creature stands, and here is why

This run builds the encounter's part of Kirk's ruling 26a for story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It is one named answer the encounter accepts from any creature's turn: "this creature stands, and here is why", with a sentence for the table and a diagnostic for the host. Real faults still fail loudly. It starts from `main` at `8576cea84` and touches the `rulebooks/dnd5e/encounter` module only. It adds no clock, tick or timer.

## The problem

A driver whose turn hits a problem that repeats returns an error from `Act`. `selectDecision` passes it up, so the verb fails, every retry fails the same way, and the fight is wedged. Resolution fixed one case (rpg-toolkit#3328, `ObeyOutput.Refused`).

## The shape: `Pass` grows `Diagnostic`

**Why `Pass` and not a named decision beside it.**
- A `Pass` that names its cause was already the told stand: a stayed beat with Cause and Why, and the turn ends.
- The ruling adds only the host's half. A second intent would tell the same stayed beat by a second road.
- Session's compulsion refusal already returns `Pass{Cause, Why}`, so it gains one field and no new vocabulary.

**Why the full version keeps it.**
- Per-watcher telling (rpg-toolkit#940) narrows the stayed beat's audience. The diagnostic is already told to nobody.
- A richer host channel later (structured diagnostics, a logger capability) reads the same host-only entry.
- A stand that should be told differently per cause is already keyed by Cause.

**The rules.**
- A `Diagnostic` with no `Cause`, or no `Why`, is a stand the table cannot be told. It aborts the verb with `ErrNoCause`.
- A `Pass` without a `Diagnostic` is byte-identical to before.

## Where the host's diagnostic goes

`BeatStandDiagnostic` (`stand_diagnostic`) is one record entry appended after the stayed beat, with an empty audience: no player's story holds it. It carries `member`, `cause` and `diagnostic`.

This is the seam the encounter already gives the host for what players must not read. The behaviour records (`behavior_config`, `behavior_decision`, `behavior_work`) are written the same way ("GM/debug records, not facts"), and `Encounter.ReadRecord` is the host's read. The encounter keeps no logger.

## The classification (the heart of this)

Conservative: when unsure, a fault.

**`TableDriver.Act`:**

| error | class | why |
|---|---|---|
| `behavior.Pick` nil input | FAULT | unreachable; a caller bug |
| `Method.Check` | FAULT | the driver passes none; a bug if it fires |
| judge error (`ErrBadTable`) | FAULT | the same sentinel also wraps a die that rolled out of range (`selection.ErrBadRoll`); not provably shape |
| `ErrSilent`, mapped to `ErrBadAnswer` (no pick) | FAULT | unreachable for `time` (an empty table holds); a guard against a nil dereference |
| weighs nothing (`ErrBadTable`) | FAULT | unreachable for `time` (it holds) |
| `ErrNoDie` (no roller) | FAULT | configuration; pinned by "a table driver with no dice" |
| `selection.Draw` error | FAULT | the dice |
| `IntentForAnswer` `ErrBadAnswer` (an answer with no word it can translate under `time`) | **SHAPE**: stands, told | a deterministic property of the row; the same words every turn |
| `IntentForAnswer` `ErrNilInput` | FAULT | unreachable |

**`BehaviorDriver`:** its `Act` returns no error (it delegates). The delegated path in `selectDecision`:

| error | class | why |
|---|---|---|
| a `Delegated` with a `Pick` (`ErrBadIntent`) | FAULT | a driver bug |
| `landMoment`: the machine refused the beat, a reader failed, a landed outcome failed, `ErrNoRoller` | FAULT | readers and outcomes reach the store and the host |
| `IntentForAnswer` `ErrBadAnswer` | **SHAPE**: stands, told | as above |
| `workFor`: completion shape, `StateOf` | FAULT | the composer's own state |

**`RefusingDriver`** stays a FAULT by design: a world never meant to be played.

**Where the one shape can come from.** Every door refuses such a row (`validateTable`; the behaviour runtime's own checks), so it arrives only as a blob past them, or from a word the dialect gains without a translation.

**Two more things a stand does.**
- It drops the pick: nothing is told as answered, and the entry's words stay the host's.
- On the delegated path the machine has already stepped. That is kept: the creature took its turn and could not act on it.

## Tests

In `stand_test.go` and `stand_internal_test.go`, red at `main` with the wedge itself (`drive monster turns "goblin": act: table driver "goblin": "flee" under time`):

1. **A table that cannot translate, round after round:**
   - the turn ends, and it is back to alice;
   - the table reads exactly `{stayed, goblin, encounter:turn:unworkable, "it stands, unable to work out what to do"}`;
   - nothing is told as answered;
   - the host's record holds `table driver "goblin": its "time" table, entry 0: "flee" under time cannot be carried out`, with an empty audience, once per turn;
   - alice's story never holds it.
2. **The composition's half** (internal; a composer holding the row swapped in after seating), over two world rounds: stands, told, with the host's diagnostic each round.
3. **A fault still fails:** a store that cannot be read, and a table driver with no dice.
4. **A stand the table cannot be told** (no cause, or no sentence) aborts with `ErrNoCause`.
5. **Any driver's stand** (a compulsion's words) is told to the table and the host.
6. **The classification as a value:** `ErrBadAnswer` stands; a store error, `ErrNoRoller` and `ErrBadIntent` do not.

Every existing test is unchanged and green, the castle transcript and the replay records included.

## What session must do

- `compelledDriver`: on `ObeyOutput.Refused`, return `encounter.Pass{Cause: Refused.Cause, Why: Refused.Told, Diagnostic: Refused.Diagnostic}` instead of logging the diagnostic itself.
- Add `encounter.BeatStandDiagnostic` to `recordOnly` (`act_family.go`), or `TestEveryBeatHasAFamily` refuses the beat.
- Log the diagnostic. After a verb, read the new record entries tagged `stand_diagnostic` (session already reads `ReadRecord` in `record.go` and `move.go`) and log member, cause and diagnostic. Its record stream already carries them to a GM read.
- Classify its own drivers the same way: `compelledIntent`'s `ErrBadTurnOutcome` and `turnDriverSeam`. Each returns the stand for a deterministic shape, and fails for a fault.

## Not verified

- No session run: session's half is not written.
- The stand's cause (`encounter:turn:unworkable`) is a ref in the stayed beat, as every stayed beat's cause is. The plain words are in Why.
