# session — the host seam: the one interface a game server implements, holding no rules

> Contract, charter and guarantees: [`doc.go`](./doc.go). **This file is not a summary of that one.**
> It answers a different question: I am building something — does it belong here, and what may I ask?

Three seams sit beside each other. [`encounter`](../encounter/doc.go) is the
composition — the world. [`resolution`](../resolution/doc.go) is the only place a
bus exists. This is the table. Read [`../CLAUDE.md`](../CLAUDE.md) for how the
three are cast, and [ADR-0034](../../../docs/adr/0034-where-encounter-logic-lives.md)
for why the split exists at all.

## What this package owns

**The verb surface.** The exported `Manager` methods are load, act, save,
return — no setup call, no teardown, no ordering for the caller to get
wrong. They include `Move`, `Attack`, `Cast`, `Activate`, `DeathSave`, `EndTurn`, `React`,
`Loot`, `Hold`, `Trade`, `Interact`, `Speak`, `OpenDoor`, `CloseDoor`, `Unlock`, `Join`,
`Exit`, `End`, `Launch`, `Rest`, `Equip`, `Unequip`, `PlaceNPC`, `Dissolve`, `Unpack`, `SetSneaking`,
`LevelUp`, and the reads `Afford`, `Roster`, `Atlas`, `AtlasOf`, `Status`,
`View`, `Story`, `Where`, `Turn`, `Doors`, `NextLevel`. A verb is a file; the
file is the unit of ownership.

**Character verbs take a character, and the seat decides the rest.**
`Equip`, `Unequip` ([`equip.go`](./equip.go)) and `LevelUp`
([`level_up.go`](./level_up.go)) take a character id and no session. The
character's SEAT ([`seats.go`](./seats.go), a host repository keyed by
character, R4) says which run holds it: unseated, the verb is a plain sheet
verb under the character's own guard; seated, it acts inside that run under
the session's guard (an equip in a fight is a turn action priced at
resolution's door). `NextLevel` is a read and takes no guard. Launch and Join
write a seat; Exit, End and the commit that closes a run clear it.

**A seat naming a run that is over still holds the character.** A run that
closes on its own (party defeated, a reached-position ending) clears its seats
in the commit that closes it, but a run a host simply abandons — never Ended,
its members never Exited — keeps every party member seated in it: their
equips go to a run nobody plays, and Launch and Join elsewhere refuse them
with `ErrSeatedElsewhere`. **The host must call `End`** (or `Exit` per member)
for every run it stops playing. There is deliberately no verb that clears a
seat on its own: a seat changes only with the run that holds it.

**Every character record goes through the verb's one sheet store**
([`store.go`](./store.go)). Nothing else calls `GetCharacter` or
`SaveCharacter` — `TestOnlyTheStoreCallsTheCharacterRepository` holds it — so
an absent sheet is one answer (`ErrNoCharacter`) and every save lands on the
verb's report.

**The four repositories and the capabilities beside them.**
[`repositories.go`](./repositories.go) declares `SessionRepository`,
`EncounterRepository`, `CharacterRepository`, and [`seats.go`](./seats.go)
`SeatRepository` — key-value, get-by-id and put-by-id
only (S12), trading in data and never in domain objects (S3). They point OUTWARD:
this package calls, the host implements. [`session.go`](./session.go) adds the
four supplied capabilities the host wires once — `Events`, `Dice`,
`PresentationIDs`, and a turn driver — and refuses to construct without any of
them (S8, `NewManager`). The last of those is a PAIR, and exactly one of the
two is set: `TurnDriver` for a stateless driver that serves every session, or
`TurnDrivers` for a host-owned source asked once per verb for the session that
verb is about (rpg-toolkit#1734). Production wires `session.Driver()` — the
creature's own authored table, rolled through this session's dice
(rpg-project#465) — which holds nothing between turns and so belongs in the
first. `TurnDrivers` remains for a host with a stateful driver of its own.

**Current reads can load without story entries.** `NewManager` discovers
`CurrentEncounterReader` on the encounter repository. Forward it through
wrappers or `Where`, `View`, `Turn`, `Afford` and `Tables` use the full load.
Current data is read-only; it cannot
stand in for a save, a resident copy, or a story read.

**The save can be fenced** ([`checkpoint.go`](./checkpoint.go)). An encounter
repository that also implements `FencedEncounterRepository` is found by type
assertion, never a Config field: a write verb loads the store's checkpoint
version with the world, and saves everything it wrote under the session's
guard (the world, the session record, seats, sheets) in one transaction that
lands only if that version still holds. Under the fence a sheet or seat write
is held in the Manager's pending overlay, read back by the same verb, and
dropped when the guard is released. The fenced read's version is also what
a resident copy is checked against (below). A stale save writes nothing and delivers
nothing (`ErrStaleCheckpoint`). The record's `NextSeq` is not the fence: a
beatless verb does not advance it. A plain repository keeps today's writes.

**The record can be appended** ([`checkpoint.go`](./checkpoint.go),
rpg-project#897 leg c). A fenced repository that also implements
`AppendingEncounterRepository` (type assertion again) is handed each save
split: the REST (the world with its story log reduced to the head, NextSeq
and LastID) plus the segment of record entries the store does not hold yet,
`Since` the first seq it lacks, and a retention `Floor`. The session keeps
that baseline beside the checkpoint version (`checkpointFence.recordNext`):
from the loaded log on a fenced read, 1 at Launch (the whole record), and
advanced only after a save lands. It is not the act's `baseline`, which stays
fixed for the verb. Reads stay whole: the host joins rest and segments with
`record.JoinData` in `GetFencedEncounter` and `GetEncounter`. A fenced host
without it still gets the whole world through `SaveFenced`, and nothing is
added to `SaveFencedInput`, so a host cannot half-adopt it and drop the record.

**The rest can be stored as pieces** ([`checkpoint.go`](./checkpoint.go),
rpg-project#897 leg b). An appending repository that also implements
`PiecesEncounterRepository` (type assertion again) is handed the rest split by
`encounter.SplitPieces` into rpg-project#770's shapes: the head (every save),
the roster one piece per member, knowledge one piece per observer, and the
journal. Each piece carries a mark, a digest of its bytes; only the pieces
whose mark moved are sent, removals are named, and `Data` is nil. The session
holds the marks beside the record baseline (`checkpointFence.marks`): the
fenced read's `Marks`, nil at Launch (every piece), replaced by the save's
new marks only after it lands. Reads stay whole: the host joins its pieces
with `encounter.JoinPieces` and then its segments. A host without it falls
back to `SaveAppended`, then `SaveFenced`, then the plain writes, unchanged.

**The encounter can stay resident** ([`residency.go`](./residency.go),
rpg-project#879 S6). A fenced repository that also implements
`CheckpointVersionReader` (type assertion again) lets a write verb's encounter
stay in memory after its final save, as a cache of the store keyed by the
checkpoint version that save left. The next write verb on the session reads
the store's version (one GET); on a match it rebinds the kept copy to its own
capabilities (`encounter.Encounter.Rebind`) and runs on it with the fence's
version, record baseline and marks the copy carries, skipping the fenced read
and the load; on a miss it drops the copy and loads. The copy is taken out of
`Config.Residency` when a verb opens (nil is `NewResidency`, in process,
bounded by count and estimated bytes) and kept again only by the guard's
release, and only when the verb's final commit staged it after its save
landed and its batches went out: a stale save, a refused verb, a commit
error, a canceled context, a continuation that failed after a pace commit, a
panic in a host collaborator and a closed run keep nothing, by structure.
Reads do not use the copy. A host without the reader loads every verb.
`Config.ResidencyObserver` (optional) is told each fenced write verb's `Hit`,
or its `Miss` and the gate it failed (`MissNoCopy`, `MissVersionMoved`,
`MissReaderError`, `MissRebindRefused`), for a host's hit-rate log.

**The site is shared by hash** ([`sites.go`](./sites.go), rpg-project#879 S5).
A stored world names its compiled site by `SiteHash` and never carries the
field. `Config.Sites` resolves it on every load (nil is
`encounter.DefaultSites`, the in-process default), Launch included, and rides
on every resolution input. An encounter repository that also implements
`SiteRepository` (found by type assertion, like the fence) stores the site
piece by hash: Launch puts it before the checkpoint that names it, and a cold
process whose provider misses reads it back and compiles it once. A hash
neither holds fails the verb closed with `ErrUnknownSite`. The site tier is
shared across games and read-only; the locker guards the instance tier only.

**The one driver is RECOGNISED, not wrapped** ([`driver.go`](./driver.go)).
Every other driver crosses the boundary by projection — the composition's
`MonsterView` flattens onto this package's twin on the way in, its `TurnIntent`
projects back on the way out. The table driver cannot: the twin carries no
table, no temperament and no deeds, and a pick's arithmetic has nowhere to ride
back on. So `Manager.resolveTurnDriver` builds `encounter.TableDriver` around
this session's dice instead, and `session.Driver()` is a marker that refuses if
anything ever drives it through the twin. If you are adding a driver, you are
adding a HOST's driver and it goes through the seam like every other.

**The compiled declaration and its selector.** [`afford.go`](./afford.go) prices
the turn; [`offers.go`](./offers.go), [`casts.go`](./casts.go) and
[`activations.go`](./activations.go) compile the rows;
[`declaration_id.go`](./declaration_id.go) mints the opaque selector each
mutating verb demands back. See [ADR-0042](../../../docs/adr/0042-afford-answers-in-declarations-not-currencies.md).

**Status rows ride the declaration (rpg-project#520, session-plan P5).** A
compiled Attack, and a compiled Cast that makes a spell attack, carries
`Declaration.StatusRows` (`StatusPreviewRow`: id, holder, ref, title, detail,
state, does, to, participation, why, and where it came from), the actor's own
statuses' answers with no target chosen. Each `TargetCandidate.StatusRows`
carries only the actor's rows that read differently against that target, under
the same id. `TargetCandidate.HeldStatusRows` are the answers of the statuses
the actor SAW that target hold, and `TargetCandidate.OthersStatusRows` those of
the statuses the actor saw anyone else hold that hear the target attacked (a
protector's), each naming its holder; a target whose holdings the actor has not
sighted carries none. [`effects.go`](./effects.go) attaches them in `Afford`
alone, after `compileOffersFor` — no execution caller computes a row, so a row
can never refuse, alter or select a command, and it is not selector material.
The rows are `resolution.InformAttack`'s answers over the actor's own
`ObservedContext`, loaded sheet and the session's game (the rulebook's statuses
and the world's list); this package projects them and decides nothing. Off
turn, while frozen, on the world clock and on blockers there are no rows.

**An out-of-reach Attack candidate names its approach (rpg-project#872 D4).**
`TargetCandidate.Approach` is the cell the attacker's own walk this turn ends
on within the weapon's reach and in sight of that candidate, set only when it
is out of reach and such a walk exists. [`reach.go`](./reach.go)'s
`approachCandidates` asks `encounter.Approaches` once per compiled Attack, after
the candidate universe is final; this seam supplies only the budget (the
readied sheet's movement left on the active member's turn, none on the world
clock) and decides nothing about where the walk ends. It is not selector
material.

**What a member holds rides sightings (R16, R19).** The equipment seam also
answers the composition's `HeldStatuses` capability
([`conditions_seen.go`](./conditions_seen.go)), so each sighting snapshots the
statuses the sighted member holds, each by its ref, its link and what it was
given with. At `commit`, a member this verb TOUCHED — a character whose sheet
it saved, a monster whose sheet it replaced with different statuses, both
carried on the `writeScope` — is re-looked (`encounter.Recheck`) when some
current sighting describes it differently from its sheet, so a held row never
outlives its status. It is an event, not a standing diff: a member no verb
touched is never compared.

**The executors.** A declared action becomes a resolution machine here and
nowhere else: `resolution.NewActivation` in [`activate.go`](./activate.go),
the cast machine in [`cast.go`](./cast.go), the swing in
[`attack.go`](./attack.go), the walk in [`move.go`](./move.go), the save in
[`death_save.go`](./death_save.go). Each one hands `resolution.Resolve` a world
view and hands the output to the one landing ([`land.go`](./land.go)), which
adopts the world back, saves dirty sheets, records (ONE `RecordTrain` call per
landing, so who is standing is asked once, after the last beat the landing
told), lands the areas the
interaction closed and opened through encounter's own verbs (`landAreas`),
poses the windows the output leaves, runs the verb's continuation, then
commits — so the story tells the cause before the membership change, and a
pause is posed only after everything that settled before it was told.

**An NPC's turn is owned by its sheet: its swing, its Disengage and its run
are paid at the door, and the sheet says what is left (rpg-project#1131,
2026-11-26 and 2026-11-27, rpg-project#1209).** `strikerSeam.Strike` hands the
door the price `monster.CostOfAction` reads for the listed action (its own
stated cost, else one action), `strikerSeam.Disengage` hands it
`monster.CostOfDisengage` (a bonus action with Nimble Escape), and
`strikerSeam.Dash` ([`dash.go`](./dash.go)) hands it `monster.CostOfDash` (one
action); the door charges the monster's own stored economy, and the sheet gives
the turn back at its own turn start, so no `Turn` rides on any cost. The
encounter keeps no count of its own: `sheetSeam.readFacts` fills
`SheetFacts.Turn` from the stored sheet (`ActionsLeft`, `BonusActionsLeft`),
and the encounter asks for a swing, a Disengage or a run only when those say
the sheet can pay. A player's `Turn` stays nil: its turn is paid through its
own verbs. The feet of a run stay the encounter's (it adds the run's speed to
the movement left and tells the run in its walk's steps); `Dash` records
nothing. A monster that cannot pay at the door is a malfunction, returned as an
ordinary error (it aborts the verb, tells nothing, saves nothing). The
session's own `TurnBudget` twin ([`turndriver.go`](./turndriver.go)) still
mirrors the view and is a later step.

**A creature uses what its stat block lets it (rpg-project#1131, 2026-11-28,
rpg-project#1240; rpg-toolkit ADR-0051).** `sheetSeam.readFacts` fills
`SheetFacts.Abilities` from `monster.AbilitiesOf` of the stored sheet (word,
name, whether it can be asked right now: the sheet can pay and nothing it holds
refuses it, so a creature already raging is not asked to rage); a character
states none. When a table row
says `activate`, the encounter asks `strikerSeam.Activate`
([`activate_npc.go`](./activate_npc.go)), written the way `Dash` is: one
`Resolve` of `resolution.NewAction` over the rules' own description on the live
encounter, the monster's sheet paying its slot and its use at the door, and,
unlike `Dash`, a landing with a `Record` that tells the story a player's
activation tells (`activated`, then one `activation-result` per effect), because
the composition cannot know what an ability did. A host driver of this module's
own (`turndriver.go`) has no intent to activate with. `CheckContent` also judges
every `activate` word of every table row, a group's rows included
(`Activations`, no `Path`: a compiled row no longer knows its line); a word the
rules do not know is refused, a real ability its creature lacks is not, and a
launch refuses the first as `ErrUnknownContent`.

**A creature acts on its own hit points (rpg-project#1131, 2026-11-28,
rpg-project#1246).** `sheetSeam.readFacts` also fills `SheetFacts.HitPoints` and
`MaxHitPoints` from a monster's stored sheet, beside `Turn` and for its reason:
the verb's facts memo forgets a monster the moment its sheet is written, so a
creature hurt or healed in the same verb is read at its new hit points. A
character states none (the encounter never drives a player's turn from a table).
The module adds no rule and no check: the encounter's `hit_points: { at_most: N }`
condition compares the two numbers, N a percent of the maximum. The session's
`MonsterView` twin omits both fields, for `Table`'s reason.

**The lookups.** Ten capabilities the composition cannot implement for itself,
each proved at compile time by a `var _` line: `standingSeam`
([`standing.go`](./standing.go):46), `checkSeam` and `witnessSeam`
([`conceal.go`](./conceal.go):98, :343), `strikerSeam`
([`striker.go`](./striker.go):38), `moverSeam` ([`mover.go`](./mover.go):35),
`announcerSeam` ([`announcer.go`](./announcer.go):31), `turnDriverSeam`
([`turndriver.go`](./turndriver.go):505), `initiativeSeam`
([`initiative.go`](./initiative.go)), `sheetSeam` ([`sheets.go`](./sheets.go),
answering both `Sheets` and `Sight` ([`sight.go`](./sight.go)) from the sheets
the verb holds),
and `reactionAttacks` ([`mover.go`](./mover.go):297, the one `resolution`
capability).

**The projection and the persistence shape.** [`convert.go`](./convert.go) and
[`types.go`](./types.go) turn inner shapes into ours; [`stream.go`](./stream.go)
numbers each member's delivered stream densely so a beat sent to somebody else
leaves no observable hole; [`data.go`](./data.go) is what the host stores.

## What it must never learn

Each of these is a *test you can run by reading* — and three of them are also
tests you can run.

**No bus.** A fold needs a bus; every route to one begins with importing
`rpg-toolkit/events`. Nothing here imports it, production or test, and
`TestNoBusLivesInThisModule` ([`no_bus_lives_here_test.go`](./no_bus_lives_here_test.go):66)
matches by import path so an alias cannot walk one in. [ADR-0038](../../../docs/adr/0038-resolution-owns-the-bus.md)
is why: resolution owns the bus, rules packages trade in values.

**No check.** No DC, no saving throw, no damage fact.
`TestSessionConstructsNoCheck` ([`no_check_lives_here_test.go`](./no_check_lives_here_test.go):85)
pins the three packages that would have to be named for the concentration rule
to leak up here.

**No inner type on the exported surface.** S2, enforced by
`TestNoInnerTypeCrossesTheBoundary` ([`boundary_test.go`](./boundary_test.go):217)
against an allow-list split into persistence shapes and contract types.

**No hit-point threshold.** `loadActorSheet` calls `combat.IsDown`;
[`standing.go`](./standing.go) finds records and
[`participation.go`](./participation.go) maps typed provider answers. Neither
computes a threshold, and `LifeState`/`DeathSaveProgress` are projections of
facts, not arithmetic.

**No decision about when a fight begins.** This is the canonical example,
because this package used to hold it and gave it away. A walk read each step's
perception delta and a first sighting stopped the walk. That is a rule, and a
wrong one twice over — sight is not the only way a fight starts, and a walker is
not the only one who can see. The composition owns it now (rpg-toolkit#964).
`doc.go` tells the story; the point for you is the shape of the mistake: it did
not look like a rule, it looked like the walk noticing something.

**The honest exception, so you can weigh it rather than discover it.** Two
range constants do live here: `helpReachFeet = 5`
([`activations.go`](./activations.go):269) and `inspirationReachFeet = 60`
([`inspiration.go`](./inspiration.go):29). Each is documented as a ruling with
its RAW divergence named.

**Do not read them as precedent** (rpg-toolkit#1630):

- `helpReachFeet` and `inspirationReachFeet` are **content facts with nowhere to
  live.** An attack declares `AttackDelivery.ReachFeet` and a cast declares
  `CastProfile.RangeFeet` ([`../combat/actions/cast.go`](../combat/actions/cast.go):66);
  an activation has no such field. These two numbers are here because the data
  model has a hole exactly where they belong, not because this package decided to
  hold game numbers. When an activation can declare its range, they leave.
- A default for an absent fact is not one of them either. Sight's stated default
  lives on the sheet that states none (`combat.DefaultSightFeet`, answered by
  the race table and the stat block through `combat.SightHolder`), and a member
  the verb holds no sheet for is refused rather than defaulted
  (rpg-project#538, R12).

So a third constant arriving is the charter slipping, and the right response is
to ask whether it is a content fact with nowhere to live rather than to weigh it
against these.

## Questions it answers, questions it asks

Direction matters more than the noun, and here it is settled by `go.mod`.

- [`encounter/go.mod`](../encounter/go.mod) names **neither** the rulebook root
  nor `resolution`. It cannot know what a sheet is. Law C1.
- [`resolution/go.mod`](../resolution/go.mod) names the rulebook root and
  `encounter`.
- [`go.mod`](./go.mod) names **all three**.

That asymmetry is the structural reason this section exists. A fact the
composition needs about a sheet has exactly one place it can come from, and this
is it. So the composition takes a **capability** — member IDs in, member IDs out
— and this package implements it. `doc.go`'s "one question this package answers
for the world" argues that case for `Participation` (rpg-toolkit#1079); it is worth
reading before you add the eleventh capability, because it is the template.

**WHAT THIS PACKAGE CONTRIBUTES IS THE LOOKUP, NOT THE RULE.**

The test is mechanical: **if your new code here contains a threshold or a die,
you have put a rule in the seam.** `standingSeam` finds records and hands them
to `resolution.Participation`. `checkSeam` stages a stored record and hands it to
`resolution.MakeCheck`, which loads the character with its statuses, picks the
approach and rolls on its own lawful bus. `initiativeSeam` hands the host's
entropy to the rulebook's `initiative.RollOne`, one member at a time in sorted order. In every case: records in, answers out.

What it ASKS for, and never computes:

| Question | Who answers |
|---|---|
| Where is anything, who sees whom, what does the map look like | `encounter` ([ADR-0047](../../../docs/adr/0047-encounter-owns-location-knowledge.md)) |
| Does this land, for how much, what status does it leave | `resolution` |
| Is this member down / dead / dying | the rulebook (`combat.IsDown`, `combat.ParticipationFor`) |
| What does this action cost, what does this spell do | content, as data ([ADR-0045](../../../docs/adr/0045-actions-are-data.md)) |
| Where are the bytes | the host, through the repositories |

## Whose question is it?

**Ask this before asking where the code could go.** It is the test the rest of
this file assumes you have already applied, and the one that is easy to skip,
because the answer to *"where could this live?"* is so often *"here, easily."*

| The question | Owner |
|---|---|
| **Where is anything** — who stands where, who can see what, what shape the floor has, who is inside a shape | [`encounter`](../encounter) |
| **What happens when things interact** — does it land, for how much, what does it leave behind, what does a fact mean | [`resolution`](../resolution) |
| **What was asked for, what is loaded, what is saved** — the host's verbs, the repositories, the integrity of what enters and leaves | **`session`** (this module) |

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

This is the seam where the mistake above is easiest to make, and the reason is
structural: **`go.mod` lets this module import all three.** It can reach the
roster, the rulebook and the machines, so almost any question *can* be answered
here. That reach exists so this package can **carry** answers between layers,
never so it can produce them.

Things that look like somebody else's and are yours: **what enters and leaves.**
Which sheets are loaded, which world view is handed over, what is written back,
what the host is told. Integrity at the boundary is the whole product.

Things that look like yours and are not: **anything with a shape or a rule in
it.** If you are about to compute a distance, compare against a threshold, or
decide what a fact implies, stop — ask the owner and inject the answer. The
existing lookups are the model, and they are lookups precisely because they find
records and hand them on: `standingSeam` finds sheets, `resolution.Participation`
decides what being down means.

## Predicates and producers

A **pointed question** — "is `to` within `rangeFeet` of `from`", "is this sheet
down", "what does the host's repository hold for this ID" — is cheap and safe.
It takes its subject as an argument and returns a verdict. `inRange`
([`reach.go`](./reach.go):29) is the shape.

A question that **produces a set** is a different animal. "Who does this action
hit" has an answer that silently depends on what happened to be loaded, unless
the universe it ranges over is *declared*. Two compilations of the same offer
against two different loads give two different answers, both look correct, and
neither names the difference.

**Every collection-returning API here names the universe it ranges over.** That
is an observation about the surface as it stands rather than a gate on the next
one. It is worth keeping because of how it fails when it is missing — invisibly.
A producer with an unstated universe returns a plausible list, and whatever it
left out looks exactly like something that was never there.

The existing producers already obey it, which is why it is writable as a rule
rather than a wish. `buildTargetPreflight` ([`offers.go`](./offers.go):701) takes
`enc`, `positions`, `holdings`, `member`, `maxRangeFeet` — the universe is its
parameter list, not something it fetches. `casts.go` then narrows that universe
in the open: live sightings except the caster, within `RangeFeet`, world NPCs
excluded (`excludeWorldNPCs`), then `filterAttackTargets`. Four named steps, each
one visible at the call site.

For a verb, **the loading IS the declaration**, and it must be visible in the
verb's own input/output types rather than buried in a helper. `Atlas` takes a
`Member` and answers what that member knows; `AtlasOf` takes a `World` and
answers whole, because an author is asking. `Doors` answers from `DoorsFor`
exclusively — the unscoped read is the host's internal whole truth and does not
cross this seam for a member-shaped question. `View` takes a `Member`. `Story`
takes a `Member` and a `FromSeq` in that member's own dense numbering. If your
new collection cannot name its universe in its `Input` type, the API is wrong
before the implementation is.

## Where does this go?

| You are building | Owner | Why |
|---|---|---|
| A new host verb | **here** | Verbs are this package's whole product; add a file, load-act-save-return |
| A new rule the verb needs | **`resolution`** | It is the only place a bus exists and a machine never sees one |
| Geometry, placement, perception, an ending | **`encounter`** | The composition is the world; the verb reports what it says happened |
| A new action or cast kind | **content + `resolution`** | Actions are data (ADR-0045); the profile IS the executor selector |
| The offer row for that kind | **here** | Compilation, selector and refusal vocabulary are the seam's |
| A fact the composition needs but cannot compute | **here, as a capability** | Only this module imports the rulebook root; supply the lookup, never the rule |
| A new persistence shape | **here**, in `data.go` | S3/S13: one repository per data type, hydration inside the laws |
| Something the host wants to display | **here**, in `types.go` | S2 forbids the inner type; project it, and put nothing in the projection the composition did not say |
| A number about the game | **the rulebook** | See the honest exception above. If it is an action's own reach it belongs in `combat/actions` beside `ReachFeet`/`RangeFeet` (rpg-toolkit#1630); if it is a fallback for a fact content did not state, it is a fail-closed question, not a range |

## Traps

**There are two down-gates, with different sources.** On the turn clock every
verb uses `actor.downed` from one strictly-single `loadActorSheet` read
(`attack.go`:268, `cast.go`:223, `activate.go`:191, `move.go`:219). Only the
*world* clock reaches `refuseIfDown` ([`standing.go`](./standing.go)), which
goes through the participation assessment's `Down` instead (`move.go`:247,
`attack.go`:254). They agree today. They are not the same code path, and a
change to one is not a change to the other.

**`TargetNone` is four rulebook values wearing one seam name.** For a cast it is
keyed off `combatActions.CastTargetSelf` ([`casts.go`](./casts.go):179); for an
ability `targetKindOfAbility` ([`activations.go`](./activations.go):251)
collapses Self, None, Position and Area into it. That is deliberate — a client is
being told "do not prompt" — but the day a cast is centred on the caster and
sprays everyone else, the same value would have to mean both "lands on you" and
"lands on everyone but you". The fix at that point is a new `TargetKind`, not a
new reading of this one.

**An unrecognised ability ref gets Help's five feet, silently.**
`allyCandidatesFor` ([`inspiration.go`](./inspiration.go):41) switches on the ref
and falls back to `helpCandidates`. The comment argues it (the narrowest rule is
the safest default) and it is the one place in this package where an unknown kind
does not fail loudly. A new ally-targeted ability that forgets its `case` is
offered adjacent allies and no error.

**A new verb string cannot mint a selector, and that is where the enum is
sealed.** `validateDeclarationVerbSlot`
([`declaration_id.go`](./declaration_id.go):196) rejects any verb or slot outside
the closed list, and `selectorVariant` refuses cross-verb material rather than
dropping it. But `verbRank` ([`offers.go`](./offers.go):909) has a silent
`default: return 7`. The selector check is what actually catches you; the sort
will not.

**Initiative is the sheet's own answer.** `RollInitiative`
([`initiative.go`](./initiative.go)) adds each member's modifier, which is the
total its sheet answers to `Initiative()` (rpg-project#990): every initiative
effect it has, by rule (Dexterity, from the rulebook's rules library) and held
(a status's bonus). This package names no source and sums nothing itself. Ties
are still broken by ID, not by Dexterity, for reproducibility (C8). A sheet with
no ability scores adds nothing for Dexterity: a missing score is not a 0.

**`../CLAUDE.md` says `initiative/` is dead. It is not.**
[`initiative.go`](./initiative.go):14 imports it, and is its only non-test
importer in the repository.

**`View` and `Story` return bare slices.** Every other verb returns a
`*XOutput`. Adding a field to those two is a breaking change; adding one to the
others is not.
