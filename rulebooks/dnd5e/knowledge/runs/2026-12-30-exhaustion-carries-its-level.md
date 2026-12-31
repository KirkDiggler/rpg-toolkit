# Run — 2026-12-30 — Classes to level 3 S17 exhaustion is a status that carries its level

Slices [rpg-project#1991](https://github.com/KirkDiggler/rpg-project/issues/1991) and [rpg-project#1998](https://github.com/KirkDiggler/rpg-project/issues/1998) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). First base: `rpg-toolkit` `main` at [`6f535276e`](https://github.com/KirkDiggler/rpg-toolkit/commit/6f535276e); reworked on `main` at [`559cda299`](https://github.com/KirkDiggler/rpg-toolkit/commit/559cda299), which carries `mechanics/effects/v0.10.2`'s `Deepen`.

## Shipped

- `refs.Statuses.Exhaustion()` (id `exhaustion`) and the rulebook status `exhaustion` in `status/rulebook_exhaustion.go`, its own family in `Rulebook()` after the standard conditions. It is one status with a `level` resource (Max 6, starting 1), `Again: deepen`, `Deepens: {level, 1}` and `EndsWhenEmpty: [level]`, and it has no effect on `Given` — [rpg-project#1998](https://github.com/KirkDiggler/rpg-project/issues/1998).
- Levels applied:
  - level 1: disadvantage on checks;
  - level 3 (`level: "3+"`): disadvantage on attacks and saves;
  - level 5 (`level: "5+"`): `Cannot CanMove`.

  A long rest lowers the level by one, and at 1 it ends exhaustion, `rested`. A short rest leaves it. Another status draining the level to 0 ends it `emptied` — [rpg-project#1991](https://github.com/KirkDiggler/rpg-project/issues/1991).
- `mechanics/effects` is pinned at v0.10.2. The written form reads and writes `"deepens": {"resource", "by"}`, so `Encode`, `NewGame` and `CompileStatus` keep it. `heldOnce` counts a deepening status as held once. `RefusesGiving` and `AgainOf` document deepen — [rpg-project#1998](https://github.com/KirkDiggler/rpg-project/issues/1998).
- Gaps, named in `docs/status.md` and in the status's doc comment:
  - level 2's speed halved, [rpg-toolkit#3175](https://github.com/KirkDiggler/rpg-toolkit/issues/3175);
  - level 4's hit point maximum halved, [rpg-toolkit#3176](https://github.com/KirkDiggler/rpg-toolkit/issues/3176);
  - level 6's death, [rpg-toolkit#3177](https://github.com/KirkDiggler/rpg-toolkit/issues/3177);
  - initiative is not asked as a check, [rpg-toolkit#3189](https://github.com/KirkDiggler/rpg-toolkit/issues/3189);
  - each link's share of a deepened count, [rpg-project#1999](https://github.com/KirkDiggler/rpg-project/issues/1999) (its open home; #1997 is closed);
  - at speed 0 a creature cannot stand up from prone, but standing up asks no movement question yet, so a level 5 creature can still stand, [rpg-toolkit#3175](https://github.com/KirkDiggler/rpg-toolkit/issues/3175).

## Decided

- Every exhaustion test names its door, and every door it names is one of this module's: `Held.Take`, `Held.Hear`, `Held.Leave`, `Game.LoadHeld`, `ToData` with `Game.Load`, `Encode`/`Decode`/`NewGame`, and `Game.RefusesGiving`. The doors that give a status in play are resolution's (GiveStatus, casts, failed saves, activations, the courier's apply step) and session's. They are proved in [rpg-project#1999](https://github.com/KirkDiggler/rpg-project/issues/1999) and [#2000](https://github.com/KirkDiggler/rpg-project/issues/2000), not here.
- A long rest at level 1 ends exhaustion `rested`, through an ending `{On: long_rest, When: {level: "1"}}` beside the drain. An ending is judged on the counts before the event's drain, and its reason wins over `emptied` — [held.go at base](https://github.com/KirkDiggler/rpg-toolkit/blob/6f535276e/mechanics/effects/held.go#L98-L107).
- Exhaustion is its own family (`exhaustionStatuses`), so its level rule and its gaps sit in one file.
- Release rule: once this merges, a rulebook tag exists in which exhaustion deepens at the leaf but resolution's doors do not handle the word. Resolution, session and the server pin this tag only together with rpg-project#1999. The pin rule of [rpg-project#1986](https://github.com/KirkDiggler/rpg-project/issues/1986) is satisfied: rpg-toolkit#3188 merged.

## Found

- Measured on a throwaway re-pin of `resolution` to this branch (a local `replace`, restored, nothing committed), giving exhaustion to the hero through `GiveStatus`:
  - The first giving holds it at level 1.
  - A second giving under a new application id fails loudly. It does not silently record a giving: `resolution: a held status's asking and hearing disagree: hero takes exhaustion: exhaustion ended and nothing says why` (`ErrAskHearDisagree`). The courier's `attribute` does not find the given copy among what is held after the leaf deepens the held one. A third giving fails the same way.
  - A second giving under the same application id answers `AlreadyHeld`, with nothing given.
  - The courier's apply step shares `take`, so it shares the failure.
- `status.Cancel` of no modes is `normal`, not empty, so "a save answers nothing" is asserted as no `Mode` among the answers.
- The frenzy fixtures in `status/kinds_data_test.go` give a test-only `exhaustion` with `again: stack` in a site game; unchanged.
- Mutants, each tried on the working tree and restored, all killed:
  - Decode drops `deepens`, or Encode drops it: the decode round-trip tests, `TestCompileStatusCastleSuite`, and the exhaustion counts all fail.
  - `heldOnce` skips Deepen: `TestHeldOnceRefusesTwoExhaustions` fails.
  - The `Given` fill is kept beside the word: `TestExhaustionHasNoGivenEffect` fails.
  - `EndsWhenEmpty` is dropped: `TestExhaustionEndsEmptiedWhenDrainedByAnotherStatus` fails.
  - Back to `Ignore`: eight exhaustion tests fail.
  - `"3+"` becomes `"2+"`, or `"5+"` becomes `"4+"`: killed.

## Mistaken

- The first version (rpg-toolkit#3179 at `baed8a749`) claimed "E0 needed no new word": `Again: ignore` plus an effect on `Given` that fills the level. Its tests drove the courier's order by hand (they asked Given, heard Given, then took). That order skips `Game.RefusesGiving`, which every door a player chooses asks first. A held `ignore` status is refused there, so through every real door a second giving added no level. The review caught it. The cause was a test acting out another module's order. The fix is the leaf word `Deepen` (rpg-project#1997) and tests that only cross this module's own doors.
- The rework's gates were reported green while CI was still running, and CI then failed at `2faedc40a`. `go.sum` still carried the two `mechanics/effects` v0.10.1 lines after `go get` to v0.10.2, and CI's `go mod tidy` followed by its modification check refused the tree. The local gates (test, lint, fmt) never ran tidy. The check that catches it locally is the one CI runs: `go fmt ./... && go mod tidy && git status --porcelain` from the module directory, which must come back empty before reporting. CI is reported only once it has finished.
- The first draft of the tests asserted "answers nothing" with `rollMode(...)` empty, but `Cancel` of no modes is `normal`.
