# Run: 2027-01-01: An ally's roll is no offer

This run follows the session review on rpg-toolkit#3211 (review 6587444357, item 4), on story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It touches the `rulebooks/dnd5e/resolution` module only.

## The false alarm, found by name

When a party member rolled a door's check, session showed the bard: "Cutting Words offers Cutting Words: <the offer's sentence>: Depends on whether the one rolling is within 60 feet of you".

**The rule already in the leaf is the one wanted:** a When that one KNOWN fact refuses does not apply, whatever else is missing (`mechanics/effects/when.go`, `When.judge`: "One facet that is refused makes it DoesNotApply whatever is unknown"). So in a fight's world, an ally's roll was already silent: `roller_ally` is known yes, and Cutting Words wants no. No facet needs to be ordered before another.

**The defect was that `roller_ally` was UNKNOWN.** A door's check (`MakeCheck`), its resume, a death save, a save roll and a skill roll install no world (`installTruth(ctx, nil, cast, nil)`). Every stance is unknown there, and resolution by design never guesses a side from membership (`authoritativeStance`).
- With `roller_ally` missing beside `within_60ft`, the When Depends, and the courier refuses it in words.
- The why names `within_60ft` only because it is the last missing facet in sorted order.
- An ally's roll and an enemy's roll were told the same refusal.

## The rule, in one sentence

An offer that any fact the world KNOWS excludes does not exist, and nothing is told of it. An offer that no known fact excludes, but that reads a fact the world cannot give, is refused and told to its holder. An offer its holder cannot pay (a spent reaction, no uses left) is never put and never told.

This holds for every facet kind: which facets silence an offer is decided by what the call knows, not by the facet's name. What this change adds is a way for a worldless roll to KNOW the stance.

## What is shipped

**Each worldless roll takes `Live LiveWorld`:** `CheckInput`, `CheckResumeInput`, `SkillRollInput`, `SaveRollInput` and `DeathSaveInput`.
- It is the encounter the roll is made in, lent as `Input.Live` is lent to `Resolve`, with no room.
- It answers who is whose ally, sight and voice. Distance stays unknown, because a check still installs no room (v1's answer, in `MakeCheck`'s doc).
- Nil lends nothing, exactly as before. **No record in this module moves.**

**Lent:**
- **An ally's check is no offer.** Nothing is asked and nothing is refused.
- **An enemy's or a neutral's check near the bard** is refused and told: "Depends on whether the one rolling is within 60 feet of you", as a worldless check told it before.
- **A neutral is no ally**, so its roll is treated as an enemy's, as it was (the 2026-12-31 run; Kirk has not ruled neutrals out).

**In a fight's world, unchanged:**
- an ally's attack roll is silent;
- an enemy's out of range is silent (a known fact excludes it);
- a bard with no reaction is never asked (`TestAnOfferTheBardCannotPayIsNeverPut`).

The brief expected the last two to be told refusals. They were never told with a world: only a MISSING fact is told.

## What session must do

- **Lend the encounter** to each worldless roll that it stages from one: `CheckInput.Live` (and `CheckResumeInput.Live`), `DeathSaveInput.Live`, `SaveRollInput.Live` and `SkillRollInput.Live`, set to the loaded encounter the verb holds.
- **Fix the test that pins the false alarm.** `TestAnUnlockTellsTheBardItsCuttingWordsCouldNotHear` (rpg-toolkit#3211, `session/cutting_words_refused_test.go`) has the bard's party member roll, and pins the refusal. Once session lends the encounter, an ally's check tells nothing. The test should flip to "an ally's unlock tells the bard nothing", and an enemy's roll should keep the told refusal.

## Findings, not changed here

- **The refusal's words** are `RefusedStep.Words()`: "<Title> <Step>: <Why>". The Step is the offer in words (`status.SayDo`: "offers <Label>: <Says>"). So the name reads twice ("Cutting Words offers Cutting Words") and the offer's whole sentence is pasted in. It is the offer's `Says`, not the feature's `Detail`.
  - The module already has a shorter shape: "<Name>: <Why>", used when there is no step (an ending, or a quiet status's refusal).
  - Whether a player-facing refusal should say only the name and the reason is a call for Kirk's words. It is not reworded here.
- **`SaveRollOutput` and `SkillRollOutput` carry no `Refused`.** A bystander's refusal on a standalone save or skill roll is dropped, told to no one. That is fail-silent where `CheckOutput` and `DeathSaveOutput` tell it. This is a gap for a follow-up.

## Mutants

All 8 were killed (L1–L8):
- the lent encounter never installed;
- each of the five doors not lending it;
- the stance never read;
- an ally read as not an ally.
