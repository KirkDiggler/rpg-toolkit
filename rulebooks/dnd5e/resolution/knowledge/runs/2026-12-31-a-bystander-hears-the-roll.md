# Run — 2026-12-31 — Classes to level 3: a bystander hears the roll (Cutting Words)

Story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). This is resolution's half of [rpg-toolkit#3312](https://github.com/KirkDiggler/rpg-toolkit/pull/3312): the after-the-roll moment another creature hears (`other_rolled`), which is what Cutting Words listens on. It also meets the three hard conditions of that PR's review (6581223758) and the story comment 8273580069. Base: `main` at `8a67e84d4`. Module `rulebooks/dnd5e/resolution` only. The rulebook pin (v0.349.0) and the encounter pin (v0.350.0) do not move.

## Shipped

- **Hard condition 1: a bystander that cannot answer is refused alone.** It is one rule for both bystander moments, in `courier.hearBystander` (bystander.go).
  - **The flaw it fixes.** On `other_attacked`, one bystander's Depends (a fact the world cannot give) used to fail the attacker's whole strike (`courier.hear` → `strikeMachine.statusHear` → `statusPaused`).
  - **What happens now.** The refusal is caught only when it is the bystander's own firing on that subject, which `said` makes before anything fires. It is told on `Output.Refused` as a `RefusedStep`, in the status's own words. Nothing the bystander holds fires on that event, and the roller's action goes on.
  - **What is told.** The bystander's player and the record get her status's title, the step it would have taken, and why, in the rulebook's words: "Depends on whether the target is your ally", or "Depends on whether the one rolling is your ally". The words name no creature. A quiet status is named nowhere, as before.
  - **Failing first.** `TestABystanderThatCannotAnswerIsRefusedAloneAndTheStrikeGoesOn` was red with the strike's error.
  - **The test's creature.** It uses a summon the encounter does not place, so its stance, sight and distance to anyone are unknown.
  - **An engine fact the test relies on.** A *neutral* creature's stance is known here: `StanceBetween` answers neutral, or none for a creature in no faction. So for a neutral roller, `roller_ally` is `no`, and Cutting Words is offered against it. The unknown stance is a creature the encounter cannot answer for.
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
  - **The cost of a bystander holding nothing.** No event is built for her and no world read is made for her.
- **The facts `other_rolled` carries** (`statusOtherRolledEvent`) are exactly the rulebook's `bystanderCarries` list. Each comes from the installed world and is left out when the world cannot give it:
  - `roll_kind`;
  - `roller`;
  - `roller_ally`, from the holder's stance toward the roller;
  - `seen`, whether the holder sees the roller;
  - `within_60ft`, on the room's grid;
  - `holder_heard`, from `HearsVoiceOf(listener = roller, speaker = holder)`, so it asks whether the ROLLER hears HER;
  - the number `roll`: the d20 face only.
  - `TestTheFactsOtherRolledCarries` pins the roller's ally, 70 feet, unheard and unseen (one way), plus the direction of the voice ask. `TestOtherRolledLeavesOutWhatTheWorldCannotGive` pins the no-world call.
- **The ask shows the face and nothing else: `Ask.FaceOnly`** (new, JSON `face_only`).
  - An offer made on `other_rolled` sets it. `askAt` then never fills `Total` or `Calculation`, at the courier or at any door's pause. This is the post-roll design's R7.
  - A pause made there takes the roll's own kind: `post_roll`, `check_roll` or `save_roll`.
  - The recordable guard accepts a face-only ask only with no total and no calculation.
- **The record says what was subtracted and by whom.** The outcome's calculation carries a subtracted dice component sourced to the bard: `SourceID` is her id, and the name is "Cutting Words". Her reaction and her use are spent, and the yes is her act (`TakenOffer`).

## Found

- The courier's site statuses are written in the shapes format (`effects`); a world list entry is written in the world format (`changes`). My first guardian was written as a world entry with `effects` and was silently inert. It is now a site shape.
- `noSheetsAsked` leaves the encounter's voice read unknown (it cannot fold sheets), so a test that needs `holder_heard` uses `standStillSheets`.
- Each other bystander holding any status costs one voice read, one sight read and one stance read per d20.

## Not here

- Damage rolls.
- Charm immunity.
- A real distance, meaning a distance fact a `when` can bound.
- The preview: the preview does not ask `other_rolled`.
- Kirk's calls 21, 22 and 23, where nothing was built.

## Not verified

- No session run.
- No host opened a face-only window.
- `MakeCheck`'s cast is the checker alone, so no bystander hears a standalone check. An ability check hears bystanders only inside `Resolve`, at an action's gated check. That door is sealed: an offer no chooser answers at once is passed over (`Output.Passed`) rather than paused.

## Gates

- **Mutants:** 27 of 28 killed (the suites are listed in the PR).
  - **The survivor, T3:** `watchRolled` lifting an outer watch when resumed at a bystander. It matters only for a frozen save nested in another test's rolled hearing, resumed at its bystander. The same rule on a fresh bystander hearing is pinned (B3).
- `go test -race ./...`, `golangci-lint`, `go fmt` and `go mod tidy` are clean.
