# Statuses are data

A creature holds statuses. A status is pools, effects and the rules that end
it. Every rule the D&D 5e rulebook runs while something is held (rage, bless,
poisoned, a site's "Drunk") is one of these, written as data.

Story: [rpg-project#1859](https://github.com/KirkDiggler/rpg-project/issues/1859).
Design issue and case file: [rpg-project#1932](https://github.com/KirkDiggler/rpg-project/issues/1932).
The shape was worked out on the bench at `prototypes/effects` on the branch
`prototype/effects`.

## Shape

```mermaid
flowchart TD
    subgraph author[What is written]
        W["a site's words<br/>changes, maintenance,<br/>when_given, again, kept_by"]
        R["the rulebook's statuses<br/>Go values"]
    end

    subgraph dnd5e["rulebooks/dnd5e/status"]
        C[Compile: words to statuses]
        K["the 5e kinds<br/>answers and steps"]
        T["a game's statuses<br/>rulebook + site, by id"]
    end

    subgraph leaf["mechanics/effects"]
        S["Status: pools, effects, endings"]
        H["Held: what one creature holds"]
        A["Ask: what applies, and why"]
        F["Hear: what fires, what ends"]
    end

    subgraph res["rulebooks/dnd5e/resolution"]
        D["the doors: strike, cast, turn, give"]
        X["carries out steps<br/>pays costs, pauses for a choice"]
    end

    W --> C --> T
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
   table of words a site author writes.
3. `rulebooks/dnd5e/resolution` is the courier. It raises events, carries out
   steps, pays costs and pauses when a creature must choose. A status never
   carries out its own step.
4. The leaf holds no state machine. A status that moves through stages is
   written as statuses that give and end one another.
5. The leaf carries its own pools. `mechanics/resources` is not part of this
   design and does not change.

### A status

6. A status is pools, effects and endings. An effect is `on`, `when`, `from`,
   `drain`, `fill`, `once_per` and `do`.
7. A `do` is a kind. A kind is an answer (it changes what a question returns:
   advantage, a bonus, resistance) or a step (the courier carries it out: give
   a status, ask for a save, deal damage). New rules arrive as new kinds.
8. A `when` reads the event's facts and the status's own pool counts as they
   were when the event arrived. A count matches "some", "empty", an exact
   number or at-least.
9. A fact a `when` names that the event does not carry is missing. The effect
   neither applies nor is skipped silently: asking reports "depends" with the
   missing fact, and firing is refused with the status named.
10. Payment is all or nothing. An offer states what it costs; nobody is asked
    what they cannot pay; the door that takes the action pays.
11. Lifecycle is written as endings (`ends`, `ends_when_empty`, `once_per`),
    never as a pool that exists only to remember.
12. When a status ends, it says why (emptied, by rule, ended by another,
    replaced), and the reason is a fact its own "ends" effects can read.
13. A status given to several creatures by one giving shares a link. Everyone
    still holding the link hears when one leaves, with how many remain.
14. Asking never changes anything. The same walk answers a preview and a
    firing, so what a player is shown is what will happen.

### Given again

15. A status says what a second giving does: replace, stack, overlap, or
    ignore. Under overlap every giving is held and the oldest does the work
    until it ends.

### A game's statuses

16. A game's statuses are the rulebook's and the site's, joined by id. A site
    status whose id is a rulebook status's id is refused when the site
    compiles.
17. The whole set is checked together: a name that no status has, a roll
    nobody hears, a hole nobody fills is a refusal with the status named.
18. The rulebook's statuses are Go values in the `dnd5e` module and are never
    saved with a game. A fix to one reaches every game.
19. A site's statuses are saved with the game that started with them. An
    author's later edit or removal reaches only games started afterwards.
20. What a creature has saved against a status (pool counts, marks) names an
    effect by a stable name, never by its position, because law 18 lets the
    definition change under a running game.
21. A held status saves as its id, its filled holes, its pool counts and its
    marks. No stored shape from before this design is read.

### What an author writes

22. A site author writes the released words and cannot invent one. `Compile`
    turns the words into a status in this shape; nothing else in the engine
    knows the words.
23. Every released word keeps its meaning. A word that this shape cannot yet
    express is a gap in the shape, not a word to withdraw.

### Replacement

24. `rulebooks/dnd5e/conditions`, `rulebooks/dnd5e/effects`, the legacy API of
    `mechanics/effects` and `mechanics/effects/machine` are deleted by this
    design. Nothing adapts the old shapes to the new.
25. A condition's Go is deleted only after its existing assertions pass
    against its data.

## Rulings

| ID | status | scope | ruled by | date |
|---|---|---|---|---|
| R1: the old effects and conditions are replaced wholesale, as one wave | settled | this design | KirkDiggler | 2026-12 |
| R2: stored data is wiped at release; no saved shape is migrated | settled | the release | KirkDiggler | 2026-12-23 |
| R3: under overlap the oldest giving applies | settled | law 15 | KirkDiggler | 2026-12-23 |
| R4: a missing fact is simply missing | settled | law 9 | KirkDiggler | 2026-12-23 |
| R5: the game you started is the game you play, for a site's content | settled | law 19 | KirkDiggler | 2026-12-23 |
| R6: a rulebook status is a rulebook thing and a fix reaches everyone | settled | law 18 | KirkDiggler | 2026-12-23 |
| R7: no state machine in the leaf | settled | law 4 | KirkDiggler | 2026-12-23 |
| R8: a `when` sees the pool as the event arrived; an offer states its cost; the door pays; endings replace memory pools | settled | laws 8, 10, 11 | KirkDiggler | 2026-12 |
| R9: the author's words stay and compile to the new shape | settled | laws 22, 23 | KirkDiggler | 2026-12-23 |
| R10: a site id that matches a rulebook id is refused | open — assumed, on rpg-project#1932 | law 16 | | |
| R11: assertions are ported before a condition's Go is deleted | open — assumed, on rpg-project#1932 | law 25 | | |
| R12: the rulebook's statuses are Go values, not text | open — assumed, on rpg-project#1932 | law 18 | | |

## Open

- **A count that starts later.** `ends_after_given` begins counting when
  another status is given. A pool that starts empty ends its status at once.
- **A status that holds nothing.** It is given, does its acts and is never
  held.
- **Time outside a fight.** `ends_on: next turn` and every count in rounds
  need the world's rounds as events a status hears.
- **Standing answers that are not rolls.** `cannot`, a changed sheet number,
  what a body does and what is drawn on it are asked for by the sheet and the
  screen, not by a d20 test.
- **What an observer has seen.** A status as its holder knows it against a
  status as another creature sees it.
- **Rules every creature has without holding them.**
- **A frenzy given again**: whether the second giving leaves exhaustion.
- **Damage rerolls and bonus dice** are reported by the bench and not rolled.
