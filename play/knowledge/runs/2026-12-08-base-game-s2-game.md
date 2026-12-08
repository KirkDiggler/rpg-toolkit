# Run — 2026-12-08 — base game S2 play/game

Slice [rpg-project#1610](https://github.com/KirkDiggler/rpg-project/issues/1610) of story [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605). Base: `rpg-toolkit` `main` at [`0186093f`](https://github.com/KirkDiggler/rpg-toolkit/commit/0186093f).

## Shipped

- New module `play/game`: closed step words, definition check, game in progress (offered, apply, answer, add, done, fold, score), settle, milestones, ToData and Load, doc.go and design R1–R10 — [rpg-project#1610](https://github.com/KirkDiggler/rpg-project/issues/1610).
- One row for `game` in `play/README.md` — [rpg-project#1610](https://github.com/KirkDiggler/rpg-project/issues/1610).

## Decided

- `holds` and `players-left` mean exactly N and `reaches` means N or more, because the issue names the words and not their comparison — [lineup tests table](https://github.com/KirkDiggler/rpg-project/blob/design/base-game/ideas/base-game/lineup.md#the-step-words).
- A count a test reads that the caller did not hand in is `ErrInvalidData`, never zero, so a mistyped place name cannot read as empty — [design R20](https://github.com/KirkDiggler/rpg-project/blob/design/base-game/ideas/base-game/design.md#the-games-definition).
- A move refused for spent uses wraps both `ErrNotOffered` and `ErrNoUses`, so the issue's reason and its test both hold — [rpg-project#1610](https://github.com/KirkDiggler/rpg-project/issues/1610).
- `Settle` zeroes the pot score and sets the carry score to the remainder; one player left wins the pot without totals, none left carries it, as `tablegame` does — [hand.go Settle](https://github.com/KirkDiggler/rpg-toolkit/blob/0186093f/play/tablegame/hand.go).
- `Check` also refuses a count-reading test with no count, a `reaches` or `Into` naming no score, and accepts an empty winner or tie rule (a game with no settle); `Settle` then refuses it with `ErrBadDefinition` — [rpg-project#1610](https://github.com/KirkDiggler/rpg-project/issues/1610).
- `Offered`, `Apply`, `Done` refuse a folded player with `ErrNotInGame`; `Score` still reads for one — [rpg-project#1610](https://github.com/KirkDiggler/rpg-project/issues/1610).

## Found

- `scripts/check-knowledge-map.sh` fails for any new module not drawn in `play/knowledge/map.md`; the issue lists no map file, reported as a gap — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1610).
- `make lint` lints only core and events; the module was linted with `golangci-lint run ./...` inside `play/game` (0 issues) — [Makefile](https://github.com/KirkDiggler/rpg-toolkit/blob/0186093f/Makefile#L48).

## Mistaken

- A first shell command with a failed `cd` wrote five test files into the workspace root; moved into the module before any commit, nothing was committed from there — [rpg-project#1610](https://github.com/KirkDiggler/rpg-project/issues/1610).

## Done means, real output

```
$ env -C play/game go test -race ./...
ok  	github.com/KirkDiggler/rpg-toolkit/play/game	(cached)
$ env -C play/game go vet ./...
(no output)
$ env -C play/game golangci-lint run ./...
0 issues.
$ make lint
0 issues. (core), 0 issues. (events)
```

Gaps reported: [map file gap](https://github.com/KirkDiggler/rpg-project/issues/1610) (not blocking). Tag `play/game/v0.1.0` is cut by the merge, not by this PR.

Issue: https://github.com/KirkDiggler/rpg-project/issues/1610 · Story: https://github.com/KirkDiggler/rpg-project/issues/1605

— mini-game agent (sonnet), on behalf of KirkDiggler
