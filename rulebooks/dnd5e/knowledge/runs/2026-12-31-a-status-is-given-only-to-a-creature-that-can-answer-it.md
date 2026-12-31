# Run — 2026-12-31 — Classes to level 3: a status is given only to a creature that can answer it

Slice [rpg-project#2072](https://github.com/KirkDiggler/rpg-project/issues/2072) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), the rulebook piece the [give-time rests-on](https://github.com/KirkDiggler/rpg-project/issues/2072#issuecomment-8254777844) splits first. It answers review 6574154948 of [rpg-toolkit#3260](https://github.com/KirkDiggler/rpg-toolkit/pull/3260). Base: `main` 624566e18. Module `rulebooks/dnd5e` only.

## Shipped

- **One table** (`status/holder_facts.go`). `askedWith` says, for every sheet question, the facts it is asked with and whether the holder's numbers fill it.
  - Sight joins it, with no facts and no numbers.
  - Can joins it, with `what` alone.
  - Three things read the table:
    - `Game.Check` (what an effect may be narrowed by);
    - `QuestionFacts` (what an asker puts on the question);
    - `Holdable` (what a creature must say to hold the status).
  - `ReadSheet` builds its armor class and speed facts with `QuestionFacts`. Resolution's askers move onto it in resolution's PR.
- **Can**, the reviewer's rule: an effect on Can whose when admits one of the five whats a sheet asks (move, act, notice, see, speak), names no what, or names a hole, carries only `what`. A door told apart by its own what (unequip) carries that door's facts, and Shillelagh passes.
- **Dice or a damage type on speed** is refused at `Check`, not at the read.
- **`Holdable(st, SheetFacts)`** and **`ErrCannotHold`**: every effect of `st` on a sheet question must be answerable by this sheet. Each fact its when reads must be said, and each number its steps read must be the sheet's or `st`'s given ones. The refusal names the status, the effect, the question and what is missing.
- **`AnyoneCanHold(st)`** is `Holdable` for the least a sheet says: a monster's stat block, with armored unsaid, six modifiers, proficiency and no levels.
- **The rulebook's own door:** a thing's `give` (`features.GiveStatus`) refuses, where the thing is written, a status not every creature can hold. Unarmored Movement is refused, naming armored. Dodging passes.
- **What a monster says of armored:** it stays unsaid. A stat block names a number, not a loadout. A status narrowed by armored is therefore not given to a monster at all.

## Found

- **The tie is now one table, not two lists.** The test lists every row by hand (`sheetRows`), so dropping any row (Sight, Appearance and the rest) turns it red. The second alternative of a when is pinned too.
- **The give doors are many.** `Game.Give` does not know the holder, and the landing is mechanics' `Held.Give/Take`:
  - about 10 sites in resolution;
  - 2 in session (plus probes);
  - 3 here.
  - They are split: resolution's courier doors call `Holdable` next; session's two doors and `CheckContent` (a site's `apply_status`) come after.
  - The class rows give each class's own status to that class's character, and are not wired here.
- **Consumers at this rulebook** (probe against main's resolution, session and encounter):
  - Resolution's `TestCheckNoticeSuite` builds a world status `keen` that narrows sight by ability, to pin the read-time refusal. Its game now refuses it at `Check`, so at resolution's next bump the fixture moves out of the game, the way #3260's `picky` did.
  - The rest of resolution's reds are its pin's known title fixtures, which rpg-toolkit#3262 places.
  - Encounter: no new reds.
  - Session main does not build against rulebook main (an older pin), so it was read instead: no session or launch fixture narrows a sheet question by a fact.
- **Mutants**, each tried and restored, all killed:
  - dropping the Sight row; dropping the Appearance row;
  - binding every Can when; binding no Can when that names no what; ignoring a hole what;
  - checking only the first when alternative;
  - `Holdable` skipping facts; `Holdable` skipping numbers;
  - `QuestionFacts` saying an unsaid fact;
  - the speed-dice check emptied;
  - `ReadSheet` asking speed or armor class with no facts;
  - the thing's door not calling `AnyoneCanHold`.

## Second round: the give sites cannot drift

- **A guard, not a list.** `TestEveryGivingAsksWhetherItsHolderCanHoldIt` parses every function in this module, skipping the nested modules, which carry their own guards. Each function that calls `Game.Give` with a `GiveInput` must call `Holdable` or `AnyoneCanHold`, or be named in `notAsked` with its reason. A new giving that asks neither turns it red, and so does a `notAsked` entry no giving needs. `notAsked` holds three:
  - `status.(*Game).load`: **LoadHeld's decision.** A load is not a giving. A saved status is read back as it was given, holdable or not, and a read that cannot answer it is the reader's to refuse. What a refusing turn start does is resolution's call (rpg-project#2072).
  - `character.giveStatuses`: the class, subclass, fighting-style and race rows. `TestEveryRowsStatusIsHoldableByTheCharacterItIsGivenTo` sweeps every class and subclass at levels 1–20, every style, and every race and subrace. It needed `classes.Subclasses(class)`.
  - `monsters.mustGive`: the catalog. `TestEveryCatalogMonsterCanHoldWhatItHolds` checks every monster against its own `SheetFacts`.
- **The truer shape, named, not built.** The single door that knows the holder is the sheet's own landing: a character or monster holding a status by asking `Holdable` with its own `SheetFacts`. Play does not land statuses there. The courier lands them on `status.Held` (mechanics' `Held.Give/Take`), and the sheet takes them back on write-back. So each module keeps one helper and its AST guard, and this module's helper is `Holdable` itself.
- **The race's part has words** (#3262's M1): the first line of every speed breakdown is titled `SheetSpeedTitle`, "Walking speed", by `SpeedOf`, not by a caller.
- **Mutants**, each tried and restored, all killed:
  - the thing's door without `AnyoneCanHold` (killed by the guard and the door test);
  - a goblin made holding `unarmored_movement` (killed by the catalog sweep);
  - the row sweep's sheet without the class level (killed at monk 2);
  - the base part untitled.
