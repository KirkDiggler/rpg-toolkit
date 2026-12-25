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
  tags (inside-out). Operator-owned: overturning any decision on
  rpg-project#1932, each merge, the walk on :3030.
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
- **Inspected baseline.** Written first at leaf `31622472`, status
  `21959aca` and facts `1d48bbdf`; corrected on 2026-12-24 against:
  - `origin/feat/effects-leaf` `mechanics/effects` at `939b2e83`
    (`HearAt`/`AskAt`, `Ending.Why`, `pools.Resource.From`; `Held.Take` and
    `Held.Give` return an error).
  - `origin/feat/status-kinds` `rulebooks/dnd5e/status` at `154f4ee4`
    (`courier.go`, the seven families joined in `Rulebook()`, `FillFor`,
    `Count`, `DealDamage.Dice`/`Half`, `within_30ft`, `save_dc`).
  - `origin/feat/resolution-status-facts` `rulebooks/dnd5e/resolution` at
    `383c1f75` (R1 and R2 committed, see their tasks), pinning
    `mechanics/effects@851921c9` and `rulebooks/dnd5e@c540479c`.
  - The family reports `report-status-round4.md`, `report-join.md`,
    `report-cleric.md` and `facts-owed.md` (job tmp).
  - The bench: `rpg-toolkit/.worktrees/prototype-effects`
    `prototypes/effects/resolution` at `cede4ed3`.
  - Survey `seams-survey.md` and inventory `conditions-inventory.md`
    (job tmp), every cited line re-read where this plan relies on it.
- **Sequence.** Development order below; R1 → R2 → R3 → R4 are the spine.
  Merge order: `mechanics/effects` (plan task 1 plus P0), then
  `rulebooks/dnd5e` (plan tasks 2–4 plus P1–P6), then this module, then
  `session` (plan task 6). This PR adopts the providers' CI tags before it
  merges. Nothing merges to unblock anything.
- **Open items.** Q1–Q5 are decided (last section) and built into the
  status words. Still open: `concentrating` is not in `Rulebook()` at
  `154f4ee4` (R7, R9 and R13 need it; owner of task 4); the old feature
  `features/warding_flare.go` and `features/wrath_of_the_storm.go` still
  subscribe the strike's chains until their features give the statuses
  (session plan, task S3).

## How the courier works (the answers to A–G)

This section is the design every task consumes. Names marked *new* are
introduced by the task in brackets.

### The courier and what it holds [R2, R3]

- `type courier struct` *new* (`courier.go`): `game *status.Game`,
  `held map[string]status.Held` (the working copy, one per participant id),
  `cast *Participants`, `roller dice.Roller`, `steps int`, `gone []goneRecord`,
  `acts []StatusAct`, `given []givenRecord`, `frames []courierFrame` (see A).
- `Participants` gains `courier *courier`; `attachAll` (`resolve.go`,
  `attachAllInput.Game`) builds it after the sheets load (`loadCourier`,
  `courier_held.go`): for each participant, in cast order,
  `Game.Load(&status.LoadInput{Saved: d})` for each `d` in
  `Character.Statuses()` / `Monster.Statuses()`. The working copy is the
  courier's; sheets are untouched until write-back. Built in R2
  (`b085550f`).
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

1. Add the holder's own numbers (`statusHolderNumbers`) under the event's,
   including `save_dc` (the holder's current spell save DC, when it casts)
   on every event.
2. `Held.Ask(e)`. Any answer with `State == effects.Depends` refuses the
   firing: `ErrStatusCannotAnswer` *new*, message
   `"<holder>'s <status> cannot answer %q: <why>"` (bench `run.fire`). Law 9.
3. `Held.Hear(e)` for dos, the new `Held` and `[]effects.Gone`.
4. Pair the applying answers of step 2 with the dos of step 3 to name each
   do's status (`pairAnswers` *new*: walk the `Applies` answers in order,
   take `len(a.Do)` dos for each; what remains are the dos of statuses
   ending, named from the `Gone`s). A count that does not match is
   `ErrAskHearDisagree` *new* — the leaf promises they are one walk.
5. `status.FillFor(st, dos, numbers)` each status's dos, `st` the held
   status the dos came from: the numbers it was given with win over the
   event's and the holder's (sanctuary's caster's `save_dc`, raging's
   `damage_bonus`, improved critical's `crit_from`). A missing number
   refuses with the status named.
6. Split: answers (`Mode`, `Bonus`, `Resistance`, `Immunity`,
   `Vulnerability`, `AutoFail`, `Reroll`, `CritRange`, `LeaveAt`, `Stop`) go
   to the door; steps are carried (below); `Stop` is both an answer and the
   instruction to stop. The dos of a status that ends on this firing are
   joined like any other (hidden's advantage on the attack that ends it).
7. Each `Gone` is recorded with its `Why` (the ending's own reason, or the
   leaf's `emptied`/`replaced`/`ended`/`done`) and told (D), then
   `LinkEnded` is raised.

A **question** (`ArmorClass`, `Sheet`, `Speed`, `AbilityScore`,
`MaxHitPoints`, `Initiative`, `Can`, `Appearance`, `Wield`) is never heard:
`courier.ask(at) ([]sourced, error)` *new* runs steps 1, 2, 4 and 5 on
`Ask` alone and changes nothing. `Game.Check` already refuses a step on a
question, so nothing is lost.

Firing a result back "at the status that asked" (`SaveResult`,
`RollResult`, `Choice`, `Lapsed`, per their godoc in `status/subjects.go`)
uses the leaf's `Held.HearAt`/`Held.AskAt` (P0, landed at `5a8fb0b8`). The
status is found again by `(Name, Link)` of the `sourced` that asked, first
match, because any `Hear`, `Take`, `Pay` or `Leave` between may have moved
it.

### A. A pending event (C1)

**Where the working value lives.** Each door that runs a test or a blow
holds a typed, JSON-serialisable working value on its machine *new*:

```go
// pendingTest is a d20 test still open: what has joined it so far.
type pendingTest struct {
    Kind     effects.Value   // status.RollAttack, RollSave, RollCheck (FacetRollKind)
    Roller   string
    Granted  []statusSource  // Mode advantage answers, by status
    Imposed  []statusSource  // Mode disadvantage answers
    Amount   int             // Tally Amount of untyped Bonus answers
    Dice     []sourcedDice   // Tally Dice, Kept (NoCrit) and Minus (Subtract)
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
| declared | `DeclaresAttack` (attacker), its results | Stop (nothing else is pending yet; its endings run: sanctuary's self-break) |
| before the die | `Attacked` (target), `Attack` (attacker, only when the attack proceeds), `OtherAttacked`→`Choice`, `Targeted`, `Save`, `Check`, results of steps carried from those | Mode, Bonus, AutoFail, CritRange (attack only), Stop |
| after the die | `Rolled`→`Choice` (number `roll`) | Bonus; Mode (a Mode that changes the cancelled result rolls one more d20 and keeps by the new mode, recorded in the keep record) |
| after the hit | `Hit`, its results | Stop (the hit does not land); a re-read armor class (below) |
| the blow | `Damage` (dealer, once per blow) | Bonus, Reroll |
| the blow | `Damaged` (asked, never heard, per component) | Resistance, Immunity, Vulnerability, LeaveAt |
| before it lands | `DroppedToZero` (heard once, blow pending), its results | LeaveAt (lowest wins), Stop |
| after it lands | `Hurt` (heard once per blow) | none: steps only (concentration's save, damage back) |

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
status.RefOf(id), Name: status.TitleOf(held, id), Description: Offer.Says
or the status's Detail, SourceID: holder}, Roll, Total}, Cost: <the turn
part of status.SplitCost(Offer.Costs), priced through the one price
table>, Frozen}`. `PauseVersion` becomes 5. On `Resume`: the door's resumer
rebuilds the machine with the frozen pending value; on a yes the door
charges `Pause.Cost` and the courier pays the held part of `SplitCost` with
`Held.Pay`, fires `Choice{FacetFor, FacetChoice}` at the offering status
(`HearAt`; on `Rolled` with the number `roll`), appends its answers to the
top frame's `Joined`, carries `Remaining`,
pops, and continues outward until the stack is empty; then the door joins
everything and goes on from the phase it froze in. Held statuses are not
frozen: they were written back at the pause and are loaded again.

**Who answers.** Each door's input takes an optional `Chooser` (decision
Q5). A door pauses only when it was given none or the chooser declines to
answer; the default chooser for a creature nobody plays answers yes, which
keeps the old autofire of protection and the opportunity attack (their
godoc in `rulebook_styles.go`, `rulebook_standard.go`).

**The step limit.** `courierStepLimit = 100` *new*. Every carried step
(each `Apply` recipient, `End`, save, roll, offer, strike, damage) adds one
to `courier.steps`; `frozenCourier.Steps` carries the count across a
resume, so one interaction and all its resumes share one budget. Past it:
`ErrStepLimit` *new*, naming the holder, status and subject that took the
101st step.

**Where each named case sits in the real machines.**

- Guidance, Resistance, Inspiration: `Rolled` with `FacetRollKind` raised by the
  roller after the d20 (`afterAttackChain`'s roll in `strike.go`; the save
  and check rolls in R8). Replaces `gatherPostRollOffers`,
  `gatherSaveOffers`, `gatherCheckOffers` and the `PostRollOffer`,
  `PostSaveRollOffer`, `PostCheckRollOffer` chains, whose only subscribers
  are conditions (`guided.go`, `inspired.go`, `resistance.go`,
  `guiding_bolt.go`).
- Sanctuary: the attacker hears `DeclaresAttack` first (the attacker's
  own sanctuary ends there, Why `broken`); the target hears `Attacked`,
  where the ward's `AskSave{To: "attacker", DCFrom: "save_dc"}` (the
  caster's DC, given with the ward) is carried before the die; a failed
  `SaveResult` returns `Stop`, the attacker never hears `Attack` (so a
  warded attack spends nothing of the attacker's), and the strike ends with
  its existing `StrikeOutcome.Warded` (the `WardOutcome` shape kept, filled
  from the `statusSource`). A spell's targeting is `Targeted` (the ward
  against spells, when `harms` is yes). Replaces `sanctuaryStep`,
  `wardCheckStep`, `strikeWards`, `endSanctuaryIfHeld` (`strike.go`,
  `sanctuary.go`). Decision Q3.
- Undead Fortitude: `DroppedToZero` heard once per blow in the target step
  after settlement and before the sheet applies (E, R7), with `radiant`,
  `critical` (`no` for a blow no attack roll dealt) and the number
  `damage`, the blow's total. Its `AskSave{Con, DC 5, DCFrom damage, DCPlus
  5}` result returns `LeaveAt{HP: 1}`; the applied total becomes `hp - 1`,
  with one trace line `"left at 1 hit point by <title>"` so the trace check
  holds.
- Shield-style on `Hit`: the target hears `Hit` after `settleHit`; an
  `Offer` pauses for the target; `Choice` yes carries the status's `Apply`
  (e.g. `shielded`); the strike re-reads armor class (B) and re-settles
  (natural 20 still hits). The bench's order (`Table.strike`).
- Protection: every participant other than attacker and target hears
  `OtherAttacked` before the die, in cast order, with `FacetTarget`,
  `FacetAttacker`, `FacetTargetAlly`, `FacetBesideHolder`, `FacetShield`,
  `FacetReach`; its `Offer` costs `{turn: {reaction: 1}}`, is not put to a
  protector who cannot pay it, and pauses for the protector unless its
  chooser answers (any audience: `PauseStatusOffer` lifts `pose`'s "only
  the roller is asked" refusal for status offers only); `Choice` yes
  returns `Mode{disadvantage}`, joined to the attacker's `pendingTest` as
  `Imposed` sourced to the protector.
- Warding Flare: on `Attacked` with `seen` and `within_30ft`, an `Offer`
  costing `{turn: {reaction: 1}, warding_flare: {uses: 1}}`; `Choice` yes
  returns `Mode{disadvantage}` for the attacker's pending roll (decision
  Q1).
- Wrath of the Storm: on `Hit` with `seen` and `within_5ft`, two offers (one
  per damage type) at the same cost; a yes to one spends the reaction, so
  the second is priced again and not asked. The yes carries
  `AskSave{To: "attacker", Dex, DCFrom: "save_dc"}` (the holder's own DC
  from the event) and its `SaveResult` a `DealDamage{Dice: "2d8", Type,
  To: "saver"}`, `Half` on a pass.

### B. Armor class

No armor class without conditions exists today: `Character.EffectiveAC`
(`character/character.go`) builds armor + capped Dex + shield and then folds
`combat.ACChain`, whose only subscribers are conditions
(`fighting_style_defense`, `shield_of_faith`, `unarmored_defense`);
`Monster.EffectiveAC` folds the same chain over the stat block's `ac`.

- **Prerequisite P1 (landed in `rulebooks/dnd5e` at the status-kinds
  head):** `(*Character).SheetAC() *combat.ACBreakdown` (the breakdown
  `EffectiveAC` builds before it publishes, with no bus and no error),
  `(*Character).WearsArmor() bool`, `(*Monster).SheetAC()`.
  `HasShieldEquipped()` exists on both (`combat.Combatant`).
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
   the primary component's total, and number `weapon_die` = the faces of
   the primary weapon component's die (left out when the attack has no
   weapon die). `statusDamageEvent` is built (R1, `0c3acb8a`). A blow no
   attack dealt says `weapon: no` (`383c1f75`).
3. `status.FillFor` first (it turns brutal critical's `DieFrom:
   "weapon_die"` and `Count` into dice), then `status.Tally` of the `Bonus`
   answers: `Amount` is a modifier line on the primary component; `Dice`
   rolled by the courier through `rolls.ResolveContributions` as
   `DiceContribution`s sourced to the status, doubled (rolled twice) on a
   critical; `Kept` (written `NoCrit`) rolled once; `Minus` (written
   `Subtract`) taken away; each `Typed` bonus a new `DamageComponent` of its
   type, its dice doubled on a crit unless `NoCrit`. Every die lands in the
   component's trace with its source.
4. `Reroll`: the highest `Below` of the answers; `Weapon: true` rerolls only
   the primary component's weapon dice, otherwise every damage die rolled in
   step 3 too; each reroll once, the new face kept, recorded as a reroll in
   the trace (the trace already carries ordered rerolls).
5. Target: `ask` `Damaged` per component (`statusDamagedEvents`, number
   `damage` = the component as dealt; `to_zero` added by the courier once
   the components' answers settle the blow; `radiant` for the whole blow),
   `status.Taken` per component. `Damaged` is a question: it is never
   heard, and `Game.Check` refuses a step, drain or ending on it. The
   multipliers reach `combat.SettleDamage` as today's `DamageMultiplier`s
   (Immunity → factor 0, Resistance → half, Vulnerability → double, each
   sourced to the status) so `receivedTrace` and the "trace explains the
   number" refusal hold unchanged. `IncomingDamageChain` and `DamageChain`
   are no longer published (only conditions and `effects/attach.go`
   subscribe them).
6. `DroppedToZero` (A) when `hp - settled <= 0`: heard once, the blow
   pending, before the sheet applies; `LeaveAt` (lowest wins) and `Stop`
   join the blow; a status that ends here (raging) ends whatever a
   `LeaveAt` keeps.
7. The target **hears** `Hurt` once per blow after it lands (decision Q2),
   with `type` only when the blow had one type, `by`, `critical`,
   `attacker`, `radiant`, the attack's facts, and the number `damage`, the
   total taken. Its steps (concentration's save, Armor of Agathys' damage)
   are carried after the sheet applies, and endings on damage happen here
   (raging's activity `Unless` reads `hurt`).

### D. Giving and ending [R3, R9]

- `Apply{Status, To, With, Link}` (`courier.give` *new*): for each
  recipient of `To` (`"holder"`, a part of the event, `"everyone"`, or a
  creature id that a `$giver` hole filled), the recipient hears `Given` with
  `FacetStatus`, `FacetGiver` **before every giving** (a same-caster recast
  ends there, Why `recast`, under `Again: Stack`); a `Stop` among its
  answers keeps it from landing (recorded as a `givenRecord{Stopped:
  true}`); otherwise `Game.Give(&GiveInput{ID, With})` with `giver` filled
  by the courier when `With` leaves it out (`status.GiverHole`), which also
  sizes each `From` resource from the giving's number (`uses`,
  `turn_ends`) and refuses a giving without it; `Status.Link = Link`; then
  `Held.Take`, whose error (a resource still unsized) fails the step naming
  the status. The `Taken` dos are carried with the recipient as holder; a
  fleeting status is gone `Done` after acting (leaf). `Replaced` ends are
  recorded and told. Within one casting's steps, the order written is the
  order given (sanctuary before the `sanctuary_immune` that would stop
  it).
- `Count{Name, Rounds}` (`courier.count` *new*): appended to
  `Output.StatusRoundCountChanges` as `{Member: holder, ApplicationID:
  status.Link, CountName: Name, Rounds}`; the host keeps the rounds in or
  out of a fight and sends back a `Lapse` (E). A `Count` on a status with no
  link is `ErrBadStep` naming the status: every giving that can carry a
  count gets the giving's link (R9).
- `End{Status, Link, To}`: `Held.Leave(match, effects.Ended)` on each holder
  of `To`; `"everyone"` is every participant in `cast.IDs()`. An `End`
  naming neither status nor link is `ErrBadStep`.
- `LinkEnded`: after any `Gone` with a `Link`, every participant still
  holding a status with that link hears `LinkEnded` with `FacetLink` and
  `FacetLeft` = how many statuses with that link the **others** hold
  (bench `run.left`). Laws 12, 13.
- Every `Gone` becomes an `encounter.ActivationResult{Kind:
  ResultConditionRemoved, Address: {MemberID, ConditionKey{ConditionRef:
  status.RefOf(id).String(), SourceID: link}}, Name: status.TitleOf(held,
  id), Detail: Gone.Why}` on `Output.Ended`; every landed `Apply` a
  `ResultConditionApplied`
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
| `Lapsed` (`FacetCount` = `Lapse.CountName`) | `boundaryMachine.lapse` | the status whose `Link` is `Lapse.ApplicationID`, held by `Lapse.Member` (`HearAt`); none held: nothing |
| `RunEnd` | `depart.go` `endRunThenRead` | the leaver |
| `ShortRest` / `LongRest` | `shortRestOn` / `longRestOn` | the rester |
| `DroppedToZero`, `Hurt` | the target step (R7) | the target |
| `DeclaresAttack`, `Attack` / `Attacked`, `Hit`, `OtherAttacked` | the strike (R6) | attacker / target / every other participant |
| `Targeted` | the cast door, per target (R9) | each target |
| `StoodUp` | the movement door when a prone creature stands (R12) | the mover |
| `Given` | `courier.give` | the recipient |
| `Cast` / `CastSeen` | the cast and activation doors (R9) | caster / every participant whose frame says it sees the caster |
| `LeavingReach` / `LeftReach` | `movementMachine.announce` (R12) | mover / each reactor |

`TurnStartTopic` stays published (`monster/load.go`'s `onTurnStart`
resets the monster's economy). `RestTopic` is published by the character
itself. `TurnEndTopic`, `CombatStart/EndTopic`, `RelocatedTopic`,
`RunEndTopic`, `StatusLapsedTopic`, `TurnEndChecksTopic` have only
condition subscribers and stop being published in R13. No door raises
`Doused` or `Inspire` today (no verb exists); a status ending on one is
never ended by this module, which is the old behaviour. `StoodUp` has its
facts maker (`statusStoodUpEvent`, `383c1f75`) and is raised once
movement can stand a creature up (prone's godoc: until then it changes
nothing).

### F. Preview [R11]

`InformAttack` asks, never hears: the actor's `Attack` (no target, then per
candidate), each candidate's `Attacked` over the statuses the actor has
**seen** it hold (the observed context's held addresses filtered against the
target's real `Held` by id and link), and `Damage`/`Damaged` with the mode
cancelled from the rows that apply (left out, so `Depends`, when a row that
would change it depends: bench `Table.Preview`). A `FillFor` failure is
shown as `Depends` with its reason. Rows are `status.Rows(who, held,
answers)`, titled by `status.TitleOf`. Law 14 is proven by a test that
fires the same facts and compares.

### G. Saves, checks, contests, casts [R8]

`saves.MakeSavingThrow` and `checks.MakeAbilityCheck` take advantage only
from their chains ("ADVANTAGE ARRIVES ON THE CHAIN AND NOWHERE ELSE",
`saves/saves.go` `SavingThrowInput`), and no status answers a chain.
Bonus dice already enter as data (`Contributions []DiceContribution`).

- **Prerequisite P2 (landed at the status-kinds head):** `Granted`,
  `Imposed` on `SavingThrowInput` (`[]RollSource`) and on
  `AbilityCheckInput` (`[]CheckModifierSource`), and `AutoFail
  []RollSource` on both, reported back as `AutoFailed`. The law's reason (a keep record
  names its sources) is met: every status source carries
  `status.RefOf(id)`, the status's title and the holder.
- The courier, at the save door: the saver hears `Save` (`FacetAbility`),
  joins Mode/Bonus/AutoFail into a `pendingTest`, passes them as
  `Granted`/`Imposed`/`AutoFail`/`Contributions`, then the saver hears
  `Rolled{roll_kind: save}` (Resistance's die). Checks the same with
  `Check`. A contest requests the save machine as today
  (`requestSave`), so it inherits this. A cast raises `Cast` at the caster
  before its contests and strikes.

## What the rulebook expects of the courier

Every obligation the godoc of `rulebooks/dnd5e/status` at `154f4ee4`
places on "the courier" or "the host", with the task that owns it. A row
with no owner here would be a status that answers Depends forever; there
is none.

**Facts and numbers on the events** (`subjects.go`, the families)

| obligation | source | task |
|---|---|---|
| Write every fact a `when` reads that resolution can establish; leave an unknown one out, never `no`; refuse the firing on any `Depends` (faerie fire, pack tactics and prone fail closed through this) | `subjects.go` facets; `rulebook_traits.go` pack tactics; `rulebook_spellscreature.go` faerie fire | R1, R3 |
| `weapon_kind`, `unarmed`, `off_hand`, `opportunity`, `by`, `target`, `attacker`, `monk_weapon`, `weapon_item`, `weapon_slot` on `attack`/`attacked`/`damage` | `facts-owed.md`; `FacetWeaponKind` and the rest | R1 (committed) |
| `within_5ft` on `attacked` and `hit`; `within_30ft` on `attacked` (warding flare) | `FacetWithin5ft`, `FacetWithin30ft` | R1 (`within_30ft` owed) |
| `holder_seen` on `attacked` (faerie fire); `seen` from the reacting holder (warding flare, wrath, opportunity attack) | `FacetHolderSeen`, `FacetSeen` | R1 |
| `target_ally`, `beside_holder`, `shield`, `reach` on `other_attacked`; never fired at the attacker | `OtherAttacked`; `rulebook_styles.go` protection | R1, R6 |
| `armored`, `shield` on `armor_class` | `FacetArmored`, `FacetShield` | R1, R5 |
| `weapon: no` (and no other weapon facts) on damage no attack dealt | `facts-owed.md`; dueling, great weapon fighting | R1 (committed) |
| `critical` on `damage`, `damaged`, `hurt`, `dropped_to_zero`, `no` for a blow no attack roll dealt | `rulebook_traits.go` undead fortitude | R1, R7 |
| `radiant` on `damaged`, `hurt`, `dropped_to_zero`: yes when any component is radiant | `FacetRadiant` | R1 (owed) |
| `to_zero` on each `damaged` question, once the components settle the blow | `FacetToZero` | R7 |
| `type` on `hurt` and `dropped_to_zero` only when the blow had one type | `Hurt`, `DroppedToZero` | R1, R7 |
| `roll_kind` on `rolled`, and the number `roll` on `rolled` and on the `choice` fired back from it | `Rolled`, `NumberRoll` | R1, R4 |
| the number `damage`: the primary component's total on `damage`, the component on `damaged`, the blow's total on `hurt` and `dropped_to_zero` | `NumberDamage` | R1, R7 |
| the number `weapon_die` on `attack` and `damage` for a weapon attack (a versatile weapon's die as wielded), left out when there is none | `NumberWeaponDie`; brutal critical | R1 (owed) |
| the number `save_dc`, the holder's current spell save DC, on every event (wrath of the storm) | `NumberSaveDC` | R1 (owed) |
| the holder's own numbers (`<ability>_mod`, `<class>_level`, `level`) beneath the event's | `Fill`, `FillFor` | R1 (committed) |
| `status` and `giver` on `given`; `link` and `left` (counted over the others) on `link_ended`; `count` on `lapsed`; `whose` on the other-turn events; `what` on `can` | `Given`, `LinkEnded`, `Lapsed`, `Can` | R1, R3, R10 |

**Order and pending events** (`subjects.go`, `kinds.go`)

| obligation | source | task |
|---|---|---|
| One attack in this order: `declares_attack` (attacker), `attacked` (target; a `Stop` there or in a result fired back while it is pending stops the attack), `attack` (attacker, only when it proceeds), the d20, `rolled`, `hit`, `damage`, `damaged`/`hurt` | `DeclaresAttack`, `Attacked` | R6 |
| `targeted` at each target of a spell before anything is rolled, with `attacker`, `by`, `spell`, `harms`; a `Stop` loses the spell against that holder | `Targeted`; sanctuary's ward against spells | R9 |
| `damaged` is asked per component and never heard; `hurt` is heard once per blow after it lands; steps and endings on damage happen on `hurt` | `Damaged`, `Hurt`; raging's `Unless: [attack, hurt]` | R7 |
| `dropped_to_zero` heard once with the blow pending: `LeaveAt` (lowest wins) and `Stop` from it and from results fired back while pending apply to that blow; a status ending there ends whatever a `LeaveAt` keeps | `DroppedToZero`, `LeaveAt` | R4, R7 |
| A `rolled` offer is put before the outcome is decided; the `Bonus` and `Mode` of its `Choice` apply to the pending roll | `Rolled`, `Offer` | R4 |
| An `other_attacked` offer's `Choice` `Mode` goes on the attacker's pending roll | `OtherAttacked`; protection | R4, R6 |
| The answers of a status that ends on the same firing still count (hidden's advantage on the attack that ends it) | `rulebook_standard.go` hidden | R3 |
| `leaving_reach` at the mover per reactor; a `Stop` (disengaging) means no `left_reach` for that reactor | `LeavingReach`; disengaging, opportunity attack | R12 |
| `left_reach` with the mover as `target` and `seen` from the reactor; only for a mover in reach (5 ft) who leaves it, a reactor not down and readied | `rulebook_standard.go` opportunity attack | R12 |
| `stood_up` when a prone creature stands | prone; `StoodUp` | R12 |

**Steps** (`kinds.go`)

| obligation | source | task |
|---|---|---|
| Fire `given` at the recipient before every giving; a `Stop` keeps it from landing; the same-caster recast ends there | `Given`; `spellsclocksRecast`; sanctuary_immune | R3 |
| Give in the order written, so a casting gives sanctuary before the `sanctuary_immune` that would stop the next | `rulebook_spellsclocks.go` sanctuary_immune | R9 |
| Fill `giver` when `Apply.With` leaves it out | `Apply`, `GiverHole` | R3 |
| Give each status with the numbers it needs; a giving without them is refused, never defaulted | `Game.Give` (`From`), `FillFor` | R3 (refusal); session plan (the givers) |
| Read a status's dos through `FillFor`, so the giving's numbers win over the event's (sanctuary's caster DC over the holder's) | `FillFor` | R3 |
| Carry `Count`: ask the host for `Rounds` world rounds for that status, by name and link; fire `lapsed` at that status when they run out, nothing if it is gone | `Count`, `Lapsed`; raging | R3, R10 |
| Carry `AskSave`/`AskRoll` and fire `save_result`/`roll_result` back at the asking status with `save`/`roll` and `for` | `AskSave`, `AskRoll` | R3 |
| Do not ask an `Offer` of a holder who cannot pay it (the `turn` part priced through the sheet; the held part against `Held`) or who cannot act (`can` with `what: act`); take the cost on a yes; fire `choice` back with `choice` and `for` | `Offer`, `SplitCost`; the cleric family | R3, R4 |
| Ask two offers of one firing in turn and price the second again after the first is paid | `rulebook_cleric.go` wrath | R4 |
| The default chooser of a creature nobody plays says yes | protection, opportunity attack godoc | R4 |
| Show `Offer.Says` to the chooser, the status's title and detail otherwise | `Offer.Says` | R4 |
| Carry `MakeAttack` with the holder's own weapon | `MakeAttack` | R12 |
| Roll `DealDamage.Dice`, add `Amount`, halve on `Half` (round down) | `DealDamage` | R3, R7 |
| `End` on `To` (`holder`, a part, `everyone`) by status, link or both | `End` | R3 |
| `Heal` never above the maximum; `Pass` and `Relocate` to the host (a region id the host checks); `Show` steps to the holder's client in the order the dos came | `Heal`, `Pass`, `Relocate`, `Show` | R3 (`Output.Acts`) |
| `Stop` at the next point where the thing can still be stopped | `Stop` | R3, R6, R7 |

**Answers and reading** (`kinds.go`, `answers.go`)

| obligation | source | task |
|---|---|---|
| Combine bonuses with `Tally`; roll the dice; double `Dice` and typed dice on a critical unless `NoCrit`; take `Minus` away; a typed bonus is its own component | `Bonus`, `Tally` | R7 |
| Name what a bonus belongs to on its roll source: `RefOf(id)`, its title, its giver | `facts-owed.md`; `RefOf` | R3 |
| `Reroll` damage dice at or below `Below` once, only the weapon's own when `Weapon` | `Reroll` | R7 |
| `Taken` per component (resistance, immunity, vulnerability) | `Taken`; `rulebook_traits.go` immunity | R7 |
| Armor class from `ArmorClassOf` over the sheet's own | `Base`, `ArmorClassOf` | R5 |
| `CritFrom` from the `Attack` answers, read through `FillFor` (`crit_from` given with improved critical) | `CritRange` | R6 |
| `UseOf` the `Wield` answers: the best ability, the last dice, magical if any | `Use`, `UseOf` | R6 |
| `CannotAny` on `can`; `CompelledBy` on `sheet` for whoever drives the turn; `SeenFrom` on `appearance`; `Become` on `sheet` | `Cannot`, `Compelled`, `Show`, `Become` | R3 (asks); session plan (projection) |
| `initiative` and `max_hit_points` asked when they are worked out | `Initiative`, `MaxHitPoints` | R5 (max hit points with the sheet read); initiative is encounter's, outside this plan |

**From the compiled site statuses** (`origin/feat/status-compile`
`8629c50c`, `report-compile.md`)

| obligation | source | task |
|---|---|---|
| On a lethal blow, raise `dropped_to_zero` before `hurt`, so a status that ends on dropping (concentrating) ends before it is asked to save | story `the_keeper_goes_down` | R7 |
| Raise no `hurt` for a blow that comes to 0 | story `damaged_ends_it` | R7 |
| Give a kept status's keeper record (`<id>-kept`) to the giver only when the receiver took the status, both under one link | `CompileStatusOutput.KeeperID` | R9 |
| Give `Game` on every entry that reads sheets: also `ParticipationInput`, the healing, stabilization and known-creature target inputs, `PayInput`, `CheckResumeInput` | `session-plan.md` P-R2b | R2 (follow-up) |

**Departures the godoc accepts** (no courier work, listed so nobody builds
them): guiding bolt is spent on `attacked` even when a ward then stops the
attack (C4); warding flare's two-option offer is two offers; prone ignores
movement; protection reads no sight and no ally.

## Prerequisites owned elsewhere (precise asks)

| id | owner (module) | ask | needed by | state at 2026-12-24 |
|---|---|---|---|---|
| P0 | `mechanics/effects` | `Held.HearAt(i, e)` and `Held.AskAt(i, e)`: fire at one held status, with its `Gone` reason. | R3, R4, R10 | landed, leaf `5a8fb0b8` |
| P1 | `rulebooks/dnd5e` character, monster | `SheetAC() *combat.ACBreakdown` on both, `WearsArmor() bool` on character (see B). | R5 | landed at the status-kinds head |
| P2 | `rulebooks/dnd5e` saves, checks | `Granted`, `Imposed`, `AutoFail` inputs (see G). | R8 | landed at the status-kinds head |
| P3 | `rulebooks/dnd5e/status` | `EncodeDos([]Do) ([]byte, error)`, `DecodeDos([]byte) ([]Do, error)`. | R4 | landed, `status/courier.go` |
| P4 | `rulebooks/dnd5e/status` | `RefOf(id) *core.Ref` (`dnd5e:statuses:<id>`) and `CheckID`; `NewGame` refuses an id that cannot name a ref. | R5–R9 | landed, `status/courier.go` |
| P5 | `rulebooks/dnd5e/status` (task 4) | `status.Rulebook() []status.Status`: the seven families, warding flare and wrath of the storm among them (decision Q1). | R6–R13 | landed at `154f4ee4`, **except `concentrating`**, which no family writes yet; the spells on a creature already give it by name (`rulebook_spellscreature.go`) |
| P5b | `rulebooks/dnd5e/status` | `SplitCost`, `TurnCost` and the four `Cost*` names; `GivenNumbers`, `FillFor`; `Count`; `DealDamage.Dice`/`Half`; `Bonus.NoCrit`; `TitleOf`, `Rows(who, held, answers)`; the numbers `weapon_die`, `damage_bonus`, `crit_from`, `turn_ends`, `uses`, `save_dc`; the facts `within_30ft`, `radiant`, `holder_seen`, `target_ally`, `roll_kind`. | R3–R12 | landed at `154f4ee4` |
| P6 | `rulebooks/dnd5e` character, monster, features; `session` | characters and monsters created holding statuses; session builds `*status.Game` per verb and sets every `Game` field; session consumes `Output.Acts`, `InformAttackOutput.Rows`, `PauseStatusOffer`. | walk; R13 | planned: `session-plan.md` |

## Tasks

### Task R1: Pins and the facts for every event

**State:** committed on `feat/resolution-status-facts` (`1d48bbdf`,
`0c3acb8a`, `383c1f75`). Still owed, in a follow-up commit of this task:
the makers for `declares_attack`, `hurt`, `targeted`, `given`,
`link_ended` and `lapsed`; `radiant` on `damaged`, `hurt` and
`dropped_to_zero`; the numbers `weapon_die` (on `attack` and `damage`) and
`save_dc` (on every event, from the holder's spell save DC); `within_30ft`
on `attacked`; and a re-pin to status `154f4ee4` or later. `to_zero` stays
the courier's (R7). Tests to add: `TestHurtIsOneEventPerBlow`,
`TestDeclaresAttackCarriesTheAttack`, `TestWeaponDieIsTheWeaponsFaces`
(greataxe 12; versatile longsword two-handed 10; an unarmed strike leaves
it out), `TestEveryEventCarriesTheSaveDC`,
`TestWithin30ftFromTheRoom` (25 ft yes, 35 ft no, no room absent).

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
- `statusAttackedEvent` adds `FacetHolderSeen` (attacker→target `Sees`).
- `statusDamageEvent(in) (generic.Event, error)` replaces
  `statusDamageEvents`: one event per blow, the primary component's type,
  number `damage` = its total; adds `FacetCritical` from a new
  `statusDamageInput.Critical bool`.
- `statusDamagedEvents` adds `FacetCritical`, `FacetBy`.
- new `statusHitEvent`, `statusOtherAttackedEvent(in, holder)` (adds
  `FacetTargetAlly` from the cast's stance holder→target,
  `FacetBesideHolder` target-to-holder), `statusRolledEvent(kind, base
  generic.Event, roll int)`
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
  target → `target_ally: yes`, `beside_holder: yes`; unknown stance →
  `target_ally` absent.
- `TestArmorClassFactsOfACharacterAndAMonster`: character in chain mail with
  shield → `armored: yes`, `shield: yes`; wolf → `armored` absent,
  `shield: no`.
- `TestRolledCarriesTheRoll`: `rolled`, `roll_kind: attack`, number `roll` 14.
- [ ] Add the tests; confirm they fail. [ ] Implement. [ ] Run checks.
**Verification:** from the courier worktree's
`rulebooks/dnd5e/resolution`: `gofmt -l .` empty; `go vet ./...`;
`go test -race -count=1 -run TestStatusFactsSuite ./...` passes.
**Completion evidence:** commit; the suite's output.

### Task R2: The held door

**State:** committed (`b085550f`) as written below, with two differences
from the first plan: the courier is built in `attachAll` (through
`attachAllInput.Game`), and `requireShape` runs once, in `step.go`'s
`start()`, for every machine (a machine names its shape through the
`shaped` interface; one that does not is legacy). `GiveStatusInput`,
`LongRestInput` and the other entry inputs carry `Game`; `requireGame`
refuses held statuses without one.

**Delivers:** the brief's "session builds the Game; resolution hydrates,
works on a copy, writes back only on success"; the one-flip guard.
**Owner:** resolution, `resolve.go` and the entry inputs.
**Prerequisites:** R1; P0 not needed.
**Files:** modify `resolve.go` (`Input`, `Input.Validate`, `Participants`,
`attachAll`, `dirtyCharacters`, `dirtyMonsters`); create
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
- `doorShape`: `shapeLegacy` / `shapeStatuses`; `start()` in `step.go`
  calls `requireShape(cast, shapeOf(machine))` before every machine starts.
  This is the one-flip enforcement: within one call no participant carries
  both systems into a door, and no door silently ignores either. Each later
  task flips its machines by adding `doorShape() doorShape { return
  shapeStatuses }`. R13 deletes it.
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
**Prerequisites:** R2; P0, P4 and P5b (landed).
**Files:** create `courier.go` (`courier`, `courierEvent`, `sourced`,
`hear`, `ask`, `pairAnswers`), `courier_carry.go` (`carry`, `give`, `end`,
`linkEnded`, `askRoll`, `askSave`, `heal`, acts), `courier_test_roll.go`
(`rollTest`), `courier_test.go`, `courier_bench_test.go`; modify `errors.go`;
modify `resolve.go` only to add `Output.Acts []StatusAct`.
**Interfaces:**
- `func (c *courier) hear(ctx context.Context, at courierEvent) (heard, error)`
- `func (c *courier) ask(at courierEvent) ([]sourced, error)`
- `func (c *courier) carry(ctx context.Context, from statusSource, steps []status.Do, parts map[string][]string) ([]sourced, error)` — returns answers produced by results.
- `func (c *courier) rollTest(ctx context.Context, t *pendingTest, src dnd5eEvents.RollSource, modifier int) error` — rolls through `rolls.RollD20` with `Granted`/`Imposed` built from the sources (`Ref: status.RefOf(id)`, `Name: status.TitleOf(held, id)`, `SourceID: holder`, and the giver from the held status's `$giver` when it has one), bonus dice through `rolls.ResolveContributions`, fills `t.Die`.
- `func (c *courier) count(from statusSource, n status.Count) error` — appends a round count (D).
- `type StatusAct struct { Holder, Status string; Done WhenGivenDone; Move *MoveDirective }` — `Show`, `Pass`, `Relocate`, `Heal` reuse `WhenGivenDone` (`give_status.go`), `ForCaller` set for all but heal; `Move` uses contest's `MoveDirective`.
- Hooks set by later tasks (nil = `ErrStepNotHere` naming the kind and door): `c.dealDamage func(...)` (R7), `c.makeAttack func(...)` (R12), `c.offer func(...)` (R4).
- Errors: `ErrStatusCannotAnswer`, `ErrAskHearDisagree`, `ErrAnswerOutOfPlace`, `ErrStepLimit`, `ErrStepNotHere`.
**Behavior:** as "Raising an event" and D above. An `AskSave` runs
`rollTest` for the saver (who hears `Save`, then `Rolled`) against the DC
`FillFor` worked out, the saver's modifier from its sheet, and fires
`SaveResult` back at the asker (`HearAt`); `AskRoll` rolls one d20, nothing
added. Offer: `status.SplitCost`; the turn part priced through the sheet's
economy and the held part checked against `Held` without paying; either
not payable, or `Can` with `what: act` answered by a `Cannot` → nobody
asked, nothing fires (law 10). `Heal` never above the maximum. `Show`
steps are passed in the order the dos came. Step limit 100.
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
  - `TestGivenIsHeardBeforeEveryGiving`: guiding bolt from caster A, then
    from A again → the first ends `recast`; from caster B → both stand.
  - `TestAGivingSizesItsPoolFromTheNumber`: blade ward given `turn_ends: 2`
    → `turns` 2; without it → the step fails naming `blade_ward` and
    `turn_ends`.
  - `TestTheGivingsNumberWinsOverTheEvents`: sanctuary given `save_dc: 15`,
    the holder's own event `save_dc` 11 → the ward's save is DC 15.
  - `TestACountIsAskedOfTheHost`: raging taken → one
    `StatusRoundCountChange{CountName: "rage", Rounds: 10}` with the
    status's link; an unlinked count → `ErrBadStep`.
  - `TestAHolderWhoCannotActIsNotOffered`: an offer costing the reaction to
    a holder with `Cannot{act}` → nobody asked.
  - `TestDealDamageRollsItsDiceAndHalves`: `DealDamage{Dice: "2d8", Half}`,
    dice 5 and 6 → 5 damage.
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
**Prerequisites:** R3; P3 (landed).
**Files:** create `courier_pending.go` (`pendingTest`, `pendingBlow`,
`join`, `joinPhase`), `courier_pause.go` (`courierFrame`, `frozenCourier`,
`courier.offer`, `courier.resume`), their `_test.go`; modify `pause.go`
(`PauseStatusOffer PauseKind = "status_offer"`, `PauseVersion = 5`).
**Interfaces:** as A. `func (c *courier) freeze() (*frozenCourier, error)`;
`func (c *courier) resume(ctx, f *frozenCourier, a Answer) ([]sourced, error)`
returns the answers to join into the door's pending value. Offer costs
(decision Q4): `status.SplitCost(Offer.Costs)`; the `turn` part is the
pause's `Cost`, priced through the one price table and charged by the door
on a yes; the held part is paid with `Held.Pay` on the yes. Each door input
gains `Chooser` (decision Q5): asked first; it answers yes, no, or
declines, and only a decline or no chooser pauses.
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
- `TestTheTurnPartIsThePausesCost`: warding flare's offer → `Pause.Cost`
  is the reaction; a yes spends the reaction and one `uses`; a no spends
  neither.
- `TestTheDefaultChooserSaysYes`: protection held by a creature nobody
  plays, with the door's default chooser → no pause, the attack at
  disadvantage, the reaction spent.
- Port the bench `Example_pause` (two questions in one attack) once R6
  lands; its assertions move to `StrikeCourierTestSuite`.
- Must keep passing: `pause_test.go`, `pause_scenes_test.go`.
**Verification:** `go test -race -count=1 -run 'CourierPause|Pause' ./...`.

### Task R5: Armor class without the chain

**Delivers:** B.
**Owner:** resolution.
**Prerequisites:** R3; P1 (landed).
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
**Prerequisites:** R4, R5; P5 (landed). Decisions Q1 and Q3 are built into
the words (`declares_attack`; the cleric family).
**Files:** modify `strike.go` (`strikeMachine` gains `pending *pendingTest`;
`Start`, `preflight` (asks `Wield`, applies `status.UseOf`),
`effectiveACStep` → `armorClass`, `afterAttackChain`, `settleHit`,
`afterOffers`; delete `sanctuaryStep`, `wardCheckStep`, `gatherAttack`,
`publishPostAttackRoll`), `strike_pose.go` (freeze `pending` and
`Courier`; `resumeStatusOffer` *new* resumer for machine `strike.status_offer`),
`attack_roll_reaction.go` and `post_hit_reaction.go` (no longer reached on
the new path: warding flare and wrath are statuses; deleted at R13),
`sanctuary.go` (deleted at R13; no longer called). The strike stops
publishing `AttackChain` and `PostHitChain` on the new path.
**Interfaces:** consumes R3's `hear`, R4's `pendingTest`, R5's
`armorClass`; `StrikeOutcome` unchanged in shape (`Warded`, `TargetAC`,
`Roll`, `Total`, `Calculation`, `Critical`), `Folded` left zero on the new
path (documented on the field).
**Behavior:** order: `Wield` ask (`status.UseOf`); armor class;
`DeclaresAttack` (attacker); `Attacked` (target); a `Stop` there → `Warded`
outcome and the attacker never hears `Attack`; `Attack` (attacker; its
`CritRange` answers through `FillFor`, so `crit_from` given with improved
critical is read); `OtherAttacked` for each other participant, never the
attacker; the die (`rollTest`); `Rolled`; `settleHit` with
`status.CritFrom`; on a hit, `Hit` → `Stop` cancels the hit, armor class
re-read, re-settled; then damage (R7). Advantage sources name statuses.
**Tests** (`StrikeCourierTestSuite`):
- `TestRecklessAttackGrantsAndInvites` (melee, not opportunity →
  advantage; attacked → advantage; opportunity attack → no advantage).
- `TestProneAtFiveFeetAndBeyond`.
- `TestPackTacticsNeedsAnAllyBeside`; unknown distance → refusal.
- `TestSanctuaryStopsTheAttackOnAFailedSave` and
  `...LetsItThroughOnASuccess` (bench `Example_wild` sanctuary lines).
- `TestShieldOnHitRereadsArmorClass` (bench `Example_pause` second swing).
- `TestProtectionImposesDisadvantageFromBeside`.
- `TestWardingFlareNeedsThirtyFeet`: attacker at 25 ft offered; at 35 ft
  not; a room with no distance → refused, naming `within_30ft`.
- `TestWrathOfTheStormAsksOnlyOneOffer`: both offers apply; the first yes
  spends the reaction; the second is not asked; the attacker saves against
  the holder's `save_dc`; 2d8 on a fail, half on a pass.
- `TestAWardedAttackSpendsNothingAndBreaksTheAttackersSanctuary`.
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
**Prerequisites:** R6 (same file); `concentrating` in `Rulebook()` for the
concentration tests (P5).
**Files:** modify `target_step.go` (`targetStepInput` gains `Courier`;
`receiveDamage` loses both chain folds, gains the courier's asks,
multipliers, `DroppedToZero`, hearing), `strike.go`, `contest.go`
(`applyPreparedDamage`, `rollContestDamage`: the same target step),
`status_facts.go` only if R1 missed a fact (coordinate).
**Interfaces:** `c.dealDamage` hook implemented: a `DealDamage` step
delivers through `receiveDamage` with one component, `Cause` naming the
status.
**Behavior:** C. A blow where `DroppedToZero` returns `LeaveAt` applies
`hp - LeaveAt.HP`; trace line explains it. A multi-type blow leaves `type`
out of `dropped_to_zero` and `hurt` and says `radiant` (decision Q2b). The
courier adds `to_zero` to each `damaged` question once the components'
multipliers settle the blow. Divine favor's "a weapon attack with no
primary weapon component" is refused here, as the old code failed it.
**Tests** (`DamageCourierTestSuite`):
- `TestRageAddsOnceToATwoTypeWeapon` (rage given with `damage_bonus: 2`).
- `TestConcentrationSavesOncePerBlow`: a two-type blow → one `hurt`, one
  save at DC from the total.
- `TestSneakAttackDoublesOnACritAndBrutalCriticalDoesNot`: crit, sneak
  2d6 → 4d6 rolled; brutal critical (`DieFrom: "weapon_die"`, `NoCrit`) on
  a greataxe → one d12.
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
id); `concentrating` in `Rulebook()`.
**Behavior:** `GiveStatus` becomes `Apply` steps run by the courier for the
input's recipients, each giving under the giving's link
(`ActionInput.StatusApplicationID` or the cast's `ApplicationID`) so a
`Count` can be addressed; `WhenGivenDone` acts come back as `Output.Acts`;
`replaceSameAddress` is replaced by each status's `Again` (law 15). A cast
raises `Cast` at the caster (sanctuary ends on a harmful cast, Why
`broken`: the `harms` fact is G23, from the spell's hostile classification
the cast already computes), `Targeted` at each target before anything is
rolled (the ward against spells), `CastSeen` at observers.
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
`StatusRoundCountChanges` is filled from `Count` steps (D);
`NextTurnsAwaited` stays empty on the new path (no status writes it). A
`Lapse` fires `Lapsed{count: CountName}` at the one status of that link.
**Tests:** `BoundaryTestSuite` all methods re-expressed;
`boundary_ended_test.go`, `turn_end_saves_test.go`,
`status_ends_by_name_test.go`, `fight_start_status_test.go`,
`relocated_status_test.go`, `lapse_status_test.go`, `short_rest_test.go`,
`long_rest_endings_test.go`; new `TestOtherTurnEndCountsTheCastersTurns`
(guiding bolt: two of the caster's turn ends), `TestRageSurvivesItsFirstTurnEnd`
(grace), `TestLapsedReachesOnlyTheStatusOfThatLink`,
`TestRageLapsesAfterTenRounds` (the count asked at the giving; its
`Lapse` ends raging with Why `expired`).
**Verification:** `go test -race -count=1 -run 'Boundary|Rest|Lapse|Fight|Relocated|TurnEnd' ./...`.

### Task R11: Preview

**Delivers:** F; law 14.
**Owner:** resolution, `inform.go`.
**Prerequisites:** R3. Parallel with R6–R10.
**Interfaces:** `InformAttackOutput` gains `Rows []status.Row` (built by
`status.Rows(who, held, answers)`),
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
hears `LeftReach` with the mover as `FacetTarget` and `seen` from the
reactor to the mover (left out when unknown), and only when the mover was
in reach (5 ft) and leaves it, the reactor is not down and is readied; its
opportunity-attack `Offer` costs `{turn: {reaction: 1}}` and is answered by
the door's chooser (driven → `MovementInput.Reactions`, whose default is
yes), else by the existing `PauseOpportunity`; `Choice` yes returns
`MakeAttack{To: "target"}`, which the courier's `makeAttack` hook turns
into the existing `swing` `Request` with `onPause`, using the reactor's
own weapon. The reaction is the offer's cost, paid on the yes (the old
code billed it after the swing). `MovementChain` is no longer folded. A
prone mover that stands hears `StoodUp`.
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

## Test coverage: the old tests the port ledgers left to the courier

The port ledgers left these old tests to the courier. The list comes from
the independent reconciliation of the built statuses against
`conditions` (part 2), grouped by concern. Each row names the old tests
(family file in brackets: std standard, mf martial_features, rg
martial_raging, sn martial_sneak, sty styles, tr traits, sc
spellscreature, sk spellsclocks_set, cl cleric), the R-task that owns its
new form, and the new test that keeps its assertion. "Kept" means the old
assertion survives word for word against `Resolve`. Machinery is counted
and deleted, never ported.

| concern | old tests | task | new proof |
|---|---|---|---|
| **1. Dice and crit doubling (C2, C3's numbers)** | mf `TestBrutalCriticalAddsExtraDieLevel9`/`13`/`17`, `TestBrutalCriticalWorksWithDifferentWeaponDice`; rg `TestRagingConditionUsesMarkedWeaponType`, `TestRagingConditionAddsDamageBonus`; sn `TestTheDamageLineNamesTheConditionRef`, `TestSneakAttackUsesMarkedWeaponType`, `TestSneakAttackAddsDiceLevel1`, `TestCriticalRollsSneakDiceTwice`; sty `TestAddsDamageWithOneHandedWeapon`, `TestAddsDamageToOffHandAttack`, `TestRerolls1sAnd2s`, `TestDoesNotRerollHigherValues`, `TestRerollsMarkedPrimaryWhenWeaponPoolsShareType`, `TestRerollsCurrentFacesAfterAnExistingReroll`, `TestRollerErrorLeavesTheCallerTraceUnmutated`, `TestNilPrimaryDiceTraceFailsClosed`, `TestRerollsEveryLowFaceButOnlyKeptOnesMoveTheSubtotal`, `TestWeaponPoolRulesFailClosedWithoutAPrimaryPool`; sc divine_favor `TestWeaponHitsReloadCriticalAndTeardown`, `TestRollFailurePropagates`, weapon_effect_rules `TestWeaponPoolRulesFailClosedWithoutAPrimaryPool` | R7 | `DamageSuite`: `TestBrutalCriticalAddsOneWeaponDiePerTier` (levels 9/13/17, greataxe d12 and a d8 weapon, typed as the weapon); `TestRageAddsItsBonusTypedAsTheWeapon`; `TestSneakAttackDoublesOnACritAndBrutalCriticalDoesNot`; `TestTheDamageLineNamesTheStatus` (`RollSource` is the status id); `TestDuelingAndTwoWeaponAreNeverDoubled` (`NoCrit`); `TestGreatWeaponFightingRerollsOnlyWeaponDice` (the seven reroll assertions kept, one subtest each); `TestARollerErrorLeavesTheTraceUnmutated`; `TestNoWeaponComponentRefusesTheReroll` (law 9); `TestDivineFavorDoublesOnACritAndRefusesOnARollerError` |
| | sc blessed `TestAddsAnUnresolvedDieToAttacksAndSavesOnly` | R6, R8 | `TestBlessAddsItsDieToAttacksAndSavesOnly` (the courier writes the `RollSource`) |
| | tr immunity/vulnerability `…AnswersOnTheIncomingFold` | R7 | `TestImmunityAndVulnerabilityAnswerOnTheDealtAmount` (C3: `damage` is the amount taken) |
| | mf `TestACastWithoutThisCharacterRefusesTheFold` | R1 | `TestNumbersComeFromTheHoldersSheet` (`StatusFactsTestSuite`) |
| | sk Sanctuary `TestTheFactoryTakesTheDCFromConfig` | R3 | `TestFillReadsSaveDCFromTheGiving` (`NumberSaveDC` via `FillFor`) |
| **2. Routing a mode or answer onto the pending roll (C1)** | sty `TestImposesDisadvantageOnNearbyAlly`; mf `TestBothAdvantageWhenBarbarianAttacksSelf`; sc `TestInspiredAnswersLaterChoiceOnHoldersAttack`, guided `TestAnotherMembersSpendLeavesThisDieAlone`, inspired `TestAnotherMembersSpendLeavesThisDieAlone`; cl warding flare's pre-roll offer | R4, R6 | `TestProtectionsDisadvantageReachesTheAttackersRoll` (spent through `SplitCost`); `TestOneSwingRaisesAttackAndAttacked` (reckless on self); `TestARolledOfferPausesAndTheBonusJoinsTheRoll` (inspired); `TestAChoiceFiresBackOnlyAtTheOfferingStatus` (two guided holders, one spends); `TestWardingFlareIsAskedBeforeTheRoll` |
| **3. Refusing on a missing fact (C5, the facts maker)** | std `TestNoDistanceFailsTheAttack`, `TestAnUnplacedAttackerFailsTheAttack`, `TestAnUnplacedProneCreatureFailsTheAttack`, `TestTheBoundaryIsOneSquare`, `TestDiagonalAdjacencyIsWithinFiveFeet`; rg `TestRagingHandlerFailsWhenRuleDepends`, `TestRagingHandlerRejectsZeroFrame`; sn `TestSneakAttackHandlerFailsWhenRuleDepends`, `TestSneakAttackRuleRefusesInvalidFrame`, `TestSneakAttackHandlerRejectsZeroFrame`, `TestSneakAttackRuleIgnoresActorAdjacency`, `…TargetsAlly`, `…ThirdFaction…`, `…AllyTooFar`, `…NeutralAdjacent…`, `…NoSideAdjacent…`, `…DependsWithoutTarget`; sty `TestUnknownDistanceFailsTheAttack`, `TestUnplacedProtectorIsNotEligible`, `TestWeaponDamageHandlersRejectAZeroFrame`; tr `TestPackTacticsFailsWhenTheFrameCannotAnswer`, `TestPackTacticsDoesNotCountANeutralOrUnsidedMember`, `TestPackTacticsReachIsFiveFeet`; sc `TestFaerieFireHandlerFailsWhenSightUnknown`, `TestInspiredOfferHandlerFailsOnZeroFrame`, `…FailsOnUnrecognisedRollKind`; mf `TestMonkWeaponDetection`, `TestTargetFrameOmittingRecklessFailsTheAttack` | R1 (measuring), R3 (refusing) | `StatusFactsTestSuite`: `TestWithin5ftIsOneSquareDiagonalsIncluded`; `TestAnUnplacedCreatureHasNoWithin5ft`; `TestBesideHolderCountsOnlyTheHoldersSide` (ally, third faction, neutral, unsided, too far: the sneak and pack-tactics tables kept as subtests); `TestAttackerAdjacencyIsNotBesideHolder`; `TestMonkWeaponComesFromTheCatalogue` (`IsMonkWeapon`, see "Resolution's exports"); `TestTheTargetsHeldStatusesAreAsked` (R13 of the old frame: the courier asks what the target holds). `CourierSuite`: `TestAMissingFactRefusesTheFiringAndNamesTheStatus` (subtests: distance, sight, roll kind, protector unplaced) |
| **4. The reaction meter (law 10, C4)** | std `TestASecondEnemyFleeingTheSameTurnGetsAway`, `TestARefreshedReactionSwingsAgain`, `TestAnotherMembersTurnStartDoesNotRefreshIt`, `TestACharacterWithAReactionLeftIsOfferedOneUntilItIsGone`, `TestACharacterWithNoReactionLeftDoesNotSwing`, `TestAMonsterWithAReactionLeftIsOfferedOneUntilItIsGone`, `TestAReactionSpentElsewhereIsStillSpent`, `TestACharactersReactionSpentElsewhereIsStillSpent`, `TestAReactorNobodyCanLookUpDoesNotReact`, `TestADownedReactorTakesNoOpportunityAttack`, `TestNoTriggerWhenReadinessOff`; sty `TestNoReactionMeansNoProtection`; cl warding flare "incapacitated"; guiding bolt's and true strike's spend timing | R12 (OA), R4 (pay), R3 (can act) | `MovementSuite`: the eleven OA meter tests kept against `LeavingReach`/`LeftReach`, one each. `PauseSuite`: `TestAnUnpayableOfferAsksNobody` (no reaction → no protection, no warding flare); `TestAnIncapacitatedHolderIsNotOffered` (`Can act` before pricing). `CourierSuite`: `TestTheCostIsSpentAtTheFiringNotTheAsk` (guiding bolt, true strike) |
| **5. Giving and ending** | sk ViciousMockery `TestTheFactoryRefusesAnUnattributedInsult`, Commanded `TestEveryRemovalCarriesTheSameAddressItWasAppliedUnder`, SanctuaryImmune `TestEveryTickPublishesPersistedStateChange`, GuidingBolt `…CasterClockSurvivesReload`; sc named_rest `TestNamedRecipientRestEndsOnlyThatAttachment`, inspired `TestFactoryRefusesAGrantWithNoGranter`, `TestItRefusesToApplyWithNoBardBehindTheDie`, blessed/baned `…RequiresRecipientAndValidOrigin`; rg `TestSharedRagingCreationHasIndependentStateAndOrigin`, `TestTurnsActiveIsDerivedAndStillWhatTheClientRenders`; std OA `TestNoTriggerOnSelfMovement`, `TestNoTriggerWhenStillInReach`, `TestNoTriggerWhenMoverNeverInReach`, disengaging `TestDoesNotAffectOtherCharactersMovement` | R9 (giving), R10 (counts), R12 (leaving reach) | `GivingSuite`: `TestGiverHoleIsFilledByTheCourier` (no giver → `GiverHole` refusal: vicious mockery, inspired, bless/bane); `TestTheEndingCarriesTheLinkItWasGivenUnder` (commanded); `TestLinkEndedSaysHowManyRemain` (named rest ends one recipient); `TestTwoGivingsAreIndependent` (rage). `BoundarySuite`: `TestACountChangeIsReportedByLink` (sanctuary-immune, guiding bolt, rage turns: `StatusRoundCountChanges`). `MovementSuite`: `TestLeftReachIsRaisedOnlyWhenAMoverLeaves` (self, still in reach, never in reach); `TestDisengagingCoversOnlyItsHolder` |
| **6. Turn and rest boundaries** | rg `TestRagingConditionIgnoresOtherCharacterRest`, `TestRagingConditionIgnoresOtherCharacterCombatEnd`; sk SanctuaryImmune `TestSomebodyElsesFightEndingLeavesIt`; sc inspired `TestSomebodyElsesFightEndingLeavesIt`, guided `TestSomebodyElsesLongRestLeavesIt`; sn `TestSneakAttackMeterResetsOnLongRest`; std `TestAnotherMembersTurnStartDoesNotRefreshIt` | R10 | `BoundarySuite`: `TestABoundaryIsRaisedOnlyAtItsHolder` (rest, fight end, turn start: rage, sanctuary-immune, inspired, guided as subtests); `TestSneakAttacksOncePerTurnResetsOnItsHoldersLongRest` |
| **7. Rows and display** | sc `TestInspiredGuidedResistanceOffersDescribed` ×3, guided offer ref/name/die, inspired LaterChoice line, target_held `TestAssessTargetHeldEffectsListsBearingHeldEffects`, `TestTargetDefencesYieldNoRow`, `TestExecutionRefusesAFrameOmittingTheHandlersOwnAddress`; the registry display, status_names, instance_detail tables; cl offer `ResourceKey`/`SourceRef`; sty effects listing (`AssessActionEffects`); sk BladeWard `TestItIsInTheDisplayCatalog` | R11, R4 (the offer's words) | `PreviewSuite`: `TestRowsNameTheStatusAndItsTitle`; `TestTheTargetsStatusesAreRowsUnderTheTarget`; `TestADefenceThatDoesNotApplyHasNoBonusRow`; `TestEveryRulebookStatusHasATitle` (replaces the display catalogue tables). `PauseSuite`: `TestAnOfferSaysWhatItGives` (`Offer.Says`, ×3: inspired, guided, resistance; the ledger's "gap" is closed); `TestTheOfferNamesItsStatusAndCost` (cleric's source and resource) |
| **8. Who hears an event** (holder, attacker or target) | mf `TestBrutalCriticalOnlyAffectsOwnAttacks`, reckless `TestNoEffectOnUnrelatedAttacks`, improved_critical "other characters"; rg `TestRagingConditionOnlyAffectsOwnAttacks`, `…ResistanceOnlyAffectsOwnCharacter`, `…TracksAttackAttempts` other actor, saves and checks for others, Athletics → str, `TestRagingRuleKnownNegatives` other actor, others' damage; sn `TestSneakAttackOnlyAffectsOwnAttacks`, `…RuleOtherActorAndNonWeapon`; sty archery `TestDoesNotAddToOtherCharacterAttacks`, defense `TestDoesNotAddToOtherCharacters`, two-weapon `TestDoesNotAddToOtherCharacter`, protection `TestDoesNotTriggerOnOwnAttack`; std hidden `TestAttackChain_UnrelatedAttackIsUntouched`, helped `TestAttackChain_OtherCharacterAttackIsUntouched`; sk TrueStrike `TestSomebodyElsesAttackIsUntouched`; sc divine_favor, shield_of_faith, faerie_fire, guided `TestItOffersNothingOnSomebodyElsesCheck`, inspired `TestItOffersNothingOnSomebodyElsesRoll`, inspired_check, `TestInspiredDoesNotApplyToAnothersAttack`, resistance; cl warding flare "another target" | R3 (routing), proved in R6, R7, R8 | `CourierSuite`: `TestEachSubjectIsRaisedAtItsListener` — one table, one row per subject: `Attack`/`DeclaresAttack`/`Damage` at the attacker only, `Attacked`/`Targeted`/`Hurt`/`DroppedToZero`/`ArmorClass` at the target only, `OtherAttacked` at every holder but the attacker and the target, `Save`/`Check`/`Rolled` at the roller only. Each door then keeps its family's negatives as subtests of one test per door: R6 `TestAStatusHeldByABystanderChangesNoAttack` (archery, reckless, rage, hidden, helped, true strike, divine favor, faerie fire, improved critical, warding flare's other target); R7 `TestABystandersStatusChangesNoDamage` (brutal, rage, sneak, dueling, two-weapon); R8 `TestABystandersStatusChangesNoSaveOrCheck` (rage's str saves and Athletics, guided, inspired, resistance) |
| **Machinery** (law 24) | constructors, `Apply`/`Remove`, the bus (std ~17, mf ~12, rg 1, sn 3, sty 13, sk 3); saved shapes and factories (dodging ×5, OA, sc factories and round trips, tr, rg, sn, sk ×8); `holds.go` (`HoldsRef` ×4, `DecodeCommanded` ×6); registry tables (`applied_twice`, `action_bearing`, `display`, `status_names`, `ref_contract`, `held_addresses`, `describe_parts`, `instance_detail`, `linked_data`, `linked_description`) | R13 deletes | not ported. Their guarantees live in `status`: `Game.Check`, `ToData`/`Load` round trip, and the status suites. `HoldsRef` and `DecodeCommanded` have readers in session-plan.md ("Exports other packages call"): `status.Find`, `CompelledBy` |

Count check: every name in reconciliation part 2 appears in one row above.
A family's old test that is not named here was ported in its family PR
(the ledgers), not left to the courier.

## Resolution's exports, and what replaces each

Resolution's application and definition machinery is the courier's, and
every name in it is deleted by R13. Callers outside resolution are named;
their replacement is in session-plan.md's table where the caller is
session, character or monster.

| export (callers outside resolution) | replaced by | task |
|---|---|---|
| `PrepareApplication`, `BindApplications`, `CreateApplication`, `ResumeApplication`, `CreateRecipient`, `FinalizeRecipientInput`, `ApplicationSpec`, `Binding`, `RecipientSpec` (session) | `Game.Give(GiveInput{ID, With})` and the courier's giving step (`Given` before every giving, `GiverHole`, `From` sizing) | R9; session S2 |
| `LinkedCondition*`, `LinkedApplicationInfo` (character, effects), `LinkedRole`, `LinkedMemberBinding`, `LinkedConditionConfig` (combatabilities) | the link: `Data.Link`, `LinkEnded` with how many remain, and `CompileStatus`'s keeper status `<id>-kept` | R9; session S2, C3 |
| `CompileDefinitions` (also `status/compile.go`), `CompiledDefinitions`, `DefinitionLibrary`, `BindDefinition`, `ValidateDefinitionReference` (session) | `CompileStatus` at launch, `NewGame(GameInput{Rulebook, Site})` and `Game.Check` | session S1 |
| `ParticipantConditions` (session) | the held door: `loadCourier` in `attachAll` (built, b085550f) | R2 |
| `ProjectHeldEffects`, `AssessActionEffects`, `AssessTargetHeldEffects` (session) | `Held.Ask` and `status.Rows(who, held, answers)` | R11; session S6 |
| `ExecuteHeldEffect` (session) | `Resolve` carrying the answer's steps | R3 |
| `ErrUnknownCondition` (session) | `Game.Load`'s "the game does not have …" error, and `ErrLegacyHeld` | R2 |
| `SanctuaryCondition`, `SanctuaryName`, `ErrWardWithoutDC`, `GuidedCondition` | the `sanctuary` and `guided` statuses; a ward without a DC is the law 9 refusal on `save_dc` | R6, R4; R13 deletes |
| `OpportunityAttackCondition` (`combat/reach.go`, `movement.go`) | the `opportunity_attack` status (`status.FreeReactions()`), `LeavingReach` + `LeftReach`. `combat/reach.go` keeps its constant; its compile-time witness against `conditions` goes with `conditions` (S7), and a `status` test asserts `opportunity_attack`'s reach is `combat`'s | R12 |
| `conditions.IsMartialArtsWeapon` (character `spend_profile.go`) | `weapons.IsMonkWeapon(ref)`, moved to the `weapons` package (no rule about statuses; the catalogue's). The facts maker sets `FacetMonkWeapon` from it; character's strike costing calls it | R1 (facts maker); session-plan C1 (character) |
| `RollerBinder` (character `load.go`, monstertraits) | nothing: no status rolls. The courier rolls with the verb's `Input.Roller` (C2); loading binds no roller | R7; session-plan C1, C2 |

## Provider/consumer seams

| provider | consumer | contract | availability | proof |
|---|---|---|---|---|
| leaf `mechanics/effects` (task 1) | R3 | `Held.Ask/Hear/HearAt/AskAt/Take/Give/Leave/Pay` (Take and Give return an error), `Gone{Why}`, `Ending.Why`, `pools.Resource.From`, `Status.Title/Detail` | pushed `939b2e83` | R3 suites build against the pin |
| `status` (tasks 2, 4) | R1–R12 | subjects, facets, kinds, `FillFor`, `Tally`, `Taken`, `ArmorClassOf`, `CritFrom`, `UseOf`, `Cancel`, `CannotAny`, `Rows`, `TitleOf`, `SplitCost`, `RefOf`, `EncodeDos`/`DecodeDos`, `Game.Give/Load/Check`, `ToData`, `Rulebook()` | pushed `154f4ee4` (moving) | every suite; re-pin at each push |
| P1, character/monster | R5 | `SheetAC`, `WearsArmor`, `HasShieldEquipped` | landed | `CourierArmorTestSuite` |
| P2, saves/checks | R8 | `Granted/Imposed/AutoFail` inputs | landed | `SaveCourierTestSuite` |
| `concentrating` in `Rulebook()` | R7, R9, R13 | a caster's status on the casting's link: save on `hurt`, `End{Link, To: everyone}` on `Ends` | **not written** | `TestConcentrationSavesOncePerBlow`; `TestLinkEndedSaysHowManyRemain` |
| `character`/`monster` `Statuses()`/`SetStatuses` | R2 | saved `[]status.Data`, dirty only on change | in status-kinds head | `CourierHeldTestSuite` |
| R2 | session (task 6) | `Input.Game` and the `Game` field on each entry input | this PR | session's suites after it adopts the pin |
| R3 | session | `Output.Acts []StatusAct` (show, pass, relocate, heal, move) | this PR | session test applying a `relocate` act |
| R3/R10 | session, encounter | `Output.Ended` as `encounter.ActivationResult` (unchanged shape; ref now `dnd5e:statuses:<id>`, source id = link) | this PR | session `status_landing` tests; encounter unchanged |
| R7/R13 | session | `Output.ConcentrationChecks/Breaks` emptied on the new path; the save is on `Output.Saved`, the end on `Ended` | this PR | session's concentration telling re-expressed in task 6 |
| R11 | session | `InformAttackOutput.Rows/ByTarget/HeldByTarget` as `[]status.Row` | this PR | session information tests in task 6 |
| R4 | session | `PauseStatusOffer`, `PauseVersion` 5; `Ask` and `Cost` as today | this PR | session pause round-trip test |
| facts maker R1 | R6–R12 | events by subject; `statusDamageEvent` once per blow; `hurt`, `declares_attack`, `targeted`, `given` makers | committed except the makers R1 still owes | R6/R7 suites |
| R3 | session | `Output.StatusRoundCountChanges` filled from `Count` steps; `Lapse` answered as `Lapsed` | this PR | session's timer tests (rage lapses) |
| R4 | session | each door input's `Chooser` | this PR | session test: a monster's protection fires without a pause |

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

As first asked. Each is decided (next section, kept as written) and the
status words now carry the decisions: `declares_attack` (Q3), `hurt` and
`radiant` (Q2, Q2b), `TurnCost` with `SplitCost` (Q4), the cleric family
(Q1), and the default chooser's yes in the families' godoc (Q5).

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
  outline; `session` and `encounter` beyond the survey (session is read for
  `session-plan.md`).
- Nothing was built or run. `combat.ACSourceCondition` was confirmed in
  `combat/ac.go`. The corrections of 2026-12-24 were read from the pushed
  branches named in the header, not built.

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
