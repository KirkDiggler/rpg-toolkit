# encounter

The D&D 5e **composition**: the module that turns the `play/*` leaves into a
world you can actually play in.

If you are here to write **monster behavior**, skip to
[Writing a decider](#writing-a-decider). That is the seam, and it is the whole
job.

## What it is

An encounter is a composition with an outcome — Setup → play → Outcome. It is
the **courier** between `play/clock`, `mind/perception`, `play/record` and
`tools/spatial`: it hands one perception pass the presences and the geometry,
lets deciders act on their own holdings, appends the story to record, and pumps
the clock.

It is also the first layer allowed to have an opinion about D&D. Rules and
trigger detection belong here. The leaves beneath it hold no rules, and the
session seam above it holds no rules either.

## What it is not

- **Not a leaf.** It composes published modules and exposes one aggregate
  persistence pair at the host seam. It is allowed dependencies the `play/*`
  modules are not.
- **Not the old `encounter` module.** The top-level `encounter/` package is the
  previous generation — `NPCAct`, `Monster.TakeTurn`, `ModeFreeRoam` /
  `ModeTurnBased`, a wired `CombatResolver`. This one is what new work builds
  on. They do not share a world model, and there is deliberately no adapter
  between them.
- **Not a room chain.** Since rpg-project#256 a dungeon is authored as
  REGIONS — named sets of absolute `[col,row]` cells. There are no rooms,
  origins or connections; `dungeonspec` version 2 is the file format, and
  `docs/adr/0044-regions-replace-rooms.md` is the decision.
- **Not a bag of crossings.** Since rpg-project#360 a WALL IS A LINE: two
  picked positions — a hex side midpoint or a centre — and the crossings it
  blocks, the cells it passes through and how much room it leaves in them are
  all derived. The pair form (`edges`) is deleted, not deprecated. The
  geometry that derives it lives in `dungeonspec/geometry.go` and nowhere
  else; this module is handed the answers and never embeds a hex.
- **Not the host's interface.** That is `rulebooks/dnd5e/session`.

## Why it exists

Because the interesting problems in live play are *compositions* of small
guarantees, and those guarantees are much easier to keep honest when each one
lives alone. Intel cannot lie to you about whether it is lying. A clock cannot
accidentally contain a rule. A ledger cannot peek at the payload it is holding.
Somebody still has to put them together — that is this module, and keeping the
assembly in one place is what lets the pieces stay small.

## Arming a creature in a site

Write `weapons:`, `addWeapons:` or `removeWeapons:` on a stat block under
`templates` or on a `room.room.monsterBindings` entry. Use full refs such as
`dnd5e:weapons:spear`, not short ids or action refs. In a legacy `place:`
entry for a monster, use `weapons:` only.

The compiler checks the ref format and carries each list in authored order,
including duplicates. The session starts with the base stat block's weapons,
then applies the template's replacement, additions and removals, followed
by the binding's replacement, additions and removals. `weapons:` is the
replacement list. Weapon order determines which reachable weapon is preferred;
these fields do not say what a body gives up when looted.

## Naming tools and placed items in a site

`dungeonspec` accepts a full toolkit ref or a plain custom item id. On a lock,
write `tool: dnd5e:tools:thieves-tools`; on a placed prop, write
`item: dnd5e:weapons:longsword`. Placed items can also use the `armor`, `tools`,
and `equipment` types, for example `{ item: dnd5e:equipment:arrows-20, count: 2 }`.
A site item such as `masterwork-picks` goes under `customItems` and keeps its
plain id in either field; a ref is not a valid custom item key.

The host provides `ToolNames` and `ItemNames` by full ref. The compiler
checks the ref type and uses the table to check membership; read-back uses the
same key for the display name. Without `ToolNames`, a well-formed tool ref
still compiles. Without `ItemNames`, a placed item must be custom.
`CheckApproach.Tool` and `ItemGrant.ID` carry the authored identifier unchanged.
A host can use `ItemGrant.Ref()` to distinguish a rulebook item from a custom
one without looking inside the grant's authored block.

## What a viewer sees of a placed item

`Encounter.AtlasFor` shows fixed placements as layout. Holdable things and
placements bound with `item:` are instead read through `Encounter.PropSightings`:
current while seen, remembered at their last seen placement otherwise. A
placed item reports `Lootable: true` and `Holdable: false`. The flag says Loot
can be tried, not that it will succeed, and discloses no item ref, name, or count.
Fixed placements report both flags false; holdable placements are not lootable.

After a loot, a viewer who sees the former placement empty gets an
`ObservedEmpty` sighting. A viewer away from it keeps the remembered shape
until they see the space empty. `Encounter.Atlas` is the truth read: it lists
an item as lootable while it stands and omits it once taken.

## Looking before looting

`Encounter.LootPreview` answers only for the requesting looter. A downed body
shows the grants a player would take with no `Leave`, sorted by item id, and
its held props with their labels in held order. A creature looter sees no
body equipment. A placed item shows its single grant. Grants are deep copies;
held props move whole when looted and are not part of `LootInput.Leave`.
These results are covered by `TestBodyListsGrantsInIDOrderAndHeldPropsWithWords`
and `TestPreviewAgreesWithWhatLootTakesAndWhatLeaveKeeps`.

The preview uses Loot's validation, including the indistinguishable refusal
for an unseen, hidden, reserved or nonexistent placed target. Unlike taking,
looking is allowed off turn. The preview writes no beat, record or fact,
refreshes no sight, moves nothing and spends no time. It neither lists intel
nor teaches what intel reveals. `TestPreviewDoesNotWriteOrSpend` and
`TestPreviewNeitherListsIntelNorTeachesItsSecret` cover those boundaries.

## Naming a status in a site

A site names a status by its id and writes none of its words: a status's
words live once, in the world's list ([rules](../status/README.md)). A site
names one where it gives it (`apply_status: { status: <id>, to }`, a thing's
`give: { status: <id> }`, a written game's `give`), where a place holds it (an
area's `holds`), or where it reads it (`status: <id>` in a `when`,
`status:<id>` in a guard, a step `on: status_given:<id>`). A root `statuses:`
is refused by name.

A relocating status sets its holder down at the place its giving names: a
line's or a state's `apply_status` writes `place: <region>`, a region of the
site, which the compiler checks. It rides onto the grant as its `with`,
`{place: <region>}` ([`StatusGrant.With`](status_grant.go)), unread. Whether a
status needs a place is the status's words: a giving of a relocating status
with no place is refused by the host's check and by the rules.
[`dungeonspec`](dungeonspec/statuses.go) names each status the site uses with
its paths (`Compiled.Statuses`); the host checks each against the world's
list before the site is launched.

## Keeping a status's world-time counts

The host arms a status's timer with `ArmStatusLapse`. An application and a
count together name the timer; an empty `Count` is the giving's own timer and
is omitted from the run data. Arming replaces just that count. Clearing the
application takes every count off; leaving the run takes off every timer of
the departing member.

`ScaleStatusLapse` multiplies the rounds left by `Times/Over`, rounds down,
and advances no clock. It reports whether the timer existed and how many
rounds remain. If none remain, the encounter deletes it before announcing a
`StatusLapsed` boundary with the count and the host's optional cause. A timer
that reaches its due round normally announces the count with no cause. The
host owns what the names mean; the encounter does not interpret status rules.
As with other verbs, an Announcer error means the caller discards the
encounter unsaved.

## Telling a saving throw

`Encounter.TellSaved` records already-rolled saves outside a cast, such as a
save a status asked for. Each entry names the source and carries the same roll,
calculation, DC and verdict as a cast's `saved` beat. The saver is the actor, and
only the saver and members whose sight reaches them read the beat in `Story`.
The debug `ReadRecord` retains the beat with its explicit audience. Telling a
save does not roll, change the status or advance time.

## Reading keyed-unlock evidence

For an unrolled keyed `Unlock`, `ReadRecord` retains `unlock_observation`
entries for player seats in the opening sight pass, and separately in the
sight pass of the wake the unlock directly pays for. These are developer
Record entries, not authorized player data. `recipient` identifies whose
sight and held testimony the receipt represents; it does not assign a player
Story audience. Do not serve a raw Record, or follow the `source_seq`
reference to disclose the attributed action, to a player.

`opening` starts with the opening pass's sight and learning, before world
payment. `wake` starts with the paid wake's final pass within the same
command. If that refresh tells a seat about **this door** standing open for
the first time, its existing reveal look contributes another receipt in
that phase, after the reveal beat. Keep both cuts in Record sequence order:
the earlier receipt never includes the later, newly authorized knowledge.
No extra look runs; unrelated discoveries and reaction refreshes do not
inherit this provenance. A wake resumed by a later command does not carry it.

A direct keyed layout change also retains `unlock_replay_cut`, linking the
same recipient's complete permitted atlas to that exact floor or reveal
entry. This reuses the after-atlas that produced the delta; a skipped sweep
or unchanged floor writes no atlas. `unlock_replay_sight` records whether
the sweep ran and identifies the sight notification the target-door receipt
can cover. Other object/creature observation changes are marked unsupported,
not explained by the target door. `unlock_replay_end` names the exact
ordered private evidence entries the operation retained and refuses to
certify a paused operation as complete. A surviving closure does not make
missing or trimmed evidence replayable. All three rows are Record-only and
count against the ordinary entry-count retention window. Use
`ReadUnlockObservation`, `ReadUnlockReplayCut`, `ReadUnlockReplaySight`,
and `ReadUnlockReplayEnd` to decode them. The cut reader restores the
encounter orientation; the caller still verifies the original links and
Story audience. A layout receipt can link to `concealment_revealed`; that
does not certify that a consumer can replay the secret learned there.

`visible` is the axial seen-now set from that pass's sweep, including known
cells that return to view. An absent `visible` means the floor sweep skipped:
while folding the ordered receipts, keep the prior visible set, not an empty
view. Fixed layout still arrives through `cells_revealed` and concealment
reveals. An optional `door` gives only the target door's ID, held state,
current channels (empty for memory), and observation time, which can be zero.
An absent door means no permitted testimony at that cut; it does not prove
invisibility or preclude a later authorized observation. No key,
actor, or lock approaches ride these entries; the attributed action keeps
its existing audience.

The normal save and load preserve receipts within the Record window. These
entries consume Record sequence numbers and count toward finite retention;
the source sequence can itself age out. A live view never reconstructs an
expired receipt.

## Reading a standalone walk cut

A host can request `StepInput.RetainWalkCut` for a standalone voluntary
world-clock step (`EndWalk`, a player mover outside a bubble, and an
open `move:` act). An ineligible step returns the ordinary `StepOutput`
without a receipt. `ReadWalkReplayCut` decodes the private receipt.
`walk_replay_cut` binds the executed ends to the original
movement beat for the mover or a direct recipient with current testimony at
both ends. Its witness sight is the result of the existing sight pass; the
mover gets the actual swept visibility. Additional observed changes,
interruptions, door crossings, or a clock change do not get a cut. A
landing witness with no current origin does not authorize a Walk stretch.
If any observer transition produces another beat in the step refresh,
no seat receives a cut, including the mover.
The receipt is private Record input, not an additional player beat.

## Writing a creature's table

**A creature's whole policy is an authored table.** There is no behaviour code
to write: `on:` in the dungeon file, keyed by trigger, with a weighted list of
entries under each key. The engine rolls it.

```yaml
on:
  time:
    - { when: { attacked: { within: 3 } }, attack: attacker, weight: 3 }
    - { when: { enemy: reach },            attack: enemy }
    - { when: { enemy: seen },             toward: enemy }
    - { when: { enemy: remembered },       toward: enemy }
    - { when: { enemy: none },             toward: { at: [3, 4] } }
    - { when: { fled: { within: 3 } },     away: actor, weight: 5 }
    - { when: { fell: { who: king, within: 3, on: ally } }, away: enemy, weight: 3 }
    - { when: { heard: { kind: clang, within: 2 } }, toward: sound }
    - { when: { fact: alarm-raised },      toward: { at: [20, 12] } }
    - { when: { enemy: seen }, say: "To arms!", fact: alarm-raised }
    - { when: [{ fact: guards-turned }, { not: { enemy: seen } }], toward: { at: [20, 12] } }
    - { when: { enemy: none },             toward: { path: [[2, 3], [6, 3], [6, 8]] } }
    - { hold: {} }
```

One trigger: `time`, which fires when the creature has time — its turn in a
fight, or a round of the world.

**A run ends at the door** (rpg-project#716). An ending may wait for the
party to leave: `{ id: king-slain, when: { left: front-door }, if: { down: king },
outcome: success }`. It fires when the last standing player leaves by that
exit, a down member keeping nobody in; its `if` (a `down`, `fact` or `stance`,
read as truth at that moment) picks which of the endings at that door it is,
the first in the list whose `if` holds, and `outcome` says success or failure.

**A death is a deed its witnesses hold** (rpg-project#716). When a member goes
down, every member whose sight reaches it holds `fell`: its actor is who
dropped it, its target is who fell. `fell: { who: <placement> }` waits on one
member's fall, and the dialect seals `who` to a monster placed in the file. A
creature that did not see the fall holds nothing, so its row is not on its
table until somebody tells it.

**What a creature answers when spoken to lives on the line that was spoken**
(rpg-project#569). `options:` on a creature or a prop lists what a character
can SAY to it: an id, the line, the check it rolls, an optional `requires`
(`{ fact }` the speaker knows, or `{ holds }` a prop the speaker carries), and
the same weighted rows under `success` and `failure`. `Speak` rolls the rows of
the verdict the check landed; a beaten Intimidation check lands `intimidated`
on every witness and a beaten Persuasion check lands `persuaded`, whatever the
line said, and every other skill lands nothing. `Speak` refuses a line to a
creature before anything is written if the target is down or either member's
sheet says it cannot speak. `OptionsFor` asks no sheet: a down target offers no
lines, and the host explains any hold on speaking in its own offer.
A sheet that says a member cannot act instead stops that member at `Unlock`,
`Loot`, world `Interact`, and rolled lines or prop options, on either clock and
before any outcome lands. A lock's roll window checks the same hold when it
opens, continues, or is checked for liveness. Plain options and `Wait` do not
ask that fact, and the offers themselves are unchanged.

```yaml
options:
  - id: stand-aside
    say: "Stand aside or bleed."
    check: [{ ability: intimidation, dc: 14 }]
    success:
      - { weight: 3, say: "…go on, then.", fact: gate-cowed }
      - { weight: 1, say: "BOSS!", flee: {} }
    failure: [{ say: "You'll bleed first." }]
```

The four verb-keyed social keys (`intimidated`, `intimidate_failed`,
`persuaded`, `persuade_failed`) retired to options and are refused by name.

### Four things load the die

1. **The rulebook's default table for the monster's kind.** Content, shipped
   beside the stat block. This is why a placement with no `on:` still fights.
2. **The author's orders**, on a faction (inherited by every placement in it)
   or on the placement itself. For each key the NEAREST layer that names it
   wins WHOLESALE — no merging, so an author never has to reason about what was
   added to what, and overriding a key visibly costs the entries under it.
3. **Temperament.** `temper: coward` on a placement, or a mix on the faction
   (`temper: { coward: 1, soldier: 2, aggressive: 1 }`) dealt per member at
   spawn through the shared dice, with a beat so the streamer sees which goblin
   came out the coward. A temperament is a weight profile and nothing else: it
   adds no entries, holds no memory and carries no trigger.
4. **What the creature has seen, suffered, heard and knows.** `when` reads the
   creature's own holdings — how close the nearest thing it is opposed to has
   got, a deed done to it within N rounds, a sound of one kind it heard within
   N rounds (`heard: { kind, within }`), or a fact it holds (`fact: <id>`);
   `not: { … }` wraps one of those. `when` is a LIST and every entry in it must
   hold; a single mapping is a list of one. An entry whose conditions do not
   all hold is not on the table for that roll; it is ABSENT, not weighted
   zero.

   The four `enemy:` bands are EXCLUSIVE, and exactly one holds at any moment:
   `reach` (within this creature's own reach, the same reach an attack is
   tested against), `seen` (in sight and NOT in reach), `remembered` (none in
   sight, one held from before), `none`. `reach` also needs an attack the
   creature can make THIS pick: on the world clock, where none is ever
   affordable, an enemy inside a crossbow's 80 feet is `seen`, so a creature
   that cannot swing still raises its alarm or walks its patrol. Writing
   `attack` under `reach` and
   `toward` under `seen` is what lets a creature close and then swing —
   an attack on somebody out of reach does not walk: the turn ends with a
   `stayed` beat saying why ("target out of reach"), and a `toward` whose
   target is already within range of any of the creature's actions (a
   shortbow's 80 feet counts) stays with "already in reach".

### Hearing (rpg-project#569)

A deed makes a sound: an attack is a `clang` whether it hit or missed — a
missed roll is steel on a shield, and still heard — a door
forced by Strength a `crash`, a cast that delivered damage a `boom`, and every
`say` on any answer row a `voice`. Each kind is a DC where it is made — 0 for
a boom, 5 for a crash, a clang or a voice — plus 5 for every region the sound
crosses to reach a listener, and 5 more for a closed door on the way. So a
fight through an open door (DC 10) reaches a passive-10 guard, a closed door
or a second room (DC 15) does not, and a boom carries two rooms. A listener
hears when its passive Perception (`SheetFacts.PassivePerception`, asked of
`Sheets` like every other sheet fact) beats that; nobody rolls. A passive of
zero hears nothing at all, so a host that has not filled it gets deaf
creatures, not omniscient ones.

What is heard is a KIND and a PLACE and never a maker: a hearer holds the
freshest sound of each kind on its sounds channel, `heard` reads it, and the
`sound` selector (`toward: sound`, `away: sound`) walks to or from where the
freshest sound of the kind the row's own `heard` names rang. A `sound` row
must carry a `heard` condition, and `sound` is refused on `attack`. The maker
does not hear itself. A player who hears
gets a `heard` beat — kind, position, hops — addressed to them alone.
A listener whose sheet says it cannot notice perceives no part of a live spoken
line; a speaker still perceives its own line. This does not change the host's
sight or passive Perception answers for sight and noise.

A rule that says "a creature that can hear you" asks `HearsVoiceOf(listener,
speaker)` (hears, known), or `VoiceHearers(speaker)` for the whole set, in member
order (rpg-project#1949: the cleric's Turn Undead, the bard's Song of Rest).
Both read the answer a line said now at `speak` from the speaker's cell would
deliver. It is the same computation `say` runs, and the voice lands on exactly
those members. The read lands nothing, writes no beat and wakes nobody. So:

- in the speaker's room the words are caught flat, a passive of zero included;
- through an open doorway they carry thirty feet, and a closed door stops them;
- beyond that, passive Perception above zero against 5, plus 5 a room and 5
  more a closed door;
- a down listener, or one that cannot notice, hears nothing.

The speaker hears her own voice, so Song of Rest finds the bard in the set.
Turn Undead asks only about the undead it catches, so neither rule needs a case
for her. An id that is no member is unknown (known false), as `SeesWithin`
answers an unknown pair.

`fact` on a `time` row is an alarm: its audience is everyone who sees the
creature say it AND everyone who hears its voice, and the row's `say` (or the
fact itself) lands a voice. `toward: { path: [cells] }` is a patrol: the next
route is a loop of legs, and each leg is the hex line between two waypoints:
a creature on a waypoint or partway along a leg walks the rest of that line
toward the next waypoint, at its full movement and on round the loop; one
knocked off the route walks back to the nearest waypoint. All of it is read
off where the creature stands, so the table holds no cursor. A route whose
legs share a cell is refused ("this route retraces itself at [c,r]…"), which
refuses the two-waypoint corridor pace (A to B and back) today — that pace is
the named next use case, for a direction derived the same way. A patrol is the line the author drew; place waypoints so the lines run
through floor. A creature or prop standing on the line stops the walk there,
as any wall does, until it moves.

### You are given only what you know

A driver receives a `MonsterView` and nothing else: its own position, actions,
table and temperament, its own sight and held location knowledge, the deeds
done to it, and the budget it has to spend. That is the **anti-wall-hack
contract (C2)**, and it is structural — there is no field on the view that
reaches the world or another member's live truth. Opposition is the one fact
the view carries that the creature could not work out alone, and it is
projected onto each sighting as `Opposed` rather than handed over as a graph.

### The roll is seen

Every pick is one die of `Σ (weight × temperament factor)`, rolled through the
shared dice, and the whole arithmetic goes on the `answered` beat: every
eligible entry with its authored weight, its factor and their product, the
total, the face, and the entry that fired. A table nobody can replay is a table
nobody can trust.

### What a round of the world guarantees you

There is no tick verb. **The world clock advances only because somebody acts**
— a walk pays a round every `SpeedFeet / 5` cells of the walker's sheet speed, asked through `Sheets` at each step, an action pays one for its
actor, a fight round wrapping pays one per fighter — and every advance names
its own member as the driver. Standing still is free.

When an advance raises the high-water, the world wakes who is due, inside the
same call (`machine.go`, rpg-project#766): a creature with a table is a machine
on the default recipe (`watch: on time → pick time`), and a due heap, rebuilt
from every machine at load, answers who acts at this round. Nothing walks the
roster.

- **Deterministic order.** Creatures due at one round step in stable
  member order.
- **A table, or nothing.** A monster with no `on:` table has no machine and is
  never on the heap: holding is what an absent table means, and asking would
  cost the round a standing consult and a sight sweep to produce a world
  nobody changed.
- **One turn's worth per round it is due**, with `AttacksLeft: 0` and `BonusActions: 0`
  in its view whatever its sheet says is left of a turn. A creature
  a round behind — one whose raise came inside another pass — steps at its own
  round and again at the next.
- **An `Attack` off the turn clock is an error**, not a skipped intent. An
  enemy in reach on the world clock is a fight sight that has already formed.
- **A refused step does not abort the round.** A cell no region owns, a wall
  in the way: that creature simply gets nowhere this round, and everything
  else proceeds.
- **Sight refreshes once**, after every creature has moved — then the fight
  that anybody walked into forms by the ordinary path.
- **Membership is read as the pass runs, not from its start.** A creature
  whose own pick — or an earlier creature's — formed a fight with it in is on
  a turn clock now: it is not picked again, not charged the world's round, and
  a creature taken off the world clock before its turn to think is skipped.
- **A monster in a fight is not consulted.** The world wakes on the tick and
  a fight thinks in turns; `Form` takes a fighter off the world clock, so the
  world has nothing to give it. Your driver never needs to detect "am I in
  combat".

A creature may run **states** of its own (`states:` on a binding or a
faction, rpg-project#766 S4, `wakebeats.go`): each state lists the beats it
listens for — `time`, `heard`, `deed` / `deed:<word>`, `seen`, `fact`,
`clock:world`, `clock:fight`, `clock:bell:<prop>` — with a `within` (hexes),
`regions`, `rounds` or `when`, the key of its table it `pick`s, and the
state it goes `to`. A sound, deed, sighting or fact wakes the listeners in its
scope in the raise it landed in, before anyone is asked the time; a state
with no `time` costs a raise nothing. A reaction's pick spends no world round.

```yaml
states:
  initial: posted
  posted: { transitions: [{ on: heard, within: 6, to: alert, do: [{ anchor: true }] }] }
  alert:
    transitions:
      - { on: time, rounds: 3, to: posted }
      - { on: time, do: [{ pick: time }] }
```

### What decides, and how you change it

A creature's whole policy is its **table**: `on:`, in the dungeon file, keyed
by trigger — `time`, for having time — and what it answers when spoken to is
the `options:` beside it. The
engine supplies one `Driver` seam and one implementation of it, `TableDriver`,
which decides nothing: it rolls the table, loaded by the creature's
temperament, filtered by what the creature has seen and suffered, and turns the
entry that fired into an intent. Changing what a monster does is editing
content, not writing Go.

### What you cannot express yet

**A creature cannot be told to go and look somewhere it has no reason to.**
The words are `hold`, `attack`, `toward`, `dash`, `activate`, `away`, `search`, `fact` and
`flee` (a `dash` is a run at `toward`'s selectors: twice the movement, no swing
that turn; `activate: <word>` names an ability as a stat block's `lets` writes it,
and is on a creature's table only when the host says it can pay for it, which
nothing does yet; a style of play is a bundle of a sender's rows in a list that states
its sender, `from: <sender>`: the old `play: <way>` is refused by name), and a selector names a creature, an authored cell, an authored route, or where a
sound was heard. A creature that walks to where it last saw somebody, or to
where a clang rang, and finds nobody there holds. `alarm`, `lure` and
`pretend` are designed and refused by name; `patrol` is refused with what to
write instead (`toward: { path }`).

**A temperament may not add entries, hold memory or carry a trigger.** It is a
weight profile and nothing else. The moment it grows one of those it is the
retired mind ladder again under a new name.

## Capabilities you must supply

Three, all **required at `NewEncounter` and `LoadEncounter`**, all refused at
construction rather than guarded later:

```go
type InitiativeRoller interface {  // what order a fight goes in
    RollInitiative(members []MemberID) ([]InitiativeRoll, error)
}

type Participation interface {     // who is down, and who counts as present
    Assess(members []MemberID) (*ParticipationAssessment, error)
}

type Sight interface {             // how far each member can see, in cells
    Sight(members []MemberID) (map[MemberID]int, error)
}
```

They are the same move. This module cannot import the rulebook, so randomness,
hit points and light are facts it **asks for**. None has a default: a nil
meaning "unshuffled", "everybody is fine" or "everyone sees this far" would be
the composition deciding a rule it is not allowed to know — and the last of
those three is a rule 5e does not even have, since sight is per-creature and
per-light-source.

`Sight` answers in **cells**, not feet. Cells are the only distance this module
has; "a square is five feet" is a 5e rule, so 60-foot darkvision is `12` and the
division is yours. Today an implementation may answer the same number for
everybody — what is load-bearing is that the SHAPE is per member, so the real
light model (bright, dim, dark, darkvision, blindness) lands later as a better
**answer** rather than as a new mechanism.

Two members answering differently is the point, and it means **A can see B
without B seeing A**. Geometry stays mutual — `spatial` pins line of sight as a
law — and what differs is reach. That is what makes 5e surprise producible: a
monster with darkvision spots a player whose torch does not reach it, the bubble
forms, and the player is in it unaware. This is not stealth
([#1020](https://github.com/KirkDiggler/rpg-toolkit/issues/1020)), which
contests whether an observer's percept holds a subject in plain view; it rides
the same seam and neither has to know the other exists.

`Participation` is a **pull**. Nothing pushes a death in, and nothing here remembers
one — the composition asks at the choke point where it already asks about sight,
so every route to zero is noticed without that route knowing this interface
exists. A member reported down is on no side of a contact, has no turn, and gets
no round of the world, while staying on the map, in the roster, and recordable
against. Answer only about the members you are asked about; a name that was not
in the question is refused as a mis-wiring rather than ignored.

`RecordTrain` asks too, after writing its last unit's beats. It is the one verb whose beats can
CHANGE who is standing, so the killing blow notices its own kill: the strike, the
body, and the `ByDefeat` ending all land in that one call, in that order. Every
other caller of the consult is a verb looking at a world something else changed.

### A kept copy is rebound, not reloaded

A host that keeps one loaded encounter in memory between verbs, as a cache of
its stored checkpoint (rpg-project#879 S6, R6), hands the next verb its
capabilities with `Rebind` instead of loading it again:

```go
err := enc.Rebind(&encounter.RebindInput{Capabilities: caps})
```

`Rebind` replaces exactly what `LoadEncounter` binds, by its rules: every
required capability is refused by the same sentinel, the concealment pair is
required on a concealed field, and the witness is held only there. It refuses
`ErrVerbInFlight` while an act is open or a driven turn or world round runs.
Everything else the instance holds is the run's state, which the copy already
has. A capability holds nothing of the verb it was built for past that verb:
the encounter asks through its own fields only, so after a rebind the last
verb's capabilities are unreachable. The id source and the site are not
capabilities; a kept copy keeps both.

The gate is `rebind_test.go`: a seeded sequence of walks, strikes, falls, turn
ends and a clang beside a listening post, played on one rebound copy and on a
fresh load of the stored checkpoint before every verb, must answer and write
the same bytes after every verb, on the small keep, its garrison and the
castle.

## Contents

| File | Holds |
|---|---|
| `encounter.go` | the aggregate: setup, verbs, member management |
| `table.go` | `Table`, `Layer`, the temperament, and the one evaluator |
| `tabledriver.go` | the one `Driver`: a table rolled, a word turned into an intent |
| `worldtime.go` | what a verb costs the world clock, and the world thinking on it |
| `trigger.go` | `InitiativeRoller` and the classification that starts a fight |
| `standing.go` | the world noticing who is down, from the `Participation` answer |
| `sight.go` | `Sight`, and how far each member can see this refresh |
| `step.go` | one step on the map, and the one place that decides what one is |
| `atlas.go` | the map reads — `Atlas` (every floor cell, region, prop, wall, doorway and wall SEGMENT, in absolute space; a cell in `Cells` and in no region is scenery, and `Sealed` is every cell nobody stands on) and `Grid` |
| `region.go` | a region is a named set of cells: `RegionAt`, `Region`, `MembersIn` |
| `compilefield.go` | the one place an authored field becomes the canvas: regions to an owner map, walls and props checked, sealed cells subtracted from standable, every `[col,row]` converted once |
| `field.go` | regions, props, walls, segments, and the per-verb output shapes |
| `projection.go` | the field as ONE member knows it: the masquerade, the threshold an unfound wall-bound door masks as footing (a presented wall adds no cell, fog-of-war R9), and the height a mask wears |
| `data.go` | `EncounterData` and the `ToData` / `LoadFromData` round trip |
| `rebind.go` | `Rebind`: a kept copy bound to the next verb's capabilities in place of a reload (rpg-project#879 S6) |
| `checkpoint.go` | `ToCheckpoint`: the rest whole, the story appended as one segment from the store's `Since`, and the retention floor (rpg-project#897) |
| `pieces.go` | `SplitPieces` / `JoinPieces`: the rest as pieces by shape (the head every save, a member each, an observer each, the journal, the roster's and knowledge's shared parts), each with a 64-bit mark, so a store writes only the pieces whose mark moved (rpg-project#897 leg b) |

## Reading it

Start with `doc.go` — it names the laws that bind this module (**C1–C8**, plus
anchoring **W1–W6**) and points at the design contract in
`docs/ideas/encounter/design.md`. Comments cite those laws by number, so `(C2)`
in the source is pointing at a specific sentence.

Then `example_tombwatch_test.go`, which narrates one member's beliefs as prose
and is the fastest way to feel what intel does.

For the layer above and below, see `play/README.md` and
`rulebooks/dnd5e/session/README.md`.

## Deliberately not here

- **Clocks, turns, initiative.** `play/clock` owns those — `Tick` for the
  world, `Turn` for a localized initiative bubble, `Transfer` between them. There
  is no `Mode` enum in this stack.
- **Storage.** The composition hands out data; the host persists it.
- **Randomness in the leaves.** Orderings and rolls arrive from the rulebook.
