# Run — 2026-11-29 — status words S6c a site may write a status that is only what it does when given

Slice [rpg-project#1312](https://github.com/KirkDiggler/rpg-project/issues/1312) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`94edf6d2`](https://github.com/KirkDiggler/rpg-toolkit/commit/94edf6d2).

## Shipped

- The shape judge in `dungeonspec/statuses.go` agrees with the rules: a status with no `changes` and a `when_given` is accepted and carried in the author's words; with neither it is refused once at `changes`; `maintenance` and `again` on it are each refused — [rpg-project#1312](https://github.com/KirkDiggler/rpg-project/issues/1312).
- Production files changed: 1, `rulebooks/dnd5e/encounter/dungeonspec/statuses.go` — [rpg-project#1312](https://github.com/KirkDiggler/rpg-project/issues/1312).

## Decided

- A status is "holding something" when the key `changes` is written, whatever its value, so `changes: []` keeps today's sentence — [issue Design 1](https://github.com/KirkDiggler/rpg-project/issues/1312).
- The shape judge checks no word inside `when_given`; `apply_status` on a row is unchanged — [issue Design 3](https://github.com/KirkDiggler/rpg-project/issues/1312).
- An `until` on a row that gives a status holding nothing is not refused here; the rules refuse it when the session compiles the status — [issue Design 3](https://github.com/KirkDiggler/rpg-project/issues/1312).

## Found

- F1 holds: four lines at `statuses.go` `:74`, `:104`, `:109`, `:113`; F2 holds: nothing else reads a status's words; F4 holds: the module has no `rulebooks/dnd5e` dependency (prints 0); F5 holds: build, vet and tests passed before any change — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1312#issuecomment-7246960647).
- F3: only `dungeonspec/status_test.go` pins the sentences (`:126` `:128` `:130` `:132` `:134` `:136` `:142`), in no other module; `TestDungeonspec_AStatusIsRefusedWhereItIsWrong` asserts through `requireExactDefect` (`require.Contains`), so its expected refusal is one among those reported — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1312#issuecomment-7246960647).
- Edited test: `status_test.go` case "a status with no changes", sentence from `a status needs changes as a non-empty list: what the status changes` to `a status needs changes, when_given, or both: what it changes while held, or what it does when given` — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1312#issuecomment-7246960647).
- Proof (a), `maintenance` accepted on a status with no changes: `TestDungeonspec_AStatusWithNoChangesIsRefusedWhereItIsWrong` failed — [rpg-project#1312](https://github.com/KirkDiggler/rpg-project/issues/1312).
- Proof (b), `again` demanded of every status: `TestDungeonspec_AStatusThatIsOnlyWhatItDoesWhenGivenIsAcceptedAndCarried` failed with an unexpected load error, and the no-changes refusal test failed — [rpg-project#1312](https://github.com/KirkDiggler/rpg-project/issues/1312).
- A bare word in `when_given` is carried as the string it is, and the content hash moves when the march's words change or `fade_out`/`fade_in` is removed — [rpg-project#1312](https://github.com/KirkDiggler/rpg-project/issues/1312).

## Mistaken

- none observed — [rpg-project#1312](https://github.com/KirkDiggler/rpg-project/issues/1312).
