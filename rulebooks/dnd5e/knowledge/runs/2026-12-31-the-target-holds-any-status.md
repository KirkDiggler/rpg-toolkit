# Run — 2026-12-31 — a when asks whether the target holds any status, and a status may be quiet

This run builds the rulebook half of Kirk's ruling on Picture 3 ([the ruling](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8264915302), [the picture](https://github.com/KirkDiggler/rpg-project/issues/2066#issuecomment-8263809216)). It is part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), starts from `main` at [`0ed1978b2`](https://github.com/KirkDiggler/rpg-toolkit/commit/0ed1978b2), and touches the `rulebooks/dnd5e` module only (`status`, plus doc links and two test calls in `character`).

## Shipped

- **`target_holds`, for any status id.** ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
  - The facet is `status.TargetHolds(id)`, written `target_holds:<id>` in a status, with the value `yes` or `no`. An author writes `when: {target_holds: <id>}` on an advantage or disadvantage on attacks, or on damage.
  - `Game.AsksHolding()` collects every id the game's statuses ask: the rulebook's, and each world entry, compiled.
  - `status.TargetHoldsFacts(asked, target)` gives a yes or a no for every asked id. The held list is complete, so a no is a real no, never "depends".
- **The three bespoke facets are deleted:** `target_surprised`, `target_yet_to_act` and `target_marked`, with their words. A status naming one is refused as an unknown fact. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **The quiet status.** ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
  - A status declares `"told": "never"` beside itself, as `refused` is written.
  - `Game.Quiet(id)` is the one place that reads it. `IsBookkeeping` (which decided by the shape of the id) is deleted, and so is `shown`.
  - `View` and `Rows` are now methods of `Game`, so they can ask.
  - The compiler's records (a keeper's record, a group's record, a place's marker) declare `told: never`. So does `yet_to_act`, through `untoldStatuses`.
  - An author writes `told: never` on a mark.
- **The leak guard for words.** A row's words name the target's status only when the attacker's sheet would show it ([`holdsWords`](../../status/target_holds.go)). ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **`told` and `target_holds` are released words.** The README table and `testdata/released_words.json` list them. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))

## Decided

- **"Would show", today.** A sheet lists every status its holder holds, to every reader, except a quiet one. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
  - `Game.WhyInWords` says the words with the game, and a moment's rows (`Game.Rows`) are said that way. A status the game has and is not quiet is named by its title as the game has it, a world status's author's name included ("The target is under Blessed by the King"). A quiet one is said as "something about the target you are not shown".
  - `WhyInWords` with no game is said with the rulebook's game. A world status is not in it, so the words say "a status this asks about", unnamed. That is true whether or not a sheet shows the status (review m1: the first head said "not shown" there, which was false for a status the sheet lists).
  - Deferred: a sheet that shows a status to one reader and not another (a veil, testimony). That would make "would show" depend on who is reading.
- **A quiet status answers nothing.** `Decode` refuses an answer kind on a status told `never`, and the compiler refuses `told: never` beside changes. An answer changes a roll or a sheet, and a quiet status would leave no row to say why. Because of this guarantee, a sheet read no longer needs to leave quiet statuses out (`askSheet`). ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **An id the game does not have.**
  - It is quiet only when it has the reserved name of a record whose world entry has left the list. Only the compiler writes those names, and it always declares them `never`, so the name is all that is left of the declaration.
  - Any other unknown id is told, as gone. The dump below holds both cases.

  ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **Where the asked id is checked.** An id no status defines is refused where the whole list is read: `CheckAuthored`, `CheckWorld` and `Game.Check`, which now checks every entry of a world game's list too (review m2: the first head's world game checked the rulebook alone). That is the load, never the strike. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
  - The compile alone does not refuse it (`checkAsking(…, false)`). The compile reads against the rulebook, and a world status may ask about another world status (hunting asks for hunted).

## The stall family, per facet

- **Today only `target_holds` is checked on both counts:** the id it asks about, and the events it may be asked on. A when that asks `target_holds` on an event with no target is refused as the status is read (`carriesTargetHolds`). These events have a target:
  - attack, declares_attack, attacked, attack_proceeds, hit, other_attacked;
  - damage, damaged, hurt, dropped_to_zero.
- **What it would take for every facet:**
  - one table of event → facets carried, owned by the rulebook;
  - `Decode` refusing a when that asks a facet on an event that does not carry it;
  - a test in resolution, for each event maker, that it fills exactly what the table says.

  `askedWith` already does this for the sheet questions. The attack facets have no such table.

## Telling: main against head

A probe dumped `listed` and `told` for every rulebook status and for everything the fixtures compile to (the tune, with its kept record and group, the burning floor and its marker, smoke and drunk). It also dumped four ids no game has: `gone-status`, `gone-kept`, `group-gone` and `gone-touched`. The probe was deleted afterwards. Each side had 74 lines, and they differ in exactly one:

```
< yet_to_act listed=true told=true
> yet_to_act listed=false told=false
```

## Evidence

- Mutants: 21 tried, 21 killed. One survived its first run: `Rows` with no quiet filter lived, because a quiet mark has no effects to give a row. The test now passes a `Gone` for the mark (its ending row) and a control row for a status that is told. Then the mutant died.
- Consumer probes, with `rulebooks/dnd5e` replaced by this tree (`go.mod` restored afterwards). These are the next piece's work:
  - **resolution:**
    - `courier.go:311` and `:957`: `status.IsBookkeeping`;
    - `inform_statuses.go:630`: `status.Rows`;
    - `status_facts_test.go:171`, `:196`, `:346`, `:396` and `:425`: `status.FacetTargetMarked`.

    With those patched in the probe (Quiet asked of the rulebook's game, and the facet dropped from `absent`), every resolution test passed except `TestOfferPoolCostSuite`, which fails with "Chain mail needs Heavy Armor proficiency". It fails the same way with `main`'s own `rulebooks/dnd5e` replaced in, so it is not this change.
  - **session:**
    - `land.go:151`, `sheets.go:541`, `status_landing.go:65` and `status_ref_reads_internal_test.go:56`: `status.IsBookkeeping`;
    - `sheets.go:588`: `status.View`.

    Session's pinned resolution also fails, at `courier.go:193` and `:772` (`IsBookkeeping`) and at `inform_statuses.go:630` (`Rows`).
  - Unrelated to this change: with resolution `main` replaced into session, session also stops on `SpeedFeet`, `EquipmentCategories` and `ActionRefusal.Reason`. That is session's pin lagging `main`.

- **Integration: ask the world's game.** That probe patch was wrong for play (review m3). An authored mark is quiet only on the game that has the world's list: `RulebookGame().Quiet("hunted")` is false, so a consumer asking the rulebook's game would tell every authored mark as gone. Resolution's and session's doors must ask `Quiet`, `View`, `Rows` and `WhyInWords` of the game built with the world's list. `TestOnlyTheWorldGameKnowsAnAuthoredMarkIsQuiet` shows the difference.

## Review round (b6971add5)

- **I1: a refused second giving named a quiet status.** "already holding Yet to Act", and an author's `when_refused` beside `told: never`. Fixed at the cause:
  - `Game.RefusesGiving` still refuses, because the door must take no price for a giving its holder would ignore. Its words are now `QuietRefusalWords` ("it cannot be given now"), which name nothing, for a quiet status that refuses (by its own again, or as a held status that stops the giving). A host or a log tells a quiet refusal apart by those words.
  - `when_refused` beside `told: never` is refused by the compiler, and `refused` beside `told: never` by `Decode`.
- **The rest of the family, every door in `status` that puts a status's title or id into words:**

  | Door | A quiet status |
  |---|---|
  | `RefusesGiving` | `QuietRefusalWords` |
  | `EndedWords` | refused, with `ErrQuiet`. A host asks `Quiet` first. A status ended by a quiet giving is worded by the reason's line, without the name. |
  | `SayGiven` | refused, with `ErrQuiet` |
  | `StatusNames` | left out |
  | `WhyInWords` (`target_holds`) | "something you are not shown" |
  | `View`, `Rows` | no row |
  | `Holdable` ("cannot be held") | none by construction: Holdable refuses only an answer on a sheet question, and a quiet status answers nothing |
  | an offer | `Decode` refuses an offer on a quiet status (it shows its label and words) |
  | a save prompt | the compiler refuses `save_when` beside `told: never`; the place marker's save is the place's own, which is told |
  | a strike rider's Refused | resolution's, worded through Holdable: none, as above |

  ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **Mutants for the round:** 13 tried, 13 killed.
- **For Kirk:** `target_marked` meant the target bears the HOLDER's OWN mark. `target_holds` asks whether it holds the id from anyone, so Hunter's Mark, Hex and every "your mark" bonus cannot be said with it yet. They need a narrowing by giver later (`target_holds` of a status given by the holder). Nothing used the facet, and no mark exists yet. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))

## Found

- **Attack and Damage are also asked at wield with no target** (resolution `wield_bonus.go`, `heldRollEvent`). There `target_holds` has no target to read. Resolution's fill must say what that moment carries; leaving the facet out would make an asking status depend there. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **A held copy saved before this change carries nothing new.** Quiet is read from the game's live template by id, never from the copy, so a saved kept record stays quiet. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))

## Mistaken

- **The new tests passed on their first run.** They could not run on `main` at all, because the API they call is new, so they never failed in the usual sense. The mutants are what show each one can fail. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
