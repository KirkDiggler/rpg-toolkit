# Run — 2026-11-29 — a status that relocates its holder S6b a giving hands its caller what it cannot do

Slice [rpg-project#1311](https://github.com/KirkDiggler/rpg-project/issues/1311) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`94edf6d2`](https://github.com/KirkDiggler/rpg-toolkit/commit/94edf6d2).

## Shipped

- `GiveStatus` accepts `fade_out`, `words`, `rounds`, `relocate` and `fade_in` beside `heal`; it does the heal and reports the other five in their authored place, `WhenGivenDone.ForCaller` true, with `Text` and `Amount` — [rpg-project#1311](https://github.com/KirkDiggler/rpg-project/issues/1311).
- `GiveStatusInput.HoldsNothing` gives a status with no library: nothing bound, admitted or delivered, no `Effects`, never `AlreadyHeld`, acts run at every giving — [rpg-project#1311](https://github.com/KirkDiggler/rpg-project/issues/1311).
- Production files changed, the count is one: `rulebooks/dnd5e/resolution/give_status.go` (plus `go.mod` and `go.sum` for the pin) — [rpg-project#1311](https://github.com/KirkDiggler/rpg-project/issues/1311).
- `rulebooks/dnd5e` pinned from `v0.253.0` to `v0.256.0`; tidy moved only that `go.mod` line and its two `go.sum` lines — [rpg-project#1311](https://github.com/KirkDiggler/rpg-project/issues/1311).

## Decided

- Refusal sentences, each wrapping `ErrBadAction` before anything is given: `status "<id>" when_given[N]: amount A is outside 1 to 1000` (heal, rounds); `status "<id>" when_given[N]: "<kind>" needs its text` (words, relocate, blank text counts as empty); `status "<id>" when_given[N]: "<kind>" is not something done when given` (unknown); `a status that holds nothing has no library`; `a status that holds nothing and does nothing when given is nothing`; an empty library without `HoldsNothing` is still `ErrBadStatusLibrary` — [rpg-project#1311](https://github.com/KirkDiggler/rpg-project/issues/1311).
- The words-act sentence ("needs its text") is the builder's wording, the issue gave only `ErrBadAction` naming `when_given[N]` — [rpg-project#1311](https://github.com/KirkDiggler/rpg-project/issues/1311).
- Amendment 1: a status that holds nothing is named by `GiveStatusInput.Name` (required, blank refused with `a status that holds nothing needs its name`); its heal's `SourceName` and roll component name use it; the first cut named the heal after the application id, which was the brief's miss — [Amendment 1](https://github.com/KirkDiggler/rpg-project/issues/1311#issuecomment-7246966173).
- Refusals name a status through one helper: its `StatusID`, or its source's id when it holds nothing; sentences for a held status are byte for byte unchanged — [Amendment 1](https://github.com/KirkDiggler/rpg-project/issues/1311#issuecomment-7246966173).
- The two `HoldsNothing` refusals are checked before the act loop, so they name the shape first — [rpg-project#1311](https://github.com/KirkDiggler/rpg-project/issues/1311).

## Found

- F1 prints 7; F2 prints the six lines at `:30`, `:81`, `:154`, `:185`, `:210`, `:329`; F3 prints `v0.253.0` — [rpg-project#1311](https://github.com/KirkDiggler/rpg-project/issues/1311#issuecomment-7246923694).
- F4 in full: `origin/main:rulebooks/dnd5e/session/statuses.go:151: resolution.GiveStatus(ctx, &resolution.GiveStatusInput{` and `:166: WhenGiven: compiled.WhenGiven,`; that module is not edited — [rpg-project#1311](https://github.com/KirkDiggler/rpg-project/issues/1311#issuecomment-7246923694).
- Suite before any change: `ok`; with the pin alone: `ok`; at the final head: `ok`; build, vet clean and `golangci-lint run ./...` 0 issues — [rpg-project#1311](https://github.com/KirkDiggler/rpg-project/issues/1311).
- Tests first failed on real assertions with the new fields stubbed: the march gave `ErrBadAction ... "fade_out" is not something done when given`, and the refusal table failed on the missing sentences — [rpg-project#1311](https://github.com/KirkDiggler/rpg-project/issues/1311).
- Proof (a), handed-back acts dropped: Tests 1, 3 and 4 failed — [rpg-project#1311](https://github.com/KirkDiggler/rpg-project/issues/1311).
- Proof (b), a second give of a status that holds nothing answered `AlreadyHeld`: Test 4 and Test 5 (the second heal) failed — [rpg-project#1311](https://github.com/KirkDiggler/rpg-project/issues/1311).
- Amendment 1 tests first failed: the heal's source name read `dose:hero` for `A dose`, the blank name was accepted, the refusal read `status "" when_given[1]` — [Amendment 1](https://github.com/KirkDiggler/rpg-project/issues/1311#issuecomment-7246966173).
- Proof (d), the application id passed as the heal's name again: `TestTheHealOfAStatusThatHoldsNothingIsNamedByItsName` failed twice (source name and roll component name), expected `A dose`, actual `dose:hero` — [Amendment 1](https://github.com/KirkDiggler/rpg-project/issues/1311#issuecomment-7246966173).
- Proof (c), a `rounds` act healed: Tests 1 and 3 failed — [rpg-project#1311](https://github.com/KirkDiggler/rpg-project/issues/1311).

## Mistaken

- none observed — [rpg-project#1311](https://github.com/KirkDiggler/rpg-project/issues/1311).
