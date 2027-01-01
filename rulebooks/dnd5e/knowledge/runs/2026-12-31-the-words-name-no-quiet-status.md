# Run — 2026-12-31 — a status's words name no quiet status

This run repairs a leak that review 6579653265 on [rpg-toolkit#3294](https://github.com/KirkDiggler/rpg-toolkit/pull/3294) found in the rulebook. It is part of [rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066) and story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It starts from `main` at [`bc52e7ae8`](https://github.com/KirkDiggler/rpg-toolkit/commit/bc52e7ae8) and touches the `rulebooks/dnd5e` module only (`status`, and its README and run records).

## The leak

`Game.SayGiven("hunting")` said "2 to the damage the holder deals, only against a target under hunted". Those are the words shown to a holder or a giver of a status that is told. They named the authored quiet mark `hunted` by its id. The words-table labels fill `{value}` with the id as written in four places, and each can name a quiet status:

- `target_holds`
- `ends_when_given`
- `turns_halve_when_given` / `rounds_halve_when_given`
- `ends_after_given`'s `status`

## Shipped

- **A word whose value is a status's id is marked so in the table** (`entry.names`). `Say` says it with a game (`Game.statusInWords`), under the leak guard `holdsWords` keeps for the fact words. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
  - A status the game has that is told is named by its title as the game has it, a world author's name included: "only against a target under Marked by the Hunt", "under Poisoned".
  - A quiet status (`Game.Quiet`) is said as "only when something about the target you are not shown is so", or "… is given something you are not shown".
  - A status the game does not have is named by nothing: "a status this asks about", "a status this names".
- **`SayInput.Game`.** `Game.SayGiven` passes its own game. `Say` with no game says the words with the rulebook's game, as `WhyInWords` does. A world status is not in that game, so it is unnamed there, told or not. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **README:** "A mark no player is told of" says how the words name statuses. It also gives review 6579653265's note for authors: quiet hides a mark from sheets and words, not from what it does. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **Run record corrections**, in [2026-12-31-the-target-holds-any-status](2026-12-31-the-target-holds-any-status.md):
  - The "every door" table missed this door.
  - A sighting of a copy whose entry is gone needs session to filter by `QuietHeld` (review m1).

## The family, hunted

| Door that renders a status into words | A quiet id |
|---|---|
| `Say` / `SayGiven`, the four words above | fixed here |
| `WhyInWords`, with or without a game (`target_holds` facts) | already guarded (`holdsWords`) |
| `Rows`, `View` | already guarded: no row, and a row's `Detail` is the status's own, which a compiled world status leaves empty |
| `EndedWords`, `RefusesGiving`, `StatusNames` | already guarded (rpg-toolkit#3289) |
| offer labels | none: an authored status writes no offer, and a quiet status's offer is refused by `Decode` |
| `SayDo` (`Apply`, `End`) | names the status by its id: a place's marker and a group's record. Found, below |

## Decided

- **`Say` with no game names no world status.** Before, an author's preview (rpg-api's authoring `SayStatus`, which calls `Say` with no game) showed the id as written: "ends when its holder is given kathys-blessing". Now it shows "a status this names". The preview gets its names back when the authoring orchestrator passes a game built with the site's list (`SayInput.Game`). That is a consumer note for rpg-api. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **Existing tests:** seven expectations of a world id as written ("given coffee", "given kathys-blessing") now read "given a status this names", because they say the words with no game. `TestSayUsesOnlyTheTablesLabels` allows the three name forms.

## Found

- **`SayDo` names a status by its id** for `Apply` and `End` ("gives burning-floor-touched to occupant"). Resolution puts it in a refusal's `Step` (`courier_carry.go`) and in a used rider's `Step` (`strike_status.go`). A quiet status's own refusal is blanked there (rpg-toolkit#3294).
  - Told statuses whose steps give a quiet one do exist: a place's "touches on" step gives its marker (`compile_status.go`), and a grouped status's giving step gives its group record.
  - So a refused step of theirs would name the quiet id in `Step`. I did not prove that a door reaches that refusal.
  - Fixing it needs `SayDo` said with a game, and resolution's callers to use it. It is not done here, because the change reaches resolution. ([rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066))
- **Resolution's run record still holds two notes the review corrected:**
  - m3: "a second giving is refused before it is made" (a place marker given again reaches Ignore).
  - m4: "none does today" (the place marker's steps are sourced, titled by the place).

  They live in `resolution/knowledge/runs/2026-12-31-the-target-holds-reaches-the-strike.md` and are left for a resolution PR.

## Evidence

- The new suite (`say_names_statuses_test.go`, six tests) failed first against the old words, before any code. The fixtures are the authored Hunting with its quiet Hunted, a told Marked by the Hunt, Warded and Counted (endings, halvings and a wait naming both marks), and Opportunist (rulebook poisoned).
- Mutants: 9 tried, 9 killed. They covered:
  - each `statusInWords` branch said with the id;
  - `Say` ignoring its game;
  - `SayGiven` not passing its game;
  - the nested word losing `names`;
  - the `names` check skipped.
- Gates: `go test -race ./...`, `golangci-lint`, `go fmt`, `go mod tidy` in `rulebooks/dnd5e`.
