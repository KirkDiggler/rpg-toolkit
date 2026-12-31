# Run — 2026-12-31 — Classes to level 3: a status is given only to a creature that can answer it

Slice [rpg-project#2072](https://github.com/KirkDiggler/rpg-project/issues/2072) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), the rulebook piece the [give-time rests-on](https://github.com/KirkDiggler/rpg-project/issues/2072#issuecomment-8254777844) splits first. It answers review 6574154948 of [rpg-toolkit#3260](https://github.com/KirkDiggler/rpg-toolkit/pull/3260). Branched from `main` 624566e18 (#3260); the fix round merges `main` 25e4635b7 (#3263, #3251, #3259). Module `rulebooks/dnd5e` only.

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

## Fix round (review 6574623846)

- **I1: a can with no when was unbound.** `Holdable` bound a when-less effect on every sheet question but Can. A when-less can answers every what a sheet asks, so one reading `monk_level` passed `Check`, `Holdable` and `AnyoneCanHold`, and then refused every sheet read. It is bound now. `TestACanWithNoWhenIsBound` was red before the fix, and nothing pinned the line until then.
- **M2: an assertion that could not fail.** "armored" is inside "unarmored_movement". The thing's door test now pins both refusals word for word, and adds the Defense style, which reads armored and nothing else. A least sheet saying armored "no" now turns it red.
- **M3: the guard read the argument, not the call.** A giving is now any call to a method `Give` with one argument, whatever that argument is. It counts as asked only when its result is assigned to a name and `Holdable` or `AnyoneCanHold` reads that same name.
  - A variable `GiveInput`, a helper's result, and an ask about another status are all red now (each tried in a scratch function).
  - Said plainly in the guard, what it cannot see: a giving through a function value (`f := g.Give`). An ask through a copied name reads as unasked: a false red, never a false green.
- **M4:** `QuestionFacts` builds the facts of armor class and speed. The other questions are built by their askers, carrying nothing the table does not list. The doc now says so.
- **M5:** the base above is the branch point, and the merge is named.
- **What is left** is written on rpg-project#2072:
  - the load, the one door that is not a giving: an unholdable saved status would load inert, with that reason;
  - per-holder at a refusing turn start.
  - For resolution's PR: question numbers from `SheetFacts.Numbers` (M1).
