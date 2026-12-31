# How an Action Resolves: Shared Data, Machines, and the One Bus

**Status:** current architecture after rpg-toolkit#1198.

```mermaid
flowchart TB
    subgraph PRODUCERS["Producers"]
        MON["monster factories\nauthor Definition directly"]
        CHAR["character.AssembleAttack\nderives Definition"]
    end

    DEF["combat/actions.Definition\nidentity · optional cost · typed profile"]

    subgraph SESSION["Active composition + host seam"]
        VIEW["encounter ActionView\nopaque ref · name · max range · kind"]
        SEAM["session selects/assembles definition\nprojects declared cost into resolution.Cost"]
    end

    subgraph RESOLUTION["resolution owns the one interaction bus"]
        NEW["NewAction\nvalidate + dispatch by profile arm"]
        START["Machine.Start\npure preflight"]
        PAY["pay cost"]
        DRIVE["drive Gather | Request | Done"]
        TEAR["teardown"]
    end

    subgraph RULES["Executable rules"]
        SEQ["Sequence\nordered steps · per-step disadvantage · stop rule"]
        STRIKE["Strike\nrange · attack · damage"]
        CONTEST["Contest\nsave-gated statuses"]
        COURIER["courier\nheld statuses hear, answer, give, end"]
    end

    GAME["status.Game\nthe host's statuses, compiled"]

    MON --> DEF
    CHAR --> DEF
    DEF --> VIEW --> SEAM
    SEAM --> NEW --> START --> PAY --> DRIVE --> TEAR
    NEW -->|Attack arm| STRIKE
    NEW -->|Sequence arm| SEQ
    SEQ -->|Request per step| STRIKE
    STRIKE -->|on-hit save| CONTEST
    STRIKE --> COURIER
    CONTEST --> COURIER
    GAME --> COURIER
```

## Ownership

| Fact or behavior | Owner |
|---|---|
| action identity, name, declared price, typed profile | `combat/actions.Definition` |
| monster-authored numbers | `monster/monsters` factory literals |
| character equipment/ability derivation | `character.AssembleAttack` |
| opaque action projection for behavior | active `encounter.ActionView` |
| profile dispatch | `resolution.NewAction` |
| a description that is only its price (no profile, a cost that gives a turn slot or banks capacity) | `Definition.OnlyItsPrice`; `NewAction` returns the gift machine ([`gift.go`](./gift.go)) |
| delivery/range, attack roll, ordered damage | Strike |
| step order, per-step modifiers, when a script stops | Sequence |
| save request | Contest / Save |
| executable effect and lifecycle | the held status as the game compiles it (`status.Game`); the courier carries its steps |
| action economy policy | caller/session projects `Definition.Cost` into `Input.Cost`; resolution charges only that supplied runtime cost |

`NewAction` consumes the definition's typed profile but does not infer who pays
or which turn applies. The caller explicitly projects `Definition.Cost` into a
`resolution.Cost` carrying that runtime payer/turn context. A definition's cost
is therefore enforced at the resolution door without making profile dispatch
own action-economy policy.

Actions never activate themselves, subscribe, apply, remove, or manage a
lifecycle. There is no producer-specific compiler in resolution and no generic
monster-action implementation ref.

## Attack profile

`AttackProfile` covers any attack-roll interaction: melee/ranged weapon,
natural, unarmed, and melee/ranged spell attacks. Delivery is an exactly-one
melee/ranged union in feet. Optional ability and weapon fields are static
evidence; precomputed monster stat blocks may omit them honestly.

Damage is ADR-0041's ordered pool collection. A profile may omit damage only
when it declares at least one on-hit status.

## Sequence profile

`SequenceProfile` is a script: ordered steps, each naming a component action
`core.Ref` the SAME actor carries plus whatever applies to that step alone.
The SRD's Multiattack is the whole of what it is for today.

`NewAction` resolves the steps against `ActionInput.Components` — the actor's
own definitions, supplied by whoever holds the actor, since this package loads
no sheets — through `actions.ResolveSequence`. A step naming something the
actor does not carry, or naming another sequence, is refused there, while
`Resolve` is still in pure preflight.

The machine owns three things and no rules: **order**, **per-step modifiers**,
and **the stop rule**. Every blow is the existing Strike, reached through
`Request` exactly as a cast reaches a contest per target, so reach, the attack
roll, criticals, damage, on-hit statuses and Sanctuary are unchanged and
unduplicated.

A step's declared disadvantage travels as a `StrikeInput.Imposed` source —
`SourceRef` the sequence (the rule), `SourceID` the attacker (the die) — and
joins the attack roll's disadvantage sources beside the long-range source
Strike appends itself, before the attacker's and target's statuses answer the
roll, so a status that grants advantage cancels it exactly as it cancels the
long range. Disadvantage is never a boolean; it lands on the keep record under
the reason the content wrote.

Every step is preflighted before the first is run, because half a multiattack
cannot be taken back.

Each entry in `SequenceOutcome.Steps` names the component that swung beside
the blow it produced, so a consumer writing a beat per step says "scimitar"
rather than walking the definition's step list in parallel and trusting the
two to stay aligned.

**Concentration is recorded per swing**, not per action (Kirk's ruling,
2026-09-20). A concentration check is a roll a defender made against ONE blow,
so it rides that blow's step along with the break it caused, exactly as a lone
strike's rides its own outcome. `Output.ConcentrationChecks` and
`ConcentrationBreaks` are therefore EMPTY for a sequence — one place, so a
consumer cannot record the same save twice by reading both. A fact no swing's
own check explains (a caster dropped to zero by the blow, whose fact carries no
save to match) rides the last step rather than being guessed at.

**The stop rule is about the target, not the blow.** A miss does not end a
sequence — "two attacks with its scimitar" is two swings whatever the first
one rolled. A downed target does, and `SequenceOutcome.Unswung` reports how
many declared steps never happened rather than leaving it to be reconstructed.

**Every interaction records what its machine ends.** The courier records
every held status that ends in the call, and `Resolve` reports them in
`Output.Ended` (`courier.endedResults`): each authored status that came off a
holder, once per holder, by the status's own name with the reason it ended
for, that the machine's own outcome does not already carry. A cure inside a
giving, a hit that wakes a sleeper, a failed save on a hit and a spell's damage
that wakes a sleeper all land there. `courier.endedResults` names what it
leaves out: a fleeting status never held, a status a giving started over, a
bookkeeping record, and a hold its break tells with what came off under it.
One status on one holder that ends twice in one interaction is told once. A
concentration that ended is told on
`Output.ConcentrationBreaks` (a sequence carries its breaks on its steps and a
movement on its reactions) and is not also in `Output.Ended`. A boundary tells
its list on `BoundaryOutcome.Ended` and leaves `Output.Ended` empty; a short
rest and a departure keep their own collectors and lists. For a sequence,
`Output.Ended` is the whole interaction's list and is not moved onto the
steps.

**Every giving is told once (rpg-project#2015).** The giving's twin of
`Output.Ended` is `Output.Given`: every status given in the call that no
teller already told, in the shape a door tells one (`ImposedEffect`, with a
deepening's `Deepened` and a replaced copy ahead of it).
- The door tellers, `appliedStatuses` and `givenEffects`, mark each giving
  they read as told (`givenRecord.Told`).
- A cast marks its own keepers (`concentrating`, `spell_lasting`) as told,
  because its outcome tells them as its concentration.
- `courier.untoldGivings` tells the rest.

What lands in `Output.Given`:
- a status an ending gave inside a blow's damage (rage over at 0, then its
  frenzy's exhaustion);
- a place's occupant marker on entry;
- a status a hit gives through a held status's step;
- the givings made before a pause.

A giving to a place is never there: it is the place's area to tell, as its
endings are never on `Output.Ended`. A stopped giving and the rules'
bookkeeping are never told.

Each outcome that has its own list carries the rest instead:
- a boundary moves the list onto `BoundaryOutcome.Given` (as it moves
  `Ended`);
- a long rest, a short rest and a departure carry `Given` on their
  outputs (a departure's: the exhaustion frenzied gives as the leaver's
  rage ends), and each its sheets' refusals on `Refused`.

Death saves are not covered yet: they become their own line when a use
case lands. A check tells its givings on `CheckOutput.Given` (below).

**Every telling of a giving carries its own cause.** `ImposedEffect.From` and
`ActivationEffect.From` are typed (`status.Origin`):
- the status whose step gave it (or the place holding that status);
- the spell, the thing or the feature.

It is this giving's cause even for a deepening, whose `Given` is the held
copy's key and so names the first giving's source. `FromLink` is the link of
the held copy whose step made the giving; it is empty for a door's, and for a
step of a status held under no link. A reader never parses `Given` for a
cause.

**What a reader can recover from `Ended` and `Given`, and what it cannot.**
- *The cause is recoverable.* When the giving was made by a status's step
  as it ended, `From` and `FromLink` match that ending's entry on `Ended`
  (its `Address.StatusRef` and `Address.Link`).
- *A chain is recoverable too.* Frenzy's exhaustion names frenzied under
  the rage's link, and frenzied's ending names the same link as raging's.
  So "raging ended, frenzied ended with it, exhaustion given because of
  that" is read by matching ref and link.
- *The order between two lists is not recoverable.* `Ended` and `Given`
  share no sequence, so a reader cannot tell which of two unrelated
  endings and givings came first. That is a gap, named for
  rpg-project#2017, and no sequence is built.

**The law, and what it holds today.** A test-only witness
(`told_once_law_test.go`, set by the package's `TestMain` through the nil
hook `tellingWitness` at the returns of `resolveOn`, `longRestOn` and
`restAnHour`, and the nil hook `checkWitness` at the returns of the check
door and its resume) holds every call in the suite to the law:
- every giving the courier recorded is told exactly once in what the call
  returns, and a telling of a giving the call does not owe is caught;
- a paused call is told at most once, because a door's telling froze with
  the outcome and the resumed call tells it. What it leaves untold is owed
  under its frozen bytes; `Resume` shows the witness which pause a machine
  takes up (the nil hook `resumeWitness`), and the resumed call owes what it
  made plus what its pause left, exactly once. A resumed check owes what
  the pause it took up left, by those bytes.

The check door tells what a held status's step gave during the check
(`CheckOutput.Given`, as a boundary's `Given`): told by the call that gave
it, a pause included, because the frozen courier carries no givings.

Not counted:
- a cast's keepers, which are told as its concentration;
- givings to places.

Three older tellings repeat a giving in a nested view. The first two are
the witness's known exceptions, each one field of one output type, so the
same field elsewhere and a new mirror are counted:
- a cast's failed save, in both `Targets[].Save.Imposed` and
  `Targets[].Applied`;
- a strike's on-hit giving, in both `Statuses[].Imposed` and
  `Statuses[].Contest.Imposed`;
- `GiveStatusOutcome.Effects`, which tells a place's giving and a kept
  status's keeper.

They are filed as rpg-project#2039.

`resolveOn` returns two separate lists
in publication order on the shared `Output`, including for a boundary:
`StatusRoundCountChanges` for rounds that begin or scale, and `NextTurnsAwaited`
for a held record waiting for its holder's next turn. A next-turn wait does not
arm a timer; a world-time caller may count one round by application and part
key only outside a fight. Rest and departure return their own result types and
carry neither list.

## On-hit statuses

A hit gives the attack's `OnHitStatuses`, the rulebook's statuses by id with
their With, gated as one by its optional `OnHitSave`. Strike refuses a giving
it does not carry during pure Start, before payment. On hit it gives them in
slice order, one `OnHitStatusOutcome` each:

- no save: give the status and record `Given:true`;
- save succeeds: record the Contest and `Given:false`;
- save fails: give the status and record `Given:true`.

A cast's save-gated effect is the same shape: its status, given on a failed
save as an entry of `ContestInput.Statuses`.

## A second giving that deepens

Every door that gives a status reaches the courier's `give`, then `take`
(`courier_carry.go`). A status whose Again is `effects.Deepen` (exhaustion),
given to a holder of it, is taken by `courier.deepen`: the leaf's report
(`effects.Held.Deepens`) is read first, the leaf takes the status, which adds
no copy and fires nothing, and the giving is recorded with that report.
Nothing here works the count out again. The record keeps the giving's own
link and giver. Every telling names the held copy, under the first giving's
link, and carries the report as `Deepened`:

| door | where it tells |
|---|---|
| `GiveStatus` | `GiveStatusReceiverOutcome.Deepened` (the third answer, beside a first giving and AlreadyHeld), the outcome's `Effects` |
| a cast | `CastTargetOutcome.Applied` |
| a failed save | `ContestOutcome.Imposed` |
| a strike's hit | `OnHitStatusOutcome.Imposed` (`Given` is true) |
| an activation (a thing's use, a feature's description) | `ActivationOutcome.Effects` |
| `Obey`'s grovel | `ObeyOutcome.Effects` (it gives only prone, which does not deepen) |
| a status's own apply step | the holder's written sheet; the step's own door tells no giving |

At the count's Max a giving changes nothing and is told so
(`Deepened.Unchanged`). A held status's Stop still stops it. The application
id names the giving: the held copy's link is the same giving, answered
AlreadyHeld; any other id deepens. Nothing remembers a retried id.

**A known gap: each giving's share of a deepened count.** The held copy keeps
the first giving's link, so ending that link (a concentration that breaks)
ends the whole status, and ending a later giving's link takes nothing back
(`TestEndingByLinkTakesBackNoShareOfADeepenedCount`). A spell whose levels end
with it (Sickening Radiance) needs each link's share, which is neither built
nor ruled out (rpg-project#1999). For the same reason a thing's giving for a
count of rounds that deepens arms no count.

## A giving's link, and a status's grant (rpg-project#2013)

**A giving's link is filled only for a status that reads it.** `take` fills
`giver` and `from` when `With` leaves them out. It fills `link` when the
giving has one, its `With` names none, and the game says the status's text
reads it (`status.Game.ReadsLink`, asked by `courier.fillLink`). The
give-status door asks the same for its giving (`giveStatusMachine.readsLink`),
and a cast's place passes its link to the courier, which fills it.

A status given under a link can then name that link: it gives its partner
under the same link (`"link": "$link"`) and ends when that partner leaves
(`LinkEnded`, `left: 0`). That is Frenzy's frenzied and its raging. Every
giving may carry `link` (`status` `withKeys`), so the game never refuses the
key, and a trial giving cannot tell a status that reads it from one that
does not. A status that reads none saves no `link` key in its `With`.

**Which dos are steps is the rulebook's answer.** The courier files each do
by `status.RoleOf` and keeps no list of kinds; a do of no kind is
`ErrBadStep`. A cancel (`status.Stop`) is an answer, heard only. A show of
`What` alone is a step that nothing here passes on (nothing draws a scene),
so it is refused `ErrStepNotHere` before anything is spent, rather than told
as empty words or dropped unseen; a show of nothing is `ErrBadStep`.

**A grant step (`status.Grant`) is carried to its holder's own sheet:**
`GrantFromStatus` on the character or on the monster, never a ledger asserted
to a sheet.
- A character in a fight banks it into the turn it is in. A turn start
  reseeds before its statuses hear it, so a grant on `turn_start` lasts the
  turn. The cost door's same-turn refresh keeps it. The next seed empties
  what was not spent.
- `BoundaryInput.CombatTurns` decides whether a `TurnStarted` reseeds its
  subject's economy; the round it reseeds to is the crossing's own
  (`Boundary.Round`). A `TurnStarted` for a character holding an economy
  with no entry there is a host that did not seed the turn: refused
  `ErrBadBoundary` at the boundary's Start, before anything is published or
  granted (`TestATurnStartTheHostDidNotSeedIsRefused`). Run, the grant would
  bank on the last turn's economy and the next cost door would lose it. One
  unseeded subject refuses the whole boundary, other subjects' crossings and
  what ends at them included (`TestOneUnseededTurnStartRefusesTheWholeBoundary`).
- A sheet's refusal is told, never an error, on `Output.Refused` and on a
  rest's `Refused` (`RefusedStep`: the holder, the status, the step and the
  sheet's words). The turn, the giving or the hearing still happens. Sheets
  refuse in three cases:
  - a monster (no monster attack spends a granted capacity yet);
  - a character outside a fight, or at a rest (no turn to hold it);
  - a holder with no sheet in the call.
- `RefusedStep.Why` is words to show, not a reason to branch on. The first
  reader that must tell one refusal from another brings a typed reason.
- A refusal is told once, on the call that made it. A paused output carries
  the refusals made before its pause, and the resume does not repeat them.
- A grant that `status.Grant.Check` refuses was written wrong past Decode.
  The courier refuses it (`ErrBadStep`) before any sheet hears it, so it is
  never told as a sheet's refusal.

## Driven activations

A monster's abilities are driven, not declared: whoever drives its turn decides
them. So `NewActivation` refuses a monster unless `ActivationInput.Driven` is
set. Resolution lands the ability's outcome on the monster the way the player
arm lands it on a character: the courier gives the same status to the monster's
held statuses (`activationMachine.statusStartDriven`), and the status's own
Again decides what a second giving does. The outcome is the player arm's
`ActivationOutcome` shape. Two abilities are driven today. Disengage gives the
disengaging status (rpg-toolkit#2032). Dash lands nothing on the sheet and
publishes nothing: it is only its payment, one action charged at the door,
because an NPC's movement is the encounter's and not on its sheet
(rpg-project#1131, rpg-project#1207). A driven Dash must carry a `Cost` with a
profile, paid by the one who runs; `Input.Validate` refuses it otherwise with
`ErrBadActivation`. Any other ability is refused by name ("Disengage and Dash
are the driven abilities"), and a character sent through the driven door is
refused because characters declare. Open question: which
status a driven ability gives (Disengage to Disengaging) is rules knowledge
held here, and when Hide arrives the rulebook should answer it instead.

### What changed on 2026-11-26 (rpg-project#1131, slice 1b)

This section used to say that a monster's economy is not on its sheet, that
`Driven` meant the driver had already decided and paid, and that a driven
activation sent with an `Input.Cost` was refused at `Input.Validate`. None of
that is true now. The operator ruled that an NPC's turn is owned by its sheet,
as a player's is (rpg-project#1131, 2026-11-26): `monster.Data.Economy` holds an
action, a bonus action and a reaction (nil for a full turn), the sheet gives
them back at its own turn start, and `*monster.Monster` is a `combat.Ledger`
(`rulebooks/dnd5e/v0.238.0`, rpg-project#1191).

- The one door charges a monster as it charges a character: `payAtTheDoorFrom`
  calls `combat.Pay(combat.WithPools(monster, budget), cost.Profile)`. A refusal
  is `ErrCannotPay` wrapping the gate's own error, with the payer's id. A nil
  profile charges nothing. A monster has no pools, so a price naming a pool is
  refused whole unless the second budget owns it.
- A monster is not refreshed at the door. `Cost.Turn` is a character's marker
  and is ignored on a monster's cost.
- `Driven` means "decided by whoever drives the monster's turn", no longer
  "decided and paid for". A driven activation sent with a `Cost` is charged at
  the door before its step runs, like every other machine; one sent with no
  `Cost` charges nothing.
- A monster's cast is still not priced at this door (`payForMachine` refuses it
  with `ErrNoPayer`).

State between two slices: no caller sends a monster a cost yet. The session's
slice is next. Until it lands, encounter's `TurnBudget` still spends the
Disengage's bonus action and counts it beside the sheet, not on it, and the
session sends the driven activation with no `Cost`, so nothing in play changes
(rpg-project#1194).

### What changed on 2026-11-27 (rpg-project#1207, slice 1d-2)

Dash became the second driven ability, so an NPC's run is paid at the one door.
The step lands nothing: the operator ruled that the sheet pays the action and
the feet stay the encounter's (rpg-project#1131, 2026-11-27). The day an NPC's
movement is on its sheet, the Dash arm banks it there as a player's Dash does.
The rules price it: `monster.CostOfDash`, one action with nothing banked
(`rulebooks/dnd5e/v0.240.0`). Nothing in play changes: no caller sends a driven
Dash yet.

### What changed on 2026-11-28 (rpg-project#1231, slice 3a)

A monster's own described ability runs through the action door, not the driven
arm. An action definition with an effect, asked of a creature built from a stat
block whose `lets` gives it the ability (`(*monster.Monster).GrantedAbility`,
`rulebooks/dnd5e/v0.243.0`), goes to `NewAction` like a strike does, with the
monster as `AttackerID` and as the cost's payer. `newEffect` hands the heal to
the activation machine's gateless arm (`cast` set), which `Start` takes before
its refusal of a monster, and `healable` admits a monster. The door charges the
monster's bonus action and its pool use together, all or none, before the heal
lands; the heal lands on the monster, the outcome is the player's
`ActivationOutcome` with a `healing-applied` effect, and the changed sheet
comes back in `Output.DirtyMonsters`. Nothing in resolution changed to allow
this: the slice proves it. The driven arm stays for what a monster's driver
decides and carries out itself (Disengage, Dash), and a declared activation of a
monster is still refused. No caller sends it yet (rpg-project#1131).

### What changed on 2026-11-28 (rpg-project#1258, slice 5b-2)

The action door runs an ability that is only its price. A description with no
profile whose cost gives a turn slot (`Definition.OnlyItsPrice`, rules
`v0.246.0`; Action Surge is the first) goes to `NewAction`, which returns the
gift machine in `gift.go`. The charge and the gift both happen at the door, in
one `combat.Pay`, after `Start` and before the machine's step, so they land
together or not at all; the step lands nothing and publishes nothing. The
payment is not optional: the gift IS the cost, so `Input.Validate` refuses a
call with no cost, a cost that charges nothing, another payer, or a gift that
differs from the description's, as `ErrBadAction`, before anything loads. The
outcome is the shape a feature that banks something reports: an
`ActivationOutcome` whose `GrantedCapacity` is the rules' words
(`combat.GrantedWords`, "1 action") and whose one effect is
`capacity-granted` naming the actor. A description with a profile is still run
by its profile, whatever its cost gives. No caller sends one yet.

### What changed on 2026-12-30 (rpg-project#1986)

A description that is only its price may bank capacity as well as give a
slot (`Definition.OnlyItsPrice`, rules `v0.337.2`): Step of the Wind's Dash
spends a ki point and a bonus action and banks the monk's speed in movement.
The gift machine keeps the description's `Grants` beside its `GrantSlots`,
and `Input.Validate` refuses a payment whose banked capacity differs from the
description's, as it refuses other slots. The words are the description's
(`combat.GrantedWords`, "30 feet of movement"), so a payment that banked
something else would have been reported as what it did not bank.

### What changed on 2026-12-31 (rpg-project#2005)

The payment is now exactly the description's price, in what it charges as
well as what it gives. A Dash paid with the action instead of the bonus
action, or with no ki, and an Action Surge paid with a bonus action or two
uses, are refused before anything is paid, in words naming the part that
differs ("charges slots map[bonus_action:1] and its payment charges slots
map[action:1]"). The door below holds no description (`combat.Pay` charges
the profile it is handed), so the comparison stays in the gift machine, the
one place that holds it. The cost's own check now runs first, so a payment
with an entry at 0 is refused as malformed ("grant of 0 for "attack" is not
a cost") instead of in words that read as a match.

## A payment is held to its reference price

Since rpg-project#2011, every machine `NewAction` builds from a description
whose cost is the whole price holds its payment to that price.
`Input.validateDescribedPrice` asks the rulebook (`SpendProfile.Differs`); the
list of a price's parts lives with the type, never here. The gift machine's own
comparison is gone. A refusal is `ErrBadAction`, naming the part that differs,
before anything loads or is paid. A malformed payment is refused first, in the
cost's own words.

| machine | reference price | where it comes from | held |
|---|---|---|---|
| gift (`gift.go`), only its price | the description's cost | `Definition.Cost` at `NewAction` | yes; a nil cost is also refused, as before |
| ability with an effect (`effect.go`) | the description's cost | `Definition.Cost` at `NewAction` | yes; paid by its user only |
| cast (`action.go`, `newCast`) | the spell description's cost | `Definition.Cost` at `NewAction` | yes; paid by its caster only |
| cast rebuilt from a pause (`pose_cast_status.go`) | the frozen price | the pause (`samePrice`) | already: paid at its first door |
| a character's swing (strike from an Attack profile) | the sheet's price | `character.CostOfSwing`: one banked attack, or the Attack action netted in | no, named: `Definition.Cost` is not its price |
| a monster's action (strike or sequence) | one action when it states no cost | `monster.CostOfAction` | no, named |
| Martial Arts and off-hand swings | the assembled description's cost | `character.CostOf…`, then `Definition.Cost` | no: a strike, priced with the swing above |
| activations (`activation.go`): a combat ability, a thing's use, a driven Dash | the feature's own or the stat block's | `monster.CostOfDash`, the feature path | no description to hold to |
| movement, boundary, contest, save, give status, obey, stand up, close place | none from a description | the caller's own | not applicable |

A nil `Input.Cost` is the door's free action only for a description whose
price charges nothing. A held machine whose price charges something, sent no
cost, is refused (`ErrBadAction`, `TestADescribedAbilityRunWithNoCostIsRefused`);
a free description still runs with none (`TestAFreeDescriptionRunsWithNoCost`).
Every session door that runs a described machine sends the description's cost,
and this is what holds a host to it.

Who pays is who acts. One check holds every machine that charges
(`Input.validatePayer`, over the machines that answer `actingMachine`): a
cast, a gift, an effect (and so a thing's activation and a reaction's
effect), an activation, a strike (an opportunity attack's attacker is the one
who reacts) and a sequence. Paid by another, each is refused in preflight as
`ErrBadAction`, naming both (`TestTheOneWhoUsesADescriptionPaysForIt`,
`TestTheOneWhoActsPaysForEveryMachineThatCharges`,
`TestAMultiattackIsPaidByTheOneWhoMakesIt`,
`TestADescribedAbilityPaidByAnotherIsRefused`). Every other machine is
not priced at this door yet, and a cost sent with one is refused the same
way. Each names what lifts it: a boundary, a save, a contest, a giving, an
obeying and a place closing need an actor to name first; a resumed machine is
paid at its resume from `Pause.Cost`; a movement step and standing up are one
`actor()` away (no caller prices them today); a commanded creature (a Beast
Master's companion, Commander's Strike's ally) acts for a payer who is not
the actor, and Commander's Strike has two, which a `Cost`'s single `PayerID`
cannot say yet. `ErrNoPayer` is
unchanged: it refuses a payer (now the actor) the cast cannot charge.

A scene that runs a priced description to test something else pays its price
through one fixture, `paidHonestly` (`honest_cost_test.go`): its actor pays the
description's own price. The fixture writes nothing into a sheet: what a scene
pays with (the slot, the turn) is its casting fixture's (`caster`), so a scene
missing it is refused with `ErrCannotPay`. A scene that tests the payment
builds its cost by hand.

Not built, named: a price that varies by choice (a cast at a higher slot, a
smite's slot level) needs the reference to take the choice. No price varies
today.

## An effect that waits on a check

A described effect may carry a test (`EffectProfile.Test`, rpg-project#2025).
The effect machine asks the effect's parts (`EffectProfile.Parts`) when it is
built and refuses, by name, a part it does not read. A part the rulebook adds
later therefore fails closed, and so does a test whose kind it does not read.
Every description reaches this runner through `NewAction`, including a thing's
named ability (`features.DescribeFromRef`). A test is therefore never run
without its check.

The check is the rulebook's, thrown once on the courier's test road
(`throwTest`):
- the user's sheet gives the skill modifier, and what its worn gear imposes
  (`CheckImposed`: plate's disadvantage on Stealth) joins the roll;
- the die is named as the check door names it;
- the user's statuses hear a check event, so Guidance answers it as it
  answers any check.

An offer nobody answers is passed over and told. Pausing there is
rpg-project#2026. A pass lands the body (a status or a heal) and a fail lands
nothing; the door has already charged. `ActivationOutcome.Check` (`CheckMade`)
tells the check whole: the skill, the die, the total, the arithmetic, and the
DC or one verdict per watcher.

**Where watchers come from.** Against `passive: perception of watchers`, the
watchers are every other participant not on the user's side
(`LiveWorld.IsAllied`, watcher toward user: a neutral guard watches, an ally
does not; rpg-project#2051) that sees the user (`LiveWorld.SeesWithin`), read
from the world the call is lent. One resolver (`watchersOf`) turns the word
into ids. Who watches is a rule, so it lives here; the encounter answers
stance and sight and nothing more. A pair whose side or sight the world
cannot tell refuses the use before the charge, as the world's (`ErrBadWorld`:
the definition is fine), so an unknown sight is never read as unseen. Watchers are worked out
in preflight, in the cast's sorted order.

**The arm and the word are switched on, never guessed.** Preflight reads
the gate's arm from the rulebook (`CheckAgainst.Arm`, rpg-project#2049) and
switches on it: a DC, or passive scores. Any other arm, or a gate against
nothing or both, is refused by name before the charge; a gate with no
passive score is not, by that alone, a DC. Inside the passive arm,
`watchersOf` is the one resolver from the `Of` word (the rulebook's closed
list, `CheckOfs`) to ids, and it refuses a word it does not read by name.
The rulebook's own validation refuses an unknown arm or word at the door
first; these switches are what keep a runner that predates a new word from
reading it as another. A place the host says nothing about is answered as
veiling every observer, which a Hide reads as unseen (rpg-project#2050).

Each watcher's DC is its sheet's passive Perception, which the sheet reads as
its statuses leave it. That DC is shifted by what the places the user stands
in do to that watcher's notice at its distance (`noticeDimmed`, the sneak's
rule). One total is compared with every watcher. A watcher is beaten when the
total meets its DC, and the check passes when every watcher is beaten; with
nobody watching, it passes.

**What worn gear imposes.** The sheet names it (`CheckImposed`,
rpg-project#2043): plate on Stealth is disadvantage, the armour named. The
plain check door joins it beside the situation's disadvantage, building the
check from the route (a bare ability route has no skill), and its route pick
ranks a route the gear hinders below one with an equal margin
(`bestApproach`). The gate's road joins it before the throw. A watcher's
dimmed notice shifts that watcher's DC, never the user's roll.

**The old activation path reads only a status.** `activationReadsParts`
refuses any other part of the effect an ability gives, by name, at preflight
and at the giving, so a tested giving is never landed there unchecked.

## Extension rule

> Add a profile arm only when a distinct machine exists. Dispatch by profile
> type, never content identity.

Ranged attacks reuse Strike because their step sequence is unchanged. A
save-area attack or healing action earns a profile only with its own machine.
Multiattack earned one: the Sequence arm above dispatches to a machine that
owns order and a stop rule, and it dispatches on the populated profile without
ever learning the word.
