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
   carries out its own step. *(Built, 2026-12-24: a door may be given a
   chooser that answers at once (courier Q5), and when it pauses, the pause
   is the courier's frozen state: the remaining steps and hearings, not a
   re-derivation.)*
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
12. When a status ends, it says why, and the reason is a fact its own
    "ends" effects can read. *(Changed by the build: the leaf carries the
    reason as an opaque `Ending.Why`. The 5e reasons are the rulebook's own
    named list in `status` (`run_ended`, `rested`, `fight_ended`,
    `dropped_to_zero`, `expired`, `consumed`, `departed`, `recast`,
    `members_empty`, `broken` and the rest), not the four the leaf once
    named.)*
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
    compiles. *(Widened by the build: reserved ids are refused too:
    `turn`, an id starting `group-` and one ending `-kept`. `NewGame`
    refuses them again when the game is made.)*
17. The whole set is checked together: a name that no status has, a roll
    nobody hears, a hole nobody fills is a refusal with the status named.
18. The rulebook's statuses are Go values in the `dnd5e` module and are never
    saved with a game. A fix to one reaches every game. A number a
    rulebook status needs (a level, a modifier, a save DC, uses) is
    supplied at the giving or read from the holder's sheet, never written
    into the value.
19. A site's statuses are saved with the game that started with them. An
    author's later edit or removal reaches only games started afterwards.
20. What a creature has saved against a status (pool counts, marks) names an
    effect by a stable name, never by its position, because law 18 lets the
    definition change under a running game.
21. A held status saves as its id, its link, its filled holes, its pool
    counts and its marks (`status.Data{ID, Link, With, Have, Marks}`). No
    stored shape from before this design is read. *(Changed by the build:
    the link is saved, because law 13's link must survive a reload.)*

### What an author writes

22. A site author writes the released words and cannot invent one. `Compile`
    turns the words into a status in this shape; nothing else in the engine
    knows the words.
23. Every released word keeps its meaning. A word that this shape cannot yet
    express is a gap in the shape, not a word to withdraw.

### Replacement

24. `rulebooks/dnd5e/conditions`, `rulebooks/dnd5e/effects`, the legacy API of
    `mechanics/effects` and `mechanics/effects/machine` are deleted by this
    design. Nothing adapts the old shapes to the new. The event bus itself
    is not deleted: it stays this wave for listeners that are not
    statuses.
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
| R10: a site id that matches a rulebook id is refused | taken on his behalf; built (`CompileStatus`, `NewGame`) | law 16 | the session driving the wave | 2026-12-24 |
| R11: assertions are ported before a condition's Go is deleted | taken on his behalf; built (the `port-*` branches' ledgers) | law 25 | the session driving the wave | 2026-12-24 |
| R12: the rulebook's statuses are Go values, not text, with their numbers supplied at the giving | taken on his behalf; built (`status.Rulebook()`, `FillFor`) | law 18 | the session driving the wave | 2026-12-24 |
| R13: statuses are named by bare id; the ref is `dnd5e:statuses:<id>` (`status.RefOf`) | taken on his behalf; built | laws 16, 21 | the session driving the wave | 2026-12-24 |
| R14: reserved ids (`turn`, `group-*`, `*-kept`, any rulebook id) are refused | taken on his behalf; built (`3492b58c`) | law 16 | the session driving the wave | 2026-12-24 |
| R15: a door's shape is chosen per call (statuses when any participant holds one, legacy otherwise, a mixed cast refused) until the legacy path is deleted | **superseded by R29** |  law 24; session-plan.md "The root module's own flip" | the session driving the wave | 2026-12-24 |
| R16: a pause stays the courier's frozen state (`status_offer`, `PauseVersion` 5); a door's chooser answers without pausing | taken on his behalf; built (`94fb7863`) | law 3; courier-plan.md Q5 | the session driving the wave | 2026-12-24 |
| R17: session builds the game per verb and saves a site's statuses compiled, at launch | taken on his behalf; built (session `2b39af89`) | law 19; session-plan.md Q1, S1 | the session driving the wave | 2026-12-24 |
| R18: a sheet never gets a game; it exposes facts (`SheetFacts`), and readers live with callers that hold one (`ReadSheet`, `ReadWield`, the courier) | taken on his behalf; **reversed by R66** | session-plan.md "The root module's own flip" | the session driving the wave | 2026-12-24 |
| R19: a number a status reads only from its giving fails closed when the giving lacks it | taken on his behalf; built (`724bfc39`) | law 9 | the session driving the wave | 2026-12-24 |
| R20: `hurt` is heard once per blow (where steps fire); `damaged` is a question per typed component (where answers apply) | taken on his behalf; built | courier-plan.md Q2 | the session driving the wave | 2026-12-24 |
| R21: the attack order: `declares_attack` (attacker) → `attack_proceeds` (target, only if nothing stopped it) → `attack` → `attacked` → `other_attacked`, as written on `declares_attack` | taken on his behalf; built (`9456aadd`) | courier-plan.md Q3 | the session driving the wave | 2026-12-24 |
| R22: an offer's cost is the turn's real economy (`turn`: action, bonus action, reaction, movement), priced through the sheet | taken on his behalf; built | law 10; courier-plan.md Q4 | the session driving the wave | 2026-12-24 |
| R23: Warding Flare and Wrath of the Storm are rulebook statuses; the strike stops publishing its chains | taken on his behalf; built (cleric family) | courier-plan.md Q1 | the session driving the wave | 2026-12-24 |
| R24: the event bus stays this wave for listeners that are not statuses | taken on his behalf | law 24; courier-plan.md header | the session driving the wave | 2026-12-24 |
| R25: `turns_halve_when_given` is deferred (a released word the shape does not yet express) | taken on his behalf | law 23; Open below | the session driving the wave | 2026-12-24 |
| R26: Warding Flare's and Wrath's uses live only in the status's own pool, sized by the giving's `uses`, resized at a long rest; the sheet's count goes at M5 | taken on his behalf | session-plan.md F2 | the session driving the wave | 2026-12-24 |
| R27: M5 deletes only root readers with no caller outside the root module; M6 the rest | taken on his behalf | session-plan.md Q12 | the session driving the wave | 2026-12-24 |
| R28: a sheet read out of play goes through `status.RulebookSheet`; a site status there fails closed | taken on his behalf (default of F6, which stays the operator's) | session-plan.md Q11, F6 | the session driving the wave | 2026-12-24 |
| R29: until the flip, a call takes the statuses path only when it is given a game and no participant holds a condition; otherwise legacy, with statuses ignored (replaces R15's mixed-cast refusal) | taken on his behalf; built (resolution `0d09efb0`) | law 24 | the session driving the wave | 2026-12-24 |
| R30: session passes the game only when one setting (`Config.StatusesLive`) says statuses are live; off by default; removed at the flip | taken on his behalf | session-plan.md P0 | the session driving the wave | 2026-12-24 |
| R31: the courier asks `given` before hearing it, and does not hear it when an answer stops the giving | taken on his behalf; built (resolution `4ea93fd7`) | law 14 | the session driving the wave | 2026-12-24 |
| R32: a cast's duration is one count on the caster's `spell_lasting` under the cast's link, counting the caster's turn ends, ending on fight end and rests, as the old maintenance did | taken on his behalf; built (root `a8223728`, `776956e2`; resolution `b98c304d`) | law 4 | the session driving the wave | 2026-12-24 |
| R33: Dash and extra movement stay with the turn's economy; statuses say nothing about movement amounts | taken on his behalf | session-plan.md P2 | the session driving the wave | 2026-12-24 |
| R34: a sheet leaves a fact it does not know unsaid (it is missing, law 9, not false) | taken on his behalf; built (root `41249ffb`) | law 9 | the session driving the wave | 2026-12-24 |
| R35: `Give` refuses a `With` key that nothing in the status reads | taken on his behalf; built (root `5143bf48`, `de4e866b`) | law 17 | the session driving the wave | 2026-12-24 |
| R36: the opportunity attack offers nothing when sight is unknown (a departure from the old code, stated in the status's godoc) | taken on his behalf; built | law 9 | the session driving the wave | 2026-12-24 |
| R37: encounter gains one opaque field on sightings (`ConditionKey.Given`), never parsed; "encounter needs no change" no longer holds | **superseded by R38** (the field rides beside the key, not in it) | law 3 | the session driving the wave | 2026-12-24 |
| R38: a sighting's set lists rows (`SeenCondition`: the key plus what it was given with); the key and the address are unchanged | taken on his behalf; built (encounter `fae711cd`, #3138) | law 3 | the session driving the wave | 2026-12-24 |
| R39: what a sighting carries is `status.GivenKey`: the givings as canonical JSON, the link left out, the giver kept | taken on his behalf; built (root `7f15f294`) | laws 13, 21 | the session driving the wave | 2026-12-24 |
| R40: resolution's tests moved to the current encounter in their own commit (they had been 160 versions behind what session builds with) | taken on his behalf; built (resolution `1b7069ba`) | plan task 5 | the session driving the wave | 2026-12-24 |
| R41: every roll part an outcome hands back carries a ref. The sheet's bonus stays one part under the legacy ref (weapon, ability, approach), as the old path has it. A guard checks every statuses outcome against encounter's recording rules | taken on his behalf; built (resolution `99f5a7ff`) | law 14 | the session driving the wave | 2026-12-24 |
| R42: no chooser means a pause, on every door; the opportunity attack's own swing taking every offer is the one explicit exception | taken on his behalf; built (resolution `4712ca4c`, `8ae9a113`); **partly reversed by R57 (a seated player's offer inside the swing pauses)** | law 3; R16 | the session driving the wave | 2026-12-24 |
| R43: a check, a save and a cast's save pause at an offer by the strike's mechanism; a status-asked save nested inside another hearing still cannot | taken on his behalf; built (resolution `2cfac16f`) | law 3 | the session driving the wave | 2026-12-24 |
| R44: `concentrating` names the spell it keeps up (ref and name, read by the host), required on the rulebook's status only | taken on his behalf; built (root `4677cfd0`) | law 18 | the session driving the wave | 2026-12-24 |
| R45: a broken concentration is recorded in the old shape with the old reason words through one mapping; the save rides the check or break and is not told twice | taken on his behalf; built (resolution `0131d378`) | law 12 | the session driving the wave | 2026-12-24 |
| R46: session reads one system per sheet through one function; a creature holding both is read, seen and priced by its conditions | taken on his behalf; built (session `47fe0322`, `readsStatuses`) | R29 | the session driving the wave | 2026-12-24 |
| R47: session's error text for a refused record stays as it is (the detail is not appended) | taken on his behalf | session | the session driving the wave | 2026-12-24 |
| R48: the flip is trialled on its own branch (`status-flip`) before it replaces the stable root head | taken on his behalf | session-plan.md, "Before the flip commit" | the session driving the wave | 2026-12-24 |
| R49: the wield reader (`status.ReadWield`) is not wired into session; the courier asks the wield | taken on his behalf | session-plan.md P3 | the session driving the wave | 2026-12-24 |
| R50: on-hit statuses: a statuses-path strike gives the attack's `OnHitStatuses` to the target. `AttackProfile.OnHitSave` gates all of them through the one save mechanism (a made save gives nothing, a miss asks no save), and a cast strips the on-hit parts from its own strike, so one place gives. Reverses "only the cast gives" (the wolf's bite) | taken on his behalf; built (root `12609467`, resolution `aac36bca`) | law 3 | the session driving the wave | 2026-12-24 |
| R51: a gateless cast that gives only a status (Blade Ward) is allowed. Preparing its condition before the path was known refused it with an empty ref | taken on his behalf; built (resolution `c2ebe97f`) | law 3 | the session driving the wave | 2026-12-24 |
| R52: no game, no giving. A giving ability activated with no game is refused. A legacy strike whose hit gives only statuses is refused by name before its die, because the legacy strike cannot give a status and gave nothing silently. An attack that also declares a legacy on-hit gives that, as before | taken on his behalf; built (resolution `f5fb381b`) | R29 | the session driving the wave | 2026-12-24 |
| R53: one source of dice per door. On the statuses path each door installs its own roller on the courier, as the legacy path reads it, instead of the call's capability roller | taken on his behalf; built (resolution `796dd818`) | law 3 | the session driving the wave | 2026-12-24 |
| R54: a frozen statuses cast checks its link like every other frozen field. A resume with the link emptied or changed would give the rest of the cast under a link nothing keeps (`ErrBadFrozen`) | taken on his behalf; built (resolution `a9bb9039`) | R16 | the session driving the wave | 2026-12-24 |
| R55: a long rest with no game over a sheet holding a site's status fails closed, as an inconsistent call | taken on his behalf | law 9 | the session driving the wave | 2026-12-24 |
| R56: ending reasons: the root's words stay, and the root adds `saved` and `save_failed`; the courier carries `given_<status>` for an ending a giving caused; session adds no mapping of its own | taken on his behalf; built (root `1146568c`, resolution `f73336ef`, session `d12cdf35`) | law 12 | the session driving the wave | 2026-12-24 |
| R57: a seated player's offer inside an opportunity attack or a walk pauses; an unseated creature takes. The swing took every offer, so a seated player's Warding Flare was taken for them and their reaction spent without asking; legacy paused. Reverses part of R42 | taken on his behalf; built (resolution `124511f1`) | law 3; R42 | the session driving the wave | 2026-12-24 |
| R58: sibling offers are one ask with choices: one status's several payable offers to the same audience at the same cost are one ask (Wrath of the Storm: lightning or thunder), and only the chosen one is paid. A bare take is refused only where choices exist; a lone offer (Warding Flare) needs no choice | taken on his behalf; built (resolution `6f88b6ad`) | law 10 | the session driving the wave | 2026-12-24 |
| R59: a kept record's receivers are told the record's own reason, as the legacy path told a kept giving's receivers. A starts-over regiving re-arms its count, remakes the keeper's record and drops receivers outside the new set with "restarted", as the legacy restart remade the whole giving. This departs from a quirk of the old code | taken on his behalf; built (resolution `85ce0bb8`, `5351c5fe`, `324c82e4`) | laws 12, 13 | the session driving the wave | 2026-12-24 |
| R60: a "next turn" count is armed by the host only outside a fight (`Count.OutsideFight`). Armed in a fight too, a status given after its holder's turn lapsed at the round wrap before that turn | taken on his behalf; built (root `1146568c`, resolution `d2b34487`) | F4 | the session driving the wave | 2026-12-24 |
| R61: an activation whose status starts a count needs its link: with no `ApplicationID` it is refused by name before the ability's price. Resolution mints no link and drops no count | taken on his behalf; built (resolution `5507909d`) | law 13 | the session driving the wave | 2026-12-24 |
| R62: an ended status clears its other counts for the host. A status with two counts that ended on one left the other armed (Drunk) | taken on his behalf; built (resolution `a13b750b`, session `4f3bfd69`) | law 11 | the session driving the wave | 2026-12-24 |
| R63: no further die is offered once a check or save already passes, the legacy check's stop rule kept for a door's d20 test. Attacks are unchanged | taken on his behalf; built (resolution `6d63cb71`) | law 10 | the session driving the wave | 2026-12-24 |
| R64: a held status refuses a use in the rulebook's words; the row stays listed, refused, and `Activate` answers with that sentence | taken on his behalf; built (root `4c9730c5`, session `cb508917`) | law 14 | the session driving the wave | 2026-12-24 |
| R65: kept differences from the old code: a giving is told before the ending it causes; a driven Disengage's expiry is told "expired"; Wrath of the Storm is asked at the hit, before damage | taken on his behalf | law 12 | the session driving the wave | 2026-12-24 |
| R66: the live sheet gets its game (option A). `ReadStatusesIn` on `Character`, `Monster` and saved monster `Data`; runtime only, never saved. One reader per kind of creature for cannot act/move/notice/speak, slots, capacity, maximum hit points and initiative. It fails closed with `ErrNotInGame`, which is distinguishable from asleep. The courier and session each own one loader that sets it, guarded by a test that refuses a raw load elsewhere, and session's own initiative addition is removed. Reason: no rulebook status takes acting away, so a cannot-act status is always a site's, which only its game can read. Reverses R18 | taken on his behalf; built (root `d8e267ca`, `7c5dc412`, `cf184495`; resolution `0a67ada3`; session `dc4227ee`, `49d6b507`). **Asked of Kirk, unanswered: keep A or take C** | R18, R46 | the session driving the wave | 2026-12-24 |
| R67: one audience rule. A telling goes to its cause's audience and an ending goes with its cause; an ability's results ride its beat; a thing's giving is told to whoever sees the holder, as the legacy giving record does | taken on his behalf; built (session `0abef631`, `82f8f28b`, `0d707c1f`) | law 3 | the session driving the wave | 2026-12-24 |
| R68: bookkeeping records. A keeper's record and a group's record are bookkeeping (`status.IsBookkeeping`): never listed and never told, and the root's readers shown to players skip them at the source. A group name ending in the kept suffix is refused at compile, so the two kinds of record never read as each other | taken on his behalf; built (root `62fee94d`, `057bde70`, `63fbb12e`; session `fd0069e3`). **Open with Kirk: whether a kept status's ending is told on the keeper** (eight old tests pin that it is) | laws 13, 16 | the session driving the wave | 2026-12-24 |
| R69: content changed after launch is refused at launch on statuses | taken on his behalf | law 19 | the session driving the wave | 2026-12-24 |
| R70: a line's own `until` is that giving's own count, armed by session after the rules' counts; a site's statuses compile with no `until`, so two lines giving one status for different durations end on their own counts | taken on his behalf; built (session `a8463b71`, resolution `f9856ca9`) | law 19; Q2 | the session driving the wave | 2026-12-24 |
| R71: a regiving renews at every door (givings, casts, abilities, things, on-hit, applied) and tells no ending of its own status; a second Dodge under one link no longer tells "replaced" at the address the new holding is at | taken on his behalf; built (resolution `d9df9aad`, `8b3f73d2`) | law 15 | the session driving the wave | 2026-12-24 |
| R72: Grovel on statuses gives the rulebook's `prone` status through the courier; it published the legacy prone condition, which statuses never heard | taken on his behalf; built (resolution `8b3f73d2`) | law 3 | the session driving the wave | 2026-12-24 |
| R73: a status's own heal sees the status just taken: the holder's statuses are written to the sheet before the when-given heal | taken on his behalf; built (resolution `d9df9aad`) | law 14 | the session driving the wave | 2026-12-24 |
| R74: a thing's status words are carried by the courier (`ActivationOutcome.WhenGiven`, `.StartedOver`); session compiles nothing | taken on his behalf; built (resolution `d9df9aad`) | law 22 | the session driving the wave | 2026-12-24 |
| R75: the three legacy multiattack-resume tests retire at the flip, because a pause resumes only on the path that made it | taken on his behalf | session-plan.md, flip checklist | the session driving the wave | 2026-12-24 |

R1–R9 are the operator's own rulings. R10–R75 were taken on his behalf
by the session driving the wave, each within this design, and each is his
to overturn on rpg-project#1932. R50–R75 are the coordinator's decisions
of 2026-12-24 and none is his ruling; Kirk may veto any. Two are put to
him and not yet answered: R66 (keep option A or take C) and R68's
question (whether a kept status's ending is told on the keeper).

## Open

Truly open:

- **Time outside a fight.** `ends_on: next turn` and every count in rounds
  need the world's rounds as events a status hears. R10 (courier) keeps the
  host's lapse timers meanwhile.
- **`turns_halve_when_given`** (R25): a released word the shape does not
  yet express, so it is a gap under law 23, not a word to withdraw.
- **A frenzy given again**: whether the second giving leaves exhaustion.
- **Any radiant component denies Undead Fortitude** (courier Q2b):
  assumed from the rules text.
- **The runtime/stored split** (`Character`/`Data`, `ToData`) against
  "one way to represent data": raised on rpg-project#1932 by the tech debt
  survey, not ruled.
- **A sight-obscuring area on statuses.** The statuses path refuses to
  open an area that obscures sight. Darkness on statuses needs its own
  decision.
- **A template monster** carries none of its base's statuses.
- **Dungeon content cannot give a monster statuses at placement.**
- **"Written, then failed" at a refused record.** A record can be written
  and the verb then fail, in the existing landing order. This is tech
  debt, not this wave.
- **Session fixtures that build creatures by hand hold neither system.**
  After the flip they test nothing that a status does (flip checklist
  line 14).
- **Status names on the wire:** `dnd5e:statuses:<id>` against
  `dnd5e:conditions:<id>` (30 checks). Recommendation: statuses.
- **Two givers of the same max-HP status:** 33 stacked (the old code)
  against 28.
- **A kept status's ending told on the keeper** (8 checks; R68).
- **Whether a status row says what gave it** (2 checks).
- **Count labels, and what a repeat does** (4 checks).
- **An authored count also named `rounds`** is replaced by a line's
  `until` (R70).
- **A share can outlive its keeper.**
- **A structured cause on the removed row.**
- **A second die against an armor class.**
- **A status bound to an item needs its own ending.**
- **A count armed outside a fight keeps running into one** (R60).
- **The live sheet's game, option A or C** (R66: asked, unanswered).
- **The operator's calls** in session-plan.md: F1 (creatures and grants
  that should hold statuses nobody gives yet), F3 (an item's status the
  game was not launched with), F4 (the next-turn count inside a fight), F5
  (shillelagh names one weapon), F6 (a site status read out of play; a
  default is built).

Answered since this list was written:

- **A count that starts later**, and **a status that holds nothing**:
  the leaf (`982ac8d6`: counts that start later, fleeting statuses).
- **Standing answers that are not rolls**: `status.ReadSheet` (cannot,
  seen, compelled, initiative, max hit points, armor class) and
  `ReadWield`.
- **What an observer has seen**: `Show`/`Screen` kinds and `SeenFrom`;
  the preview asks what each viewer saw (R11).
- **Rules every creature has without holding them**: they are held,
  given at creation (`status.FreeReactions()`: the opportunity attack).
- **Damage rerolls and bonus dice**: the words exist (`Reroll.Weapon`,
  `NoCrit`, `Bonus.Dice`); the rolling is courier task R7.
