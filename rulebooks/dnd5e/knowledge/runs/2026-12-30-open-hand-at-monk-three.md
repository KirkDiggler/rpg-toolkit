# Run — 2026-12-30 — Classes to level 3: the Way of the Open Hand at monk 3

This run is slice [rpg-project#2056](https://github.com/KirkDiggler/rpg-project/issues/2056) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It starts from `rpg-toolkit` `main` at [`d4fc24855`](https://github.com/KirkDiggler/rpg-toolkit/commit/d4fc24855) and touches the `rulebooks/dnd5e` module only. The twelve-class survey that found the gap is [on #1949](https://github.com/KirkDiggler/rpg-project/issues/1949#issuecomment-8246633117).

## Shipped

- The monk asks for a **Monastic Tradition** at monk 3: choice `monk-tradition`, with options Open Hand, Shadow and Four Elements (`classes/data.go`). Advancement narrows these to Open Hand, the only tradition with a row. ([rpg-project#2056](https://github.com/KirkDiggler/rpg-project/issues/2056))
- The Way of the Open Hand's row gives `open_hand_technique` at monk 3 (`classes/subclass_grant.go`). This is the Champion's road. ([rpg-project#2056](https://github.com/KirkDiggler/rpg-project/issues/2056))
- `refs.Statuses.OpenHandTechnique()`. `open_hand_technique` joins the martial family as a mark: a title and a detail, Again Ignore, no effect and no ending. ([rpg-project#2056](https://github.com/KirkDiggler/rpg-project/issues/2056))
- Tests cover every door:
  - `NextLevelRequirements` offers `[open-hand]`;
  - `Advance` requires the tradition, refuses Way of Shadow as not offered, and records Open Hand with the status's origin;
  - save and load keep both;
  - `status.View` shows the row with its words, nothing it does, and not inert.

  11 of 11 mutants were killed. ([rpg-project#2056](https://github.com/KirkDiggler/rpg-project/issues/2056))

- **Fix round (review 6571466065): the words say what is not in play.**
  - Open Hand Technique's detail, Flurry of Blows' description and Deflect Missiles' description now open with "Not yet implemented." followed by one sentence on what each will do. This is Blessing of the Trickster's convention. The sentence is deleted when the effects land.
  - `TestEveryMarkSaysWhetherItPlays` checks every rulebook status with no effect and no ending. Each must say it is not in play, unless it is named with its reader. Only `nimble_escape` is named today.
  - The features' empty-card list (`undescribedFeatures`) became `notInPlayFeatures`. Each entry must say it is not in play and names what lifts it: Deflect Missiles (toolkit#1992), Flurry of Blows (rpg-project#2060), and Blessing of the Trickster (the Stealth workflow).

  10 of 10 mutants were killed. ([rpg-toolkit#3226](https://github.com/KirkDiggler/rpg-toolkit/pull/3226))
- **Deflect Missiles is granted at monk 3**, from the class row, whatever the tradition. It is words only: its activation publishes events nothing consumes (toolkit#1992). ([rpg-toolkit#3226](https://github.com/KirkDiggler/rpg-toolkit/pull/3226))

## Decided

- **Open Hand Technique is a mark, not a special case.** Statuses are read live from the rulebook, so its effects join this same status once the fact they are heard on exists. A monk created now gains them with nothing to migrate. ([rpg-project#2056](https://github.com/KirkDiggler/rpg-project/issues/2056))
- **The monk's list is the three 2014 traditions.** This is the barbarian's shape, which lists Totem without rows. ([rpg-project#2056](https://github.com/KirkDiggler/rpg-project/issues/2056))

## Found

- **The first missing tool is Flurry of Blows itself.**
  - It is a feature with no definition, so the sheet shows its words only.
  - Resolution has no flurry action.
  - No attack fact names a flurry strike. `FacetOffHand` and `FacetOpportunity` are the pattern.

  Open Hand Technique's effects would be heard on that fact. ([rpg-project#2056](https://github.com/KirkDiggler/rpg-project/issues/2056))
- **Also missing for the technique:** a ki save DC number (8 + proficiency + Wisdom), and a "cannot take reactions" answer, since `Cannot.What` has no react. A push is a `Move` away from the giver, prone is `Apply`, and the save is `AskSave`. Those already exist. ([rpg-project#2056](https://github.com/KirkDiggler/rpg-project/issues/2056))
- **The empty-level test now builds its own class.** `TestALevelThatGrantsNothingIsStillALevel` used to search for a real class with nothing at level 3. It found monk 3, then the warlock, and both were gaps: in 2014 every class gains something at every level. The test now registers a class in `classes.ClassData` with no rows and advances it from 1 to 2. The entry is removed on cleanup. ([rpg-toolkit#3226](https://github.com/KirkDiggler/rpg-toolkit/pull/3226))

- **Main moved under this branch.** The martial arts die ([rpg-toolkit#3219](https://github.com/KirkDiggler/rpg-toolkit/pull/3219)) merged with a test that advanced a monk to 3 with no choice. Its `monkAt` now takes the Open Hand when level 3 asks for a tradition. ([rpg-project#2056](https://github.com/KirkDiggler/rpg-project/issues/2056))

## Mistaken

- **I moved the empty-level test to the warlock**, onto a second gap (Pact Boon), instead of asking whether any real class has an empty level. None does in 2014. The review caught it. ([rpg-toolkit#3226](https://github.com/KirkDiggler/rpg-toolkit/pull/3226))
- **I wrote Open Hand Technique's detail as a working feature.** "A mark is not inert" held for the engine, but the sheet's words read as a benefit the monk does not get. The review caught it, and the mark test now fails on that wording. ([rpg-toolkit#3226](https://github.com/KirkDiggler/rpg-toolkit/pull/3226))

- I first wrote a `monkAtTwo` helper. One already existed in `advance_test.go`, and the compiler caught the duplicate. The test file now builds on it. ([rpg-project#2056](https://github.com/KirkDiggler/rpg-project/issues/2056))
