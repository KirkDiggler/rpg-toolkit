# Statuses are data

A creature holds statuses, and so does a place. A status is pools, effects
and the rules that end it. Every rule the D&D 5e rulebook runs while
something is held (raging, blessed, poisoned, a fog cloud, a world's
"Drunk") is one of these, written as data.

Story: [rpg-project#1859](https://github.com/KirkDiggler/rpg-project/issues/1859).
Design issue and case file: [rpg-project#1932](https://github.com/KirkDiggler/rpg-project/issues/1932).
What merged, with its tags: [implementation.md](implementation.md).

This page is the law. How each piece works is on the pages it links, kept
true with the code:

- [Statuses](../../architecture/components/rulebook-dnd5e-status-effects.md):
  where a status lives, a giving, what a spell names, the courier's side.
- [The status README](../../../rulebooks/dnd5e/status/README.md): every
  author word, the four agains, worked examples, a status written in Go.
- [The leaf](../../../mechanics/effects/README.md): `Status`, `Held`,
  `Ask`, `Hear`, pools.
- [Where the conditions went](../../architecture/components/rulebook-dnd5e-conditions.md).
- [How to add a mechanic](../../how-to/add-a-mechanic.md).

## Shape

```mermaid
flowchart TD
    subgraph host[rpg-api]
        WL["a world's list<br/>id to author's words<br/>Put, Delete, Export, Import"]
    end

    subgraph site[a site's file]
        N["names a status by id<br/>a row, a state, a thing, a game, an area, a read"]
    end

    subgraph sess["rulebooks/dnd5e/session"]
        CC["CheckContent and Launch<br/>judge the names"]
        V["every verb: the world's words, by world id"]
    end

    subgraph dnd5e["rulebooks/dnd5e/status"]
        R["the rulebook's statuses<br/>Go values"]
        C["CompileStatus<br/>words to a status"]
        G["a game: rulebook + world, by id"]
    end

    subgraph leaf["mechanics/effects"]
        S["Status: pools, effects, endings"]
        H["Held: what one creature or place holds"]
    end

    subgraph res["rulebooks/dnd5e/resolution"]
        D["the doors: strike, cast, walk, turn, rest, give"]
        X["carries out steps<br/>pays costs, pauses for a choice"]
    end

    WL -->|WorldStatusRepository| V --> C --> G
    R --> G
    N --> CC
    G --> CC
    G -->|give by id, holes filled| H
    S --> H
    D -->|an event and its facts| H
    H -->|answers| D
    H -->|steps| X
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
2. `rulebooks/dnd5e/status` owns the 5e words: the kinds a `do` can be
   (`kinds.go`), the events and facts a `when` can read (`subjects.go`,
   `fact_words.go`), the rulebook's own statuses (`rulebook_*.go`), and the
   table of words an author writes (`words.go`).
3. `rulebooks/dnd5e/resolution` is the courier. It raises events, carries
   out steps, pays costs and pauses when a creature must choose. A status
   never carries out its own step. A door may be given a chooser that
   answers at once; when it pauses, the pause is the courier's frozen state
   (the remaining steps and hearings), not a re-derivation. A seated
   player's offer pauses wherever it is heard; an unseated creature's offer
   is taken by its chooser.
4. The leaf holds no state machine. A status that moves through stages is
   written as statuses that give and end one another.
5. The leaf carries its own pools. `mechanics/resources` is not part of
   this design.
6. Every call to the courier is given the game; a call with none is refused
   (`resolution.ErrNoGame`). There is one path.

### A status

7. A status is pools, effects and endings. An effect is `on`, `when`,
   `from`, `drain`, `fill`, `once_per` and `do`.
8. A `do` is a kind. A kind is an answer (it changes what a question
   returns: advantage, a bonus, resistance, what can be seen) or a step
   (the courier carries it out: give a status, ask for a save, deal damage,
   end statuses). New rules arrive as new kinds.
9. A `when` reads the event's facts and the status's own pool counts as
   they were when the event arrived. A count matches "some", "empty", an
   exact number or at-least.
10. A fact a `when` names that the event does not carry is missing. Asking
    reports "depends" with the missing fact; firing is refused with the
    status named.
11. Payment is all or nothing. An offer states what it costs; nobody is
    asked what they cannot pay; the door that takes the action pays.
12. Lifecycle is written as endings (`ends`, `ends_when_empty`,
    `once_per`), never as a pool that exists only to remember.
13. When a status ends, it says why (`Ending.Why`); the 5e reasons are the
    rulebook's named list in `status` (`rested`, `fight_ended`,
    `dropped_to_zero`, `expired`, `saved`, `save_failed`,
    `concentration_broken`, `given_<status>` and the rest).
14. A status given to several creatures by one giving shares a link.
    Everyone still holding the link hears when one leaves, with how many
    remain.
15. Asking never changes anything. The same walk answers a preview and a
    firing, so what a player is shown is what will happen.

### Given again

16. What a second giving does is one configured choice on the status, read
    through `Game.AgainOf` and `Game.RefusesGiving`: `stacks` (both count),
    `one applies` (the oldest counts), `starts over` (every copy on the
    creature ends, whoever gave it, and a fresh one starts) or `refused`
    (refused before anything is paid, told in the status's words: the
    rulebook's `refusedWords`, an author's `when_refused`, or "already
    holding <title>"). No other rule decides a repeat.
17. Two copies at one address (one id under one link) are told apart by
    what each was given with (`status.GivenKey`), on the frame, the
    sighting and the telling.

### A game's statuses

18. A game's statuses are the rulebook's and one world's list, joined by
    id. Nothing else contributes. The game ships no custom status: the
    server reads no export, and a world plays a custom status only once its
    list holds it.
19. The rulebook's statuses are Go values in the `dnd5e` module
    (`status.Rulebook()`), never saved with a game; a fix reaches every
    game. A number a rulebook status needs (a level, a modifier, a save DC,
    uses) is filled at the giving or read from the holder's sheet, never
    written into the value.
20. A world's list belongs to the world. The host stores it by world id,
    never in a game, and hands it to the session on every verb
    (`session.WorldStatusRepository`, by the world id the session saved at
    launch). An edit reaches games already running. The root compiles an
    entry the first time a verb asks for it.
21. A custom status is staged as data in a world and shared by export and
    import: rpg-api's `AuthoringService` puts, deletes, lists, exports and
    imports a world's statuses, and an export is text whose root
    `statuses:` maps each id to its words. A fix reaches another world when
    that world imports again.
22. An id the rulebook does not have is the world's. A world id may not be
    `turn`, start `group-` or end `-kept`, and may not be a rulebook id.
    Each entry's words are judged when they are written (`CheckWorld`); a
    put whose words are refused writes nothing and answers with the
    refusals.
23. A site names a status by id and writes none of its words: a line's or a
    state's `apply_status`, a thing's `give` in its `lets`, a written
    game's `give`, an area's `holds`, and the reads (`status:` in a `when`,
    `on: status_given:` and `status_ended:`). The root `statuses:` of a
    site is refused by name. The encounter carries the ids unread; the
    session's `CheckContent` and launch judge every name against the game
    (`ErrNotOnWorldList`), at the first path the site names it. They judge
    names, not words: the list is live.
24. A giving supplies what is the giving's. A relocating status sets its
    holder down at the region its giving names (`place:` on an
    `apply_status`, checked against the site's regions), never at a place
    of its own.
25. A world status that a site in the world names is not deleted (the
    host's refusal). A held world status whose entry is gone, does not
    compile, no longer fits what it was saved with, or is taken by the
    rulebook loads inert: it does nothing, blocks nobody, and its row says
    why. An id that is nobody's stays loud (`Game.Unknown`).
26. What a holder has saved against a status (pool counts, marks) names an
    effect by a stable name, never by its position.
27. A held status saves as `status.Data{ID, Link, With, Have, Marks}`. The
    giver, the link and the origin ride in `With`. On the wire a held
    status is `dnd5e:statuses:<id>`.

### Where a status came from

28. Every held status records its origin (`status.Origin`, saved in
    `With["from"]`): `ref` (a thing, feature, spell, class or monster),
    `prop`, `member`, `table` or `place`. The courier fills it in one place
    from the giving's source; the root's own doors fill it as they give.
    Nobody names themselves: a line's giving names its own creature as
    giver.
29. A spell remembers who it reached: each status its caster holds under
    the cast's link (`concentrating`, `spell_lasting`, a kept record) is
    marked with every holder the spell landed on (`status.ReachOf`). Ending
    the spell ends it for all of them, and a call that would end or count a
    link without a reached holder loaded is refused.

### What is told

30. A status given or ended is told with who gave it, what it was given
    with and, for an ending, its reason. A place's end is told with its
    reason.
31. A giver is told when their concentration ends, and nothing else. A
    kept status's ending is not told on its keeper. A keeper's record and a
    group's record are bookkeeping (`status.IsBookkeeping`): never listed
    and never told.

### Time

32. A count of rounds is the host's timer, not a pool: a giving's `Count`
    starts it and its running out is heard as `Lapsed`.
33. A count ticks on the clock its holder is on: a fight's rounds for a
    member in one, the world's rounds for anyone outside a fight
    (`Encounter.ArmStatusLapse`). Free roam is one clock, and it ticks for
    everyone on it. A fight's rounds push the world clock.
34. A spell's time is one count on its caster's clock; a rest ends it, a
    fight's end does not.

### Places

35. A place holds statuses. It is a holder beside the creatures: it hears
    events and carries steps, and it holds no sheet. A cast opens one
    (`CastArea.Place`) under the cast's link, so the caster's concentration
    and the spell's lasting hold it; it closes when its status ends, with
    that reason.
36. An author puts one in a room as an area: a site of version 5 writes
    `areas:` (`id`, `name`, `region` or `cells`, `holds`, `opens: launch |
    named`, `until: {rounds}`), opened by `open_area:` and closed by
    `close_area:`. A version 2 site names no status, so its `areas:` is
    refused by name.
37. A place's status writes `occupants` or `obscures` and no `changes`,
    `when_given` or `kept_by` (`Game.ForPlaces`); a creature's status
    writes neither. The content check refuses either given to the wrong
    holder.
38. The encounter holds a place's footprint. Who stands in a place is asked
    at the moment it matters and never stored. A place hears `Entered`,
    `Left` and `OccupantTurnStart`; in a fight it burns on entering and at
    the start of each of the occupant's turns there, and outside a fight on
    stepping in and again each world round.
39. A place's damage names whoever made it: the caster whose spell opened
    it, or the creature it came from. An area an author put in the room
    names itself (`place:<id>`).

### Senses and veils

40. What a creature sees is two answers, read through the root: its range
    (`SheetRead.SightFeet`) and its veils. A place's `Obscures{Veil}` is
    countered by a creature's `SeesThrough{Veil, Feet}`; `ReadVeils` answers
    how far each observer sees through each place, and the encounter blocks
    a sightline that crosses a place beyond that reach.
41. Senses are rulebook statuses given with their range: `darkvision`,
    `blindsight`, `blindsight_only`, `truesight`. A monster holds exactly
    the senses its stat block lists; a character holds its race's. A
    lightly obscured place gives disadvantage on noticing by sight.

### What an author writes

42. An author writes the released words and cannot invent one: `name`,
    `changes`, `maintenance`, `when_given`, `again`, `when_refused`,
    `kept_by`, `occupants`, `obscures`. The table is `status/words.go`,
    held to the README by test. `CompileStatus` turns the words into a
    status; nothing else in the engine knows them.
43. Every released word keeps its meaning. A word the shape cannot yet
    express is held back (`HeldBackWords()`), not withdrawn.
44. A giving's own duration (`until: {rounds}` on a line or a thing) is
    that giving's count, not the status's words, so two givings of one
    status end on their own counts.

### Replacement

45. Nothing is kept for backward compatibility. "It matches the old
    behaviour" is no reason for a choice; a status's godoc names each way
    it departs from the 5e text or the old code.
46. There is no conditions package, no `dnd5e/effects` and no
    `monstertraits`: a condition of the rules is a rulebook status. The
    event bus stays for listeners that are not statuses.

## Rulings

Scope names the Law section the ruling binds. R1–R9, R76–R88 and R96–R103
are the operator's. The rest were taken on his behalf by the session
driving the wave, each within this design and his to overturn on
rpg-project#1932.

| ID | status | scope | ruled by | date |
|---|---|---|---|---|
| R1: the old effects and conditions are replaced wholesale, as one wave | settled; built | Replacement | KirkDiggler | 2026-12 |
| R2: stored data is wiped at release; no saved shape is migrated | settled | the release | KirkDiggler | 2026-12-23 |
| R3: under `one applies` the oldest giving counts | settled; built | Given again | KirkDiggler | 2026-12-23 |
| R4: a missing fact is simply missing | settled; built | A status | KirkDiggler | 2026-12-23 |
| R5: the game you started is the game you play, for a site's content | narrowed by R83 to a site's content other than statuses | A game's statuses | KirkDiggler | 2026-12-23 |
| R6: a rulebook status is a rulebook thing and a fix reaches everyone | settled; built | A game's statuses | KirkDiggler | 2026-12-23 |
| R7: no state machine in the leaf | settled; built | The layers | KirkDiggler | 2026-12-23 |
| R8: a `when` sees the pool as the event arrived; an offer states its cost; the door pays; endings replace memory pools | settled; built | A status | KirkDiggler | 2026-12 |
| R9: the author's words stay and compile to the new shape | settled; built | What an author writes | KirkDiggler | 2026-12-23 |
| R10: a site id that matches a rulebook id is refused | superseded by R83 and R91 | A game's statuses | the session driving the wave | 2026-12-24 |
| R11: a condition's assertions are ported before its Go is deleted | built | Replacement | the session driving the wave | 2026-12-24 |
| R12: the rulebook's statuses are Go values, their numbers supplied at the giving | built | A game's statuses | the session driving the wave | 2026-12-24 |
| R13: statuses are named by bare id | ruled by the operator as R76 | A game's statuses | the session driving the wave | 2026-12-24 |
| R14: reserved ids (`turn`, `group-*`, `*-kept`, any rulebook id) are refused | built | A game's statuses | the session driving the wave | 2026-12-24 |
| R15: a door's path chosen per call | superseded by R29, ended by R93 | The layers | the session driving the wave | 2026-12-24 |
| R16: a pause is the courier's frozen state; a door's chooser answers without pausing | built | The layers | the session driving the wave | 2026-12-24 |
| R17: a site's statuses saved compiled at launch | superseded by R83 | A game's statuses | the session driving the wave | 2026-12-24 |
| R18: a sheet never gets a game | reversed by R66 | The layers | the session driving the wave | 2026-12-24 |
| R19: a number a status reads only from its giving fails closed when the giving lacks it | built | A status | the session driving the wave | 2026-12-24 |
| R20: `hurt` is heard once per blow; `damaged` is asked per typed component | built | A status | the session driving the wave | 2026-12-24 |
| R21: the attack order is `declares_attack`, `attack_proceeds`, `attack`, `attacked`, `other_attacked` | built | The layers | the session driving the wave | 2026-12-24 |
| R22: an offer's cost is the turn's economy (action, bonus action, reaction, movement), priced through the sheet | built | A status | the session driving the wave | 2026-12-24 |
| R23: Warding Flare and Wrath of the Storm are rulebook statuses | built | A game's statuses | the session driving the wave | 2026-12-24 |
| R24: the event bus stays for listeners that are not statuses | built | Replacement | the session driving the wave | 2026-12-24 |
| R25: `turns_halve_when_given` is held back | built (held back) | What an author writes | the session driving the wave | 2026-12-24 |
| R26: Warding Flare's and Wrath's uses live in the status's own pool, sized by the giving, resized at a long rest | superseded by [rpg-project#1964](https://github.com/KirkDiggler/rpg-project/issues/1964): the uses are a sheet pool the Light or Tempest domain's row brings, sized by the Wisdom modifier (at least 1) and filled by a long rest; the status holds no count and its offer's cost names the pool on the payer (`pool`) | A status | the session driving the wave | 2026-12-24 |
| R27: root readers with no outside caller go first, the rest after | done | Replacement | the session driving the wave | 2026-12-24 |
| R28: a sheet read out of play goes through `status.RulebookSheet`; an authored status there fails closed | built | A game's statuses | the session driving the wave | 2026-12-24 |
| R29: until the flip, a call takes the statuses path only when given a game | ended by R93 | The layers | the session driving the wave | 2026-12-24 |
| R30: one session setting switches statuses on until the flip | ended by R93 | The layers | the session driving the wave | 2026-12-24 |
| R31: the courier asks `given` before hearing it, and does not hear it when an answer stops the giving | built | A status | the session driving the wave | 2026-12-24 |
| R32: a cast's duration is one count on the caster's `spell_lasting` under the cast's link | built; amended by R104 | Time | the session driving the wave | 2026-12-24 |
| R33: Dash and extra movement stay with the turn's economy | built | The layers | the session driving the wave | 2026-12-24 |
| R34: a sheet leaves a fact it does not know unsaid | built | A status | the session driving the wave | 2026-12-24 |
| R35: `Give` refuses a `With` key nothing in the status reads | built | A game's statuses | the session driving the wave | 2026-12-24 |
| R36: the opportunity attack offers nothing when sight is unknown | built | A status | the session driving the wave | 2026-12-24 |
| R37: a sighting's key gains an opaque field | superseded by R38 | What is told | the session driving the wave | 2026-12-24 |
| R38: a sighting lists rows (`encounter.SeenStatus`: the key plus what it was given with) | built | What is told | the session driving the wave | 2026-12-24 |
| R39: what a sighting carries is `status.GivenKey` | built | Given again | the session driving the wave | 2026-12-24 |
| R40: resolution's tests run on the current encounter | done | the build | the session driving the wave | 2026-12-24 |
| R41: every roll part an outcome hands back carries a ref | built | The layers | the session driving the wave | 2026-12-24 |
| R42: no chooser means a pause, on every door | built; partly reversed by R57 | The layers | the session driving the wave | 2026-12-24 |
| R43: a check, a save and a cast's save pause at an offer; a status-asked save nested in another hearing cannot | built | The layers | the session driving the wave | 2026-12-24 |
| R44: `concentrating` names the spell it keeps up | built | A game's statuses | the session driving the wave | 2026-12-24 |
| R45: a broken concentration is recorded through one mapping of reasons | built | What is told | the session driving the wave | 2026-12-24 |
| R46: session reads one system per sheet | ended with the conditions (R93) | The layers | the session driving the wave | 2026-12-24 |
| R47: session's error text for a refused record stays as it is | built | What is told | the session driving the wave | 2026-12-24 |
| R48: the flip is trialled on its own branch first | done | the build | the session driving the wave | 2026-12-24 |
| R49: the wield reader is not wired into session; the courier asks the wield | built | The layers | the session driving the wave | 2026-12-24 |
| R50: a strike gives the attack's on-hit statuses; one save gates all of them; a cast strips its strike's on-hit parts | built | The layers | the session driving the wave | 2026-12-24 |
| R51: a gateless cast that gives only a status (Blade Ward) is allowed | built | The layers | the session driving the wave | 2026-12-24 |
| R52: no game, no giving | ended by R93 (every call has a game) | The layers | the session driving the wave | 2026-12-24 |
| R53: one source of dice per door | built | The layers | the session driving the wave | 2026-12-24 |
| R54: a frozen cast checks its link like every other frozen field | built | The layers | the session driving the wave | 2026-12-24 |
| R55: a long rest with no game over an authored status fails closed | built | A game's statuses | the session driving the wave | 2026-12-24 |
| R56: the root adds the reasons `saved` and `save_failed`; the courier carries `given_<status>` | built | A status | the session driving the wave | 2026-12-24 |
| R57: a seated player's offer inside an opportunity attack or a walk pauses | built | The layers | the session driving the wave | 2026-12-24 |
| R58: one status's sibling offers to one audience at one cost are one ask with choices | built | A status | the session driving the wave | 2026-12-24 |
| R59: a kept record's receivers are told the record's reason; a starts-over regiving remakes the record | built | What is told | the session driving the wave | 2026-12-24 |
| R60: a "next turn" count is armed by the host only outside a fight | built | Time | the session driving the wave | 2026-12-24 |
| R61: an activation whose status starts a count needs its link | built | Time | the session driving the wave | 2026-12-24 |
| R62: an ended status clears its other counts | built | Time | the session driving the wave | 2026-12-24 |
| R63: no further die is offered once a check or save passes | built | A status | the session driving the wave | 2026-12-24 |
| R64: a held status refuses a use in the rulebook's words; the row stays listed, refused | built | Given again | the session driving the wave | 2026-12-24 |
| R65: a giving is told before the ending it causes; a driven Disengage's expiry is "expired"; Wrath of the Storm is asked at the hit | built | What is told | the session driving the wave | 2026-12-24 |
| R66: the live sheet gets its game (`ReadStatusesIn`), failing closed with `ErrNotInGame` | built; option A or C asked of the operator, unanswered | The layers | the session driving the wave | 2026-12-24 |
| R67: a telling goes to its cause's audience | built | What is told | the session driving the wave | 2026-12-24 |
| R68: keeper's and group's records are bookkeeping, never listed or told | built | What is told | the session driving the wave | 2026-12-24 |
| R69: content changed after launch is refused at launch | overtaken by R83 | A game's statuses | the session driving the wave | 2026-12-24 |
| R70: a giving's own `until` is that giving's count | built | What an author writes | the session driving the wave | 2026-12-24 |
| R71: a regiving renews at every door and tells no ending of its own status | built | Given again | the session driving the wave | 2026-12-24 |
| R72: Grovel gives the rulebook's `prone` through the courier | built | The layers | the session driving the wave | 2026-12-24 |
| R73: a status's own heal sees the status just taken | built | A status | the session driving the wave | 2026-12-24 |
| R74: a thing's status words are carried by the courier; session compiles nothing | built | The layers | the session driving the wave | 2026-12-24 |
| R75: the legacy multiattack-resume tests retire at the flip | done | the build | the session driving the wave | 2026-12-24 |
| R76: a held status is `dnd5e:statuses:<id>` on the wire | settled; built | A game's statuses | KirkDiggler | 2026-12-24 |
| R77: Fog Cloud and Darkness fit the status shape | settled; Fog Cloud built, Darkness shown in tests | Places | KirkDiggler | 2026-12-24 |
| R78: a repeat is one configured choice per status; a refresh ends every copy | settled; built | Given again | KirkDiggler | 2026-12-24 |
| R79: every held status records what it came from | settled; built | Where a status came from | KirkDiggler | 2026-12-24 |
| R80: a giver is told when their concentration ends, and nothing else | settled ("fine for now"); built | What is told | KirkDiggler | 2026-12-24 |
| R81: a thing's rules come from the world; the world's list behaves like the rulebook | settled; built | A game's statuses | KirkDiggler | 2026-12-24 |
| R82: a place holds a status; a world status in use is not deleted; a held one whose entry is missing, changed or broken loads inert | settled; built | Places; A game's statuses | KirkDiggler | 2026-12-24 |
| R83: there are no site statuses; every authored status is the world's; one name is one status | settled; built | A game's statuses | KirkDiggler | 2026-12-24 |
| R84: nothing is kept for backward compatibility, and the work is not done until all of it is in | settled; built | Replacement | KirkDiggler | 2026-12-24 |
| R85: a second Guidance or Resistance is refused ("already guided"); the second caster keeps their action | settled; built | Given again | KirkDiggler | 2026-12-24 |
| R86: monsters hold exactly the senses their stat blocks list | settled; built | Senses and veils | KirkDiggler | 2026-12-24 |
| R87: a place's damage names whoever made it, or the place an author put there | settled; built | Places | KirkDiggler | 2026-12-24 |
| R88: outside a fight a place burns on stepping in and each world round; in a fight, on entering and at each turn start there | settled; built | Places | KirkDiggler | 2026-12-24 |
| R89: a second Bardic Inspiration is refused ("already inspired") | built | Given again | the session driving the wave | 2026-12-24 |
| R90: Blade Ward and Vicious Mockery are one applies; True Strike stacks; a fighting style granted twice is refused silently | built | Given again | the session driving the wave | 2026-12-24 |
| R91: an id the rulebook does not have is the world's; a world entry with a rulebook id is refused and left out | built | A game's statuses | the session driving the wave | 2026-12-24 |
| R92: a held id that is nobody's stays loud | built | A game's statuses | the session driving the wave | 2026-12-24 |
| R93: every call to the courier is given the game; the legacy path goes | built | The layers | the session driving the wave | 2026-12-24 |
| R94: tremorsense is not a status; it needs a fact about each creature perceived | taken | Senses and veils | the session driving the wave | 2026-12-24 |
| R95: two copies at one address are told apart by `GivenKey` | built | Given again | the session driving the wave | 2026-12-24 |
| R96: a spell remembers who it reached | settled; built | Where a status came from | KirkDiggler | 2026-12-25 |
| R97: thin smoke follows the rulebook: `obscures: light` gives disadvantage on noticing by sight | settled; built | Senses and veils | KirkDiggler | 2026-12-25 |
| R98: a site's list of them is `areas:`, opened and closed by `open_area:` and `close_area:` | settled; built | Places | KirkDiggler | 2026-12-25 |
| R99: a count ticks on the clock its holder is on; free roam is one clock that ticks for everyone on it | settled; built | Time | KirkDiggler | 2026-12-25 |
| R100: a fight's rounds pushing the free roam clock stands for now | settled for now; to revisit (see Open) | Time | KirkDiggler | 2026-12-25 |
| R101: the world's list is not stored in the game; the host stores it by world | settled; built | A game's statuses | KirkDiggler | 2026-12-26 |
| R102: a site's file names a status only | settled; built | A game's statuses | KirkDiggler | 2026-12-26 |
| R103: custom statuses are staged as data in a world and shared by export and import; local only for now | settled; built | A game's statuses | KirkDiggler | 2026-12-26 |
| R104: a spell's time is one count on its caster's clock; a fight's end no longer ends it; True Strike lasts until the end of the caster's next turn | built | Time | the session driving the wave | 2026-12-25 |
| R105: a version 2 site names no status, so its `areas:` is refused by name | built | Places | the session driving the wave | 2026-12-27 |

One is put to the operator and not answered: R66 (option A or C).

## Open

### Not built, or not writable today

- **A status that gives a status.** The rulebook's Go can (`Apply`); an
  author has no word for it. A world status cannot give another.
- **An item that gives a status while it is worn.** An item's grants are
  abilities offered while it is worn or owned (`magicitems.Description.Grants`);
  a thing gives a status only when used (`lets: give:`). A held status for
  as long as the item is worn has no word.
- **`turns_halve_when_given`** and the `turns` key of `ends_after_given`
  are held back from sites (R25): the leaf's pools have no halving amount.
- **The leaf's legacy composer.** `Assemble`, `Compose`, `Lifetime` and
  the `machine` package still sit in `mechanics/effects`, imported by
  nothing outside it. Their deletion is not done.
- **`status.CheckAuthored`** checks site-written status blocks, which no
  site writes now; it has no caller outside its tests.
- **Darkness** is shown to fit (R77) in tests; no spell casts it.
- **Rulebook statuses no grant gives.** `reckless_attack` (barbarian
  level 2; the feature exists, the barbarian has no level 2 grant),
  `brutal_critical` and `improved_critical` (no class grant), and
  `undead_fortitude` and `pack_tactics` (no catalog creature holds them).

### Follow-ups

- [rpg-project#1937](https://github.com/KirkDiggler/rpg-project/issues/1937): rpg-api recompiles a world's sites on every status listing and delete.
- [rpg-project#1938](https://github.com/KirkDiggler/rpg-project/issues/1938): the status check does not catch an offer cost naming an undeclared resource.
- [rpg-project#1939](https://github.com/KirkDiggler/rpg-project/issues/1939): resolution comments still describe a legacy path.
- [rpg-project#1940](https://github.com/KirkDiggler/rpg-project/issues/1940): session's restart proof cannot tell a reset count from an untouched one.
- [rpg-project#1941](https://github.com/KirkDiggler/rpg-project/issues/1941): listing characters reads the world per character.
- [rpg-project#1942](https://github.com/KirkDiggler/rpg-project/issues/1942): a friendly spell on a neutral creature starts a fight.
- [rpg-project#1943](https://github.com/KirkDiggler/rpg-project/issues/1943): fold the statuses reference site into the castle.
- [rpg-project#1927](https://github.com/KirkDiggler/rpg-project/issues/1927):
  class features and spells of levels 1 to 3. Its text asks for a JSON
  book on the prototype; on main a rulebook status is a Go value (R12),
  so the work is the section below.

### Unsettled

- **The clocks against Divinity: Original Sin** (R100): a fight as its own
  turn-based bubble while those outside keep acting. Not to be built on
  further without asking.
- **The live sheet's game, option A or C** (R66).
- **A frenzy given again**: whether the second giving leaves exhaustion.
- **Any radiant component denies Undead Fortitude**: assumed from the
  rules text.
- **The runtime/stored split** (`Character`/`Data`, `ToData`) against
  "one way to represent data": raised by the tech debt survey, not ruled.
- **A template monster** carries none of its base's statuses, and dungeon
  content cannot give a monster statuses at placement.
- **"Written, then failed" at a refused record**: tech debt.
- **A share can outlive its keeper; a structured cause on the removed row;
  a second die against an armor class; a status bound to an item needs its
  own ending.**
- **Shillelagh names one weapon**: a caster holding two eligible weapons
  must pick one; the recommendation is that the cast takes the weapon as
  its target.

## Adding a status to the rulebook

For a level 1 to 3 class feature. Every path and name here is on main.

### First, which kind of thing it is

- **Held while it lasts, or always on** (a bonus, an advantage, a
  resistance, a rule that ends): a rulebook **status**.
  - Always on from a level (Unarmored Defense, Sneak Attack, Martial
    Arts): the class's grant gives it, `classes/grant.go`,
    `Grant.Statuses` with a `StatusRef{ID, With}` at that `Level`.
  - Given when a feature is used (Rage gives `raging`): the feature in
    `features/` returns an `actions.Definition` whose `Effect` is
    `&actions.EffectProfile{To: actions.EffectSelf, Status:
    &actions.StatusGiving{ID, With}}`, and the grant lists the feature
    under `Features`.
  - Given by a spell: the spell's cast profile names it ([What a spell
    names](../../architecture/components/rulebook-dnd5e-status-effects.md#what-a-spell-names)).
- **Done once, leaving nothing held** (Second Wind heals, Action Surge
  gives an action): a **feature** in `features/` alone, no status.

### The files, for a rulebook status

All under `rulebooks/dnd5e/`.

1. `status/rulebook_<family>.go`: the Go value, and its line in the
   family's list (`martialStatuses()` and the rest), which `Rulebook()` in
   `status/rulebook.go` concatenates. The families are standard, traits,
   martial (barbarian, monk, rogue, champion), styles, spellscreature,
   spellsclocks, cleric, concentration, lasting, places, senses. A class
   with no family yet gets a new file and a new line in `Rulebook()`. The
   godoc names every departure from the 5e text.
2. `status/rulebook_test.go`: the id in the family's list
   (`rulebookMartial` and the rest). `TestTheFamiliesAreTheRulebook` fails
   until it is there. `TestTheSetIsSound`, `TestIdsAreUnique`,
   `TestEveryStatusRoundTrips`, `TestEveryEffectSaysWhatItDoes` and
   `TestEveryResourceNamedIsDeclared` then run over it unasked.
3. `refs/statuses.go`: one accessor minting `dnd5e:statuses:<id>`.
   `TestEveryRefNamesARulebookStatus` (`status/refs_are_statuses_test.go`)
   holds the two together.
4. `status/refusal.go`: a line in `refusedWords` when its again is
   `effects.Ignore` and the refusal is told ("already raging").
5. The giver: `classes/grant.go` for a grant, or the feature in
   `features/`. A feature's giving joins `features/every_giving_test.go`,
   which gives every giving the module builds through the rulebook game.

### The test pattern

A suite in `status/`, package `status_test`, beside its family
(`status/rulebook_<family>_<topic>_test.go`):

- give through a game of the family alone (`martialGame`, built by
  `status.NewGame` over `rulebookFamily(t, rulebookMartial)`), and take it
  into a `status.Held` as the courier would (`martialTake`);
- for an answer, ask: `held.Ask` of an event with its facts, then
  `status.Fill` with the holder's numbers, then the reader
  (`status.ArmorClassOf` and the rest);
- for a step or an ending, hear: `held.Hear` of an event, and assert the
  `[]effects.Gone` with its `Why`;
- refuse what is missing: `Game.Give` and `Game.Load` without a hole's
  filling, each an error;
- save and load: `status.Data` round-trips and still answers.

Then the giver's own test (`classes/grant_test.go` for a grant; the
feature's `features/<feature>_test.go`), and a sheet test in `character/`
when the answer shows on the sheet. A player-facing mechanic also owes the
cross-project acceptance evidence in the toolkit's `CLAUDE.md` and the
checklist in `rulebooks/dnd5e/character/CLAUDE.md`.

### Worked example: Unarmored Defense, barbarian level 1

- **The status.** `martialUnarmoredDefense` in
  `status/rulebook_martial.go`, listed in `martialStatuses()`: one effect,
  `unarmored`, on `ArmorClass`, when `FacetArmored` is `No` and
  `FacetShield` is `No` or the hole `$with_shield`, doing
  `Bonus{AmountFrom: "$mod"}`. Again is `effects.Ignore`. It holds no
  number: `$mod` names the ability modifier, read from the sheet when the
  armor class is asked.
- **Its name.** `refs.Statuses.UnarmoredDefense()` in `refs/statuses.go`.
- **The giver.** `getBarbarianGrants` in `classes/grant.go`, level 1:
  `Statuses: []StatusRef{{ID: refs.Statuses.UnarmoredDefense().ID, With:
  map[string]any{"mod": "con_mod", "with_shield": "yes"}}}`. The monk's
  grant gives the same status with `"wis_mod"` and `"no"`: one status, two
  givings.
- **The tests.** `status/rulebook_martial_features_test.go`:
  `TestUnarmoredDefenseReadsTheGivenModifier`,
  `TestUnarmoredDefenseAndAShield`, `TestUnarmoredDefenseInArmor`,
  `TestUnarmoredDefenseRefusesAMissingModifier`,
  `TestUnarmoredDefenseNeedsItsVariant`, `TestUnarmoredDefenseSaves`.
  `classes/grant_test.go`:
  `TestGetGrants_Barbarian_Level1UnarmoredDefense`. The sheet:
  `character/unarmored_defense_ac_test.go`.

Rage is the activated contrast: `features/rage_named_ability.go` gives
`raging` with `damage_bonus` read from the barbarian's level
(`rageDamageBonus`), and `status/rulebook_martial_raging_test.go` hears it
through turn ends, attacks and `Lapsed`.

### A class feature that is not yet a status

Danger Sense (barbarian level 2) is in no file. It is held, so it is a
status: a value in `status/rulebook_martial.go` with a `Mode` toward
advantage on `Save` when `FacetAbility` is Dexterity (as raging's
`strong` reads Strength), given by a new level 2 grant in
`getBarbarianGrants`. Its "effects you can see" and "not blinded,
deafened or incapacitated" read facts the save does not carry today. A
missing fact is a finding: a new fact word in `status/fact_words.go`, or
a new kind in `status/kinds.go`, is a change to the shape and comes back
to the operator, and the courier's half of it is its own `resolution`
pull request (one module per pull request).
