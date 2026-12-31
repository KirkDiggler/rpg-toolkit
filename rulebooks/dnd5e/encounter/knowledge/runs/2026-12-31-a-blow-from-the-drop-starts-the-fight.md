# Run — 2026-12-31 — Classes to level 3: a blow from the drop starts the fight

This is the deed-path fix for the finding in [rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066): a swing from the drop started no fight at all. It follows the ruling of [rpg-project#785](https://github.com/KirkDiggler/rpg-project/issues/785) R3: "the deed lands on the world clock, the fight forms inside the deed, then the world is charged its round: the swinger gets the first blow for free, the surprise flag records who was caught." The picks are in [the lead's comment](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555). This PR touches the `rulebooks/dnd5e/encounter` module only.

## Shipped

- **A blow is a contact.** A hostile attack that landed engages the attacker and its target whether or not the target saw it coming. That covers a hit, a miss, and a spell through the same door. It happens after the blow and before the world is charged its round. `deedBlow` carries the pair into the one formation: trigger.go's drop arm forms when the pair is the blow's, which is the "attacking from here counting as initiation" that `contactDrop` named. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
- **One formation, not two.** A blow that turns a neutral pair hands its contact to the turning's own formation (`formOnStance`). The fight that forms therefore holds both the struck target and everyone the turning brought face to face. A pair that was already hostile forms by the same door from `landAttack`. Who is surprised is read once, from current view. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
- **The two finding tests from rpg-toolkit#3265 flipped.** In both the hostile and the neutral case, the start now says `{alice: false, goblin: true}`. The BothWays test is unchanged. ([gap](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8255418428))

## Decided

- **No new verb.** The fight forms in `landAttack`/`formOnStance`, and there is no `Initiate`. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
- **A miss forms the fight.** #785 R3 makes the deed the swing, and `hostileIntent` provokes on an attack roll whether it hits or misses. OutcomeMissed lands the same deed, so it forms the same fight. A probe pins this. ([#785](https://github.com/KirkDiggler/rpg-project/issues/785))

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
- **The castle's gate guard now stays in the fight.** In the subtest "a guard that never saw the hero", the hero spears gate-1 from hiding. That blow is now contact, so gate-1 is in the fight, caught. In the fight he still never sees the hero and never leaves the gatehouse. But his fight table paces the gatehouse rather than walking back beneath the gate, so the old claim "he holds the crossing" no longer holds. The subtest is re-aimed to its own claim, "never hunts what he never saw", and the change is named here as castle fight content for a call, not a choice made in this PR. ([#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **A blind swing at a neutral creature that sees the swinger marks the SWINGER surprised.** The blow turns the pair, the goblin sees an enemy and the fight forms. Surprise is read from current view, and the swinger's view holds nobody. The same test passes on main's encounter, so this is the old verdict and this PR does not change it. Whether a creature who chose to attack can be caught by the fight its own blow started is a call; a blow-aware verdict would exempt the attacker. Session cannot reach it today, because Attack needs sight. ([#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **A blow costs one more contact question.** The fight's formation asks who is in contact once, and asks it only for a blow made off a fight. Two tests that count `Assess` calls moved by one: the gated cast and the concentration train. Two beat-sequence tests now read `bubble-formed` after a blow struck through a wall. ([#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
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

## Mistaken

- **First draft: two formations.** It formed the blow's fight after the turning's. When the turning formed a fight with an ally who saw the swinger, the struck goblin joined that fight as a straggler and was not marked caught. The ally-who-noticed probe caught it before review. The blow now rides the turning's own formation, so there is one formation and the goblin is caught. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
