# Run — 2026-12-31 — The session's integration branch: pins, #2020, #2000, batch 2, the Berserker

Part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e/session`, PR rpg-toolkit#3211 (draft, takes pins until the toolkit batch settles).

## Shipped

- **The pin.** rulebooks/dnd5e v0.337.14 and resolution v0.117.8, together (effects moves to v0.10.2 with them).
- **Green at the pin, with no assertion weakened.**
  - The level-up refusals read the rulebook's "X is not offered".
  - The free hand:
    - A fixture that only needs a known blow holds a shield (`withShield`): the healing scenes, the attack duel (at launch and in its rewind), the conceal fight, and the react and offer windows.
    - The warhammer facts test pins the two-handed d10 and the "Two-handed" grip, because the facts are its subject.
  - The selector tripwire: the effect's test and its seven parts are mechanical. They reach the selector already, through EffectProfile, which is reused whole. A client reads the test from the row's facts, never from the selector.
  - The option tie-break in `abilityRowLess` is pinned.
- **rpg-project#2020.** LevelUp loads through `playCharacter`, over the game `WorldOf`'s lookup names (`levelGame`). A seat whose run is gone is no world.
- **rpg-project#2000.**
  - A giving of a status whose Again is Deepen is asked under its own occurrence (`givingApplicationID`): `status:<session>:<status>:<member>:<giver>|occurrence:<act>[/window:<id>]/<n>`. Other Agains keep the per-giver id.
  - A deepened answer arms no rounds of its own (`statusLanding.deepened`).
  - A giving at the top (the rules' `Deepened.Unchanged()`) is landed and not told (interim review finding 3).
  - With no game, `givingApplicationID` refuses rather than reading an Again from nothing (finding 1).

- **Batch 2 pins**, together: rulebooks/dnd5e v0.337.19, resolution v0.117.10, encounter v0.349.3.
  - The loop over the deleted `Requirements.EquipmentCategories` goes.
  - A `checked` beat folds into the checker's activation (`ActivateAct.Check`), or stands as the checker's own when none is open.
  - A step a sheet refused (`Output.Refused`, `ShortRestOutput.Refused`, `LongRestOutput.Refused`) is shown to its holder alone, after what it was part of; a first admission's refusals once the rester stands.
  - rpg-project#2050: `Veils` answers unsaid only for a place it cannot read; Launch gives its places their statuses before the board is placed.
- **Batch 2 re-pinned**, together: rulebooks/dnd5e v0.337.20 (Frenzy), resolution v0.117.12, encounter v0.349.3. Nothing went red. v0.337.22 stays out: it moves the Martial Arts die into a field resolution v0.117.12 does not read.
- **Resolution v0.117.13**, alone (rulebook stays v0.337.20): the suite was green unchanged, so every door still sends a cost only to the machine that acts, and only the actor pays.
- **The monk pair**, together: rulebooks/dnd5e v0.337.22 with resolution v0.117.14 (`4ef92bb10`), encounter stays v0.349.3. Green unchanged. The proof (`martial_arts_die_test.go`): a level-1 monk's unarmed strike and dagger roll the d4, a level-5 dagger the d6 (red at the previous pair). Found: the Attack row's base damage agrees only for the level-1 dagger. `attachInformation` describes the status-blind `AssembleAttack` swing, so the level-1 unarmed row says 1d1 + STR and the level-5 dagger 1d4. The sheet's equipment line does not cross the session seam. The main hand could read the projection's wielded Actions; the Martial Arts bonus strike and the off-hand need resolution to export the wield. Ruled: rpg-project#2061, batch 3, resolution first; no session-only main-hand fix.
- **Batch 3 pins**, together: rulebooks/dnd5e v0.337.26, resolution v0.117.16, encounter v0.349.4 (`02b7f9d43`). Green unchanged. origin/main merged (`3de0722cd`); status.md's one conflict kept both halves.
- **rpg-project#2048** (`9f9fc8cd5`): a plain first rest at 1/2/3 leaves 0/1/2; a frenzied one at 0/1/2 stays. Only 0 tells the new order from the old (recover, then the frenzy's giving): at 1 and 2 both net the same.
- **rpg-project#2029/#2030** (`226f1b0ae`): the base Hide went down the described path with no session code. Session records `ActivationOutcome.Check` as the beat's `checked` (checker alone) and returns `ActivateOutput.Check`. A paused Hide (a seated Guidance holder) is not tested; a creature's Hide is unreachable (no stat block has one).
- **`CheckOutput.Given`** (`bb58df4ab`): held in `saveCheckDirty`, told at the commit with the held takes. No rulebook status or authored word gives on a roll, so the proof is internal, with a status in the rules' shape.
- **rpg-project#2057** (`9f3883ad4`): Origin and Deepened copied in activationResults, the cast outcome and tellGivings; the reader reads origin, deepened and an ending's description. Survive, named: an activation's and a cast's Deepened copy (nothing deepens through those doors today).
- **rpg-project#2061** (`15ade780e` resolution v0.117.17, `d95e4f1b0`): Afford asks `WieldAttacks` once for every compiled Attack; the information and the effect rows read the wielded answer; a refused swing says why and carries no rows (internal proof: unreachable at levels 1 to 5). The set-aside cases are truth now (unarmed 1d4 + DEX, level-5 dagger 1d6, the bonus strike 1d4 + DEX; a raging monk's Rage row does not apply). Left, named: the row's bonus (Archery, Rage, Dueling) is added at the roll; the sheet's weapon line does not cross the seam.
- **The capacity pair**, together: rulebooks/dnd5e v0.338.0 with resolution v0.117.18 (`f071e122e`), encounter stays v0.349.4. Green unchanged. Not past v0.338.0: v0.339.0 is the monk's Open Hand row.
- **rpg-project#2058** (`f49d671e4`): the three `grantedAttack` branches are one loop over `Character.AttackCapacityRows`; `grantedAttack` is deleted. A row the rulebook cannot price or assemble is ErrBadAttack. Green unchanged.
- **rpg-project#2064** (`c3f0e7d5c`): a member who leaves a fight that goes on keeps no economy. `exitDepartedCombatants`, at commit beside `exitDissolvedCombatants`, clears every player a turn clock held when the scope opened (or the last commit landed) whom `ClockOf` now puts on the world clock. It reads the encounter's answer, never a beat. Proof: a barbarian dies out of a fight the fighter keeps fighting, and her stored sheet holds no economy (red before).
- **A refused granted row stays available, with why** (ruled): session describes an offer and never changes one. The honest end state is resolution or the rulebook saying the row cannot be made, availability from the refusal's owner. Unreachable at levels 1 to 5 today.
- **The interim review's test gaps** (review 6572436854, `5b52d387e`): every door's tellings are pinned black-box. A refused step is shown to its holder alone at Rest, at Launch's and Join's first rest, and at a departure. The Rest door tells what its short rest's endings give. The checked fold is read off the act stream: one activation, the Hide row's, carrying the check. No rulebook status grants at a rest or a departure, and a frenzied rester cannot reach Rest: Frenzy is offered only on a turn, Rest refuses a fighter, and a fight's end ends the rage first. So those statuses are joined in the rules' own shape (`WithRuleShapesForTest`; `rulebookGame` is a variable for it).
- **Unsaid stays internal**: no door reaches an unsaid place. Every place a verb opens has its statuses written to `SessionData.Places` (`places.go`); a launch place is given its status before the look; and every write verb's facts memo builds a game (`standing.go`). Unsaid is the fail-closed answer for a place the session holds nothing for.
- **A refused row's words are resolution's**: `WieldedAttack.Refused` is a Go error (`resolution: a held status cannot answer: …`), shown as is. Player words belong to its owner, as `RefusedStep` carries a name, a step and a why; session does not rewrite it.
- **rpg-project#2017.**
  - A status a held status's step gave that no door's outcome told (`Output.Given`, `BoundaryOutcome.Given`, the rests' `Given`) is told through `TellGiven` (`tellGivings`), after the endings; a first rest's once the rester stands (`restTold`, beside the refused steps).
  - The bonus melee attack a held status banks is an Attack row of its own, by the capacity's CanMake/CostOf/Assemble, outside the Martial Arts / off-hand chain. (Since rpg-project#2058, one loop over the rulebook's table.)
  - A departure's `Given` and `Refused` are told as a rest's, just before the encounter takes the leaver off the board. A refused step is shown by `RefusedStep.Name`, and a refusal naming nothing is refused.
  - Proven on a Berserker levelled 2 to 3 through LevelUp: Frenzy's row (bonus, self, rage charges), its press told as Frenzied and Raging, no bonus row on the frenzy turn and one after, its use spending the bonus action and the bank, both rows for a two-weapon fighter, and the exhaustion told at a turn's end, at a blow that drops her, at the fight's end, and at a first rest at Launch and at Join, and as she leaves the run.

- **The words pair**, together: rulebooks/dnd5e v0.339.4 with resolution v0.117.20, and encounter v0.349.6 (`1b6d1363a`). Not past v0.339.4: v0.339.5 carries `scale`, which resolution does not place yet. Red, rewritten to the new truth: Battle Master reads "not available yet"; a wizard takes level 2 with no Arcane Tradition, and NextLevel carries the rulebook's `NotAvailable` (next_level.go dropped it); a feature's prose is carried as written (no prose is no information, pinned internally). The monk level-3 fixture did not go red.
- **rpg-project#2074** (`c0c364040`): who left a fight is read off the commit's one Settlement (`LeftFights`, `JoinedFights`), each member by its last move by seq; the clock snapshot is deleted. Out and back in within one verb keeps the economy (internal: no door does it today).
- **rpg-project#2061 item 1** (`c357d62f3`): Afford keeps resolution's whole `WieldedAttack`; the row's information states "Attack bonus" (`AttackBonus()`) and, when a status adds to the blow, "Damage bonus" (`DamageBonus()`). A status's dice are listed beside the total by its title ("+5 plus 1d4 (Blessed)"), never counted. The effect rows already carried each status's own amount from InformAttack. A refused row is left as is.
- **rpg-project#2071, session half** (`aae106ffa`): a place's ending carries `PlaceEnded.Description` into `RemoveSightAreaInput.Description` on both roads (landAreas; closePlaceAreas for a rest, a departure, a check). The concentration-ended act carries a break's words, on its own beat and a rest's. A status-ended row's words pass through as resolution wrote them (pinned on Warded).
- **The flurry strike row** (rpg-toolkit#3239, `6ffc2d955`): at v0.339.4 the capacity table's fourth row comes through the one loop with no new code. Production: no flurry strike row, and the Flurry press is refused in the rulebook's words with nothing spent; it was answered "declaration is stale", and a feature not in play now refuses as a held status does (`notInPlayRefusal`). Banked: two flurry strikes written on her turn's economy (v0.339.4 has no test-only unlisting) give one unarmed row, no slot, available with the bonus action spent. The offer only.
- **The second pair**, together: rulebooks/dnd5e v0.339.10 with resolution v0.117.22, and encounter v0.349.7 (`34fc73446`). Not past v0.339.10. Red, folded reason ids only: damage -> damaged, caster_down -> dropped_to_zero. Compile breaks from the refused row (rpg-toolkit#3253): a refused swing is a `SwingRefusedError` of session's own (Kind on this seam's closed set, Words the rulebook's `RefusalWords`), since the boundary test keeps resolution's types off the seam; a conflict alone is `ErrConflictingOffers`. `tellRefused` shows `RefusedStep.Words()`. The break's words are pinned at the strike door.
- **The flurry press** (`79f3e56b7`): behind `internal/notinplay.Unlist` (v0.339.8 on), the monk presses Flurry through the Activate door (one ki, the bonus action, two strikes banked) and the loop offers the row. The banked-strikes stand in is gone.

## Decided

- **The occurrence comes from the act**, as a cast's application does. It never comes from the record's sequence, which R30 keeps off the wire. A window's answer adds its window, because it reopens the act.
- **An unchanged giving is not told.** It changed nothing, and with no level on the beat (G5) the table could not tell it from a real dose.
- **The thing door keeps the occurrence id for one id scheme.** Resolution's action door deepens even under the held copy's own link, and GiveStatus answers that link AlreadyHeld, so the id makes no difference there today. That difference is on rpg-project#2047.
- **No `Occurrence` field on the giving verbs** (lead's ruling). The primitive is an idempotency key on every mutating command (rpg-project#2047). A giving-only field nobody sends would make its zero value quietly mean "repeat".

- **A checked beat's audience is the encounter's.** The fold carries what its recipient was told and derives no audience, verdict or pass.
- **Launch gives its places before the first look** (rpg-project#2050's first option), not an answer from the authored hold: the hold would have mended sight and left the first turn's start wrong.
- **The bonus melee row stays** (lead's ruling): it names the capacity, never Frenzy, and shares one compile with the other two. All three go at the pin that brings rpg-project#2058, the rulebook's table of attack capacities.
- **A departure's givings are told before the leave.** After it, the leaver is no member to tell, so the exhaustion is told just ahead of the leave that carries the frenzy's ending.
- **A refused step with no name is refused**, as a giving with no name is: its id is never shown.
- **Hide's row waits for batch 3.** At dnd5e v0.337.20 no content carries a CheckGate (Cunning Action leaves Hide out; the goblin has no Hide), so nothing presses a gated Hide; the base Hide needs rpg-project#2033 and rpg-toolkit#3224. rpg-project#2034's DC 0 stays until then.

- **Which beat speaks for a break** (rpg-project#2071): the concentration-ended beat speaks for the hold; each status the break took off is its own removal row, worded by its own ending. The caster's concentrating row is never among them (resolution's `removedUnder`), so one ending is told once. Resolution does not word a break yet, so the act's words are empty until it does.
- **A contest removal's Description is not copied.** `ImposedEffect.Description` is "<name> ends", a sentence of its own, not the clause read after "<Title> ended: ". No door sets a contest removal.
- **The interim review's findings** (review 6574612421, `bf79e879a`). A swing refused for any reason but a conflict (martial_arts on a fighter holding a club) answered the Attack verb "declaration is stale": the gate found a blocker's refusal only through `ErrConflictingOffers`, which only a conflict carries since the second pair. The gate now finds any `SwingRefusedError` blocker of the verb. A wield-refused row is unavailable and carries its refusal (`refuseSwing`): pressed, it could otherwise have struck the unwielded attack. Guard: `TestPressingARefusedRowAnswersItsRefusalNeverStale`, at the one gate for Attack, Move, Activate, Cast, DeathSave and EndTurn. Each refusal kind is pinned and an unknown kind fails closed; a taken die reads "minus" (Bane); `WithRuleShapesForTest` sets the environment so a parallel caller panics.
- **Not widened: a row short of its price stays stale.** About fifty tests pin "a now-unavailable echoed offer is stale before resolution's payment door" (economy spent, slots empty, charges gone). That is the world moving since the read, and it stays stale. Only a refusal from the rules answers as itself.

- **Every door that leaves a fight clears the economy.** Exit, End and a run an ending closes now clear each departing player through `exitCombatIfPlayer`, the clearing the settlement reads use, after the departure's sheets are staged (`exitCombatOfLeavers`). Failing first, with the reviewer's barbarian probe (her Rage spent the bonus action): Exit and End both left her economy on the stored sheet. End was not in the finding. Guard: `TestEveryDoorThatLeavesAFightClearsTheEconomy`, one test over the list: the fight dissolved, her death out of a fight that goes on, Exit while it goes on, End, an ending closing the run. A stance turn leaves by the same settlement read as her death.

- **The third pair**, together: rulebooks/dnd5e v0.339.25 with resolution v0.117.23 (which pins exactly these) and encounter v0.349.9. Each red was fixed at its cause:
  - compile: `Sheet.SpeedFeet` is `Sheet.Speed.Feet` (entities.go, sheets.go);
  - a monk's turn banks 40 (Unarmored Movement reaches the turn), and Step of the Wind's Dash banks the sheet's 30 (pinned; Dash does not read the speed yet, a known lie);
  - an untitled world status is shown by the title its copy saved ("Bull's strength", rpg-toolkit#3259);
  - economy_test.go reads `character.GrantedAttacks`, not the literal "attacks";
  - moved beats go only to witnesses (rpg-toolkit#3267). The gatehouse example drops 26 far-room walks alice does not see. The troupe transcript proves the reserves walked by the board (the pathfinder's distance to the gate falls), and that alice is told none of their steps.
  - `Boundary.Surprised` is not wired; no stored crossing in a session fixture went red.
- **A walk breaks where its witness missed a step** (`walkPiece`): `absorb` and `continues` join a step only when it is one axial hex from the last cell (`oneStepApart`). Failing first: seen, unseen, seen again folded to one path through the unseen cell. `TestAWalkBreaksWhereItsWitnessMissedAStep`.
- **A giving the rules refuse is `ErrGivingRefused`** at every door (a `translateResolution` arm). Failing first at the Rest door: a fighter whose rule-shaped status gives Unarmored Movement at a short rest was answered `ErrBadCharacter` ("character data could not be loaded"). A monster's strike rider is unreachable at this rulebook: the one rider, the wolf's prone, every creature can hold.
- **`SwingRefusals()`** is pinned equal to `resolution.RefusalKinds()`, kind for kind, in order.
- **Sight on every moved beat** (`BenchmarkCastleSheets`, 30x, three runs, against the previous head): one step goes from 34.1 to 42.5 character reads and from 59.6 to 131.0 monster loads, about 30 to 37 ms per verb becoming 34 to 58 ms. One world round goes from 170.9 to 221.7 character reads and from 281.9 to 713.7 monster loads, about 81 to 92 ms becoming 95 to 105 ms.


## Found

- **A retry is a repeat.** A plain giving line keeps its Speak revision, so a line resent at the same revision is a second dose. The test pins what is true today (`TestALineRepeatedAtTheSameRevisionDeepensAgain`); rpg-project#2047 flips it.
- **The table is not told the count** (G5). Encounter's status-given result forbids Amount, Before and After.
- **A thing's deepening rides its activation beat.** It is told at the held copy's link, and the thing's split matches its own application's link.
- **A line's two identical grants arrive as one giving**, so no door gives one status twice from one giver in one verb. The `<n>` counter has no reachable case today.
- **The two-givers deepening was already written and told** before this run. That test pins current behaviour; it was never red.
- **The thing's second use deepens even under the per-giver id.** That test pins S4's ahead-check, which the issue asked for as tests only.

- **The launch window asks a rule question.** The formation pass reads percepts only, but a fight that forms at launch begins its first turn inside the board's placement. With the places given after, a burning pit did not burn at that first turn's start.
- **The burning pit's turn-start scene leaned on the old answer.** Its seated party saw nobody at launch only because the pit veiled everyone at the first look. Restaged: the fight forms at launch, and "standing in it from launch is no step in" is asserted on bob.
- **Every priced door already paid honestly** under rpg-toolkit#3210; nothing changed.
- **No status a host can hold grants yet**, so no verb produces a refused step end to end before Frenzy. (Frenzy now grants, but only at a turn start, which never refuses.)
- **No launch place stands between a party and a hostile in any content.** The castle and rpg-api's sandbox seeds author no `opens: launch` area; only session tests and one local walk file do, so the launch-fight change shows in no shipped site.
- **An ending's reason is an id.** frenzied ends as `members_empty`, with no words a player could read (rpg-project#2059).
- **A turn-start grant needs the turn's seed.** It survives into that turn's payment only because the boundary is handed the combat turns (`combatTurnsOf`); the bonus-row tests fail without it.
- **A payer who is not the actor** is resolution's `ErrBadAction`, which `translateResolution` passes through unmapped (it maps only `ErrNoPayer` to `ErrBadCost`). Unreachable today; a client would get a raw resolution error, no session sentinel.
- **A refusal names its status by id.** `RefusedStep` carries no title.
- **The typed cause has no beat to ride.** `encounter.ActivationResult` has no cause field; the givings `FromLink` pairs arrive on the `Given` lists, which are berserker-6's (rpg-project#2015).

## Not built

- A cast still offering a target holding exhaustion: no cast gives a deepening status.
- An immune member refused ahead: no status word stops a giving of exhaustion.
- Hide's row (rpg-project#2029): batch 3, as above.
- A giving's typed cause (`From`, `FromLink`) on the told beat: rpg-project#2057 (encounter first).
- The count on a told deepening (G5): encounter's result carries no level.
- `CheckOutput.Given`: no status gives on a check roll today, and it must be carried through the stage: batch 3, with Hide's row.
- The long rest's order (rpg-project#2048): a frenzied rest leaves 1 where the rules give 0.
- **The flurry strike, made** (next pin pair): attempted once in a probe at v0.339.4, a banked flurry strike was made (a miss) and spent one banked strike, leaving the Martial Arts bonus attack banked, with no spends fact set by resolution.
- **An authored place's ending words**: encounter's `ClosePlaceInput` takes no Description, so an authored place's area is told by its reason alone.

## Mutants

Killed:
- LevelUp reading without its game, the original red;
- the gone-run arm dropped;
- the occurrence never formed (four tests);
- the deepened landing still arming rounds;
- the option tie-break `return false`;
- the checked beat: no family, verdicts dropped, the DC not carried, passed lost, never absorbed, the stand-alone row dropping its check;
- a priced door sending no payment (activate's described path, the NPC door);
- `land` not telling `Refused`, a place's refusal failing the landing, Why dropped, a first rest's refusals dropped;
- the launch places given after the board, an unreadable place answered veiled;
- givings: `land` not telling, the boundary's `Given` not read, `Output.Given` not read, Launch's and Join's first rest dropping theirs;
- the bonus row chained as an `else if` (the two-weapon test), the bonus row removed, the turn's seed dropped;
- a departure's `Given` dropped, Exit not telling it, a refused step shown by id, the no-name refusal dropped;
- rechecked with the land suite in the filter: land not telling `Refused`, Why dropped, a first rest's refusals dropped;
- the capacity loop: no rows, the first row only;
- the departure clearing: no call, the clock read inverted, the snapshot inverted, no snapshot at open;
- the door tellings, black-box: Rest's `told.tell` deleted, `tellRefused` nil, `restTold` skipping refusals, a departure's, Launch's, a first admission's and Rest's refusals dropped, Rest's givings dropped;
- the checked fold, black-box: never absorbed, verdicts dropped, the check dropped, passed lost, a verdict's DC lost;
- the settlement clearing: any leave clears, no call, joins ignored, not the last by seq;
- the row's bonus: not carried, attack dice not listed, dice from either roll, damage row always, damage total lost, sign inverted;
- the ending words: endedPlaces, placeEnding and the removal dropping words, the concentration act dropping words, tellEnded dropping a row's words;
- the level words: NotAvailable not carried;
- the flurry proof: the not-in-play refusal never built (stale again), the capacity loop skipped;
- the second pair: the conflict kind lost, words not the rulebook's, the break's words dropped;
- the review's mutants: the blocker found only through a conflict, every kind wrapping a conflict, no_number swapped with cannot_answer, an unknown kind passed off as a conflict, never "minus", a refused row left available, a refused row carrying no refusal, a named refusal answered stale, the parallel guard removed (9/9).
- the leaving doors: Exit, End and the closed run not cleared, and the loop clearing none (4/4).
- the third pair: absorb and continues each ignoring the gap, adjacency off by one, the giving arm dropped, session's list reordered (5/5).

Survived, and named:
- **The seat ignored in `levelGame`.** World words make only a flat `max_hit_points` amount (`changes: [{max_hit_points: N}]` compiles to `Bonus{Amount: N}`; no `amount_from`), and a flat raise reads the same before and after a level in either game. Only a level-scaled raise (draconic resilience's `sorcerer_level`) could tell them apart, and that is the rulebook's, in every game. It dies the day world words learn a level-scaled amount.
- **The thing door back on the per-giver id** (finding 2): resolution's action door deepens either way.
- **The `<n>` counter fixed at 1.** There is no reachable case, as above.
- **The window part dropped.** No test gives a deepening status inside a reopened act.
- **The short rest's, Join's and Launch's telling of refused steps.** Frenzy grants only at a turn start, which never refuses.
- **The short rest's givings.** A frenzied sheet entering a run is first-admission rested, so no short rest reaches a held frenzy through the doors.
- **The Max filter on a told giving.** No test reaches exhaustion 6.
- **A leaver marked changed by a giving alone.** frenzied's own ending already marks her changed.

- **Sight is read once per verb** (review 6577142482, rpg-project#2076): `sheetSeam.Sight` reloaded every member's sheet on every step a witness may see (rpg-toolkit#3267). It now keeps each range in the verb's `sheetFactsMemo`, forgotten by the same writes (write.go: a character save, a dirty monster sheet). Failing first: `TestASightRangeIsReadOncePerVerbAndAWrittenSheetIsReadAgain` read alice twice; the mutant that keeps a range past a write misses a blindness given mid-verb. `BenchmarkCastleSheets` (30x x3) against `46f61ee3a`: OneStep monster loads 59.63 -> 56.80, character reads 34.07 -> 33.73; OneWorldRound 281.9 -> 171.4 and 170.9 -> 157.9.
- **The fourth pair: rulebook v0.339.32 + resolution v0.117.26 + encounter v0.349.9**, one commit, exactly as resolution v0.117.26 pins them. Exactly the four expected reds, each fixed at its cause:
  - Step of the Wind banks 80: a Dash banks its payer's 40 (rpg-toolkit#3275); the lie is closed and the monk is told "40 feet of movement".
  - Cure Wounds (Life) 11 -> 8 and Healing Word 10 -> 7: casting reads the `disciple_of_life` mark (rpg-toolkit#3274). The fixtures are made Life clerics through the creation path (`lifeCleric`, `character.StatusesAtLevel`), and `spare_the_dying_cleric.json` now holds what creation gives her, checked against the same path on every load.
  - `combat.SpendProfile.GrantsInSpeeds` is selector identity (what a price banks), classified mechanical; `SpendProfile` rides the projection whole.
  - `shortfallForPay` counted a capacity without the price's own grant, where the gate counts it (rpg-toolkit#3285, rpg-project#2060): a first swing short of a charge was reported short of the attack its grant pays. Failing first: `TestAShortfallCountsWhatThePriceItselfBanks`; the doc says the count.
  - A driven monster's rider its target cannot hold: `TestADrivenStrikesRiderItsTargetCannotHoldIsToldAndTheTurnPasses` (a test-only wolf bite giving Unarmored Movement to a fighter, no save). The turn passes, the bite lands, nothing is given, and she is shown "Unarmored Movement: cannot be held: …" once; the control (the plain bite) passes with nothing told. Mutant (tellRefused silent) killed. What the player reads for a copy with no title is its status's name, as `RulebookStatusNames` names an untitled rulebook status; an empty name is still refused.
  - Race training reaching sheets (Dwarves, Elves): no fixture number moved. The selector hash of a first swing changed; no test pins one.
- **The turn session seeds banks her speed** (review 6579003053). Session built `Turn{Speed: sheet.GetSpeed()}`, the race's base, at seven sites. A run with every site instrumented over the whole suite (1,128 first seeds logged) showed which ones seed a turn: `readyForClock` (worldround.go, on both clocks), the equip door (equip.go) and a checked line's spend (social.go). `priceSwing` (economy.go, two) and Activate's cost (activate.go) never did, because the offers ready the same sheet first. Failing first, an unarmored level-2 monk on a turn clock no crossing had filed got 30, not 40, at each of four doors: the offers, a plain line (through the offers), a checked line, and a stow. `TestATurnSessionSeedsBanksTheSpeedHerStatusesGive`. All seven sites now read one number, `turnSpeed` (resolution's projection of the sheet, `Sheet.Speed`, the read its own crossing seeds from). The offers carry it on `actorSheet.speed` from the projection `loadActorSheet` already made. Known lie: a sheet whose weapon will not compile has no projection, so its offers seed the race's speed.
- **Fixtures built through creation** (review 6579003053): the barbarian (join_folds_ac_test.go, attack_test.go `unarmoredBarbarian`) and the monks (`competingOffersMonk`, `quarterstaffMonk`) now hold `CreatedStatusesForTest` (`character.StatusesAtLevel`), not hand-listed copies without the `from` creation records. `clubFighterWithMartialArts` stays hand-listed on purpose: a fighter holding martial_arts is the impossible sheet its refusal test needs.
- **The fifth pair: rulebook v0.340.2 + resolution v0.117.27 + encounter v0.349.9**, one commit, exactly as resolution v0.117.27 pins them (not v0.341.0, not the newer encounter). Nothing went red.
  - #3287: a price that pays a spend wholly from its own grant no longer validates. `shortfallForPay` now validates first, and such a price is `ShortfallUnreadable` in the rulebook's words with an `ErrBadCost` refusal, never "action cannot be paid for". Failing first with a hand-built price: `TestAPriceTheRulebookRefusesIsUnreadableNotUnpayable`.
  - #3286: session projects no creation equipment options. NextLevel translates cantrips, spells, a subclass and a fighting style, and refuses any other kind, so there is no option to carry an `Unavailable` reason on.
  - #3288: `TestAWoodElfsTurnAndDashBankHer35`. A Wood Elf's turn banks 35 and her Cunning Action's Dash banks 35 more. The offers and `turnSpeed` now read one function, `projectedTurnSpeed`. A mutant that returns 30 from it turns this test and the four turn-seed doors red; before, the offers read the projection field directly and that mutant survived.
- **The sixth set: rulebook v0.347.0 + resolution v0.118.1 + encounter v0.350.0**, one commit, exactly as resolution v0.118.1 pins them (not rulebook v0.347.1). Five compile breaks and four reds.
  - **Off `status.IsBookkeeping` and `status.View` (rpg-toolkit#3289) onto the world game.** A probe over the whole suite logged every id the old bookkeeping checks caught: the sheet-side checks (sheets.go's held facts, status_landing.go's copies) caught keeper and group records hundreds of times; land.go's result filter caught one, in its own unit test, and none from a verb, because resolution's lists already leave every quiet giving, ending and break removal out (rpg-toolkit#3294). So the result and break filters (land.go, activate.go, announcer.go, depart.go, rest.go, status_given.go) are deleted rather than moved: keeping them would be a second copy of resolution's rule. The sheet-side doors now load the copies in the verb's game and ask `QuietHeld`: the sheet's rows (`game.View`), the held facts (`heldReads`), the sighting (`seenStatuses`, behind `HeldStatuses`), the status-change copies (`statusCopies`), and `titles` (a quiet id shown as "something you are not shown", its entry kept; the rulebook lets a quiet status answer nothing, so none reaches it today). `QuietDoorsSuite` holds all five with a world status declared told never beside a told one; each mutant is red (5/5).
  - **A refused step of a quiet status was still told.** Resolution's `RefusedStep` names the status (a rider it would give, a grant its holder refused) with no quiet check. `tellRefused` now asks the verb's game (`quiet.refusals`). Failing first: `TestAStepOfAStatusNoPlayerIsToldOfIsToldNowhere` (yet_to_act, a world told-never status, and a told one beside them). Mutants: no filter, and the rulebook's game alone (the world's status then told): both red.
  - **The two late-joiner tests were not a re-pin.** They went red because `MoveOutput.JoinedCombat` was false. Under rpg-toolkit#3276 a walker an opponent had lost sight of is contact again on the step that brings her back into view, and that step's own look joins her to the running fight. `StepOutput` has no Formed for it and names no join, and the next admission finds her already in. Order, round and first_round are unchanged. The walk now reads the walker's clock after a step it took on the world's clock: if she is on a turn she entered a fight, `JoinedCombat` is set, and the rest of the path is dropped (a last step still completes). Both tests pass unchanged. `TestAFightFormsWhileTheRoundsPass` caught a first cut that stopped a completed one-step walk.
  - **Selector guard:** `CastAffects.CreatureTypes`, `CastAffects.PerceivesCaster`, `CastProfile.Affects`, `healing.Declaration.Ceiling`, `status.Ceiling.Numerator` and `.Denominator` are selector identity (who a cast lands on, how far a heal goes). `Affects` is mirrored on `selectorCastProfile` under its own tag. The ids of casts that carry it change; no other held id moves.
  - **Inspiration (rpg-toolkit#3300):** the offer's words now include saving throws, re-pinned at window_information_test.go. No session test pinned its duration or its end at a fight's end. inspiration.go's "no hearing primitive exists" is corrected: `HearsVoiceOf` exists, and gating on it is the named follow-up.
  - **Jack of All Trades (rpg-toolkit#3305):** no session number moved, because no session fixture is a level-2 bard's untrained check. `TestABardTakingLevelTwoIsAJackOfAllTrades` traces it through `LevelUp`: passive Perception 11 to 12, initiative gains "Jack of All Trades:1". Dropping the status from the stored sheet reads 11 and Dexterity alone.
  - **target_holds (rpg-toolkit#3294):** resolution fills it from what the target holds, and the preview from what the actor saw, told ids only. The session fills nothing. What it hides is its sightings' quiet copies, matching the preview, which skips them.
  - Sighting transcripts: `TestConditionSeamReportsSheets`' goblin now holds a vulnerability that loads (it has a damage type; the seam loads each sheet to ask quietness) and a yet_to_act that is in no sighting.

## Mistaken

- **The second time a refusal was answered stale** (first the flurry press, then any non-conflict swing). Both times a refusal reached the gate by a path the gate did not look on. The fix this time is at the gate, verb by verb, not at the refusal.
- **A false comment** (write.go, `exitDepartedCombatants`): "a member who exited the run was settled by its own door". Nothing settles her: Exit never clears the economy, and the settlement read finds no roster entry. The comment now says what is true. The behaviour is a known lie.

- **"Nothing written at every door" was claimed for `ErrGivingRefused` without probing Launch** (review 6577142482). Launch saves the rested sheets and seats before it places the board, so a giving refused by its fight's first turn comes back with `ErrSaveFailed` and a report naming them. The claim now says so (errors.go, Launch's doc, `docs/status.md`), pinned by `TestALaunchWhoseFirstTurnGivesWhatCannotBeHeldReportsWhatItWrote`; the mutant that drops the report at the board is red.
- **Two tests passed a wrong answer** (review 6577142482): `oneStepApart`'s test used cells on one axis, so a square-grid reading (`max(|dx|,|dy|)==1`, joining (0,0) to (1,1)) and `<=1` both survived; the troupe's `Less` passed a reserve missing from the board (a missing key reads 0). `TestOneStepApartIsAHexNeighbour`, an off-axis walk case and a presence check now kill each.
- A mutation run reported "survived" for mutants that did not build (a variable left unused). Rerun with build failures caught.
- The first shield fix on the attack duel did nothing: `rewound()` writes the fixture sheets back after the launch. Both places now hold the shield.
- **A key misread as a mapping.** At v0.339.4 `character.GrantedActionKey(combat.CapacityFlurryStrike)` was reported as a function returning "flurry_strike" against the ledger's "flurry_strikes". `GrantedActionKey` is a type: that expression converts the capacity's name, which is not the granted key. No caller in session keys that way; rpg-toolkit#3258 makes them one key.
