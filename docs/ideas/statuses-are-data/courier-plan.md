# The courier in `rulebooks/dnd5e/resolution`: implementation plan

Detail of `docs/ideas/statuses-are-data/plan.md` task 5, and the resolution half
of its tasks 6 and 7. Written to the shape of
`rpg-project/.agents/skills/design/planning.md`.

## Header

- **Goal and scope.** Every door in `rulebooks/dnd5e/resolution` raises the
  5e events at the statuses each participant holds, asks before it fires,
  carries out the steps they return, pauses with the real frozen pause when a
  creature must choose, and writes what is held back to the sheet. When the
  last door is on the new path, the module no longer imports
  `rulebooks/dnd5e/conditions`, `rulebooks/dnd5e/effects` or the legacy
  `mechanics/effects` API, and the files the survey lists as replaced are
  gone. **Non-goals:** `status.Compile` producing statuses (task 3), writing
  the 41 conditions as data (task 4), `session`, `encounter`, any change to
  the words a site may write, `mechanics/resources`.
- **Finish line.** One draft PR for module `rulebooks/dnd5e/resolution`
  (one nearest-`go.mod` module per PR), its branch carrying tasks R1 to R13
  below as commits, pinned to the pushed heads of `mechanics/effects` and
  `rulebooks/dnd5e`; `go vet`, `go test -race -count=1 ./...` and the
  repository's pre-commit gates green at the head; every test named below
  present and passing; the PR ready for review only when R13 has deleted the
  legacy path. Merge waits for the walk in plan task 7 and for its providers'
  tags (inside-out). Operator-owned: the questions under "Architectural
  questions" marked as blocking, each merge, the walk on :3030.
- **Authority.** `rpg-toolkit/docs/ideas/statuses-are-data/design.md` (laws
  1–25, rulings R1–R12), `plan.md` tasks 5–7; rulings on rpg-project#1932;
  the decisions in this task's brief (one flip; the real pause; the bus stays
  for non-condition listeners; session builds `*status.Game`; a missing fact
  refuses; port the old behaviour except Undead Fortitude).
- **Constraints.** Design laws 3, 9, 10, 12, 13, 14 bind every task here.
  Resolution's own laws R1–R7 (`doc.go`) stay: one bus per interaction, data
  at the seam, a machine never sees the bus, the door pays, one pause per
  run. testify suites; every export commented; `play/`-style purity is not
  required here (resolution is the composition). Module isolation: this PR
  touches only `rulebooks/dnd5e/resolution`; every change elsewhere is a
  prerequisite with its own owner (section "Prerequisites owned elsewhere").
  New tests must fit the module's CI test budget
  (`.github/testbudget/<module>.allow`).
- **Inspected baseline.**
  - `rpg-toolkit/.worktrees/effects-leaf` `mechanics/effects` at `31622472`
    (grace, title/detail, once per several, fleeting).
  - `rpg-toolkit/.worktrees/status-kinds` `rulebooks/dnd5e/status` at
    `21959aca` (moving under another worker; read at that head).
  - `rpg-toolkit/.worktrees/resolution-facts` `rulebooks/dnd5e/resolution` at
    `1d48bbdf` (facts maker), pinning `mechanics/effects@657666ed` and
    `rulebooks/dnd5e@e8e7b00c`.
  - The bench: `rpg-toolkit/.worktrees/prototype-effects`
    `prototypes/effects/resolution` at `cede4ed3`.
  - Survey `seams-survey.md` and inventory `conditions-inventory.md`
    (job tmp), every cited line re-read where this plan relies on it.
- **Sequence.** Development order below; R1 → R2 → R3 → R4 are the spine.
  Merge order: `mechanics/effects` (plan task 1 plus P0), then
  `rulebooks/dnd5e` (plan tasks 2–4 plus P1–P6), then this module, then
  `session` (plan task 6). This PR adopts the providers' CI tags before it
  merges. Nothing merges to unblock anything.
- **Open items.** Blocking questions Q1 (warding flare and wrath of the
  storm), Q2 (per-blow damage subject), Q3 (attack order under a ward) block
  only the tasks they name. Everything else is decided below.

## How the courier works (the answers to A–G)

This section is the design every task consumes. Names marked *new* are
introduced by the task in brackets.

### The courier and what it holds [R2, R3]

- `type courier struct` *new* (`courier.go`): `game *status.Game`,
  `held map[string]status.Held` (the working copy, one per participant id),
  `cast *Participants`, `roller dice.Roller`, `steps int`, `gone []goneRecord`,
  `acts []StatusAct`, `given []givenRecord`, `frames []courierFrame` (see A).
- `Participants` gains `courier *courier` *new*; `attachAllLocal`
  (`resolve.go`) builds it after the sheets load: for each participant, in
  sorted order (R4), `Game.Load(&status.LoadInput{Saved: d})` for each
  `d` in `Character.Statuses()` / `Monster.Statuses()`. The working copy is
  the courier's; sheets are untouched until write-back.
- Write-back: `dirtyCharacters` and `dirtyMonsters` (`resolve.go`) call
  `courier.writeBack()` *new* first, which for each participant whose `Held`
  differs from what was loaded (`status.ToData` of each, compared with
  `reflect.DeepEqual`) calls `SetStatuses`; `SetStatuses` marks the sheet
  dirty only when the list differs. `resolveOn` returns before
  `dirtyCharacters` on every error path, so a failed call writes nothing. A
  paused call is a successful call: what was paid and heard before the pause
  is written back with the dirty sheets, exactly as hit points and economy
  are today.

### Raising an event [R3]

`courier.hear(at courierEvent) (heard, error)` *new*, where
`courierEvent{Holder string; Event effects.Event; Parts map[string][]string}`
and `heard{Answers []sourced; Steps []sourced}`, `sourced{Holder, Status,
Link string; Do status.Do}`:

1. Add the holder's own numbers (`statusHolderNumbers`) under the event's.
2. `Held.Ask(e)`. Any answer with `State == effects.Depends` refuses the
   firing: `ErrStatusCannotAnswer` *new*, message
   `"<holder>'s <status> cannot answer %q: <why>"` (bench `run.fire`). Law 9.
3. `Held.Hear(e)` for dos, the new `Held` and `[]effects.Gone`.
4. Pair the applying answers of step 2 with the dos of step 3 to name each
   do's status (`pairAnswers` *new*: walk the `Applies` answers in order,
   take `len(a.Do)` dos for each; what remains are the dos of statuses
   ending, named from the `Gone`s). A count that does not match is
   `ErrAskHearDisagree` *new* — the leaf promises they are one walk.
5. `status.Fill` each do with the event's numbers; a missing number refuses
   with the status named.
6. Split: answers (`Mode`, `Bonus`, `Resistance`, `Immunity`,
   `Vulnerability`, `AutoFail`, `Reroll`, `CritRange`, `LeaveAt`, `Stop`) go
   to the door; steps are carried (below); `Stop` is both an answer and the
   instruction to stop.
7. Each `Gone` is recorded and told (D), then `LinkEnded` is raised.

A **question** (`ArmorClass`, `Sheet`, `Speed`, `AbilityScore`,
`MaxHitPoints`, `Initiative`, `Can`, `Appearance`, `Wield`) is never heard:
`courier.ask(at) ([]sourced, error)` *new* runs steps 1, 2, 4 and 5 on
`Ask` alone and changes nothing. `Game.Check` already refuses a step on a
question, so nothing is lost.

Firing a result back "at the status that asked" (`SaveResult`,
`RollResult`, `Choice`, `Lapsed`, per their godoc in `status/subjects.go`)
needs the leaf to fire at one held status: prerequisite **P0**
(`Held.HearAt`/`Held.AskAt`). The status is found by `(Name, Link)` of the
`sourced` that asked, first match.

### A. A pending event (C1)

**Where the working value lives.** Each door that runs a test or a blow
holds a typed, JSON-serialisable working value on its machine *new*:

```go
// pendingTest is a d20 test still open: what has joined it so far.
type pendingTest struct {
    Test     effects.Value   // status.TestAttack, TestSave, TestCheck
    Roller   string
    Granted  []statusSource  // Mode advantage answers, by status
    Imposed  []statusSource  // Mode disadvantage answers
    Amount   int             // Tally Amount of untyped Bonus answers
    Dice     []sourcedDice   // Tally Dice (and Minus, Subtract set)
    AutoFail []statusSource
    Stopped  *statusSource   // first Stop that joined
    CritFrom int             // status.CritFrom; 20 when none
    Against  int             // armor class or DC; re-read after Hit
    Die      *d20Rolled      // nil before the die: Face, Faces, Keep, Total
}

// pendingBlow is one blow's damage still open.
type pendingBlow struct {
    Components []dnd5eEvents.DamageComponent // as rolled, bonus components appended
    Critical   bool
    LeaveAt    *leaveAt      // {HP int; By statusSource}; lowest HP wins
    Stopped    *statusSource
}
```

`statusSource{Holder, Status, Link string}`. `pendingTest.join(answers
[]sourced, phase joinPhase) error` *new* and `pendingBlow.join` accept only
the kinds legal at that phase, and refuse any other with
`ErrAnswerOutOfPlace` *new* naming the status and kind:

| phase | event heard | kinds that join |
|---|---|---|
| before the die | `Attack`, `Attacked`, `OtherAttacked`→`Choice`, `Save`, `Check`, results of steps carried from those | Mode, Bonus, AutoFail, CritRange (attack only), Stop |
| after the die | `Rolled`→`Choice` | Bonus; Mode (a Mode that changes the cancelled result rolls one more d20 and keeps by the new mode, recorded in the keep record) |
| after the hit | `Hit`, its results | Stop (the hit does not land); a re-read armor class (below) |
| the blow | `Damage` (dealer) | Bonus, Reroll |
| the blow | `Damaged` (asked, per component) | Resistance, Immunity, Vulnerability |
| before it lands | `DroppedToZero`, its results | LeaveAt, Stop |

**How a carried step's answer reaches it.** `courier.carry` returns the
answers produced by firing each result back (`SaveResult`, `RollResult`,
`Choice`) as `[]sourced`; `hear` appends them to `heard.Answers`. The door
joins `heard.Answers` into its pending value after `hear` returns, so an
answer produced three steps deep joins the event that started it. This is
the bench's mechanism (`run.fire` returns `append(dos, more...)`, and
`run.test` reads `Stop` from that list), made typed.

**What is frozen at a pause.** An `Offer` whose chooser must answer from
outside (`courier.offer`, R4) stops the call. The courier keeps a stack of
frames, one per `hear` in progress:

```go
type courierFrame struct {
    Event     courierEvent
    Asker     statusSource     // the status whose step is being carried
    Remaining json.RawMessage  // status.EncodeDos of steps not yet carried (P3)
    Joined    []sourcedData    // answers already produced in this frame
}
type frozenCourier struct {
    Steps  int
    Frames []courierFrame      // outermost first
    Offer  status.Offer
    By     statusSource        // the offering status
}
```

The door's own frozen state embeds `Courier *frozenCourier` and its pending
value (`pendingTest` / `pendingBlow`), and the `Pause` is
`Pause{Kind: PauseStatusOffer, Ask: Ask{Audience: chooser, Offer: Offer{Ref:
status.RefOf(id) (P4), Name: Title or id, Description: Detail, SourceID:
holder}, Roll, Total}, Cost: <economy part of Offer.Costs>, Frozen}`.
`PauseVersion` becomes 5. On `Resume`: the door's resumer rebuilds the
machine with the frozen pending value; the courier pays the pool part of
`Offer.Costs` with `Held.Pay` on a yes (the door already charged
`Pause.Cost`), fires `Choice{FacetFor, FacetChoice}` at the offering status
(P0), appends its answers to the top frame's `Joined`, carries `Remaining`,
pops, and continues outward until the stack is empty; then the door joins
everything and goes on from the phase it froze in. Held statuses are not
frozen: they were written back at the pause and are loaded again.

**The step limit.** `courierStepLimit = 100` *new*. Every carried step
(each `Apply` recipient, `End`, save, roll, offer, strike, damage) adds one
to `courier.steps`; `frozenCourier.Steps` carries the count across a
resume, so one interaction and all its resumes share one budget. Past it:
`ErrStepLimit` *new*, naming the holder, status and subject that took the
101st step.

**Where each named case sits in the real machines.**

- Guidance, Resistance, Inspiration: `Rolled` with `FacetTest` raised by the
  roller after the d20 (`afterAttackChain`'s roll in `strike.go`; the save
  and check rolls in R8). Replaces `gatherPostRollOffers`,
  `gatherSaveOffers`, `gatherCheckOffers` and the `PostRollOffer`,
  `PostSaveRollOffer`, `PostCheckRollOffer` chains, whose only subscribers
  are conditions (`guided.go`, `inspired.go`, `resistance.go`,
  `guiding_bolt.go`).
- Sanctuary: the ward's `AskSave{To: "attacker"}` on `Attacked`, before the
  die; `SaveResult` failed returns `Stop`; the strike ends with its existing
  `StrikeOutcome.Warded` (the `WardOutcome` shape kept, filled from the
  `statusSource`). Replaces `sanctuaryStep`, `wardCheckStep`,
  `strikeWards`, `endSanctuaryIfHeld` (`strike.go`, `sanctuary.go`). Order
  is Q3.
- Undead Fortitude: `DroppedToZero` raised in the target step after
  settlement and before the sheet applies (E, R7). Its `AskSave` result
  returns `LeaveAt{HP: 1}`; the applied total becomes `hp - 1`, with one
  trace line `"left at 1 hit point by <title>"` so the trace check holds.
- Shield-style on `Hit`: the target hears `Hit` after `settleHit`; an
  `Offer` pauses for the target; `Choice` yes carries the status's `Apply`
  (e.g. `shielded`); the strike re-reads armor class (B) and re-settles
  (natural 20 still hits). The bench's order (`Table.strike`).
- Protection: every participant other than attacker and target hears
  `OtherAttacked` before the die, in sorted id order, with `FacetTarget`,
  `FacetAttacker`, `FacetAlly`, `FacetWithin5ft`; its `Offer` pauses for the
  protector (any audience: `PauseStatusOffer` lifts `pose`'s
  "only the roller is asked" refusal for status offers only); `Choice` yes
  returns `Mode{disadvantage}`, joined to the attacker's `pendingTest` as
  `Imposed` sourced to the protector.

### B. Armor class

No armor class without conditions exists today: `Character.EffectiveAC`
(`character/character.go`) builds armor + capped Dex + shield and then folds
`combat.ACChain`, whose only subscribers are conditions
(`fighting_style_defense`, `shield_of_faith`, `unarmored_defense`);
`Monster.EffectiveAC` folds the same chain over the stat block's `ac`.

- **Prerequisite P1 (root module `rulebooks/dnd5e`, character and
  monster):** `(*Character).SheetAC() *combat.ACBreakdown` — the breakdown
  `EffectiveAC` builds before it publishes, with no bus and no error;
  `(*Character).WearsArmor() bool`; `(*Monster).SheetAC()
  *combat.ACBreakdown` (one base component of `m.ac`). `HasShieldEquipped()`
  exists on both (`combat.Combatant`).
- **The courier** (`armorClass(holder) (*combat.ACBreakdown, error)` *new*,
  R5): `ask` `ArmorClass` with facts `FacetArmored` (character: `WearsArmor`;
  monster: left out, so a status reading it refuses — the inventory's
  unarmored defense is a character feature) and `FacetShield`
  (`HasShieldEquipped`), numbers = the holder's own; then
  `status.ArmorClassOf(base.Total, dos, numbers)`. The breakdown returned is
  the sheet's components, then one `combat.ACComponent{Type:
  combat.ACSourceCondition (exists, `combat/ac.go`), Source: status.RefOf(id), Value: n}` per `Base`
  that won (as the difference over the sheet's base) and per `Bonus`, so
  `character.ACNote` keeps naming each source.

### C. Damage

In `strike.rollDamage` and the target step (R7):

1. The weapon's components are rolled as today (`rollDamageComponent`).
2. The dealer hears `Damage` **once per blow** (not per component, so a
   two-type weapon does not add Rage twice), facts from the primary
   component (its type) and the attack, `FacetCritical`, number `damage` =
   the primary component's total. R7 changes `statusDamageEvents` to
   `statusDamageEvent`.
3. `status.Tally` of the `Bonus` answers: `Amount` is a modifier line on the
   primary component; `Dice` rolled by the courier through
   `rolls.ResolveContributions` as `DiceContribution`s sourced to the
   status, doubled (rolled twice) on a critical; `Kept` rolled once;
   `Minus` with `Subtract`; `WeaponDice` = that many more of the primary
   component's die (`parseDieSize`), doubled on a crit, `KeptWeaponDice`
   not; each `Typed` bonus a new `DamageComponent` of its type, its dice
   doubled on a crit unless `NotDoubled`. Every die lands in the
   component's trace with its source.
4. `Reroll`: the highest `Below` of the answers; `Weapon: true` rerolls only
   the primary component's weapon dice, otherwise every damage die rolled in
   step 3 too; each reroll once, the new face kept, recorded as a reroll in
   the trace (the trace already carries ordered rerolls).
5. Target: `ask` `Damaged` per component (`statusDamagedEvents`, number
   `damage` = the component as dealt), `status.Taken` per component. The
   multipliers reach `combat.SettleDamage` as today's `DamageMultiplier`s
   (Immunity → factor 0, Resistance → half, Vulnerability → double, each
   sourced to the status) so `receivedTrace` and the "trace explains the
   number" refusal hold unchanged. `IncomingDamageChain` and `DamageChain`
   are no longer published (only conditions and `effects/attach.go`
   subscribe them).
6. `DroppedToZero` (A) when `hp - settled <= 0`.
7. The target **hears** the damage: blocked on Q2 (per component or once per
   blow). Its steps (concentration's save, Armor of Agathys' damage) are
   carried after the sheet applies.

### D. Giving and ending [R3, R9]

- `Apply{Status, To, With, Link}` (`courier.give` *new*): for each
  recipient of `To` (`"holder"`, a part of the event, `"everyone"`, or a
  creature id that a `$giver` hole filled), the recipient hears `Given` with
  `FacetStatus`, `FacetGiver`; a `Stop` among its answers keeps it from
  landing (recorded as a `givenRecord{Stopped: true}`); otherwise
  `Game.Give(&GiveInput{ID, With + giver})`, `Status.Link = Link`,
  `Held.Take`; the `Taken` dos are carried with the recipient as holder; a
  fleeting status is gone `Done` after acting (leaf). `Replaced` ends are
  recorded and told.
- `End{Status, Link, To}`: `Held.Leave(match, effects.Ended)` on each holder
  of `To`; `"everyone"` is every participant in `cast.IDs()`. An `End`
  naming neither status nor link is `ErrBadStep`.
- `LinkEnded`: after any `Gone` with a `Link`, every participant still
  holding a status with that link hears `LinkEnded` with `FacetLink` and
  `FacetLeft` = how many statuses with that link the **others** hold
  (bench `run.left`). Laws 12, 13.
- Every `Gone` becomes an `encounter.ActivationResult{Kind:
  ResultConditionRemoved, Address: {MemberID, ConditionKey{ConditionRef:
  status.RefOf(id).String(), SourceID: link}}, Name: title or id, Detail:
  reason}` on `Output.Ended`; every landed `Apply` a `ResultConditionApplied`
  on the outcome's results. The encounter shape does not change.
- Replaced files (survey section 4), and what replaces each:

| file | replaced by |
|---|---|
| `application_binding.go`, `prepared_application_condition.go` | `Game.Give` in `courier.give` |
| `give_status_group.go`, `give_status_receiver.go` | `Apply{To: "targets", Link}` + `LinkEnded` |
| `ended_names.go`, `carried_removals.go`, `boundary.go`'s `endingsHeard`/`hearEndings`/`told` | `goneRecord` → `Output.Ended` |
| `concentration.go` (collector) | the rulebook's `concentrating` status (task 4): its save on damage, `End{Link, To: everyone}` on `Ends` |
| `sanctuary.go` | the sanctuary status on `Attacked` |
| `damagetaken.go` follow-ups, `boundary_checks.go` | `AskSave` steps carried from `TurnEnd` / damage |
| `frame.go` held projection (`castHeld`, `targetHeldEffects`, `sheetHeld`) | `courier.ask` |
| `inform.go`'s condition assessment | `courier.ask` + `status.Rows` |
| `depart.go` linked release | `RunEnd` + `Leave` + `LinkEnded` |
| `cast_application.go` (the linked half) | `Apply` steps with a `Link` |
| `give_status.go` binding half | `courier.give` |

### E. Turn, fight and rest boundaries [R10]

| event | raised by | to whom |
|---|---|---|
| `TurnStart` / `OtherTurnStart` (`FacetWhose`) | `boundaryMachine.at` for `encounter.TurnStarted` | subject / every other participant |
| `TurnEnd` / `OtherTurnEnd` | `boundaryMachine.at` for `encounter.TurnEnded` (replaces `turnEndChecks`) | subject / every other |
| `FightStart` | `boundaryMachine.at` for `combatStarted` | the crossing's subject |
| `FightEnd` | `boundaryMachine.at` for `encounter.CombatEnded` | the crossing's subject |
| `Relocated` | `boundaryMachine.at` for `relocated` | the subject |
| `Lapsed` (`FacetCount`) | `boundaryMachine.lapse` | the status whose `Link` is `Lapse.ApplicationID`, held by `Lapse.Member` (P0 `HearAt`); none held: nothing |
| `RunEnd` | `depart.go` `endRunThenRead` | the leaver |
| `ShortRest` / `LongRest` | `shortRestOn` / `longRestOn` | the rester |
| `DroppedToZero` | the target step (R7) | the target |
| `Given` | `courier.give` | the recipient |
| `Cast` / `CastSeen` | the cast and activation doors (R9) | caster / every participant whose frame says it sees the caster |
| `LeavingReach` / `LeftReach` | `movementMachine.announce` (R12) | mover / each reactor |

`TurnStartTopic` stays published (`monster/load.go`'s `onTurnStart`
resets the monster's economy). `RestTopic` is published by the character
itself. `TurnEndTopic`, `CombatStart/EndTopic`, `RelocatedTopic`,
`RunEndTopic`, `StatusLapsedTopic`, `TurnEndChecksTopic` have only
condition subscribers and stop being published in R13. No door raises
`Doused`, `StoodUp` or `Inspire` today (no verb exists); a status ending on
one is never ended by this module, which is the old behaviour (prone has no
stand-up path).

### F. Preview [R11]

`InformAttack` asks, never hears: the actor's `Attack` (no target, then per
candidate), each candidate's `Attacked` over the statuses the actor has
**seen** it hold (the observed context's held addresses filtered against the
target's real `Held` by id and link), and `Damage`/`Damaged` with the mode
cancelled from the rows that apply (left out, so `Depends`, when a row that
would change it depends: bench `Table.Preview`). A `Fill` failure is shown
as `Depends` with its reason. Rows are `status.Rows`. Law 14 is proven by a
test that fires the same facts and compares.

### G. Saves, checks, contests, casts [R8]

`saves.MakeSavingThrow` and `checks.MakeAbilityCheck` take advantage only
from their chains ("ADVANTAGE ARRIVES ON THE CHAIN AND NOWHERE ELSE",
`saves/saves.go` `SavingThrowInput`), and no status answers a chain.
Bonus dice already enter as data (`Contributions []DiceContribution`).

- **Prerequisite P2 (root module, `saves` and `checks`):** add
  `Granted, Imposed, AutoFail []dnd5eEvents.RollSource` to
  `SavingThrowInput` and `AbilityCheckInput`, rolled through
  `rolls.RollD20`'s own `Granted`/`Imposed`, `AutoFail` non-empty failing
  the result without changing the recorded roll; keep folding the chain (it
  will have no subscribers once `effects/attach.go` is deleted) or stop, the
  owner's call. The law's reason (a keep record names its sources) is met:
  every status source carries `status.RefOf(id)` and the holder.
- The courier, at the save door: the saver hears `Save` (`FacetAbility`),
  joins Mode/Bonus/AutoFail into a `pendingTest`, passes them as
  `Granted`/`Imposed`/`AutoFail`/`Contributions`, then the saver hears
  `Rolled{FacetTest: save}` (Resistance's die). Checks the same with
  `Check`. A contest requests the save machine as today
  (`requestSave`), so it inherits this. A cast raises `Cast` at the caster
  before its contests and strikes.

## Prerequisites owned elsewhere (precise asks)

| id | owner (module) | ask | needed by |
|---|---|---|---|
| P0 | `mechanics/effects` (plan task 1's PR) | `func (h Held[D]) HearAt(i int, e Event) ([]D, Held[D], []Gone)` and `func (h Held[D]) AskAt(i int, e Event) []Answer[D]`: the existing `fire(e, i)` exported through `settle`, so a result fires at the status that asked, with its `Gone` reason. Tests: a `SaveResult` at index 1 leaves index 0's marks and pools untouched; an ending at index 1 reports `ByRule`. | R3, R4, R10 |
| P1 | `rulebooks/dnd5e` character, monster | `SheetAC() *combat.ACBreakdown` on both, `WearsArmor() bool` on character (see B). | R5 |
| P2 | `rulebooks/dnd5e` saves, checks | `Granted`, `Imposed`, `AutoFail []RollSource` inputs (see G). | R8 |
| P3 | `rulebooks/dnd5e/status` | export `EncodeDos([]Do) ([]byte, error)` and `DecodeDos([]byte) ([]Do, error)` over the existing `encodeDo`/`decodeDo`, round-trip tested for every kind in `kinds`. | R4 |
| P4 | `rulebooks/dnd5e/status` | `func RefOf(id string) *core.Ref` — `{Module: "dnd5e", Type: "statuses", ID: id}` — the one ref a status is named by in roll sources, AC components and ended addresses. | R5–R9 |
| P5 | plan task 4 (`rulebooks/dnd5e/status` rulebook set) | the rulebook statuses as one exported set (`status.Rulebook() []status.Status`) including `concentrating`, `opportunity_attack`, `sanctuary`, `undead_fortitude`; and Q1's answer for warding flare and wrath of the storm. | R6–R13 |
| P6 | `rulebooks/dnd5e` character (`draft.go` `FreeReactions`), monster traits, and `session` (plan task 6) | characters and monsters are created holding statuses (`opportunity_attack` for every combatant, monster traits) instead of condition blobs; session builds `*status.Game` per verb and sets the new `Game` fields; session consumes `Output.Acts` and `InformAttackOutput.Rows`. | walk; R13 |

## Tasks

### Task R1: Pins and the facts for every event

**Delivers:** law 9 at the source (facts the code cannot establish are left
out); C3 (the numbers `Fill` reads); the facts every later task raises.
**Owner:** rpg-toolkit, `rulebooks/dnd5e/resolution`, `status_facts.go`.
**Prerequisites:** pushed heads of the leaf (`31622472` or later) and
status-kinds (`21959aca` or later).
**Files:** modify `go.mod`/`go.sum`; modify `status_facts.go`,
`status_facts_test.go` (existing `statusAttackEvent`, `statusAttackedEvent`,
`statusDamageEvents`, `statusDamagedEvents`, `statusSaveEvent`,
`statusCheckEvent`, `statusAttackFacts`, `statusHolderNumbers`).
**Interfaces:** produced, all unexported, each returning
`(generic.Event, error)` or a slice:
- `statusAttackFacts` additionally sets `FacetOpportunity`
  (`Frame.Action.Opportunity`), `FacetUnarmed`, `FacetWeaponKind`,
  `FacetMonkWeapon`, `FacetItem`, `FacetSlot`, `FacetOffHand` (from the
  profile and `Frame.Action`), `FacetTarget`, `FacetAttacker`,
  `FacetWithin5ft` (pair distance ≤ `combat.AdjacentCells`), `FacetYourTurn`
  (when the frame knows whose turn it is; else left out), `FacetBy =
  ByAttackRoll`.
- `statusAttackedEvent` adds `FacetSeesHolder` (attacker→target `Sees`).
- `statusDamageEvent(in) (generic.Event, error)` replaces
  `statusDamageEvents`: one event per blow, the primary component's type,
  number `damage` = its total; adds `FacetCritical` from a new
  `statusDamageInput.Critical bool`.
- `statusDamagedEvents` adds `FacetCritical`, `FacetBy`.
- new `statusHitEvent`, `statusOtherAttackedEvent(in, holder)` (adds
  `FacetAlly` from the cast's stance holder→target, `FacetWithin5ft`
  target-to-holder), `statusRolledEvent(test, base generic.Event, roll int)`
  (number `roll`), `statusDroppedToZeroEvent(in, settled int)`,
  `statusArmorClassEvent(cast, holder)` (`FacetArmored`, `FacetShield`),
  `statusTurnEvent(subject, whose, holder)`, `statusCastEvent`,
  `statusLeavingReachEvent`, `statusLeftReachEvent`, `statusWieldEvent`.
**Behavior:** a fact the frame or sheet does not know is absent, never
`No`; a monster leaves out `FacetArmored`, `FacetOtherHand`,
`FacetShield` only when unknowable (`HasShieldEquipped` is known: false).
**Tests** (`StatusFactsTestSuite`, existing 17 methods keep passing):
- `TestAnOpportunityAttackSaysSo`: frame `Action.Opportunity` known true →
  `opportunity: yes`; unknown → absent.
- `TestAThrownDaggerIsAMeleeWeaponAtRange`: dagger thrown →
  `reach: ranged`, `weapon_kind: melee`.
- `TestDamageIsOneEventPerBlow` (replaces `TestDamageIsOneEventPerComponent`):
  longsword + 1d4 fire component → one `damage` event, `type: slashing`,
  `damage` = the slashing total, `critical: no`.
- `TestDamagedIsOneEventPerComponent`: same blow → two `damaged` events,
  types slashing and fire.
- `TestOtherAttackedNamesAllyAndDistance`: protector 5 ft from an allied
  target → `ally: yes`, `within_5ft: yes`; unknown stance → `ally` absent.
- `TestArmorClassFactsOfACharacterAndAMonster`: character in chain mail with
  shield → `armored: yes`, `shield: yes`; wolf → `armored` absent,
  `shield: no`.
- `TestRolledCarriesTheRoll`: `rolled`, `test: attack`, number `roll` 14.
- [ ] Add the tests; confirm they fail. [ ] Implement. [ ] Run checks.
**Verification:** from the courier worktree's
`rulebooks/dnd5e/resolution`: `gofmt -l .` empty; `go vet ./...`;
`go test -race -count=1 -run TestStatusFactsSuite ./...` passes.
**Completion evidence:** commit; the suite's output.

### Task R2: The held door

**Delivers:** the brief's "session builds the Game; resolution hydrates,
works on a copy, writes back only on success"; the one-flip guard.
**Owner:** resolution, `resolve.go` and the entry inputs.
**Prerequisites:** R1; P0 not needed.
**Files:** modify `resolve.go` (`Input`, `Input.Validate`, `Participants`,
`attachAllLocal`, `dirtyCharacters`, `dirtyMonsters`); create
`courier_held.go`, `courier_held_test.go`; modify `errors.go`; add a
`Game *status.Game` field (struct and validation only) to `CheckInput`
(`check.go`), `ShortRestInput`, `LongRestInput`, `DepartInput`,
`GiveStatusInput`, `InformAttackInput`, `ProjectCharacterInput`.
**Interfaces:**
- `Input.Game *status.Game` — the game's statuses, built by session.
- `ErrNoGame` (a participant holds statuses and no game was given),
  `ErrLegacyHeld` (a door on the new path met a condition blob; names the
  participant and the blob's ref), `ErrStatusesUnheard` (a door still on the
  old path met a participant holding statuses).
- `courier.load(cast) error`, `courier.writeBack(cast) error`,
  `courier.heldBy(id) status.Held`.
- `doorShape` *new*: `shapeLegacy` / `shapeStatuses`; each machine's
  `Start` calls `requireShape(cast, shape)`. This is the one-flip
  enforcement: within one call no participant carries both systems into a
  door, and no door silently ignores either. R13 deletes it.
**Behavior:** a saved status the game refuses (`Game.Load` error) fails the
call naming the participant and status id (strict load, as legacy blobs are
today). Write-back happens in `dirtyCharacters`/`dirtyMonsters`, which run
only after the machine succeeded or paused.
**Tests** (`CourierHeldTestSuite`, driven through `Resolve` with a test-only
machine `heldProbe` in `courier_held_test.go`):
- `TestAHeldStatusSurvivesANoOpResolve`: hero holding `blessed` (game with
  one rulebook status) → no dirty character returned.
- `TestAChangeIsWrittenBackOnSuccess`: hero holds `helped` (`uses` 1);
  the probe hears `attack` → `helped` ends `emptied` → the returned dirty
  sheet's `Statuses()` no longer holds it.
- `TestAFailedCallWritesNothing`: probe changes `Held` then errors → no
  dirty sheets.
- `TestAStatusTheGameDoesNotHaveFailsTheLoad`: saved id `"nope"` →
  error contains `nope`.
- `TestNoGameIsRefusedWhenStatusesAreHeld` → `ErrNoGame`.
- `TestTheFlipGuardRefusesBothDirections`: statuses door + condition blob →
  `ErrLegacyHeld`; legacy door + statuses → `ErrStatusesUnheard`.
- Must keep passing: `dirty_test.go`, `TestOnlyTheDoorInstallsGameContext`,
  `resolve_test.go`, `saved_test.go`.
**Verification:** `go test -race -count=1 -run 'CourierHeld|Dirty|Resolve' ./...`.
**Completion evidence:** commit; output.

### Task R3: The courier core and the d20 test

**Delivers:** laws 3, 9, 10 (offer cost checked before asking), 12, 13; C4
(spent at the firing); D (except pausing offers); the shared d20 test.
**Owner:** resolution.
**Prerequisites:** R2; P0 pushed; P4 pushed.
**Files:** create `courier.go` (`courier`, `courierEvent`, `sourced`,
`hear`, `ask`, `pairAnswers`), `courier_carry.go` (`carry`, `give`, `end`,
`linkEnded`, `askRoll`, `askSave`, `heal`, acts), `courier_test_roll.go`
(`rollTest`), `courier_test.go`, `courier_bench_test.go`; modify `errors.go`;
modify `resolve.go` only to add `Output.Acts []StatusAct`.
**Interfaces:**
- `func (c *courier) hear(ctx context.Context, at courierEvent) (heard, error)`
- `func (c *courier) ask(at courierEvent) ([]sourced, error)`
- `func (c *courier) carry(ctx context.Context, from statusSource, steps []status.Do, parts map[string][]string) ([]sourced, error)` — returns answers produced by results.
- `func (c *courier) rollTest(ctx context.Context, t *pendingTest, src dnd5eEvents.RollSource, modifier int) error` — rolls through `rolls.RollD20` with `Granted`/`Imposed` built from the sources (`Ref: status.RefOf(id)`, `Name: title`, `SourceID: holder`), bonus dice through `rolls.ResolveContributions`, fills `t.Die`.
- `type StatusAct struct { Holder, Status string; Done WhenGivenDone; Move *MoveDirective }` — `Show`, `Pass`, `Relocate`, `Heal` reuse `WhenGivenDone` (`give_status.go`), `ForCaller` set for all but heal; `Move` uses contest's `MoveDirective`.
- Hooks set by later tasks (nil = `ErrStepNotHere` naming the kind and door): `c.dealDamage func(...)` (R7), `c.makeAttack func(...)` (R12), `c.offer func(...)` (R4).
- Errors: `ErrStatusCannotAnswer`, `ErrAskHearDisagree`, `ErrAnswerOutOfPlace`, `ErrStepLimit`, `ErrStepNotHere`.
**Behavior:** as "Raising an event" and D above. An `AskSave` runs
`rollTest` for the saver (who hears `Save`, then `Rolled`) against `DC`, the
saver's modifier from its sheet, and fires `SaveResult` back at the asker
(P0); `AskRoll` rolls one d20, nothing added. Offer: cost not payable →
nobody asked, nothing fires (law 10). Step limit 100.
**Tests:**
- `CourierTestSuite` (test machine `courierProbe` raising one event through
  `Resolve`):
  - `TestAMissingFactRefusesTheFiringAndNamesTheStatus`: dodging holding
    `when seen: yes`, event without `seen` → `ErrStatusCannotAnswer`,
    message contains `dodging` and `seen is missing`; held unchanged.
  - `TestAskChangesNothing`: helped (`uses` 1) asked on `attack` → answers
    `applies`; `uses` still 1; heard → 0 and gone `emptied`.
  - `TestGivenCanStopAGiving`: holder of `sanctuary_immune` given
    `sanctuary` → not held; one `givenRecord{Stopped}`.
  - `TestLinkEndedSaysHowManyRemain`: heroism on two recipients with link
    `L`, caster holds `concentrating` link `L`; one recipient's status
    empties → caster hears `link_ended` `left: 1`; second empties →
    `left: 0` and `concentrating` ends `rule` (bench `Example_leftover`).
  - `TestEndEveryone`: `End{Link: L, To: everyone}` removes `L` from all
    three participants; three `Ended` results with reason `ended`.
  - `TestAResultFiresAtTheStatusThatAsked`: two statuses both on
    `save_result` with the same `for`; only the asker's effect fires.
  - `TestTheStepLimit`: a status that gives itself on `taken` → error
    `ErrStepLimit` after 100 steps.
  - `TestAFleetingStatusActsAndIsGone`.
  - `TestAnUnpayableOfferAsksNobody`.
- Ported bench examples as suite methods with the bench's pinned outputs as
  assertions (`courier_bench_test.go`): `Example_game` (law 19 half that is
  resolution's: a loaded game's statuses play as saved), `Example_others`
  (guiding bolt counts the caster's turn ends; poisoned ends on antidote;
  immune stops sanctuary), `Example_leftover` (reasons, last one leaves,
  DC from damage — damage steps wait for R7: those lines are ported in R7),
  `Example_live` (numbers read at firing: `barbarian_level` missing →
  refusal naming it), `Example_wild` sanctuary and mirror image (roll
  kind). Counterspell, warding bond and wild shape are ported in R9/R7/R5.
**Verification:** `go test -race -count=1 -run 'Courier' ./...`.
**Completion evidence:** commit; output.

### Task R4: Pending events and the frozen pause (C1)

**Delivers:** A in full; law 10 (the cost is stated on the pause, paid at
the resume); the real pause for status offers.
**Owner:** resolution.
**Prerequisites:** R3; P3 pushed.
**Files:** create `courier_pending.go` (`pendingTest`, `pendingBlow`,
`join`, `joinPhase`), `courier_pause.go` (`courierFrame`, `frozenCourier`,
`courier.offer`, `courier.resume`), their `_test.go`; modify `pause.go`
(`PauseStatusOffer PauseKind = "status_offer"`, `PauseVersion = 5`).
**Interfaces:** as A. `func (c *courier) freeze() (*frozenCourier, error)`;
`func (c *courier) resume(ctx, f *frozenCourier, a Answer) ([]sourced, error)`
returns the answers to join into the door's pending value. Offer costs:
see Q4 — until it is answered, `Offer.Costs` entries are paid from status
pools only and the pause's `Cost` is nil.
**Behavior:** one pause per run; the first offer that needs an outside
answer freezes. A resume whose frozen `By` status is no longer held answers
`No` without asking (`Choice no` fired nowhere) and continues. `Decline`
fires `Choice no`. `PauseVersion` 4 blobs are `ErrStalePause`.
**Tests** (`CourierPauseTestSuite`, a test door `pendingProbe` that runs a
pending test through the courier):
- `TestARolledOfferPausesAndTheBonusJoinsTheRoll`: guided holder, check DC
  15, d20 13 → pause `status_offer`, `Ask.Roll` 13; resume `Take("")`, d4 3
  → total 16, passed; `die` pool 0, guided gone `emptied`.
- `TestDecliningCostsNothing`: same, `Decline()` → total 13, failed, guided
  held with `die` 1.
- `TestTheFrozenStackCarriesTheRemainingSteps`: a status whose `rolled`
  effect does `[Offer, AskRoll]` → after the resume, the roll is made.
- `TestTheStepBudgetSpansAResume`: 60 steps, pause, 41 more → `ErrStepLimit`.
- `TestAPausedCallWritesBackWhatWasPaid`: a pool drained before the pause is
  in the returned sheet's `Statuses()`.
- `TestAStaleVersionIsRefused`: header `v: 4` → `ErrStalePause`.
- Port the bench `Example_pause` (two questions in one attack) once R6
  lands; its assertions move to `StrikeCourierTestSuite`.
- Must keep passing: `pause_test.go`, `pause_scenes_test.go`.
**Verification:** `go test -race -count=1 -run 'CourierPause|Pause' ./...`.

### Task R5: Armor class without the chain

**Delivers:** B.
**Owner:** resolution.
**Prerequisites:** R3; P1 pushed.
**Files:** create `courier_armor.go`, `courier_armor_test.go`; modify
`projection.go` (`projectCharacterOn`'s armor class read). Does not touch
`strike.go` (R6 calls `armorClass`).
**Interfaces:** `func (c *courier) armorClass(holder string) (*combat.ACBreakdown, error)`.
**Behavior:** B. A monster with an armor-reading status → `Depends` →
refusal naming it.
**Tests** (`CourierArmorTestSuite`):
- `TestUnarmoredDefenseTakesTheHigher`: barbarian Dex +2 Con +3, no armor,
  sheet 12 → 15; puts on breastplate (sheet 16) → 16, unarmored defense
  does not apply (bench `Example_live` lines 1–2).
- `TestDefenseAddsOneWhenArmored`: chain mail 16 + defense → 17; breakdown
  names `fighting_style_defense`.
- `TestShieldOfFaithOverlapsAndAddsTwoOnce`: two castings → +2.
- `TestAMonsterWithAnArmorReadingStatusRefuses`.
- `TestProjectCharacterShowsTheSameArmorClass`.
- Re-expressed with statuses (same assertions): `effective_ac_test.go`
  (`EffectiveACTestSuite`), `strike_effective_ac_refusal_test.go`.
**Verification:** `go test -race -count=1 -run 'CourierArmor|EffectiveAC|Project' ./...`.

### Task R6: The strike door's attack roll

**Delivers:** laws 3, 9, 10, 14 at the strike; A's sanctuary, Shield and
Protection; G19 crit range; Wield (martial arts, shillelagh).
**Owner:** resolution, `strike.go`.
**Prerequisites:** R4, R5; P5 for every condition the strike's events reach;
**Q1 answered** (blocking: see Q1); Q3 answered.
**Files:** modify `strike.go` (`strikeMachine` gains `pending *pendingTest`;
`Start`, `preflight` (asks `Wield`, applies `status.UseOf`),
`effectiveACStep` → `armorClass`, `afterAttackChain`, `settleHit`,
`afterOffers`; delete `sanctuaryStep`, `wardCheckStep`, `gatherAttack`,
`publishPostAttackRoll`), `strike_pose.go` (freeze `pending` and
`Courier`; `resumeStatusOffer` *new* resumer for machine `strike.status_offer`),
`attack_roll_reaction.go` and `post_hit_reaction.go` (kept only for Q1's
outcome), `sanctuary.go` (deleted at R13; no longer called).
**Interfaces:** consumes R3's `hear`, R4's `pendingTest`, R5's
`armorClass`; `StrikeOutcome` unchanged in shape (`Warded`, `TargetAC`,
`Roll`, `Total`, `Calculation`, `Critical`), `Folded` left zero on the new
path (documented on the field).
**Behavior:** order: `Wield` ask; armor class; `Attacked` (target) and
`Attack` (attacker) per Q3; `Stop` → `Warded` outcome; `OtherAttacked` for
each other participant; the die (`rollTest`); `Rolled`; `settleHit` with
`CritFrom`; on a hit, `Hit` → `Stop` cancels the hit, armor class re-read,
re-settled; then damage (R7). Advantage sources name statuses.
**Tests** (`StrikeCourierTestSuite`):
- `TestRecklessAttackGrantsAndInvites` (melee, not opportunity →
  advantage; attacked → advantage; opportunity attack → no advantage).
- `TestProneAtFiveFeetAndBeyond`.
- `TestPackTacticsNeedsAnAllyBeside`; unknown distance → refusal.
- `TestSanctuaryStopsTheAttackOnAFailedSave` and
  `...LetsItThroughOnASuccess` (bench `Example_wild` sanctuary lines).
- `TestShieldOnHitRereadsArmorClass` (bench `Example_pause` second swing).
- `TestProtectionImposesDisadvantageFromBeside`.
- `TestImprovedCriticalLowersTheThreshold`: 19 crits.
- `TestTheFoldedACDecidesTheHitNotJustTheReport` re-expressed.
- Re-expressed with statuses, same assertions: `sanctuary_test.go`,
  `protection_strike_test.go`, `strike_target_holds_test.go`,
  `attack_roll_reaction_test.go`, `strike_test.go`'s
  `TestBaneAttackUsesOneSelectedContributionAndRecordsCalculation`,
  `TestBaneWithAdvantageRollsTwoD20FacesAndOneD4`.
- Unchanged and passing: `TestTheExtremesOfTheD20DecideTheBlowWhateverTheTotalSays`,
  `TestDeliveryRangeAndLongRangeDisadvantage`,
  `TestAttackRequiresItsRollerDuringPurePreflight`.
**Verification:** `go test -race -count=1 -run 'Strike|Sanctuary|Protection|EffectiveAC' ./...`.

### Task R7: Damage and the target step

**Delivers:** C; Undead Fortitude's intended rule; law 14 for damage.
**Owner:** resolution, `target_step.go`, `strike.go` (`rollDamage`,
`rollDamageComponent`).
**Prerequisites:** R6 (same file); **Q2 answered** for step 7 of C.
**Files:** modify `target_step.go` (`targetStepInput` gains `Courier`;
`receiveDamage` loses both chain folds, gains the courier's asks,
multipliers, `DroppedToZero`, hearing), `strike.go`, `contest.go`
(`applyPreparedDamage`, `rollContestDamage`: the same target step),
`status_facts.go` only if R1 missed a fact (coordinate).
**Interfaces:** `c.dealDamage` hook implemented: a `DealDamage` step
delivers through `receiveDamage` with one component, `Cause` naming the
status.
**Behavior:** C. A blow where `DroppedToZero` returns `LeaveAt` applies
`hp - LeaveAt.HP`; trace line explains it. Multi-type `DroppedToZero`: see
Q2b.
**Tests** (`DamageCourierTestSuite`):
- `TestRageAddsOnceToATwoTypeWeapon`.
- `TestSneakAttackDoublesOnACritAndBrutalCriticalDoesNot`: crit, sneak
  2d6 → 4d6 rolled; brutal 1 weapon die → 1.
- `TestDivineFavorIsItsOwnRadiantComponent`.
- `TestGreatWeaponFightingRerollsOnlyWeaponDice`.
- `TestResistanceImmunityVulnerabilityPerComponent` (bench
  `Example_leftover` elemental lines: 10 slashing → 5, fire → 0, cold →
  20, untyped → refusal naming `type`).
- `TestUndeadFortitudeLeavesAtOneOnAPass` / `...DropsOnAFail` /
  `...NotOnRadiant` / `...NotOnACrit`.
- `TestTheTraceExplainsTheNumber` (the existing refusal still fires on a
  mismatched trace).
- Re-expressed, same assertions: `DamageCustodyTestSuite`
  (`TestResistanceHalvesDamageThroughTheOwnedFold`,
  `TestARagingTargetsResistanceReadsTheEventsDamageType`),
  `ActivationTestSuite.TestARagingCreatureHitsHarderAndTakesSlashingHalved`,
  `TestGreatWeaponFightingTraceSurvivesTheStrike`,
  `TestCriticalStrikeTracesTheDoubledPool`, `contest_damage_test.go`,
  `contest_half_test.go`.
**Verification:** `go test -race -count=1 -run 'Damage|Contest|Strike' ./...`.

### Task R8: Saves, checks and contests

**Delivers:** G.
**Owner:** resolution, `save.go`, `save_pose.go`, `save_roll.go`,
`check.go`, `check_pose.go`, `skill_roll.go`, `contest.go` (save half),
`contest_pose.go`, `death_save.go`.
**Prerequisites:** R4; P2 pushed; R7 (contest.go ordering).
**Files:** as named; `saveMachine.gatherSavingThrow` raises `Save`, passes
`Granted`/`Imposed`/`AutoFail`/`Contributions`, raises `Rolled`; delete
`gatherSaveOffers`, `gatherCheckOffers`, `describeRollContributions`.
`ResumeCheck` resumes a `status_offer` pause through the courier.
**Tests** (`SaveCourierTestSuite`, `CheckCourierTestSuite`):
- `TestDodgingGivesAdvantageOnDexSaves`; `TestRagingGivesAdvantageOnStrSavesAndChecks`.
- `TestBlessAddsADieAndBaneTakesOne`.
- `TestResistanceDieOffersAfterTheSave` (pause and resume).
- `TestPoisonedChecksAtDisadvantage`.
- Re-expressed: `CheckTestSuite.TestARagingCheckerGetsAdvantageOnAnAthleticsCheck`,
  `ContestFoldTestSuite.TestARagingSaverTakesHalfASpellsBludgeoning`,
  `ContestTestSuite.TestRagingFoldsIntoTheContestsSave`,
  `check_offers_test.go`, `save_roll_test.go`, `untrained_test.go`
  (unchanged: no condition), `death_save_test.go` (unchanged).
**Verification:** `go test -race -count=1 -run 'Save|Check|Contest|Death' ./...`.

### Task R9: Giving, casts and activations

**Delivers:** D at the doors; laws 12, 13; `Cast`/`CastSeen`.
**Owner:** resolution, `give_status.go`, `activation.go`,
`cast_application.go`, `cast_pose.go`, `cast_recipient.go`, `contest.go`
(consequences: `publishCondition`, `publishPreparedCondition`,
`replaceSameAddress`, `publishRemoval`), `obey.go`, `depart.go`
(release half).
**Prerequisites:** R8 (contest.go); task 3's `Compile` output for site
statuses given by `GiveStatus` (session passes the game; resolution gives by
id).
**Behavior:** `GiveStatus` becomes `Apply` steps run by the courier for the
input's recipients; `WhenGivenDone` acts come back as `Output.Acts`;
`replaceSameAddress` is replaced by each status's `Again` (law 15). A cast
raises `Cast` at the caster (sanctuary ends on a harmful cast, Q-free: the
`harms` fact is G23, from the spell's hostile classification the cast
already computes), `CastSeen` at observers.
**Tests:** `give_status_*_test.go` family re-expressed (again, kept,
receivers, said, when-given, heal); `linked_application_test.go`,
`linked_cast_test.go`, `bless_test.go`, `guiding_bolt_test.go`,
`depart_test.go`; new `TestAKeptByGiverStatusEndsWhenTheLastRecipientLeaves`,
`TestARepeatGivingFollowsAgain` (replace, stack, overlap, ignore), bench
`Example_wild` counterspell.
**Verification:** `go test -race -count=1 -run 'Give|Linked|Cast|Activation|Depart|Bless' ./...`.

### Task R10: Boundaries and rests

**Delivers:** E.
**Owner:** resolution, `boundary.go`, `boundary_checks.go` (deleted),
`short_rest.go`, `long_rest.go`, `status_round_counts.go`, `resolve.go`
(the round-count and next-turn subscriptions).
**Prerequisites:** R3, P0. Parallel with R6–R9 (no shared file).
**Behavior:** E's table; `BoundaryOutcome.Ended` from `goneRecord`s;
`BoundaryOutcome.FollowUps` from saves carried by `TurnEnd`.
`StatusRoundCountChanges` and `NextTurnsAwaited` stay empty on the new path
(design Open "time outside a fight"; encounter's lapse timers keep running
and reach statuses as `Lapsed`).
**Tests:** `BoundaryTestSuite` all methods re-expressed;
`boundary_ended_test.go`, `turn_end_saves_test.go`,
`status_ends_by_name_test.go`, `fight_start_status_test.go`,
`relocated_status_test.go`, `lapse_status_test.go`, `short_rest_test.go`,
`long_rest_endings_test.go`; new `TestOtherTurnEndCountsTheCastersTurns`
(guiding bolt: two of the caster's turn ends), `TestRageSurvivesItsFirstTurnEnd`
(grace), `TestLapsedReachesOnlyTheStatusOfThatLink`.
**Verification:** `go test -race -count=1 -run 'Boundary|Rest|Lapse|Fight|Relocated|TurnEnd' ./...`.

### Task R11: Preview

**Delivers:** F; law 14.
**Owner:** resolution, `inform.go`.
**Prerequisites:** R3. Parallel with R6–R10.
**Interfaces:** `InformAttackOutput` gains `Rows []status.Row`,
`ByTarget map[string][]status.Row`, `HeldByTarget map[string][]status.Row`
replacing the `contributions.Effect` lists (session consumer, P6).
`InformAttackInput.Game`, and `Held` for the actor from its own sheet.
**Tests** (`InformAttackTestSuite` re-expressed):
`TestThePreviewEqualsTheFiring` (the bench `Example_preview` table as
assertions: blessed applies +1d4, archery does not apply with its reason,
dodging depends `seen is missing`, sneak attack depends `mode is missing`;
then the strike with the same facts joins exactly the applying rows);
`TestAPreviewSpendsNothing`; `TestOnlySeenHoldingsAreAsked`.
**Verification:** `go test -race -count=1 -run InformAttack ./...`.

### Task R12: Movement and the opportunity attack

**Delivers:** `LeavingReach`, `LeftReach`, `MakeAttack`; G15.
**Owner:** resolution, `movement.go`, `movement_pose.go`.
**Prerequisites:** R6 (strike), R4.
**Behavior:** the mover hears `LeavingReach` per reactor (`FacetAttacker`);
`Stop` (disengaging) removes that reactor's trigger. Each remaining reactor
hears `LeftReach`; its opportunity-attack `Offer` is answered through the
existing `movementMachine.react` path (player → `PauseOpportunity`, driven →
`MovementInput.Reactions`), preserving today's behaviour; `Choice` yes
returns `MakeAttack{To: "mover"}`, which the courier's `makeAttack` hook
turns into the existing `swing` `Request` with `onPause`.
`MovementChain` is no longer folded.
**Tests:** `movement_test.go`, `encounter_reach_test.go`,
`driven_dash_test.go` re-expressed; new
`TestDisengagingProvokesNothing`, `TestAnUnseenMoverIsNotOffered`.
**Verification:** `go test -race -count=1 -run 'Movement|Reach|Dash' ./...`.

### Task R13: Delete the legacy path

**Delivers:** law 24 for this module; plan task 7's resolution half.
**Prerequisites:** R5–R12 on the branch; task 4 complete (every condition's
assertions passing as data, law 25).
**Files:** delete `application_binding.go`, `prepared_application_condition.go`,
`give_status_group.go`, `give_status_receiver.go`, `ended_names.go`,
`carried_removals.go`, `concentration.go` (collector half; the Output
fields it fed are filled from `goneRecord`s or emptied — see seams),
`sanctuary.go`, `boundary_checks.go`, `damagetaken.go` follow-ups,
`frame.go` held projection, `status_round_counts.go`, `doorShape` and
`requireShape`; remove every import of `conditions`, `rulebooks/dnd5e/effects`
and legacy `mechanics/effects` names; `go mod tidy` **in this module only**.
**Tests:** the whole suite; a new `TestNoConditionPackageIsImported`
(reads `go list -deps` output in the test via `go/build`? — simpler: a test
that parses every non-test file's imports with `go/parser` and refuses the
three paths).
**Verification:** `go test -race -count=1 ./...`; `go vet ./...`;
`gofmt -l .`; `git grep -n 'dnd5e/conditions\|dnd5e/effects' -- '*.go'`
prints nothing.

## Parallel work and file order

| track | tasks | files it owns | can run beside |
|---|---|---|---|
| spine | R1 → R2 → R3 → R4 | `status_facts.go`, `resolve.go`, `courier*.go`, `pause.go`, `errors.go` | nothing before R3 |
| armor | R5 | `courier_armor.go`, `projection.go` | R10, R11 (after R3) |
| attack chain | R6 → R7 → R8 → R9 | `strike*.go`, `target_step.go`, `contest*.go`, `save*.go`, `check*.go`, `give_status*.go`, `activation.go`, `cast*.go`, `depart.go` | R10, R11 |
| boundaries | R10 | `boundary*.go`, `short_rest.go`, `long_rest.go`, `status_round_counts.go`, round-count lines of `resolve.go` | R5–R9, R11 |
| preview | R11 | `inform.go` | R5–R10 |
| movement | R12 | `movement*.go` | after R6; beside R7–R11 |
| deletion | R13 | everything above | last |

Files that force an order: `strike.go` (R6 then R7), `contest.go` (R7 then
R8 then R9), `resolve.go` (R2 then R3's one field then R10's
subscriptions), `errors.go` (spine only; later tasks add errors in their own
files), `status_facts.go` (R1; R7 edits only if R1 missed a fact),
`depart.go` (R9 release, R10 `RunEnd` — R10 owns `endRunThenRead`, R9 owns
`release`; do R9 first). Parallel worktrees branch from the spine head and
are merged into the courier branch in the order above.

## Requirement coverage

| requirement | task(s) | proof |
|---|---|---|
| Law 3: the courier raises events and carries steps; a status never carries its own | R3, R6–R12 | every door test drives `Resolve`; no status code runs outside `courier.carry` (`TestAResultFiresAtTheStatusThatAsked`) |
| Law 9 / C5: a missing fact refuses, asking says depends | R1, R3, R11 | `TestAMissingFactRefusesTheFiringAndNamesTheStatus`; R11's depends rows; `TestAMonsterWithAnArmorReadingStatusRefuses` |
| Law 10: all-or-nothing pay; nobody asked what they cannot pay; the door pays | R3, R4 | `TestAnUnpayableOfferAsksNobody`; `TestDecliningCostsNothing`; existing `TestTakingAPostHitReactionChargesTheFrozenPrice` |
| Law 12: reason on ending | R3, R10 | `TestLinkEndedSaysHowManyRemain` (reasons emptied, rule); `Ended` results carry the reason |
| Law 13: link and how many remain | R3, R9 | `TestLinkEndedSaysHowManyRemain`; `TestAKeptByGiverStatusEndsWhenTheLastRecipientLeaves` |
| Law 14: preview equals firing | R3, R11, R7 | `TestAskChangesNothing`; `TestThePreviewEqualsTheFiring` |
| C1: a pending event | R4, R6, R7, R8 | `TestARolledOfferPausesAndTheBonusJoinsTheRoll`; sanctuary, Shield, Protection, Undead Fortitude tests |
| C2: dice rolled by the courier, crits double | R7 | `TestSneakAttackDoublesOnACritAndBrutalCriticalDoesNot`; `TestGreatWeaponFightingRerollsOnlyWeaponDice` |
| C3: the numbers Fill reads | R1 | `StatusFactsTestSuite`; bench `Example_live` refusal on `barbarian_level` |
| C4: spent at the firing, never at the ask | R3, R11 | `TestAskChangesNothing`; `TestAPreviewSpendsNothing` |
| C5 | as law 9 | as law 9 |
| One flip | R2, R13 | `TestTheFlipGuardRefusesBothDirections`; R13's import test |
| Real pause | R4 | `TestTheFrozenStackCarriesTheRemainingSteps`; `TestAStaleVersionIsRefused` |
| Hydrate, copy, write back on success | R2 | `CourierHeldTestSuite` |
| Port old behaviour; Undead Fortitude intended | R5–R12 | each re-expressed legacy test keeps its assertions; R7's four fortitude tests |

Deferred with authority: time outside a fight (design Open) — R10 keeps the
host's lapse timers. Not in scope: `Doused`, `StoodUp`, `Inspire` raisers
(no verb exists).

## Provider/consumer seams

| provider | consumer | contract | availability | proof |
|---|---|---|---|---|
| leaf `mechanics/effects` (task 1) | R3 | `Held.Ask/Hear/Take/Leave/Pay`, `Gone`, reasons, `Status.Title/Detail` | pushed `31622472` | R3 suites build against the pin |
| P0, leaf | R3, R4, R10 | `HearAt`, `AskAt` | not built | `TestAResultFiresAtTheStatusThatAsked`, `TestLapsedReachesOnlyTheStatusOfThatLink` |
| `status` (task 2) | R1–R12 | subjects, facets, kinds, `Fill`, `Tally`, `Taken`, `ArmorClassOf`, `CritFrom`, `UseOf`, `Cancel`, `Rows`, `Game.Give/Load`, `ToData` | pushed `21959aca` (moving) | every suite; re-pin at each push |
| P3, `status` | R4 | `EncodeDos`/`DecodeDos` | not built | `TestTheFrozenStackCarriesTheRemainingSteps` |
| P4, `status` | R5–R9 | `RefOf(id) *core.Ref` | not built | roll calculations validate (`ValidateRollCalculation`) in R6/R8 tests |
| P1, character/monster | R5 | `SheetAC`, `WearsArmor`, `HasShieldEquipped` | not built (last one exists) | `CourierArmorTestSuite` |
| P2, saves/checks | R8 | `Granted/Imposed/AutoFail` inputs | not built | `SaveCourierTestSuite` |
| P5, task 4 rulebook set | R6–R13, tests | `status.Rulebook()`; ids equal to today's condition ids | in progress | each re-expressed test builds its game from it |
| `character`/`monster` `Statuses()`/`SetStatuses` | R2 | saved `[]status.Data`, dirty only on change | in status-kinds head | `CourierHeldTestSuite` |
| R2 | session (task 6) | `Input.Game` and the `Game` field on each entry input | this PR | session's suites after it adopts the pin |
| R3 | session | `Output.Acts []StatusAct` (show, pass, relocate, heal, move) | this PR | session test applying a `relocate` act |
| R3/R10 | session, encounter | `Output.Ended` as `encounter.ActivationResult` (unchanged shape; ref now `dnd5e:statuses:<id>`, source id = link) | this PR | session `status_landing` tests; encounter unchanged |
| R7/R13 | session | `Output.ConcentrationChecks/Breaks` emptied on the new path; the save is on `Output.Saved`, the end on `Ended` | this PR | session's concentration telling re-expressed in task 6 |
| R11 | session | `InformAttackOutput.Rows/ByTarget/HeldByTarget` as `[]status.Row` | this PR | session information tests in task 6 |
| R4 | session | `PauseStatusOffer`, `PauseVersion` 5; `Ask` and `Cost` as today | this PR | session pause round-trip test |
| facts maker R1 | R6–R12 | events by subject; `statusDamageEvent` once per blow | R1 commit | R6/R7 suites |

## Plan checks and findings

- Every task's tests assert behaviour that the old code or the bench pins;
  no test asserts an unsettled question (Q1–Q4 tests are named only where
  the default below is adopted).
- The integration check of the joined path is the walk (plan task 7),
  after session adopts this PR's pushed head; no task here claims it.
- Finding: the facts maker fires `damage` per component
  (`statusDamageEvents`); a per-blow bonus would be added once per
  component. Disposition: R1 changes it to once per blow (a door decision
  the survey flagged).
- Finding: `InformAttack` and the concentration outputs change shape for
  session; listed as seams, consumed in task 6.

## Architectural questions

**Q1 (blocking R6): the strike cannot be one system while two features
stay on its chains.** `features/warding_flare.go` subscribes
`AttackChain` (`onAttack`, a before-roll offer that imposes disadvantage
through `answerBeforeRoll`) and reads incapacitation through
`castView.HasCondition`; `features/wrath_of_the_storm.go` subscribes
`PostHitChain`. Neither is a condition, so the brief's bus-stays rule keeps
them, but Warding Flare's disadvantage and the statuses' modes would then
join one d20 — two systems inside one roll. Options: (a) both become
rulebook statuses (Warding Flare: `attacked` → `Offer` costing the
reaction and its pool → `Choice` → `Mode{disadvantage}`; Wrath:
`hit`/`damage` → `Offer` → `AskSave` + `DealDamage`), added to task 4's
families; the strike stops publishing `AttackChain` and `PostHitChain`.
(b) Keep them on the bus and accept the merge for features only.
**Recommendation: (a).** It is the only way the one-flip rule holds at the
strike, and both rules fit existing kinds.

**Q2 (blocking R7's step 7): hearing damage per component or per blow.**
`Damaged` carries one `FacetType`, so answers (resistance) must be asked per
component (G10). Hearing it per component makes concentration ask one save
per damage type and work its DC from part of the damage (the old collector
saves once per blow on the whole amount, `damagetaken.go`); hearing it once
per blow leaves `FacetType` out on mixed damage, and every type-reading
`Damaged` effect then refuses (law 9). Options: (a) a new per-blow subject
(`hurt`: total taken, type only when single) for steps, `Damaged` kept per
component for answers — a word for the status owner; (b) hear per component
and accept the departure. **Recommendation: (a).** Q2b, the same for
`DroppedToZero` on a mixed blow (a paladin's radiant rider against a
zombie): with (a)'s rule the type is left out and Undead Fortitude's
`when type` refuses; ruling needed on whether fortitude reads "any
radiant" (then a fact `has_type` list) — recommend the operator rules RAW
("unless the damage is radiant": any radiant component denies the save) and
the status owner adds a `radiant: yes/no` fact on `dropped_to_zero`.

**Q3 (blocking R6's order): who hears first under a ward.** Old: the ward
save comes before the attack chain, so a warded attack spends nothing of
the attacker's (helped, true strike) and does not end hidden; but the
attacker's own Sanctuary ends on the attempt regardless
(`strike.go` `sanctuaryStep`). New: Sanctuary's self-break is `ends on
attack`, so the attacker must hear `Attack` to end it, and hearing `Attack`
also spends helped and ends hidden. Options: (a) target hears `Attacked`
first; on `Stop` the attacker still hears `Attack` (self-break works;
helped/hidden spent on a warded attack — a departure); (b) attacker first,
same departure plus the ward checked after the attacker's own answers; (c)
a status word for "declares an attack" heard before the ward, `attack` only
when it proceeds. **Recommendation: (c) if the status owner accepts one more
subject, else (a).**

**Q4 (R4): what an `Offer` costs when the cost is the turn's economy.** A
reaction is the sheet's action economy (`combat.SpendProfile`,
`reactionCost` in `cost.go`), not a status pool; `Offer.Costs` names status
pools only (`effects.Cost`). Options: (a) a reserved status name `turn`
whose resources `action`, `bonus_action`, `reaction`, `movement` the
courier prices as `Pause.Cost` through the one price table; (b) an economy
field on `Offer` (a kind change); (c) a `turn` status held by everyone — a
second representation of the economy, refused by the toolkit's "one way to
represent data". **Recommendation: (a)**, with `Game.Check` refusing a
status that declares id `turn`.

**Q5 (R4/R6): who answers an offer to a creature nobody plays.** Old
Protection never asks (it spends the reaction itself,
`fighting_style_protection.go:230`); movement asks a driver through
`MovementInput.Reactions`. Options: (a) every door takes an optional
`Chooser` capability on its input and pauses only when it is nil or
declines to answer; (b) always pause and let session answer for NPCs.
**Recommendation: (a)**, mirroring `ReactionAttacks`; Protection's
autofire is then the NPC chooser's answer, the old behaviour.

## What I did not read

- `AGENTS.md` past its first ~6,000 characters; `README.md`,
  `ARCHITECTURE.md`, `knowledge/` of resolution; `docs/how-to/run-tests.md`
  (the pre-commit gates are cited, not read).
- Bodies of `contest.go`, `activation.go`, `give_status.go`, `cast*.go`,
  `movement.go`, `depart.go`, `short_rest.go`, `long_rest.go`,
  `check.go` past their outlines; `frame.go` beyond the survey's spans;
  `truth.go`, `surface.go`, `action.go`, `sequence*.go`. The `Request`
  graph (which machines request which) was taken from `step.go`'s comments,
  not traced; `requireShape` per machine is chosen so that a nested machine
  still on the old path refuses rather than ignores.
- Test bodies: names only, except the bench's examples. "Re-expressed, same
  assertions" assumes each named test's assertions are about behaviour and
  not about the bus; an implementer must check each.
- `status/compile.go`, `say.go`, `words.go`; `checks/checks.go` past its
  outline; `session` and `encounter` beyond the survey.
- Nothing was built or run. `combat.ACSourceCondition` was confirmed in
  `combat/ac.go`.

## Decisions on the architectural questions

Taken on 2026-12-24 by the session driving the wave, within the design; each
is the operator's to overturn on rpg-project#1932.

- **Q1: Warding Flare and Wrath of the Storm become rulebook statuses.** The
  strike stops publishing `AttackChain` and `PostHitChain`; one roll is never
  two systems. They are ported as a seventh family.
- **Q2: a per-blow subject for steps.** `damaged` stays per typed component
  and is where answers (resistance, immunity, vulnerability, `leave_at`) are
  asked. A new subject, heard once per blow with the total taken, is where
  steps fire (concentration's save, Armor of Agathys). Its type fact is set
  only when the blow has one type.
- **Q2b: any radiant component denies Undead Fortitude's save.** Assumed from
  the rules text; a fact on `dropped_to_zero` and on the lethal `damaged`
  says whether the blow carried radiant damage. Open to the operator.
- **Q3: a "declares an attack" subject.** Heard by the attacker before the
  target is asked anything; `attack` is heard only when the attack proceeds.
  A warded attack therefore spends nothing of the attacker's and still ends
  the attacker's own Sanctuary.
- **Q4: the reserved name `turn`.** An offer's cost may name `turn` with the
  resources `action`, `bonus_action`, `reaction` and `movement`. The courier
  prices it through the sheet's one action economy. No creature holds a
  `turn` status, and `Game.Check` refuses a status with that id.
- **Q5: an optional chooser on each door.** A door pauses only when no
  chooser is given or the chooser declines to answer.
