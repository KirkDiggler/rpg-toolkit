# Run — 2027-01-01 — a level's answers are judged together

Part of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), call 20a, ruled by Kirk ([comment 8288915759](https://github.com/KirkDiggler/rpg-project/issues/1949#issuecomment-8288915759)): at bard 3, Expertise may name a skill the College of Lore gives at the same level. Base: `rpg-toolkit` `main` at [`1cac9e453`](https://github.com/KirkDiggler/rpg-toolkit/commit/1cac9e453).

## Shipped

- **Expertise is judged over the sheet the rest of the level leaves** (`expertiseRefusal`, `Character.levelGain`). That sheet is the class's row, the chosen subclass's row, and the level's other answers, built by the applier `Advance` uses (`gainOf`). Before this, it was judged against the sheet from before the level, so a bard could not name one of Lore's three new skills ([proficiency_gain.go](../../character/proficiency_gain.go)).
- **`Advance` applies the same gain it judged** (`levelGain`), so the judge and the sheet cannot disagree ([advance.go](../../character/advance.go)).
- **Creation goes through the same judge.** `compileSkills` leaves expertise out, then `ToCharacter` judges the expertise over it and applies it. `validateExpertiseSelections` is deleted ([draft.go](../../character/draft.go)).

## Decided

- **Special to expertise, not a general "judge the set".** Expertise is the one answer that reads another answer's proficiency.
  - Judging it over the level's result is order-free by construction: nothing reads expertise, so no dependency can loop.
  - The subclass pick was already judged with the level: its questions, grants and spell exclusions use the level's chosen subclass (`levelSubclass`).
  - No other check reads a same-level grant today. `checkNothingAlreadyProficient` is against the sheet before the level, which is right: a choice names something new.

  ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949))
- **An expertise never rests on itself.** The sheet it is judged over carries no expertise, so a skill only the expertise names is "not proficient" ([level_answers_together_test.go](../../character/level_answers_together_test.go)).
- **Creation is level 1 by the same methods.** It already judged expertise over the whole draft (race, background, class, in any order; rpg-toolkit#1555). It now also refuses one skill named twice, in the level's words; before, creation took it silently ([level_answers_together_test.go](../../character/level_answers_together_test.go)).

## Found

- **The Expertise question offers no options.** `ExpertiseRequirement` is an id, a count and a label ("Choose 2 skills for expertise"). So before Lore is answered it offers nothing, and after it offers nothing either. A client draws the skills itself, and cannot know Lore's picks until they are answered. Kirk's ruling wants unavailable options shown greyed with a reason and the engine answering "proficient?". The follow-up is for the Expertise question to carry every skill, each marked by the engine. Which skills are proficient is known from the sheet and the level's rows. A skill that only a same-level question could give needs the level's answers so far, which `NextLevelRequirements` does not take ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).
- **Rows granting a skill at the level count.** No row gives a skill at bard 3, so a test stands the rows in ([level_answers_together_test.go](../../character/level_answers_together_test.go)).
- **Every class ladder 1–3 is identical**, main against head (`ProficiencyMatrixSuite.ladder`, every class, whole `Data` minus timestamps). The intended change is not on a ladder: its bard stops at 2 (the second-level spell gap, rpg-project#1951) ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).

## Mistaken

- **A first test case left Lore's three skills empty** and got the empty-answer refusal, not the expertise one. It now leaves that answer out entirely ([level_answers_together_test.go](../../character/level_answers_together_test.go)).
