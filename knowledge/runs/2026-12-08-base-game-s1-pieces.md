# Run — 2026-12-08 — base game S1 pieces kit

Slice [rpg-project#1609](https://github.com/KirkDiggler/rpg-project/issues/1609) of story [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605). Base: `rpg-toolkit` `main` at [`0186093f`](https://github.com/KirkDiggler/rpg-toolkit/commit/0186093f).

## Shipped

- Module `play/pieces`: rules, board, verbs (Roll, Reveal, Move, Turn), per-viewer view, Sum, milestones, ToData/LoadBoard, doc.go, 9 sentinel errors — [issue path 1-7](https://github.com/KirkDiggler/rpg-project/issues/1609).
- Contract `docs/ideas/play/pieces/design.md` (R1-R10) and a row in `play/README.md` — [issue path 8](https://github.com/KirkDiggler/rpg-project/issues/1609).
- Every named test, written first (the package did not exist, so each failed to build), in `play/pieces/pieces_test.go` — [issue Tests](https://github.com/KirkDiggler/rpg-project/issues/1609).

## Decided

- A `turned` milestone carries `Faces` as the old face then the new, because the issue gives `Milestone` one `Faces` field and Turn reports the old face — [design: Verbs](https://github.com/KirkDiggler/rpg-toolkit/blob/feat/base-game-s1-pieces/docs/ideas/play/pieces/design.md).
- A place a roll never filled has no shown-after wait, so a first reveal from `unrolled` is never `ErrTooSoon` — [design: Verbs](https://github.com/KirkDiggler/rpg-toolkit/blob/feat/base-game-s1-pieces/docs/ideas/play/pieces/design.md).
- Rules also refuse an empty or repeated source or place `ID` with `ErrBadRules`, because verbs address both by ID — [design: Rules](https://github.com/KirkDiggler/rpg-toolkit/blob/feat/base-game-s1-pieces/docs/ideas/play/pieces/design.md).
- `Sum` refuses a faceless piece with `ErrBadFace`, because the issue forbids a default face value — [issue: Leave alone](https://github.com/KirkDiggler/rpg-project/issues/1609).
- `ViewFor` accepts a viewer who is not a player (a spectator sees only `SeenEveryone` places) and refuses the zero viewer — [design: View](https://github.com/KirkDiggler/rpg-toolkit/blob/feat/base-game-s1-pieces/docs/ideas/play/pieces/design.md).
- `MoveInput` gains `At time.Time`: a `Move` taking pieces out of a place inside its shown-after wait is refused `ErrTooSoon`, because the wait is a rule of the place and no verb may carry pieces out early; `Turn` inside the wait stays allowed — lead's decision on the review of [rpg-toolkit#2864](https://github.com/KirkDiggler/rpg-toolkit/pull/2864), base-game design R17.
- `Move` with `To` or `Rest` equal to `From` is refused `ErrBadPlace`, because `Rest == From` destroyed the unpicked pieces — lead's decision on the review of [rpg-toolkit#2864](https://github.com/KirkDiggler/rpg-toolkit/pull/2864).
- A zero `At` on `Roll`, `Reveal` and `Move` is refused with the new sentinel `ErrBadTime` naming the field, and `LoadBoard` refuses a filled place with a zero fill time, because a zero time silently voids the wait; the sentinel is my choice, the list in the issue had none for it — [rpg-toolkit#2864](https://github.com/KirkDiggler/rpg-toolkit/pull/2864).
- Milestones carry hidden faces and are for the host only, never a viewer — [design: Verbs](https://github.com/KirkDiggler/rpg-toolkit/blob/feat/base-game-s1-pieces/docs/ideas/play/pieces/design.md).

## Found

- `make lint` at the toolkit root lints only `core` and `events`; the new module is linted by the pre-commit hook and by `golangci-lint run ./...` in `play/pieces`, which reports 0 issues — [Makefile](https://github.com/KirkDiggler/rpg-toolkit/blob/0186093f/Makefile#L48).

## Mistaken

- Two of my own tests were wrong first (an empty `Rules{}` is valid; a nil-to-nil data edit proved nothing) and were corrected before the commit — [pieces_test.go](https://github.com/KirkDiggler/rpg-toolkit/blob/feat/base-game-s1-pieces/play/pieces/pieces_test.go).

## Done means (real output)

```
$ env -C play/pieces go test -race -count=1 ./...
ok  	github.com/KirkDiggler/rpg-toolkit/play/pieces	1.035s
$ env -C play/pieces go vet ./...
(no output)
$ make lint   (toolkit root)
0 issues.  (core, events)
$ golangci-lint run ./...   (play/pieces)
0 issues.
```

Tag `play/pieces/v0.1.0` is after merge, by the lead.

## Review fixes

A test of mine (`TestCountOnlyShowsACountToEveryone`) called `Move` with `Rest == From` and silently lost three dice; the review found it, and the verb now refuses and the test asserts what it means — [rpg-toolkit#2864](https://github.com/KirkDiggler/rpg-toolkit/pull/2864).

## Gaps reported

none

— mini-game agent (sonnet), on behalf of KirkDiggler
