# Run — 2026-12-31 — Classes to level 3: a blow at a creature in no fight starts one

This is the deed-path fix for the finding in [rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066). Originally the finding was that a swing from the drop started no fight. After the hunt merged, it became that a blow at a creature in no fight starts nothing from anywhere. The fix follows two rulings:

- [rpg-project#785](https://github.com/KirkDiggler/rpg-project/issues/785) R3: "the deed lands on the world clock, the fight forms inside the deed, then the world is charged its round: the swinger gets the first blow for free, the surprise flag records who was caught."
- Kirk on #2066 ([comment](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8264915302)): "seeing an enemy can start a fight. we have to ensure we can do things."

This PR touches the `rulebooks/dnd5e/encounter` module only.

## Rework onto the hunt (rpg-toolkit#3276, #3292)

The draft was held while the hunt was built. This round merges `main` at [`b2c53bf0a`](https://github.com/KirkDiggler/rpg-toolkit/commit/b2c53bf0a) and re-reads the draft against what merged. ([order](https://github.com/KirkDiggler/rpg-project/issues/2066))

- **Survives unchanged:**
  - the blow is a contact (`deedBlow`), carried into the one formation (`formOnStance` and `classify`'s drop arm);
  - the guard that skips formation when the pair already shares the fight;
  - casts stay out;
  - every draft test.

  ([turning.go](../../turning.go))
- **Merged beside it:** main's `blowLanded` ("a fight in which blows land is not over"). It runs after the formation, so the fight a blow forms counts that blow. No test tells this order from the other. ([deed.go](../../deed.go))
- **Goes: the held blocker.** On this branch the castle subtest that pins #836 R4 A ("he holds the crossing") was red: speared from hiding, gate-1 stayed in a fight that never ended. The hunt now ends that fight when he gives the hero up, so the subtest is green as main has it, with no castle pin moved. ([#3276](https://github.com/KirkDiggler/rpg-toolkit/pull/3276))
- **Goes: carol's blow from outside.** `TestABlowOnAMemberFromOutsideKeepsItGoing` (from #3276) had carol, in no fight, swing at a fight member. Her blow now brings her into that fight, so the test's precondition no longer holds. The claim, that a blow ON a fight member keeps the fight going, moves to the wolf, an ally of the goblin, whose blow forms nothing. A new test holds that carol's blow brings her in. ([unseen_internal_test.go](../../unseen_internal_test.go))
- **Goes: "until rpg-toolkit#3269"** in unseen.go's doc and in status.md. ([unseen.go](../../unseen.go))

## Shipped

- **A blow is a contact.** A recorded swing, hit or miss, engages the attacker and its target whether or not the target saw it coming, after the blow lands. A cast keeps its old path. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
- **One formation, not two.** A blow that turns a neutral pair hands its contact to the turning's own formation. A pair that was already hostile forms by the same door from `landAttack`. Who is surprised is read once, from current view. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
- **The cases, each a test:**
  - from the drop, a hit and a miss: the struck goblin is caught;
  - a ranged blow from far outside its sight;
  - in plain sight after a fight was called off, a hit and a miss: a fight starts and nobody is caught (`TestABlowInPlainSightAfterADecisionEndStartsAFight`);
  - the watcher, after the goblin gave her up and the fight ended, striking it from the dark, a hit and a miss: a fight forms (`TestTheWatcherStrikesTheGoblinThatGaveHerUp`);
  - a blow at a member of a running fight brings the striker in (`TestABlowFromOutsideBringsTheStrikerIn`, `TestABlowNearAFightAlreadyRunningJoinsItUncaught`);
  - a fighter striking an unaware creature outside her fight brings it in.

  ([#2066](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8264915302))
- **A paused driven turn finished by `Resume` carries its last look's deltas.** The goblin's walk pauses on a window, and its eyes come back with nobody moving after the walk. What the last look saw reaches `ResumeOutput.IntelDeltas` (`TestAResumedDrivenTurnsLastLookReachesTheCaller`). ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3292#pullrequestreview-6579431340))

## Decided

- **No new verb.** The fight forms in `landAttack`/`formOnStance`. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
- **A miss forms the fight.** This is inference from the aggression law: `hostileIntent` counts an attack roll as hostile whether it hits or misses. It is not in R3's words. ([#785](https://github.com/KirkDiggler/rpg-project/issues/785))
- **Who acts first in a drop: what exists.**
  - The blow has already landed on the world clock, which is the "first blow for free" in R3.
  - The fight's order is the host's `Initiative` roll.
  - The start marks the struck target that sees nobody as `Surprised`.
  - Nothing here builds surprise's effects. They are resolution's statuses, and rpg-toolkit#3279 rebuilds them on `target_holds`.

  ([#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))

## Found

- **A blow at an ally starts nothing, and nothing new decides that.**
  - The rule is [#493](https://github.com/KirkDiggler/rpg-project/issues/493) R3: "An allied pair is NOT turned by an attack (friendly fire is not betrayal in this cut; it can be its own use case)".
  - Two members of one side form no fight, because a fight forms only between opposed members. This is pinned for alice striking bob, and for the wolf striking its own side's goblin.
  - A neutral target is turned and fights. A world NPC is refused as a target (#493 R4).
  - No ruling is needed for this PR. A fight within one side would be the use case #493 names.

  ([both-ways design](https://github.com/KirkDiggler/rpg-project/blob/main/ideas/living-world/disposition/both-ways.md))
- **Kirk's suspicion, probed, with the rule unchanged.** The suspicion is "the npc machines that give up to trigger the end" ([ruling](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8266997116)). The probe stops a player's live sight from keeping the hunt on: in `huntGoesOn`, sight counts only where memory is read (a driven member's, or anyone's in a fight with no driven member). Results on this head:
  - Encounter: 7929 passed, 7 failed.
    - `TestOneSideSeeingKeepsItGoing` is the rule's own pin.
    - The six `FightCountSuite` tests hold their fight with a player's sight in the dark. They are fixtures, not players stranded.
    - Every castle test passes.
  - Session at rpg-toolkit#3211's head: 4245 passed, 2 failed. These are the same two AsBuilt `JoinedCombat` pins as without the probe, so the probe adds no failure there.
  - Scene probe: alice watches the goblin, which sees nobody, and the fight ends after one turn of hers. She can still step on the world clock, and her blow starts a fight again. A goblin whose eyes come back and that sees her forms a fight.
  - The one thing she cannot do from there is start a fight with a hostile cast, which forms nothing (casts are out, as before).

  On this evidence, nothing strands a player when her sight stops counting. The probe is not shipped. ([ruling](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8266997116))
- **Consumers, with a replace to this head:**
  - resolution at `main`: 2084 passed, 0 failed, the same as its base;
  - session at rpg-toolkit#3211's head (`8917c9de2`): 4245 passed, 2 failed, against a base of 4247 passed, 0 failed. The two are `TestNextTurnR8LateJoinerEndsAtRoundWrapAsBuilt` and `TestNextTurnDodgingD7LateJoinerEndsAtRoundWrapAsBuilt`, the `JoinedCombat` pins that #3276's reacquire rule moved. This PR adds no red.

  ([#3211](https://github.com/KirkDiggler/rpg-toolkit/pull/3211))
- **Still left, from the first round:**
  - a blow that kills outright starts nothing;
  - an ally who noticed nothing stays out;
  - no surprise while any fight runs (a joiner never is);
  - the second target of one swing stays outside;
  - a blind swing marks the swinger caught;
  - a hostile cast starts no fight.

  Each is pinned in `drop_blow_test.go`. ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3269#pullrequestreview-6575813359))
- **Mutants.** Seven were tried this round and restored, and six were killed:
  - the swing flag off;
  - the drop arm ignoring the blow;
  - the blow's contact dropped;
  - never forming for a hostile pair;
  - always forming;
  - `blowLanded` counting only the actor;
  - the `Resume` merge dropped.

  One survived: letting an allied pair turn changes nothing observable, because the opposition check in formation still forms no fight within one side. The eight from the first round were all killed. ([#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))

## Mistaken

- **First round: I pushed during review.** The blind-swing pin went to the branch after the PR was handed to a reviewer. ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3269#pullrequestreview-6575813359))
- **First round: I re-aimed a test that pins a ruling.** The castle subtest pinned #836 R4 A, and I weakened it rather than holding the change for Kirk. It is restored, and it is green now that the hunt ends the fight. ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3269#pullrequestreview-6575813359))
- **First round: I claimed a cost without measuring the in-fight case.** A test now pins the in-fight swing at main's count. ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3269#pullrequestreview-6575813359))
- **First draft: two formations.** When the turning formed a fight with an ally, the struck goblin joined it as a straggler and was not caught. The blow now rides the turning's own formation. ([picks](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8256411555))
- **This round: a castle watcher test I could not write.** On the hero's route back to the gate, she and gate-1 see each other on the same step, so there is no cell where she has the drop on him. The watcher case is pinned in the internal dark scene instead. ([#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
