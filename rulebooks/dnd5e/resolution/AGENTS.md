# resolution — where one interaction happens, on the only bus that exists

> Contract, laws (R1–R7) and guarantees: [`doc.go`](./doc.go). **This file is not a summary of that one.**
> It answers a different question: I am building something — does it belong here, and what may I ask?

Its two neighbours answer the same question for themselves:
[`../encounter/doc.go`](../encounter/doc.go) (the composition) and
[`../session/doc.go`](../session/doc.go) (the host seam). Which package plays
which part is [`../CLAUDE.md`](../CLAUDE.md).

## What this package owns

- **The bus.** One per interaction, created in [`resolve.go`](./resolve.go),
  torn down with the call ([ADR-0038](../../../docs/adr/0038-resolution-owns-the-bus.md)).
  Nothing above or below holds one. If your design needs a subscription, it
  needs an interaction, and an interaction starts here.
- **The step vocabulary and the fold.** `Gather | Request | Pause | Done` in
  [`step.go`](./step.go) and [`pause.go`](./pause.go) — sealed, and opaque on purpose: a machine cannot
  construct a `Gather` or a `Request`, it calls a constructor here that names
  what it wants. That opacity is how R6 is a guarantee rather than a habit.
- **The machines — the rules of D&D as steps over data.** `NewSave`
  ([`save.go`](./save.go)), `NewContest` ([`contest.go`](./contest.go)),
  `NewActivation` ([`activation.go`](./activation.go)), `NewStrike`
  ([`strike.go`](./strike.go)), `Resume` — the one way back from any
  `Pause` ([`pause.go`](./pause.go)), `NewAction`
  ([`action.go`](./action.go)), `NewMovement` ([`movement.go`](./movement.go)),
  `NewBoundary` ([`boundary.go`](./boundary.go)).
- **What a compelled creature does.** `Obey` ([`obey.go`](./obey.go)) —
  one compelled turn, answered in the same `ImposedEffect` vocabulary a cast's
  consequences travel in, so the composition applies it the way it applies a
  cast's. It is handed the rulebook's `status.Compelled` whole. A Direction
  drives the turn; without one, the Word is an act (rpg-project#1949, call
  21b). A walk is read from the data (toward or away from By, `Dash` for a
  run, `Cornered` for what the board does when it can get no farther, which
  only the board decides), so an author's wordless compulsion is obeyed.
  Whether a compulsion can be carried out is the rulebook's ONE rule,
  `status.Compelled.Check`, which Obey calls (it keeps no rule of its own);
  a hole left unfilled is refused too. Each act in the rulebook's set
  (`status.CompelActs()`, today grovel) has an arm here, and a test fails
  when the rulebook names an act with none. A compulsion that cannot be
  carried out (its shape) is NOT an error: the creature stands, told why
  (`ObeyOutput.Refused`: Cause, and two sentences kept apart by name:
  `Told`, the table's, which a driver carries as the pass's Why, and
  `Diagnostic`, the host's, never put in a beat), so a bad status never
  wedges a fight. A caller's
  mistake (no Member, no Source) still fails the verb. Tests pin Command's
  menu, every rulebook compulsion and every shape Check accepts against
  what Obey does.
- **The target step** ([`target_step.go`](./target_step.go)). Every damage
  source — a strike's blow, a contest's damage — delivers through
  `receiveDamage`: the dealt fold (the source's rules), a made save's halving,
  the incoming fold (the target's reductions and multipliers, refused if it
  altered what it was dealt), combat's settlement, the sheet, then the damage
  taken report. It poses no question. Both outcomes carry its one trace, and
  it refuses to apply a number the trace does not explain.
- **A second giving at one address is the status's own Again.** When a
  holder already holds a status at the address a giving lands on, the status's
  Again (`effects.Again`: replace, stack, overlap, ignore, deepen) decides,
  and the courier carries it for every giving door — a cast, a strike's on-hit
  statuses, a contest's statuses, `GiveStatus`, an activation, `Obey`'s word, a
  status's own apply step. Deepen adds no copy: the courier takes the leaf's
  own report (`effects.Held.Deepens`) and every door tells it as
  `Deepened` at the held copy's address. Nothing here keys a giving by ref.
- **The door, and the door pays.** `Machine.Start` is pure preflight; the cost
  is charged after it and before the first step — [`resolve.go:452-459`](./resolve.go),
  `payAtTheDoor` at [`cost.go:148`](./cost.go). A resolution nobody can pay for
  executes no step and writes nothing. `Equip` ([`equip.go`](./equip.go)) is the
  same door for an in-fight equipment change: it readies the turn, has the
  rulebook price the change, charges it through `payAtTheDoor`, and only then
  applies it; an unpaid change returns no record.
- **Ambient truth.** `installTruth` at [`truth.go:60`](./truth.go) is the ONE
  function allowed to call a `gamectx.With*`: the room, the cast, reaction
  readiness. Nine attached-behaviour entries reach it and `Preflight` is
  deliberately not one — see [`preflight.go`](./preflight.go).
- **The attach loop and its teardown.** Sheets are loaded purely, attached in
  sorted order, and every subscription this package granted is revoked, success
  or failure. `Output.Hooks` is the record of what attached.
- **The entries with no interaction to run**: `ProjectCharacter`
  ([`projection.go`](./projection.go)), `Participation`
  ([`participation.go`](./participation.go)),
  `MakeCheck` ([`check.go`](./check.go)), `LongRest` ([`long_rest.go`](./long_rest.go)),
  `ShortRest` ([`short_rest.go`](./short_rest.go)), `Equip` ([`equip.go`](./equip.go)),
  `Depart` ([`depart.go`](./depart.go)),
  `DeathSave` ([`death_save.go`](./death_save.go)). Each goes through the same
  door; none is a mode of another. `InformAttack` ([`inform.go`](./inform.go))
  opens no door at all: it asks the actor's own effects how they bear on an
  attack, and per candidate the effects that candidate was SEEN holding, from
  an information frame built from the actor's observed context alone (and its
  own sheet for what it holds itself), and spends, rolls and publishes nothing.
- **The frame a rule answers from** ([`frame.go`](./frame.go)), built once per
  action and target: the information frame from what the actor knows, the
  execution frame from authoritative state — and one strike builds it once,
  at its Sanctuary step, and hands it to the ward check, the attack chain, the
  offers and the damage fold (rpg-project#520). Both frames say what members
  hold and who sees whom; information knows only what was sighted. Both carry
  the actor's class levels from the actor's own sheet, asked as the frame is
  built (rpg-project#538): a class-scaled rule reads its level there, never
  from a copy on an effect. A contest's damage frame carries the
  instigator's, unknown when it has no sheet in the cast, because nothing of
  its own is attached to read them.

## What it must never learn

- **Anything between calls.** There is no resolution process. The bus dies with
  the call and the sheets go back out as data. A field you want to keep "just
  until next time" belongs to the caller.
- **How to persist.** [`resolve.go`](./resolve.go) hands back
  `Output.World`, `Output.DirtyCharacters`, `Output.DirtyMonsters`. Writing them
  is `session`'s job (load-act-save). This package opens no repository.
- **The bus, inside a machine (R6).** Guaranteed BY CONSTRUCTION: the step
  constructors' internals are unexported, so a machine cannot build a step that
  touches a bus.
- **The ledger — and here the seal does not exist.** "The runner spends, machines
  yield" is a DISCIPLINE, not a compiler-checked claim: `Participants` hands a
  machine the same `*character.Character` the gate debits, and `combat.Pay`
  ([`cost.go:168`](./cost.go)) is an ordinary exported function. `doc.go` says
  so plainly and rpg-toolkit#1095 is the issue. Do not reason about the two
  as if they were the same kind of guarantee.
- **Geometry, and who is on the board.** Those are `encounter`'s. This package
  builds no room; it installs the canvas the composition compiled. `encounter`
  does not even require `rulebooks/dnd5e` in its `go.mod` — which is why hit
  points are a fact it can only be told, and why the roster question comes back
  through `Input.World` rather than being computed here.
- **Which spell it is holding.** A cast declares an `actions.CastProfile`
  ([`../combat/actions/cast.go:65`](../combat/actions/cast.go)) that names no
  spell ([ADR-0045](../../../docs/adr/0045-actions-are-data.md)). Content
  declares, the machine executes. `spells.CastDefinition`
  ([`../spells/cast.go:286`](../spells/cast.go)) reads the `castContent` table
  and hands over a filled-in form.
- **What an action cost.** `Input.Cost` is compiled above this package. A
  machine cannot tell a swing that cost an action from one that cost nothing.

## Questions it answers, questions it asks

It ANSWERS exactly one question: **what happened when this interaction ran** —
and it answers in data (R2). `Output` carries the world, the dirty sheets, the
outcome (everything settled, including what settled before a pause) and the
pause that waits, the hooks, the concentration checks and breaks, and the
runtime areas the interaction opened and closed. No
runtime object crosses either way.

It ASKS the caller for everything else, through the embedded
`encounter.Capabilities`, whose godoc on `Input` says so: `Initiative`,
`Participation`, `Sight`, `Equipment`, `HeldStatuses`, `Sheets`, `Driver`, `CheckResolver`,
`Witness` and the `Actors` are **carried, never consulted** — handed to the
composition so a world can be loaded at all. `resolution.Actors` is the value
for the three actors. `Roller` is REQUIRED and
never defaulted (rpg-toolkit#1033): a silent default is unreproducible dice in a
result that looks fine.

**R3 is the sharp one.** Pass everyone in. Not "everyone who might matter" —
everyone. Applicability is the effect's own predicate; scope is the caller's
business. Deciding relevance out in the wiring is how a rule ends up somewhere
no rulebook can see it, and it fails in the direction nobody looks: the effect
that would have applied never receives the event. A reaction makes the same
move: every held status hears the event, and its own When decides whether it
answers.

## Whose question is it?

**Ask this before asking where the code could go.** It is the test the rest of
this file assumes you have already applied, and the one that is easy to skip,
because the answer to *"where could this live?"* is so often *"here, easily."*

| The question | Owner |
|---|---|
| **Where is anything** — who stands where, who can see what, what shape the floor has, who is inside a shape, a runtime area and who stands in it, where an observer believes a subject stands, which side a member is on | [`encounter`](../encounter) |
| **What happens when things interact** — does it land, for how much, what does it leave behind, what does a fact mean | **`resolution`** (this module) |
| **What was asked for, what is loaded, what is saved** — the host's verbs, the repositories, the integrity of what enters and leaves | [`session`](../session) |

All three seam docs carry this same table. If they ever disagree, that is the
bug — not a nuance.

**Computability is not ownership.** That a module *can* produce an answer —
because it happens to hold the two facts the answer is made from — is not
evidence the answer is its to give. Every seam here can reach far enough to
answer a neighbour's question. That is what makes them useful to each other, and
it is exactly what makes this mistake easy and quiet.

The counter-question that works: **if a second caller needed this same answer
later, from somewhere else, where would they have to go and get it?** If the
honest answer is "somewhere other than where I am about to put it", it belongs
there instead.

### The worked example, because it nearly shipped

A spell that names a shape in space — a five-foot radius around the caster — and
the engine works out who is caught by it.

`session` holds the roster and can call `Distance`, so it *can* fold the two into
a target list in about fifteen lines. It was designed that way for two drafts,
and the argument each time was economy: fifteen lines here versus a new method
there.

That is a mechanism argument, and it survived the predicate/producer test below
— the fold names its universe perfectly well at the call site. What it never
faced was the ownership question. *"Who is standing in this shape"* is a
**placement** question. `encounter` owns placement, and already answers this
exact question for an authored footprint (`MembersIn` — a roster read, filtered
through the same `placementOf` projection every other member read uses).

The cost of getting it wrong was not fifteen lines. Fireball's lingering floor is
the same question asked *continuously*, and its home is a runtime-minted region
answered by `MembersIn`. Answer the transient case in `session` and one question
has two mechanisms in two modules forever; answer both here and the persistent
case becomes *"mint the region, then ask the question we already ask."*

**One question, one owner** — decided before, and independently of, where the
answer is convenient to compute.

### What that means for this module in particular

Things that look like somebody else's and are yours: **what a fact means.** A
condition's effect, a save's consequence, whether a hit lands, what a follow-up
rolls. If it is a decision the rules make, it belongs in a machine here even when
the data is more convenient somewhere else.

Things that look like yours and are not: **where anything is.** `installTruth`
hands you a room and a live encounter, so a machine at `Start` genuinely *can*
measure positions — see Traps. Being able to is not permission. Placement
questions are answered by `encounter` and arrive here as data already settled.

## Predicates and producers

Two shapes of question, and they are not the same animal.

A **pointed question** — "does this participant have condition X", "is this save
a success", "is b hostile to a" — is cheap and safe. It names its subject, the
answer is about that subject, and a wrong universe cannot hide inside it.

A question that **produces a set** — "who does this spell hit", "who is in this
area" — is different. Its answer silently depends on what happened to be loaded.
Two identical calls over the same fiction return different sets if the caller
attached a different cast, and nothing in the signature says so.

> **Every collection-returning API here names the universe it ranges over.** An
> observation about the surface as it stands, not a gate on the next one — but
> worth keeping, because a producer with an unstated universe fails invisibly:
> whatever it left out looks exactly like something that was never there.

For this package, R3 already supplies the universe: **the participant list IS
the declared universe of a resolution.** That is precisely why R3 says pass
everyone in — the completeness of the cast is what makes a derived set mean
anything. So: **a machine that derives a target set may only range over what was
attached**, and it says so where it is declared.

The producers that exist today all obey it, and are the models to copy:

- `Participants.IDs()` ([`resolve.go:325`](./resolve.go)) — the cast, in attach
  order.
- `gamectx.Cast.Members()` ([`../gamectx/cast.go:75`](../gamectx/cast.go)) —
  the same cast, deterministic order, and its godoc says why (R4).
- `spells.Castable(ids)` ([`../spells/cast.go`](../spells/cast.go)) — returns a
  subset of the ids it was GIVEN, preserving their order. The universe is the
  argument.

A footprint in space — the first content that declares a shape rather than a
target list — is the case this rule was written for, and it is the case the rule
**refuses to let this package settle on its own**. A machine here may only range
over what was attached; the attached cast is not the set a shape in space
catches. Three universes nest, and they are not the same size:

- the caster's intel — what a compiled offer ranges over, which skips stale
  memories (`len(h.CurrentVia) == 0`) and drops world NPCs entirely
  (`excludeWorldNPCs`, [`../session/offers.go:677`](../session/offers.go));
- the **roster** — `encounter.Members()`, everyone actually standing there;
- the **participants** — this package's cast, built from roster members that
  HAVE A SHEET. `compileResolutionCast` skips `KindWorld` outright:
  [`../session/attack.go:891`](../session/attack.go), *"placed world NPC — no
  sheet, contributes nothing to the cast"*.

So a footprint fold over `Participants` would return a target list silently
short by exactly the members most worth seeing — a blast that reached the
shopkeeper standing beside the caster and never named them. Folding over the
room instead is worse: `readOnlyRoom.GetEntitiesInRange`
([`../encounter/canvas.go:197`](../encounter/canvas.go)) returns every entity
the composition placed, **props included** (`propEntityOf`,
`../encounter/compilefield.go:808`), and declares no universe at all.

The caught set is drawn from the roster and the resolvable set from the
participants, and only `session` sees both. Which is why the answer is being
designed rather than assumed — rpg-project#421. Do not pick an owner for it
here.

## Where does this go?

| I am adding… | Owner | Why |
|---|---|---|
| A new rule (what Rage does, what a condition does) | `../conditions`, `../combat`, `../features` — the rules packages | They know the rule; they do not know what a session is. This package drives them, it does not hold them. |
| A machine that waits for a person — an offer, a reaction, a choice | here: one [`Pause`](./pause.go), frozen through `writeFrozen`, resumed through one `resumers` entry | `Pause` is the only suspension and `Resume` the only way back. What settled before the wait rides `Output.Outcome`; the pause carries only the question, its price and the frozen state. A new frozen type writes the one header, never its own kind or version. |
| The price of a reaction | here: [`reactionCost`](./cost.go), charged by `payAtTheDoor`; a status's offer priced from its own cost by [`offerCost`](./courier_pause.go) | One table, one door. A status's offer puts its turn part and the pools it names on the payer's sheet (`status.PoolCost`: the cleric's `warding_flare`) into one profile, so `combat.CanPay` decides whether it is asked and `combat.Pay` charges both at the door; only a status's own count is paid after the choice (`payPool`). A pause states its price as `Cost` and the resume charges exactly that; a reaction a machine takes without asking is charged through the same door as it is taken. A character and a monster each pay from their own sheet through the one gate (`combat.Pay`), all of a price or none; since 2026-11-26 (rpg-project#1131) a monster's sheet holds an action, a bonus action and a reaction. Never publish a spend request for a reaction. |
| A new die roll inside an interaction | here, in a machine | Machines roll with the roller they were handed. A test (a save, a check, an attack roll) is thrown by the courier after the roller's held statuses answer it (`courier.rollTest`), so no door can roll one unheard. |
| A new status | the game's list: `../status` for the rulebook, a world's entries for a site | It is data: the game compiles it and the courier carries its steps. This package never learns its name. |
| A save or roll a status wants | the status's own step (`status.AskSave`, `status.AskRoll`) | **STATUSES ASK, THE COURIER ROLLS.** The status names the save; the courier rolls it nested in the same interaction and fires the result back at the status that asked (`courier.fireBack`). Concentration (`status.ConcentratingID`) is the worked example. |
| A new cast shape | content first, then the one cast door ([`cast_status.go`](./cast_status.go)) | `statusCarried` reads the profile and refuses what the door cannot deliver: a save delivers at most one effect, and only to its target; a spell attack gives its `OnHitStatuses`. Fit the shape or extend the door — never a spell name. |
| A monster ability its driver decided — Nimble Escape's Disengage, a run's Dash | here: a case in `startDriven` ([`activation.go`](./activation.go)), reached by `ActivationInput.Driven` | **The driver decides, the door charges, resolution lands, the composition tells.** Since 2026-11-26 (rpg-project#1131) a driven activation may carry a `Cost`, which the door charges to the monster's own sheet before the step runs; with no `Cost` it charges nothing. Until the session's slice lands, encounter's `TurnBudget` still counts the bonus action beside the sheet and the session sends no `Cost` (rpg-project#1194). Session calls `NewActivation` with `Driven: true`; this arm gives the SAME status the player's ability gives, to the monster's held statuses. Driven today: Disengage, which gives its status, and Dash (2026-11-27, rpg-project#1207), which lands nothing on the sheet and must carry a `Cost` paid by the one who runs (`Input.Validate` refuses it otherwise): an NPC's movement is the encounter's, not the sheet's. Anything else is refused by name until its use case adds its case. A driven activation for a character is refused: characters declare. |
| A monster ability its stat block lets it use — Second Wind from `lets` | the action door: `NewAction` with the definition from `(*monster.Monster).GrantedAbility`, the monster as `AttackerID` and as the `Cost` payer | **A described ability is an action, whoever has it.** Since 2026-11-28 (rpg-project#1231) a monster's own described ability (an action definition with an effect) runs as a strike does: `newEffect` delivers it through the activation machine's gateless arm, the door charges the monster's bonus action and its pool use both or neither, the heal lands on the monster, and its sheet comes back in `Output.DirtyMonsters`. The driven arm above is for what a monster's driver decides and carries out itself (Disengage, Dash); a declared activation of a monster is still refused. |
| An ability that is only its price — Action Surge's shape, and Step of the Wind's Dash | the action door: `NewAction` on a description with no profile whose cost gives a turn slot or banks capacity (`Definition.OnlyItsPrice`), the gift machine in [`gift.go`](./gift.go) | **The price is the whole ability.** Since 2026-11-28 (rpg-project#1258) the door charges and gives in one `combat.Pay` before the step, which lands nothing and reports `GrantedCapacity` (`combat.GrantedWords`, "1 action", "30 feet of movement") and one `capacity-granted` effect naming the actor. Its payment is not optional: `Input.Validate` refuses no cost, a price that charges nothing, another payer, a malformed payment (in the cost's own words), a gift unlike the description's, in the slots it gives or the capacity it banks, or a payment unlike the description's price (`ErrBadAction`; since rpg-project#2011 every described machine, gift, effect and cast, is held to its reference price through `SpendProfile.Differs`, ARCHITECTURE.md "A payment is held to its reference price"). A description with a profile is run by that profile, whatever its cost gives. |
| A target's answer to damage — immunity, resistance, vulnerability, a fixed reduction | the rules packages, on `IncomingDamageChain` | The target step folds it and combat settles it. A condition that answers on both sides — Rage's bonus and Rage's resistance — subscribes to each fold separately; the dealt fold carries nothing a target answers. |
| A spell whose area outlasts the cast — Fog Cloud's cloud | `encounter` owns the area and its membership | The cast reports it on `Output.OpenedAreas`, a concentration that ends reports its caster on `Output.ClosedAreas`, and the session applies both through encounter's own verbs. No condition records membership on a sheet, and nothing here selects an area by its spell. |
| Aiming at a creature the caster remembers | `encounter.BelievedAim` answers; the stale-target policy is here | The believed point, its range on a clear line and whether the target moved off it are the encounter's answer. This package only decides what it means: refuse the cast, or attempt and miss. It decodes no testimony and measures nothing. |
| An effect that MOVES a creature | here as an [`ImposedMove`](./contest.go), and `encounter` walks it | Resolution DESCRIBES the move — a policy, the anchor it is measured from, a budget — and never which cells. The cells are read from the field under `encounter`'s own fold, so a push obeys the same refusals a chosen step does and there is no second author of passability (rpg-project#431 §2). A step that was not chosen names its cause in `MovementInput.ForcedBy`, which suppresses the opportunity attacks. |
| Something that must survive the call | `session` (and `encounter`'s record) | The bus dies with the call and this package opens no repository. What survives is what leaves in `Output`. |
| A new ambient fact a predicate needs | `installTruth` — as a design decision | One installer, on every path, inside no condition. A registry populated by the call sites that happen to need it is rpg-toolkit#1251, which fought a whole campaign at base AC and logged nothing. |

## Traps

- **A `gamectx` reader in a plain typed handler sees nothing.** Chain handlers
  are given the PUBLISHER's context, so they see the door's installs; a typed
  subscription closes over the context it was SUBSCRIBED with, which from where
  `installTruth` is called is nothing. It fails closed and logs nothing —
  rpg-toolkit#1251 said back to us. [`truth.go:51-59`](./truth.go).
- **A machine CAN reach the room at `Start`.** `installTruth(ctx, room, cast, enc)`
  runs at [`resolve.go:438`](./resolve.go), fourteen lines BEFORE
  `start(ctx, in.Machine, cast)` at [`resolve.go:452`](./resolve.go), so
  `gamectx.Room` is installed for the whole of pure preflight. "Resolution
  cannot see the map" is false and should not be repeated. The reason not to
  enumerate from it is the undeclared universe, not the absence of one.
- **A step returned as a pointer compiles.** `isStep()` has a value receiver, so
  `*Done` and `*Gather` satisfy `Step` and are refused at RUNTIME, not by the
  compiler. The vocabulary is the value forms.
- **A nil `Input.Cost` is a free action, not a missing one.** A profile that
  forgot to compile its price is indistinguishable here from a monster's innate
  cast. If the price matters, it is the caller who must not lose it.
- **`resolution.ErrBadAction` has no arm in `session`'s `translateResolution`**
  ([`../session/attack.go:572`](../session/attack.go)). `cast.go` names it by
  hand for the construction error only; an `ErrBadAction` raised DURING a run —
  `strike.go:196`, `contest.go:366/422/444` — falls through the default arm and
  reaches the host unchanged. It is also absent from `resolutionSentinels`, so
  nothing catches it.
- **A condition that rolls in its own handler is the OLD way.** It puts a rules
  decision in a subscription order and hides the roll from the record. Several
  survive, and several reach for a process-global roller when theirs is nil —
  `../features/deflect_missiles.go:186`, `../conditions/sneak_attack.go:230`.
  Bring them to a status's `AskSave` or `AskRoll` when you touch them; do not
  copy them.
- **Don't cite ADR-0007 for sealed enumerations.** Its actual subject is generic
  restoration triggers, and the link in [`doc.go`](./doc.go) points at a file
  that does not exist. Check an ADR's title before repeating a citation.
