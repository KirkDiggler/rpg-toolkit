# Run — 2026-11-29 — a status that relocates names a region of its site, S6d3

Slice [rpg-project#1318](https://github.com/KirkDiggler/rpg-project/issues/1318) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`2afa5107`](https://github.com/KirkDiggler/rpg-toolkit/commit/2afa5107).

One line per entry. Every line ends with a link.

## Shipped

- `CheckContent` refuses a compiling status whose `relocate` names no region of the site, as one `StatusRefusal` per bad piece, `when_given[N].relocate: "<text>" is not a region of this site` — [commit cab14c83](https://github.com/KirkDiggler/rpg-toolkit/commit/cab14c83).
- Production files changed: one, `rulebooks/dnd5e/session/statuses.go` (the tests and this record are the other two files) — [commit cab14c83](https://github.com/KirkDiggler/rpg-toolkit/commit/cab14c83).

## Decided

- Only a status that compiles is asked about regions; a refused one keeps the rules' single refusal (the issue's Design 1) — [issue](https://github.com/KirkDiggler/rpg-project/issues/1318).
- The act's index N is its place in the compiled `WhenGiven`, which is the author's list order, one act per piece — [issue](https://github.com/KirkDiggler/rpg-project/issues/1318).

## Found

- F1-F4 hold at `2afa5107`: `statuses.go` `:312 :395 :403 :494`, `grammar.go:974-975`, `status/compile.go:123` — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1318#issuecomment-7247787114).
- A compiled site lists its regions at `Compiled.Field.Regions`, `[]encounter.RegionInput` with `ID string`; there is no other region list — [compile.go:446](https://github.com/KirkDiggler/rpg-toolkit/blob/2afa5107/rulebooks/dnd5e/encounter/dungeonspec/compile.go#L446).
- Launch asks the content check at `launch.go:156` through `refuseLaunchContent` (`statuses.go`), which returns the first status refusal as `ErrUnknownContent`; launch is unchanged — [launch.go](https://github.com/KirkDiggler/rpg-toolkit/blob/2afa5107/rulebooks/dnd5e/session/launch.go#L156).
- F5 before the change: build, vet and the module suite pass (`session` 64.4s) — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1318#issuecomment-7247787114).
- Seen to fail first: Test 2 (misspelt) got no refusals (nil); Test 3 (two in one status) got nil; Test 6 (launch) got no `ErrUnknownContent`; Tests 1, 4, 5 are guards that pass before the change, shown to bite by the proofs — [commit cab14c83](https://github.com/KirkDiggler/rpg-toolkit/commit/cab14c83).
- Proof (a), accept any region: Tests 2, 3 and 6 fail — [commit cab14c83](https://github.com/KirkDiggler/rpg-toolkit/commit/cab14c83).
- Proof (b), ask a status that did not compile too: Test 4 fails (the check dereferences the nil compiled output and panics) — [commit cab14c83](https://github.com/KirkDiggler/rpg-toolkit/commit/cab14c83).
- At the final head the module suite, build, vet and `golangci-lint` pass (0 issues) — [commit cab14c83](https://github.com/KirkDiggler/rpg-toolkit/commit/cab14c83).

## Mistaken

- none observed — [issue](https://github.com/KirkDiggler/rpg-project/issues/1318).
