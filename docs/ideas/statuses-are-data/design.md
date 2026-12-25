# Statuses are data

A creature holds statuses, and so does a place. A status is pools, effects
and the rules that end it. Every rule the D&D 5e rulebook runs while
something is held (rage, bless, poisoned, a fog cloud, a world's "Drunk")
is one of these, written as data.

Story: [rpg-project#1859](https://github.com/KirkDiggler/rpg-project/issues/1859).
Design issue and case file: [rpg-project#1932](https://github.com/KirkDiggler/rpg-project/issues/1932).
The shape was worked out on the bench at `prototypes/effects` on the branch
`prototype/effects`.

## Shape

```mermaid
flowchart TD
    subgraph author[What is written]
        W["the world's list<br/>authored words: changes, maintenance,<br/>when_given, again, when_refused, kept_by"]
        R["the rulebook's statuses<br/>Go values"]
    end

    subgraph dnd5e["rulebooks/dnd5e/status"]
        C[Compile: words to statuses]
        K["the 5e kinds<br/>answers and steps"]
        T["a game's statuses<br/>rulebook + world, by id"]
    end

    subgraph leaf["mechanics/effects"]
        S["Status: pools, effects, endings"]
        H["Held: what one creature or place holds"]
        A["Ask: what applies, and why"]
        F["Hear: what fires, what ends"]
    end

    subgraph res["rulebooks/dnd5e/resolution"]
        D["the doors: strike, cast, walk, turn, rest, give"]
        X["carries out steps<br/>pays costs, pauses for a choice"]
    end

    W -->|handed in every verb| C --> T
    R --> T
    K --> S
    T -->|give by id, holes filled| H
    D -->|an event and its facts| H
    H --> A
    H --> F
    F -->|steps| X
    A -->|answers| D
    X -->|an event and its facts| H
```

One effect, in the order it is read:

```mermaid
flowchart LR
    on["on<br/>which event"] --> when["when<br/>facts and pool counts"] --> once["once_per<br/>a mark"] --> pay["drain / fill<br/>the pools"] --> do["do<br/>kinds"]
```

## Law

### The layers

1. `mechanics/effects` is the leaf. It holds `Status`, `Effect`, `When`,
   `Held`, pools, costs, marks and endings, generic over what a `do` is. It
   knows no rulebook word, takes no `context.Context`, publishes nothing and
   returns its results as values.
2. `rulebooks/dnd5e/status` owns the 5e words: the kinds a `do` can be, the
   events and facts a `when` can read, the rulebook's own statuses, and the
   table of words an author writes.
3. `rulebooks/dnd5e/resolution` is the courier. It raises events, carries out
   steps, pays costs and pauses when a creature must choose. A status never
   carries out its own step. A door may be given a chooser that answers at
   once; when it pauses, the pause is the courier's frozen state (the
   remaining steps and hearings), not a re-derivation. A hearing pauses at
   an offer a seated player must answer wherever it is heard: a door, a
   walk, a turn's boundary, a status's own damage, a drop to zero. An
   unseated creature's offer is taken by its chooser.
4. The leaf holds no state machine. A status that moves through stages is
   written as statuses that give and end one another.
5. The leaf carries its own pools. `mechanics/resources` is not part of this
   design and does not change.
6. Every call to the courier is given the game. There is no path without
   one.

### A status

7. A status is pools, effects and endings. An effect is `on`, `when`, `from`,
   `drain`, `fill`, `once_per` and `do`.
8. A `do` is a kind. A kind is an answer (it changes what a question
   returns: advantage, a bonus, resistance, what can be seen) or a step (the
   courier carries it out: give a status, ask for a save, deal damage, end
   statuses). New rules arrive as new kinds.
9. A `when` reads the event's facts and the status's own pool counts as they
   were when the event arrived. A count matches "some", "empty", an exact
   number or at-least.
10. A fact a `when` names that the event does not carry is missing. The
    effect neither applies nor is skipped silently: asking reports "depends"
    with the missing fact, and firing is refused with the status named.
11. Payment is all or nothing. An offer states what it costs; nobody is asked
    what they cannot pay; the door that takes the action pays.
12. Lifecycle is written as endings (`ends`, `ends_when_empty`, `once_per`),
    never as a pool that exists only to remember.
13. When a status ends, it says why. The leaf carries the reason opaquely
    (`Ending.Why`); the 5e reasons are the rulebook's named list in `status`
    (`run_ended`, `rested`, `fight_ended`, `dropped_to_zero`, `expired`,
    `consumed`, `departed`, `recast`, `members_empty`, `broken`, `saved`,
    `save_failed`, `next_turn`, `concentration_broken`, `let_go`,
    `given_<status>` and the rest). An `End` step says why the statuses it
    ends ended: concentrating's says `concentration_broken`, and a keeper's
    record passes on the reason the keeper itself ended with.
14. A status given to several creatures by one giving shares a link.
    Everyone still holding the link hears when one leaves, with how many
    remain.
15. Asking never changes anything. The same walk answers a preview and a
    firing, so what a player is shown is what will happen.

### Given again

16. What a second giving of a status does is one configured choice on the
    status, read through the root's one reader (`Game.AgainOf`,
    `Game.RefusesGiving`):

    | choice | author word | leaf | what happens |
    |---|---|---|---|
    | stack | `stacks` | stack | held twice; both count |
    | one applies | `one applies` | overlap | held twice; the oldest counts, and the next takes over when it ends |
    | refresh | `starts over` | replace | every copy of that status on the creature ends, whoever gave it, and a fresh one starts |
    | refuse | `refused` | ignore | the giving is refused before anything is paid, in the status's own words |

    A refusal is told in the status's words: the rulebook's ("already
    guided"), an author's `when_refused`, or "already holding <title>".
    Inside a step that a door did not choose, an ignored giving changes
    nothing and fires nothing. Each status says its own choice; no other
    rule decides a repeat.
17. Two copies a creature holds at one address (one id under one link) are
    told apart by what each was given with (`status.GivenKey`: the givings
    as canonical JSON, the link left out, the giver kept). A frame, a
    sighting and a telling carry it, so one link giving one status twice
    (an animated armor's poison and psychic immunity) is two rows and two
    endings.

### A game's statuses

18. A game's statuses are the rulebook's and the world's list, joined by id.
    Nothing else contributes. A site names the statuses it uses and owns
    none; one name is one status, so a line and a tonic that both give
    "Bull's strength" give the same status.
19. The rulebook's statuses are Go values in the `dnd5e` module and are never
    saved with a game. A fix to one reaches every game. A number a rulebook
    status needs (a level, a modifier, a save DC, uses) is supplied at the
    giving or read from the holder's sheet, never written into the value.
20. The world's list is handed in by the host on every verb (session's
    `WorldStatusRepository`, by the world id the session saves) and is never
    saved with a game. It behaves like the rulebook: an edit reaches games
    already running. The root compiles an entry the first time a verb asks
    for it. Until the host has a world list, the toolkit's interim list
    gathers every block a site writes (lines, states, table givings, custom
    items) and every block a joining sheet's things carry, keyed by the
    session when no world id is passed.
21. An id the rulebook does not have is the world's. A world id may not be
    `turn`, start `group-` or end `-kept`. A world entry whose id the
    rulebook has is refused at authoring (`CheckWorld`) and left out of a
    game; its held copy loads as the rulebook's when it fits and inert when
    it does not.
22. The whole set is checked together where content is authored and at
    launch (`CheckWorld`, `CheckAuthored`): a name no status has, a roll
    nobody hears, a hole nobody fills is a refusal with the status named.
    No check runs per verb.
23. A held authored status whose entry is gone, does not compile, no longer
    fits what it was saved with, or is taken by the rulebook loads inert:
    it does nothing, blocks nobody, and its row says why. Deleting a world
    status that is in use is the world list's own refusal; inert loading is
    the toolkit's safety net. An id that is nobody's at all stays loud
    (`Game.Unknown`).
24. What a holder has saved against a status (pool counts, marks) names an
    effect by a stable name, never by its position, because laws 19 and 20
    let the definition change under a running game.
25. A held status saves as its id, its link, its filled holes, its pool
    counts and its marks (`status.Data{ID, Link, With, Have, Marks}`). The
    giver, the link and the origin ride in `With`. On the wire a held status
    is named `dnd5e:statuses:<id>`.

### Where a status came from

26. Every held status records its origin (`status.Origin`): a kind and an
    id, saved in `With["from"]`. The kinds are `ref` (a thing, feature,
    spell, class or monster), `prop` (a site's prop whose line gave it),
    `member` (a creature whose line gave it), `table` (a table game) and
    `place`. Every giving through the courier fills it in one place from
    the giving's source; the root's own doors (a class's grants, a monster's
    block, a race's senses) fill it as they give.

### What is told

27. A status given or ended is told with who gave it and what it was given
    with, beside its address, and an ending is told with its reason (law
    13). A place's end is told with its reason too.
28. A giver is told when their concentration ends, and nothing else. A kept
    status's ending is not told on its keeper. A keeper's record and a
    group's record are bookkeeping: never listed and never told.

### Places

29. A place holds statuses. It is a holder beside the creatures: it hears
    events and carries steps, and it holds no sheet. A cast opens one
    (`CastArea.Place`): the place takes the spell's status under the cast's
    link, so the caster's concentration and the spell's lasting hold it,
    and it closes when its status ends, with that reason.
30. The encounter holds a place's footprint. Who stands in a place is asked
    at the moment it matters and never stored. Entering, leaving and the
    place's end are told to the creature and to whoever sees it.
31. A place hears its occupants: `Entered`, `Left` and `OccupantTurnStart`,
    with the part `occupant` and the fact `forced`. Places ride every door
    that hears statuses: walks, forced moves, turn boundaries, rests,
    departures and checks. In a fight a burning place burns on entering and
    at the start of each of the occupant's turns there. Outside a fight it
    burns on stepping in and again each world round while the occupant
    stays.
32. A place's damage names whoever made the place: the caster whose spell
    opened it, or the creature it came from. A place an author put in the
    room names itself.
33. Fog Cloud is a place holding `fog_cloud`. Darkness and a burning floor
    are the same shape: Darkness a place holding `Obscures{magical_darkness}`;
    a burning floor a place whose status gives each occupant a marker that is
    refused while held and ends at any turn's end, whose taking asks a save
    and deals the damage, halved on a pass.

### Senses and veils

34. What a creature sees is two answers, both read through the root. Its
    range (`SheetRead.SightFeet`) is zero when it cannot notice, and only its
    blindsight's reach when it cannot see. Its veils: a place's
    `Obscures{Veil}` (`heavy`, `darkness`, `magical_darkness`) is countered
    by a creature's `SeesThrough{Veil, Feet}`, and `any` counters every
    veil. `ReadVeils` answers how many feet each observer sees through each
    place; the encounter blocks a sightline that crosses a place unless it
    is within that reach.
35. Senses are rulebook statuses given with their range in feet:
    `darkvision` (counters `darkness`, never `magical_darkness`),
    `blindsight` and `blindsight_only` (counter every veil; the second is
    blind beyond its radius), and `truesight`. A monster holds exactly the
    senses its stat block lists; a character holds its race's. `blinded`
    takes seeing away, and an author writes it as `cannot: ["see"]`. Nothing
    sees through `fog_cloud` but `any`.

### What an author writes

36. An author writes the released words and cannot invent one: `changes`,
    `maintenance`, `when_given`, `again`, `when_refused`, `kept_by`,
    `until`. `Compile` turns the words into a status in this shape; nothing
    else in the engine knows the words.
37. Every released word keeps its meaning. A word this shape cannot yet
    express is a gap in the shape, not a word to withdraw.

### Replacement

38. Nothing is kept for backward compatibility. "It matches the old
    behaviour" is no reason for a choice; each status does what is right for
    it.
39. `rulebooks/dnd5e/conditions`, `rulebooks/dnd5e/effects`, the legacy API
    of `mechanics/effects` and `mechanics/effects/machine` are deleted by
    this design. Nothing adapts the old shapes to the new. The event bus
    itself stays for listeners that are not statuses.
40. A condition's Go is deleted only after its existing assertions pass
    against its data.

## Not yet built: an author places fog or fire in a room

Designed, not built. The work does not close without it.

- **Where.** A site writes a `places:` list. Each place has an `id`, a
  `name` (its told label), either `region:` or `cells:` (a region's cell
  spelling), `holds: <status>` (a rulebook id such as `fog_cloud`, or a world
  status), `opens: launch | named` and an optional `until: {rounds}`.
- **Words.** An author's status says what a place does with `occupants:`
  `{on: [entered, turn starts], damage: {dice, type}, save: {ability, dc, half}}`.
  It says what a place veils with `obscures: heavy | light`, and is put out
  with `ends_on: doused`. `occupants` compiles to the place's effects plus a
  generated `<id>-touched` marker, the way `kept_by` writes `-kept`.
  `occupants` and `obscures` make a status place-only; `changes` makes it
  creature-only. The content check refuses either given to the wrong
  holder.
- **Opening and closing.** A place opens at launch, or from a row's or
  state's `open_place`. It closes on its `until`, on `doused`, on a
  `close_place`, or at the run's end. Its status records
  `OriginPlace(<id>)`.
- **What it needs that is not built.**
  - A place footprint as a set of cells. Today a place is a circle; a
    cast's radius would compute its cells.
  - A world round heard at a place outside a fight (law 31).
  - A door that douses cells.

## Rulings

| ID | status | scope | ruled by | date |
|---|---|---|---|---|
| R1: the old effects and conditions are replaced wholesale, as one wave | settled | this design | KirkDiggler | 2026-12 |
| R2: stored data is wiped at release; no saved shape is migrated | settled | the release | KirkDiggler | 2026-12-23 |
| R3: under overlap the oldest giving applies | settled | law 16 | KirkDiggler | 2026-12-23 |
| R4: a missing fact is simply missing | settled | law 10 | KirkDiggler | 2026-12-23 |
| R5: the game you started is the game you play, for a site's content | narrowed by R83: it covers a site's content other than statuses | laws 18, 20 | KirkDiggler | 2026-12-23 |
| R6: a rulebook status is a rulebook thing and a fix reaches everyone | settled | law 19 | KirkDiggler | 2026-12-23 |
| R7: no state machine in the leaf | settled | law 4 | KirkDiggler | 2026-12-23 |
| R8: a `when` sees the pool as the event arrived; an offer states its cost; the door pays; endings replace memory pools | settled | laws 9, 11, 12 | KirkDiggler | 2026-12 |
| R9: the author's words stay and compile to the new shape | settled | laws 36, 37 | KirkDiggler | 2026-12-23 |
| R10: a site id that matches a rulebook id is refused | **superseded by R83 and R91** (no site statuses; a world entry whose id the rulebook has is left out of a game) | law 21 | the session driving the wave | 2026-12-24 |
| R11: assertions are ported before a condition's Go is deleted | taken on his behalf; built (the `port-*` branches' ledgers) | law 40 | the session driving the wave | 2026-12-24 |
| R12: the rulebook's statuses are Go values, not text, with their numbers supplied at the giving | taken on his behalf; built (`status.Rulebook`, `FillFor`) | law 19 | the session driving the wave | 2026-12-24 |
| R13: statuses are named by bare id; the ref is `dnd5e:statuses:<id>` (`status.RefOf`) | ruled by the operator as R76 | laws 21, 25 | the session driving the wave | 2026-12-24 |
| R14: reserved ids (`turn`, `group-*`, `*-kept`, any rulebook id) are refused | taken on his behalf; built. With R83 the reserved ids bind world ids | law 21 | the session driving the wave | 2026-12-24 |
| R15: a door's shape is chosen per call (statuses when any participant holds one, legacy otherwise, a mixed cast refused) until the legacy path is deleted | **superseded by R29** | law 39; session-plan.md "The root module's own flip" | the session driving the wave | 2026-12-24 |
| R16: a pause stays the courier's frozen state (`status_offer`, `PauseVersion` 5); a door's chooser answers without pausing | taken on his behalf; built | law 3; courier-plan.md Q5 | the session driving the wave | 2026-12-24 |
| R17: session builds the game per verb and saves a site's statuses compiled, at launch | **superseded by R83**: the game is built per verb from the rulebook and the world list; launch saves only the world id | laws 18, 20; session-plan.md Q1, S1 | the session driving the wave | 2026-12-24 |
| R18: a sheet never gets a game; it exposes facts (`SheetFacts`), and readers live with callers that hold one (`ReadSheet`, `ReadWield`, the courier) | taken on his behalf; **reversed by R66** | session-plan.md "The root module's own flip" | the session driving the wave | 2026-12-24 |
| R19: a number a status reads only from its giving fails closed when the giving lacks it | taken on his behalf; built | law 10 | the session driving the wave | 2026-12-24 |
| R20: `hurt` is heard once per blow (where steps fire); `damaged` is a question per typed component (where answers apply) | taken on his behalf; built | courier-plan.md Q2 | the session driving the wave | 2026-12-24 |
| R21: the attack order: `declares_attack` (attacker) → `attack_proceeds` (target, only if nothing stopped it) → `attack` → `attacked` → `other_attacked`, as written on `declares_attack` | taken on his behalf; built | courier-plan.md Q3 | the session driving the wave | 2026-12-24 |
| R22: an offer's cost is the turn's real economy (`turn`: action, bonus action, reaction, movement), priced through the sheet | taken on his behalf; built | law 11; courier-plan.md Q4 | the session driving the wave | 2026-12-24 |
| R23: Warding Flare and Wrath of the Storm are rulebook statuses; the strike stops publishing its chains | taken on his behalf; built (cleric family) | courier-plan.md Q1 | the session driving the wave | 2026-12-24 |
| R24: the event bus stays this wave for listeners that are not statuses | taken on his behalf | law 39; courier-plan.md header | the session driving the wave | 2026-12-24 |
| R25: `turns_halve_when_given` is deferred (a released word the shape does not yet express) | taken on his behalf | law 37; Open below | the session driving the wave | 2026-12-24 |
| R26: Warding Flare's and Wrath's uses live only in the status's own pool, sized by the giving's `uses`, resized at a long rest; the sheet's count goes at M5 | taken on his behalf | session-plan.md F2 | the session driving the wave | 2026-12-24 |
| R27: M5 deletes only root readers with no caller outside the root module; M6 the rest | taken on his behalf | session-plan.md Q12 | the session driving the wave | 2026-12-24 |
| R28: a sheet read out of play goes through `status.RulebookSheet`; a site status there fails closed | taken on his behalf; built. With R83 it reads "an authored status" | session-plan.md Q11, F6 | the session driving the wave | 2026-12-24 |
| R29: until the flip, a call takes the statuses path only when it is given a game and no participant holds a condition; otherwise legacy, with statuses ignored (replaces R15's mixed-cast refusal) | taken on his behalf; built. Ends at the flip with R93 | law 39 | the session driving the wave | 2026-12-24 |
| R30: session passes the game only when one setting (`Config.StatusesLive`) says statuses are live; off by default; removed at the flip | taken on his behalf; built. Ends at the flip with R93 | session-plan.md P0 | the session driving the wave | 2026-12-24 |
| R31: the courier asks `given` before hearing it, and does not hear it when an answer stops the giving | taken on his behalf; built (resolution) | law 15 | the session driving the wave | 2026-12-24 |
| R32: a cast's duration is one count on the caster's `spell_lasting` under the cast's link, counting the caster's turn ends, ending on fight end and rests, as the old maintenance did | taken on his behalf; built (root; resolution) | law 4 | the session driving the wave | 2026-12-24 |
| R33: Dash and extra movement stay with the turn's economy; statuses say nothing about movement amounts | taken on his behalf | session-plan.md P2 | the session driving the wave | 2026-12-24 |
| R34: a sheet leaves a fact it does not know unsaid (it is missing, law 9, not false) | taken on his behalf; built (root) | law 10 | the session driving the wave | 2026-12-24 |
| R35: `Give` refuses a `With` key that nothing in the status reads | taken on his behalf; built (root) | law 22 | the session driving the wave | 2026-12-24 |
| R36: the opportunity attack offers nothing when sight is unknown (a departure from the old code, stated in the status's godoc) | taken on his behalf; built | law 10 | the session driving the wave | 2026-12-24 |
| R37: encounter gains one opaque field on sightings (`ConditionKey.Given`), never parsed; "encounter needs no change" no longer holds | **superseded by R38** (the field rides beside the key, not in it) | law 3 | the session driving the wave | 2026-12-24 |
| R38: a sighting's set lists rows (`SeenCondition`: the key plus what it was given with); the key and the address are unchanged | taken on his behalf; built (encounter, #3138) | law 3 | the session driving the wave | 2026-12-24 |
| R39: what a sighting carries is `status.GivenKey`: the givings as canonical JSON, the link left out, the giver kept | taken on his behalf; built (root) | laws 14, 25 | the session driving the wave | 2026-12-24 |
| R40: resolution's tests moved to the current encounter in their own commit (they had been 160 versions behind what session builds with) | taken on his behalf; built (resolution) | plan task 5 | the session driving the wave | 2026-12-24 |
| R41: every roll part an outcome hands back carries a ref. The sheet's bonus stays one part under the legacy ref (weapon, ability, approach), as the old path has it. A guard checks every statuses outcome against encounter's recording rules | taken on his behalf; built (resolution) | law 15 | the session driving the wave | 2026-12-24 |
| R42: no chooser means a pause, on every door; the opportunity attack's own swing taking every offer is the one explicit exception | taken on his behalf; built (resolution); **partly reversed by R57 (a seated player's offer inside the swing pauses)** | law 3; R16 | the session driving the wave | 2026-12-24 |
| R43: a check, a save and a cast's save pause at an offer by the strike's mechanism; a status-asked save nested inside another hearing still cannot | taken on his behalf; built (resolution) | law 3 | the session driving the wave | 2026-12-24 |
| R44: `concentrating` names the spell it keeps up (ref and name, read by the host), required on the rulebook's status only | taken on his behalf; built (root) | law 19 | the session driving the wave | 2026-12-24 |
| R45: a broken concentration is recorded in the old shape with the old reason words through one mapping; the save rides the check or break and is not told twice | taken on his behalf; built (resolution) | law 13 | the session driving the wave | 2026-12-24 |
| R46: session reads one system per sheet through one function; a creature holding both is read, seen and priced by its conditions | taken on his behalf; built (session, `readsStatuses`) | R29 | the session driving the wave | 2026-12-24 |
| R47: session's error text for a refused record stays as it is (the detail is not appended) | taken on his behalf | session | the session driving the wave | 2026-12-24 |
| R48: the flip is trialled on its own branch (`status-flip`) before it replaces the stable root head | taken on his behalf | session-plan.md, "Before the flip commit" | the session driving the wave | 2026-12-24 |
| R49: the wield reader (`status.ReadWield`) is not wired into session; the courier asks the wield | taken on his behalf | session-plan.md P3 | the session driving the wave | 2026-12-24 |
| R50: on-hit statuses: a statuses-path strike gives the attack's `OnHitStatuses` to the target. `AttackProfile.OnHitSave` gates all of them through the one save mechanism (a made save gives nothing, a miss asks no save), and a cast strips the on-hit parts from its own strike, so one place gives. Reverses "only the cast gives" (the wolf's bite) | taken on his behalf; built (root, resolution) | law 3 | the session driving the wave | 2026-12-24 |
| R51: a gateless cast that gives only a status (Blade Ward) is allowed. Preparing its condition before the path was known refused it with an empty ref | taken on his behalf; built (resolution) | law 3 | the session driving the wave | 2026-12-24 |
| R52: no game, no giving. A giving ability activated with no game is refused. A legacy strike whose hit gives only statuses is refused by name before its die, because the legacy strike cannot give a status and gave nothing silently. An attack that also declares a legacy on-hit gives that, as before | taken on his behalf; built. Ends at the flip with R93 | R29 | the session driving the wave | 2026-12-24 |
| R53: one source of dice per door. On the statuses path each door installs its own roller on the courier, as the legacy path reads it, instead of the call's capability roller | taken on his behalf; built (resolution) | law 3 | the session driving the wave | 2026-12-24 |
| R54: a frozen statuses cast checks its link like every other frozen field. A resume with the link emptied or changed would give the rest of the cast under a link nothing keeps (`ErrBadFrozen`) | taken on his behalf; built (resolution) | R16 | the session driving the wave | 2026-12-24 |
| R55: a long rest with no game over a sheet holding a site's status fails closed, as an inconsistent call | taken on his behalf. With R83 it reads "an authored status" | law 10 | the session driving the wave | 2026-12-24 |
| R56: ending reasons: the root's words stay, and the root adds `saved` and `save_failed`; the courier carries `given_<status>` for an ending a giving caused; session adds no mapping of its own | taken on his behalf; built (root, resolution, session) | law 13 | the session driving the wave | 2026-12-24 |
| R57: a seated player's offer inside an opportunity attack or a walk pauses; an unseated creature takes. The swing took every offer, so a seated player's Warding Flare was taken for them and their reaction spent without asking; legacy paused. Reverses part of R42 | taken on his behalf; built (resolution) | law 3; R42 | the session driving the wave | 2026-12-24 |
| R58: sibling offers are one ask with choices: one status's several payable offers to the same audience at the same cost are one ask (Wrath of the Storm: lightning or thunder), and only the chosen one is paid. A bare take is refused only where choices exist; a lone offer (Warding Flare) needs no choice | taken on his behalf; built (resolution) | law 11 | the session driving the wave | 2026-12-24 |
| R59: a kept record's receivers are told the record's own reason, as the legacy path told a kept giving's receivers. A starts-over regiving re-arms its count, remakes the keeper's record and drops receivers outside the new set with "restarted", as the legacy restart remade the whole giving. This departs from a quirk of the old code | taken on his behalf; built (resolution) | laws 13, 14 | the session driving the wave | 2026-12-24 |
| R60: a "next turn" count is armed by the host only outside a fight (`Count.OutsideFight`). Armed in a fight too, a status given after its holder's turn lapsed at the round wrap before that turn | taken on his behalf; built (root, resolution) | F4 | the session driving the wave | 2026-12-24 |
| R61: an activation whose status starts a count needs its link: with no `ApplicationID` it is refused by name before the ability's price. Resolution mints no link and drops no count | taken on his behalf; built (resolution) | law 14 | the session driving the wave | 2026-12-24 |
| R62: an ended status clears its other counts for the host. A status with two counts that ended on one left the other armed (Drunk) | taken on his behalf; built (resolution, session) | law 12 | the session driving the wave | 2026-12-24 |
| R63: no further die is offered once a check or save already passes, the legacy check's stop rule kept for a door's d20 test. Attacks are unchanged | taken on his behalf; built (resolution) | law 11 | the session driving the wave | 2026-12-24 |
| R64: a held status refuses a use in the rulebook's words; the row stays listed, refused, and `Activate` answers with that sentence | taken on his behalf; built (root, session) | law 15 | the session driving the wave | 2026-12-24 |
| R65: kept differences from the old code: a giving is told before the ending it causes; a driven Disengage's expiry is told "expired"; Wrath of the Storm is asked at the hit, before damage | taken on his behalf | law 13 | the session driving the wave | 2026-12-24 |
| R66: the live sheet gets its game (option A). `ReadStatusesIn` on `Character`, `Monster` and saved monster `Data`; runtime only, never saved. One reader per kind of creature for cannot act/move/notice/speak, slots, capacity, maximum hit points and initiative. It fails closed with `ErrNotInGame`, which is distinguishable from asleep. The courier and session each own one loader that sets it, guarded by a test that refuses a raw load elsewhere, and session's own initiative addition is removed. Reason: no rulebook status takes acting away, so a cannot-act status is always a site's, which only its game can read. Reverses R18 | taken on his behalf; built (root; resolution; session). **Asked of Kirk, unanswered: keep A or take C** | R18, R46 | the session driving the wave | 2026-12-24 |
| R67: one audience rule. A telling goes to its cause's audience and an ending goes with its cause; an ability's results ride its beat; a thing's giving is told to whoever sees the holder, as the legacy giving record does | taken on his behalf; built (session) | law 3 | the session driving the wave | 2026-12-24 |
| R68: bookkeeping records. A keeper's record and a group's record are bookkeeping (`status.IsBookkeeping`): never listed and never told, and the root's readers shown to players skip them at the source. A group name ending in the kept suffix is refused at compile, so the two kinds of record never read as each other | taken on his behalf; built. Its open question is answered by R80 (not told on the keeper) | laws 14, 21 | the session driving the wave | 2026-12-24 |
| R69: content changed after launch is refused at launch on statuses | **overtaken by R83**: no status is saved at launch, so none is compared there | laws 18, 20 | the session driving the wave | 2026-12-24 |
| R70: a line's own `until` is that giving's own count, armed by session after the rules' counts; a site's statuses compile with no `until`, so two lines giving one status for different durations end on their own counts | taken on his behalf; built. With R83 "a site's statuses" reads "authored statuses" | laws 18, 20; Q2 | the session driving the wave | 2026-12-24 |
| R71: a regiving renews at every door (givings, casts, abilities, things, on-hit, applied) and tells no ending of its own status; a second Dodge under one link no longer tells "replaced" at the address the new holding is at | taken on his behalf; built (resolution) | law 16 | the session driving the wave | 2026-12-24 |
| R72: Grovel on statuses gives the rulebook's `prone` status through the courier; it published the legacy prone condition, which statuses never heard | taken on his behalf; built (resolution) | law 3 | the session driving the wave | 2026-12-24 |
| R73: a status's own heal sees the status just taken: the holder's statuses are written to the sheet before the when-given heal | taken on his behalf; built (resolution) | law 15 | the session driving the wave | 2026-12-24 |
| R74: a thing's status words are carried by the courier (`ActivationOutcome.WhenGiven`, `.StartedOver`); session compiles nothing | taken on his behalf; built (resolution) | law 36 | the session driving the wave | 2026-12-24 |
| R75: the three legacy multiattack-resume tests retire at the flip, because a pause resumes only on the path that made it | taken on his behalf | session-plan.md, flip checklist | the session driving the wave | 2026-12-24 |
| R76: a held status is named `dnd5e:statuses:<id>` on the wire, in place of `dnd5e:conditions:<id>` | settled; built | law 25 | KirkDiggler | 2026-12-24 |
| R77: Fog Cloud and Darkness fit the status shape before the flip: Fog Cloud is built, Darkness is shown to fit with what counters it | settled; Fog Cloud built, Darkness in tests only | laws 29–35 | KirkDiggler | 2026-12-24 |
| R78: a repeat is one configured choice per status (stack, one applies, refresh, refuse), and a refresh ends every copy of that status on the creature, whoever gave it | settled; built (root, resolution, session) | law 16 | KirkDiggler | 2026-12-24 |
| R79: every held status records what it came from, filled at every way of giving | settled; built (`status.Origin`, one courier writer) | law 26 | KirkDiggler | 2026-12-24 |
| R80: a giver is told when their concentration ends, and nothing else; a kept status's ending is not told on the keeper | settled ("fine for now") | law 28 | KirkDiggler | 2026-12-24 |
| R81: a thing's rules come from the world, and the world's list behaves like the rulebook: handed in on every verb, never saved with a game, an edit reaching running games | settled; built (session's `WorldStatusRepository`) | law 20 | KirkDiggler | 2026-12-24 |
| R82: a place holds a status (Fog Cloud a place tied to the cast; a floor burning from a fireball); a world status in use is not deleted, and the toolkit loads a held one whose entry is missing, changed or broken inert | settled; built (places, inert loading) | laws 23, 29 | KirkDiggler | 2026-12-24 |
| R83: there are no site statuses; every authored status is the world's; one name is one status; the toolkit's interim list gathers a site's blocks until the world list exists | settled; built (root, resolution, session) | laws 18, 20 | KirkDiggler | 2026-12-24 |
| R84: nothing is kept for backward compatibility, and the work is not done until all of it is in (a pausing save at a turn's end or from spell damage, the specific end reason, blinded and blindsight, monsters' senses, an author placing fog or fire, an author's refusal words, places heard on rests, departures and checks) | settled; all built but authored places | law 38; Not yet built | KirkDiggler | 2026-12-24 |
| R85: a second Guidance or Resistance on its holder is refused ("already guided"), the second caster keeps their action, and the first die and its caster's concentration stay; this replaces R78's refresh for these two | settled; built (root, resolution, session) | law 16 | KirkDiggler | 2026-12-24 |
| R86: monsters hold exactly the senses their stat blocks list, read from now on, so blindsight sees through Fog Cloud | settled; built (root, session) | law 35 | KirkDiggler | 2026-12-24 |
| R87: a place's damage names whoever made the place, and the place itself when an author put it in the room | settled; built (resolution) | law 32 | KirkDiggler | 2026-12-24 |
| R88: outside a fight a place burns on stepping in and again each world round; inside a fight, on entering and at the start of each turn there | settled; the world round is built with authored places | law 31 | KirkDiggler | 2026-12-24 |
| R89: a second Bardic Inspiration is refused in words ("already inspired") and the second bard keeps their use; a creature holds one inspiration die at a time | taken on his behalf; built (root, session) | law 16 | the session driving the wave | 2026-12-24 |
| R90: Blade Ward and Vicious Mockery from a second caster are one applies; True Strike stacks; a fighting style granted twice is refused silently, since a grant is not a chosen door | taken on his behalf; built (root) | law 16 | the session driving the wave | 2026-12-24 |
| R91: an id the rulebook does not have is the world's (no prefix); a world entry the rulebook's id takes is refused at authoring and left out of a game, its held copy loading as the rulebook's when it fits and inert when it does not | taken on his behalf; built (root) | law 21 | the session driving the wave | 2026-12-24 |
| R92: a held id that is nobody's (neither rulebook nor world) stays loud, so a rulebook typo is not hidden by inert loading | taken on his behalf; built (`Game.Unknown`) | law 23 | the session driving the wave | 2026-12-24 |
| R93: every call to the courier is given the game; the legacy path and the per-call choice of path go at the flip (ends R29, R30, R52) | taken on his behalf; being built on the flip trial | law 6 | the session driving the wave | 2026-12-24 |
| R94: tremorsense is not a status; it needs a fact about each creature perceived | taken on his behalf | law 35 | the session driving the wave | 2026-12-24 |
| R95: two copies at one address are told apart by what each was given with (`GivenKey`), on the frame, the sighting and the telling; a told removal names the copy that ended and its giver | taken on his behalf; built (root, encounter, resolution, session) | laws 17, 27 | the session driving the wave | 2026-12-24 |

R1–R9 and R76–R88 are the operator's own rulings. R10–R75 and R89–R95
were taken on his behalf by the session driving the wave, each within this
design, and each is his to overturn on rpg-project#1932. One is put to him
and not yet answered: R66 (keep option A or take C).

## Open

- **Time outside a fight.** `ends_on: next turn` and every count in rounds
  need the world's rounds as events a status hears. The host's lapse timers
  stand in meanwhile. The world round a place hears (law 31) is the same
  moment.
- **`turns_halve_when_given`** (R25): a released word the shape does not
  yet express, so it is a gap under law 37, not a word to withdraw.
- **A frenzy given again**: whether the second giving leaves exhaustion.
- **Any radiant component denies Undead Fortitude** (courier Q2b):
  assumed from the rules text.
- **The runtime/stored split** (`Character`/`Data`, `ToData`) against
  "one way to represent data": raised on rpg-project#1932 by the tech debt
  survey, not ruled.
- **A template monster** carries none of its base's statuses.
- **Dungeon content cannot give a monster statuses at placement.**
- **"Written, then failed" at a refused record.** A record can be written
  and the verb then fail, in the existing landing order. This is tech
  debt, not this wave.
- **Session fixtures that build creatures by hand hold neither system.**
  After the flip they test nothing that a status does (flip checklist
  line 14).
- **An authored count also named `rounds`** is replaced by a line's
  `until` (R70).
- **A share can outlive its keeper.**
- **A structured cause on the removed row.**
- **A second die against an armor class.**
- **A status bound to an item needs its own ending.**
- **A count armed outside a fight keeps running into one** (R60).
- **The live sheet's game, option A or C** (R66: asked, unanswered).
- **The world list itself** (storage, authoring, the name comparison, the
  refusal to delete a status in use) belongs to rpg-api and the studio.
- **The operator's calls** in session-plan.md: F1 (creatures and grants
  that should hold statuses nobody gives yet), F3 (an item's status the
  game was not launched with), F4 (the next-turn count inside a fight), F5
  (shillelagh names one weapon), F6 (a status read out of play; a default
  is built).
