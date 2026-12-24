# Statuses are data: where the wave stands

This page was read off the pushed heads on 2026-12-24 (`git log
origin/main..origin/feat/<branch>`). It records state only. The plans are
`plan.md` (tasks 1–7), `courier-plan.md` (R1–R13) and `session-plan.md`
(C0–C4, S1–S7, M1–M6, A1). Nothing in the wave is merged. Every module
develops on its providers' pushed commits.

## By module

| module | branch (head) | draft PR | done | in flight | not started |
|---|---|---|---|---|---|
| design and plans | `idea/statuses-are-data` | #3134 | design, plan, courier plan, session plan | this page | `implementation.md` (after the walk) |
| leaf `mechanics/effects` | `feat/effects-leaf` (`939b2e83`) | #3135 | task 1: the leaf, pools, `HearAt`/`AskAt`, `Ending.Why`, resources sized by the giving | none | task 7's deletion of the legacy API |
| `rulebooks/dnd5e` `status` | `feat/status-kinds` (`9456aadd`) | #3136 | task 2 (kinds, game, check, rows). Task 3: the compile, merged in `61e0f0e7`, with `turns_halve_when_given` deferred (`724bfc39`). Task 4's data half: 43 statuses, `concentrating` among them (`a8e0172c`). C0 (`7cff56de`: `Find`, `FreeReactions`, `StatusNames`, `LoadHeld`, `ReadSheet`). M2 in part: `ReadSheet(held, SheetFacts)` with armor class (`4737289e`); `ReadWield` returning `[]SourcedUse` (`2ea7b412`) | none | M2's `View` and `RulebookSheet` |
| `rulebooks/dnd5e` creation | `feat/status-creation` (`7c528fe8`; it holds status-kinds up to C0, but not `4737289e`, `2ea7b412` or `9456aadd`) | none | C1 and C2, additive (`8be731ca`): creatures hold statuses beside conditions. `Character.Numbers()`/`Monster.Numbers()` and `weapons.IsMonkWeapon` (`5b366c94`). Creation uses C0 (`7c528fe8`) | none | M1's `SheetFacts()` method; M3; M5 (the flip); M6 |
| `rulebooks/dnd5e` features and casts | `feat/status-features-c3` (`e4808947`) | none | `StatusGiving.With` by id (`89230841`); C3 (`f9163475`): rage, reckless, step of the wind, bardic inspiration; C4 (`cea21d2d`): every cast | none | `combatabilities` (dodge, disengage, help, hide) and `equipment_conditions.go` (M4's rest) |
| `resolution` | `feat/resolution-status-facts` (`9e37822b`) | #3137 | R1 (facts), R2 (held door, one-flip guard), R3 and R4 (courier, d20 test, frozen status offer, `94fb7863`). `Game` on the remaining inputs (`9e37822b`) | none | |
| | `feat/courier-armor` (`e240828a`) | none | R5 (armor class without the chain) | none | |
| | `feat/courier-boundaries` (`4b276026`) | none | R10 (boundaries, rests, run end, counts). The per-call door shape, tested in all four cases (`20b0c17a`) | none | |
| | `feat/courier-preview` (`51f66cae`, on boundaries) | none | R11 (preview per call, beside the legacy one) | none | R6, R7, R8, R9, R12, R13 |
| `session` | none | none | none | none | S1–S7 |
| `encounter` | none | none | no change planned beyond session's shapes | none | none |
| rpg-api | none | none | none | none | pin bump (W1); A1, the status rows on the wire (Q8) |

The resolution work sits on four branches that have not been joined. The
three courier branches each merge `resolution-status-facts`, and
`courier-preview` also merges `courier-boundaries`. No branch has R5 and
R10 together yet.

**A drift to settle:** C3 at `f9163475` makes features give statuses
*only*: their `Activate` refuses and the five files no longer import
`conditions`. The ruling for M4 is "beside conditions until M5". Either
C3 is taken as part of the flip, or it gives the condition again until M5.

## Waiting on the operator

All are recorded in `session-plan.md` ("For the operator to rule"), and
the lead's interim decisions are on rpg-project#1932.
- **F1 (gameplay eligibility).** Zombie undead fortitude, wolf pack
  tactics, brutal critical and improved critical grants. The statuses
  work, but nothing gives them. Recommended: keep the catalog as it is
  this wave.
- **F2 (behaviour).** Warding flare and wrath uses move from the sheet's
  pools to the status pool, resized at the long rest. **Gates M5.**
- **F3 (missing data).** An item whose status the game was not launched
  with is refused when given.
- **F4 (behaviour).** The next-turn count is armed only outside a fight,
  as today.
- **F5 (gameplay eligibility).** Shillelagh names one weapon, so a caster
  holding two picks one.
- **F6 (missing data).** A site status read out of play fails closed;
  this default is built. A player would see that character's sheet fail
  to load outside a game, with an error naming the status. Inside a game
  nothing changes.
- **Q1–Q5 (courier) and Q11/Q12 (session).** Decided by the lead and open
  to overturn.
- **`design.md` "Open".**
  - Built work now answers most of the list, but `design.md` has not been
    updated: a count that starts later (leaf `982ac8d6`), a status that
    holds nothing (fleeting, `982ac8d6`), standing answers that are not
    rolls (`ReadSheet`), what an observer has seen (`SeenFrom`, the
    preview's sightings), rules every creature has (`FreeReactions`), and
    damage rerolls and bonus dice (owed by R7).
  - Still open: time outside a fight (R10 keeps the host's timers) and a
    frenzy given again (exhaustion).

## The next two milestones

**W0: a created fighter strikes a catalog skeleton.** This is a
resolution test, run on statuses only, with no flip.
- Still needs:
  - **R6** (the attack roll) and **R7** (damage), both not started;
  - one branch joining R1–R5 with them;
  - a resolution pin of a creation head (`7c528fe8` or later) so the
    test can finalize the fighter and take the catalog skeleton.
    Resolution pins `aaa03778` today, and that creation head must
    first merge status-kinds' `2ea7b412` (`ReadWield`, which R6 uses);
  - the test itself, with its `statusesOnly` helper.
- Does not need M1: R6 and R7 can read `Numbers()`, which is built.

**W1: the same fight live on :3030.** Create a fighter in the web, enter a
site, and attack a skeleton beside you, with nobody leaving reach.
- Still needs, everything above plus:
  - toolkit root: M1, M4's rest, **M5** (the flip, gated on F2 and its
    checklist);
  - resolution: **R12**, R10 joined in, and a bump to M5's head;
  - session: **S1, S3, S4**, none started, then a bump to M5;
  - rpg-api: a pin bump;
  - a check of whether the web's action menu previews through
    resolution (if so, R11, which is built, joins).
- Not needed for W1: A1, M3, R4's live offers, S2, S5, S6. Until A1
  lands, the sheet shows no statuses.
