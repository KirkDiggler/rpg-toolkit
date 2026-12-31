# Run — 2026-12-31 — Classes to level 3: a blow from the drop starts the fight

This is the deed-path fix for the finding in [rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066): a swing from the drop started no fight at all. It follows the ruling of [rpg-project#785](https://github.com/KirkDiggler/rpg-project/issues/785) R3: "the deed lands on the world clock, the fight forms inside the deed, then the world is charged its round: the swinger gets the first blow for free, the surprise flag records who was caught." The picks are in [the lead's comment](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555). This PR touches the `rulebooks/dnd5e/encounter` module only.

## Shipped

- **A blow is a contact.** A recorded swing engages the attacker and its target whether or not the target saw it coming. That covers a hit and a miss; a cast keeps its old path (review round, below). It happens after the blow and before the world is charged its round. `deedBlow` carries the pair into the one formation: trigger.go's drop arm forms when the pair is the blow's, which is the "attacking from here counting as initiation" that `contactDrop` named. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
- **One formation, not two.** A blow that turns a neutral pair hands its contact to the turning's own formation (`formOnStance`). The fight that forms therefore holds both the struck target and everyone the turning brought face to face. A pair that was already hostile forms by the same door from `landAttack`. Who is surprised is read once, from current view. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
- **The two finding tests from rpg-toolkit#3265 flipped.** In both the hostile and the neutral case, the start now says `{alice: false, goblin: true}`. The BothWays test is unchanged. ([gap](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255418428))

## Decided

- **No new verb.** The fight forms in `landAttack`/`formOnStance`, and there is no `Initiate`. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
- **A miss forms the fight.** This is inference, not R3's words: R3 says "the deed", and the aggression law (`hostileIntent`) counts an attack roll as hostile whether it hits or misses. OutcomeMissed lands the same deed, so it forms the same fight. A probe pins this. ([#785](https://github.com/KirkDiggler/rpg-project/issues/785))

## Found

Each probe below is a test in `drop_blow_test.go`.

- **A blow that kills outright starts nothing.** The struck target is out of contact, so no pair forms. The swinger stays on the world clock, and nobody is told a start. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
- **Range does not matter.** A blow from the tomb's mouth, far outside the goblin's torchlight, starts the same fight with the goblin caught. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
- **The struck goblin's allies:**
  - An ally who noticed nothing stays out, on the world clock. `pullInWatchers` follows opposed links only, and the ally never saw the swinger. It joins later by contact, and it is never marked surprised.
  - An ally who did notice the swinger (a neutral camp the blow turned) comes in with the fight, not caught.
  ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
- **A fight already running anywhere is joined, never started.** The policy is one fight per encounter, so a blow from the drop near a fight running elsewhere brings its pair into that fight as stragglers. A straggler is never surprised. The same holds for a swinger who is already fighting and strikes an unaware creature outside the fight: the creature joins her fight without being caught. For the Assassin, this means an opener is surprise-free whenever any fight is running in the encounter. That is a consequence of the joiner rule, and this PR does not change it. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
- **A target that already sees the swinger behaves as it did before.** The hostile pair in view is already fighting, and there is no second start. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
- **The castle's gate guard now stays in the fight (first round; see the review round).** In the subtest "a guard that never saw the hero", the hero spears gate-1 from hiding. That blow is now contact, so gate-1 is in the fight, caught. In the fight he still never sees the hero and never leaves the gatehouse. But his fight table paces the gatehouse rather than walking back beneath the gate, so the old claim "he holds the crossing" no longer holds. The subtest is re-aimed to its own claim, "never hunts what he never saw", and the change is named here as castle fight content for a call, not a choice made in this PR. ([#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **A blind swing at a neutral creature that sees the swinger marks the SWINGER surprised.** The blow turns the pair, the goblin sees an enemy and the fight forms. Surprise is read from current view, and the swinger's view holds nobody. The same test passes on main's encounter, so this is the old verdict and this PR does not change it. Whether a creature who chose to attack can be caught by the fight its own blow started is a call; a blow-aware verdict would exempt the attacker. Session cannot reach it today, because Attack needs sight. ([#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **A blow costs one more contact question.** The fight's formation asks who is in contact once. The first round said "only for a blow made off a fight", and that was false: every swing inside a running fight paid it too (+8% on the in-fight swing, per the review). A guard now skips the formation when the pair already shares the one fight, and a test pins the in-fight swing at main's count. The concentration train's count moved by one; the gated cast's is back to main's, since casts are out. Two beat-sequence tests now read `bubble-formed` after a blow struck through a wall. ([#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **Mutants.** Eight were tried and restored, and all eight were killed:
  - the hostile pair's own formation dropped;
  - the drop arm ignoring the blow;
  - the blow's contact not added;
  - the turning formed without the blow;
  - the pair read one way only;
  - the deed forming twice;
  - classify handed no blow;
  - every pair taken for the blow's.
  ([#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))

## Review round ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3269#pullrequestreview-6575813359))

- **Blocker, held for Kirk.** The deed path breaks #836 R4 A: speared from hiding, gate-1 stays on the turn clock pacing, the crossing stands open, and the fight never ends because neither side perceives the other. Dropping "he holds the crossing" weakened the test, and that assertion is restored (red at this head). No rule ends a fight because nobody perceives an opponent: `dissolveBubble` has four causes (decision, emptied, defeat, stance), and the stance step-back is about opposition. The same never-ending fight already happens on main when a foe hides for good (the pursuit subtest ends on turns). Keeping both rulings needs a new ending rule or a castle content change, so it is a question for Kirk, not built. ([note](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8258480148))
- **Casts out.** The lead's pick 3 was attacks only. A cast keeps its old path, and a test pins a hostile cast from the drop at main's behaviour: no fight. The area case (Sacred Flame on two unaware goblins catches only the first) is left for when casts come in: one formation per cast. ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3269#pullrequestreview-6575813359))
- **Found, left: no surprise while any fight runs.** `classify` answers "join" before it reads surprise whenever a fight exists, so a struck creature as unaware as any is not marked caught. The rule owed is "a joiner who was already in contact is not surprised". That is outside this change: joiners' starts and the merged `Boundary.Surprised` contract say a joiner never is. Pinned as a finding and named on the issue. ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3269#pullrequestreview-6575813359))
- **Found: the second target of one swing stays outside the fight.** A deed names one target. Pinned. ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3269#pullrequestreview-6575813359))
- **Found: a blind swing marks the swinger caught.** The `deedBlow` doc no longer says the attacker never is. ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3269#pullrequestreview-6575813359))

## Mistaken

- **I pushed during review.** The blind-swing pin went to the branch after the PR was handed to a reviewer. ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3269#pullrequestreview-6575813359))
- **I re-aimed a test that pins a ruling.** The castle subtest pinned #836 R4 A, and I weakened it rather than holding the change for Kirk. A test whose comment cites a ruling is a ruling. ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3269#pullrequestreview-6575813359))
- **I claimed a cost without measuring the in-fight case.** ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3269#pullrequestreview-6575813359))

- **First draft: two formations.** It formed the blow's fight after the turning's. When the turning formed a fight with an ally who saw the swinger, the struck goblin joined that fight as a straggler and was not marked caught. The ally-who-noticed probe caught it before review. The blow now rides the turning's own formation, so there is one formation and the goblin is caught. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
