# Run — 2026-12-31 — Classes to level 3: a bystander hears the roll (Cutting Words)

Story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). This is resolution's half of [rpg-toolkit#3312](https://github.com/KirkDiggler/rpg-toolkit/pull/3312): the after-the-roll moment another creature hears (`other_rolled`), which is what Cutting Words listens on. It also meets the three hard conditions of that PR's review (6581223758) and the story comment 8273580069. Base: `main` at `8a67e84d4`. Module `rulebooks/dnd5e/resolution` only. The rulebook pin (v0.349.0) and the encounter pin (v0.350.0) do not move.

## Shipped

- **Hard condition 1: a bystander that cannot answer is refused alone.** It is one rule for both bystander moments, in `courier.hearBystander` (bystander.go).
  - **The flaw it fixes.** On `other_attacked`, one bystander's Depends (a fact the world cannot give) used to fail the attacker's whole strike (`courier.hear` → `strikeMachine.statusHear` → `statusPaused`).
  - **What happens now.** The refusal is caught only when it is the bystander's own firing on that subject, which `said` makes before anything fires. It is told on `Output.Refused` as a `RefusedStep`, in the status's own words. Nothing the bystander holds fires on that event, and the roller's action goes on.
  - **What is told.** The bystander's player and the record get her status's title, the step it would have taken, and why, in the rulebook's words: "Depends on whether the target is your ally", or "Depends on whether the one rolling is your ally". The words name no creature. A quiet status is named nowhere, as before.
  - **Failing first.** `TestABystanderThatCannotAnswerIsRefusedAloneAndTheStrikeGoesOn` was red with the strike's error.
  - **The test's creature.** It uses a summon the encounter does not place, so its stance, sight and distance to anyone are unknown.
  - **An engine fact the test relies on.** A *neutral* creature's stance is known here: `StanceBetween` answers neutral, or none for a creature in no faction. So for a neutral roller, `roller_ally` is `no`, and Cutting Words is offered against it. That is the rule: the 2014 feature needs no enemy ("a creature that you can see within 60 feet of you"), and `roller_ally` is the game's one narrowing. Pinned by the "a neutral roller" case of `TestTheFactsOtherRolledCarries` (the lore camp declared neutral to the party). The unknown stance is a creature the encounter cannot answer for.
  - **Only her own refusal is caught** (`ownRefusal`): hers, and on the moment she hears. Another creature's, or hers on another subject (made deeper, by what a taken offer set going), fails the call. No door today carries such a refusal up through a bystander, so the rule is pinned on itself (`TestOnlyTheBystandersOwnRefusalIsToldAndGoneOn`).
- **Hard condition 2: the stop rule neither skips nor reveals a bystander's offer.**
  - **The rule.** `pastTheDC` watches only the roller's own rolled hearing, and `courier.watchRolled` refuses to watch a test standing at a bystander's hearing (`openTest.After` > 0). `hearBystander` lifts any watch while a bystander hears, including an outer test's watch when a save is thrown inside a check's rolled hearing.
  - **Pinned on the strike:** `TestASecondOfferIsPutWhetherTheRollPassesOrFails`. The roller has Inspiration and there are two Lore bards. A 19 and a 2 put the same three asks.
  - **Pinned on the check door:** `TestCuttingWordsOnAGatedCheckIsOfferedWhetherItPassesOrFails`. Guidance passes the check, and both watcher bards are still asked.
  - **Pinned across a resume:** `TestABystanderResumedAfterThePassingRollIsStillAskedItsNextOffer`. Resistance is taken first, then the heckle, then the jeer, all on a passing save.
  - **Pinned when nested:** `TestABystanderOfASaveInsideAPassingCheckIsStillAsked`.
  - **The roller's own stop rule is unchanged.** `TestAFirstDieThatPassesTheCheckAsksNothingMore` still holds.
- **Hard condition 3: an offer she cannot pay is never put.** `canPay` already drops the offer before the chooser is asked: no use left in the `inspiration` pool, no reaction, or a status that takes reacting (turned). `TestAnOfferTheBardCannotPayIsNeverPut` pins all three beside a bard who can pay and is asked.
- **`other_rolled` is raised after every d20 test, on one code path.** `courier.afterTheRoll` is the path.
  - **Who hears, in order.** Hearer 0 is the roller, who hears `rolled` (their own Bardic Inspiration or Guidance, as before). Hearer i is the i-th creature in cast order other than the roller; each hears `other_rolled` as a bystander.
  - **Who uses it.** The strike walks it in `strikeRolled` with `st.other` as the index. A door's check or save walks it in `carryTest`'s rolled stage with `openTest.After` as the index. Both are frozen, so a pause resumes in place.
  - **When the test settles.** Each hearer's answers join the roller's pending test after the die. The test settles only after the last hearer, so a subtracted die changes the total before the outcome is decided.
  - **The attack's target is a hearer.** It hears `other_rolled` ("each creature but the roller", `status.OtherRolled`), so a Lore bard who is attacked may cut the roll against her.
  - **Only a listener costs anything** (review 6582027792, S2). A bystander's event is built, and the world read for it (stance, sight, distance, voice), only when a status she holds listens on that moment. `heldListens` reads the statuses' own declarations: an effect on the moment, an effect counted once per it (its mark is reset there), an ending on it, or an ending put off by it (`Unless`: its kept mark is set there). Resolution keeps no list. The gate is a second reading of what `effects.Held.Hear` consumes, and it missed an ending's `Unless` once (review 6582212972, B1: a status put off by a bystander's moment was never told of it, and ended). So I took the guard over a new read in the effects layer: `TestTheListensGateReadsEverySubjectAStatusDeclares` walks every field of the `Status` shape, at any depth, whose type names subjects, builds a status declaring only that field with the moment, and asks the gate; a subject field in a shape it cannot build fails it too. It is bound to the gate itself, not to a list in the test, and it needs no other module. The durable home is a read in `mechanics/effects` beside `Held.Hear` (`Held.Listens(subject)`, or `Status.HearsSubject`), so that one package owns both the hearing and the question; named as a follow-up module change, not built here. `TestAnEndingPutOffByABystanderMomentIsPutOff` pins the reviewer's "vigil" (`ends [{on: [other_rolled], unless: [other_attacked]}]`) through a real strike. The same gate is on `other_attacked`, which had the same shape and no gate at all: every other participant's event was built on every attack.
  - **Measured** in the reviewer's four-member room (hero, ally, two bards), 300 strikes, the bards holding nothing against the bards holding only `focus`: before, 1.13 ms and 1.22 ms per strike with 2 voice reads per strike (the reviewer measured 1.16 and 1.32); after, 1.13 ms and 1.12–1.16 ms with no voice read. `TestBystandersWhoDoNotListenCostTheWorldNothing` counts the world's reads: two bystanders holding `focus` and Bardic Inspiration ask exactly what two holding nothing ask, and no voice read.
- **The facts `other_rolled` carries** (`statusOtherRolledEvent`) are exactly the rulebook's `bystanderCarries` list. Each comes from the installed world and is left out when the world cannot give it:
  - `roll_kind`;
  - `roller`;
  - `roller_ally`, from the holder's stance toward the roller;
  - `seen`, whether the holder sees the roller;
  - `within_60ft`, on the room's grid;
  - `holder_heard`, from `HearsVoiceOf(listener = roller, speaker = holder)`, so it asks whether the ROLLER hears HER;
  - the number `roll`: the d20 face only.
  - `TestTheFactsOtherRolledCarries` pins the roller's ally, a neutral roller (offered), 60 feet exactly (offered) and 65 feet (not), unheard and unseen (one way), plus the direction of the voice ask. `TestOtherRolledLeavesOutWhatTheWorldCannotGive` pins the no-world call.
- **The ask shows the face and nothing else: `Ask.FaceOnly`** (new, JSON `face_only`).
  - An offer made on `other_rolled` sets it. `askAt` then never fills `Total` or `Calculation`, at the courier or at any door's pause. This is the post-roll design's R7.
  - A pause made there takes the roll's own kind: `post_roll`, `check_roll` or `save_roll`.
  - The recordable guard accepts a face-only ask only with no total and no calculation.
- **The record says what was subtracted and by whom.** The outcome's calculation carries a subtracted dice component sourced to the bard: `SourceID` is her id, and the name is "Cutting Words". Her reaction and her use are spent, and the yes is her act (`TakenOffer`).

## Found

- The courier's site statuses are written in the shapes format (`effects`); a world list entry is written in the world format (`changes`). My first guardian was written as a world entry with `effects` and was silently inert. It is now a site shape.
- `noSheetsAsked` leaves the encounter's voice read unknown (it cannot fold sheets), so a test that needs `holder_heard` uses `standStillSheets`.
- Each other bystander holding any status cost one voice read, one sight read and one stance read per d20, and the voice read runs the encounter's whole `perceive`. The listens gate ends that for a bystander whose statuses do not listen.
- **A standalone check and a death save DO hear bystanders** (review 6582027792, S1). `attachChecker` casts the checker with `Others`, and `DeathSave` casts its `Others` too; neither installs a world. So a Lore bard among them is heard on `other_rolled` and refused ("Depends on whether the one rolling is within 60 feet of you"). The refusal was made and dropped: neither output had `Refused`. Both now carry `Refused`, told as `Output.Refused` is, on the finished check, on its pause, and on the death save. I chose telling over skipping `other_rolled` when no world is installed: skipping would make an author's bystander status work inside an action and silently do nothing on a standalone check, which is the trap; telling lets a host show the author why. Pinned: `TestAStandaloneCheckTellsTheBystanderItCouldNotHear`, `TestAStandaloneCheckThatPausesStillTellsTheRefusal`, `TestADeathSaveTellsTheBystanderItCouldNotHear`.

## Not here

- Damage rolls.
- Charm immunity.
- A real distance, meaning a distance fact a `when` can bound.
- The preview: the preview does not ask `other_rolled`.
- Kirk's calls 21, 22 and 23, where nothing was built.

## Not verified

- No session run.
- No host opened a face-only window.
- An action's gated check is sealed: an offer no chooser answers at once is passed over (`Output.Passed`) rather than paused, so a host that answers by pausing never sees Cutting Words on Hide. The roller's own Guidance is in the same position there.

## Gates

- **Mutants:** all but one killed (the suites and the count are in the PR), the reviewer's M2, M9, M10, M11 and M13 among them.
  - **The survivor, T3 (follow-up):** `watchRolled` lifting an outer watch when resumed at a bystander. It matters only for a frozen save nested in another test's rolled hearing, paused at its bystander and resumed. The fresh path is pinned (B3, and M11: the outer watch put back after a bystander hears, by the nested test's Guidance not being asked past the DC). Pinning the resume needs a nested save paused at its bystander with the outer roller holding a later offer: a fixture of its own.
- `go test -race ./...`, `golangci-lint`, `go fmt` and `go mod tidy` are clean.
