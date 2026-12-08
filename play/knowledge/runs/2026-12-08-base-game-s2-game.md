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
- `Check` also refuses a count-reading test with no count, a `reaches` naming no score, a `Pot`, `Carry` or `Into` naming a per-player score, and a game with a `settle` step or a `Pot` and no winner or tie rule (naming it and listing the words); a game with neither may leave both empty — [review of PR 2865](https://github.com/KirkDiggler/rpg-toolkit/pull/2865).
- `Offered`, `Apply`, `Done` refuse a folded player with `ErrNotInGame`; `Score` still reads for one — [rpg-project#1610](https://github.com/KirkDiggler/rpg-project/issues/1610).
- Amendment: `Definition.Pot` and `Carry` are gone; the settle step's `From` is the pot and what the split leaves in it is the carry, as `tablegame.OpenHand` adds the carry to the stakes — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1610).
- Amendment: `Until` is allowed on `turns` and `round` as well as `repeat`, because the amendment has `turns` end on "players left 1"; an Until test that reads a count not handed in does not hold (an Until is read after verbs that carry no counts), and a reaches in an Until must name a shared score — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1610).
- Amendment: `Advance` ends a go in a round after an OnTurn move, so the game saves the reporting player's move (`ReportingMove`), a field the amendment's save list did not name — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1610).
- Amendment: `NextHand` emits `HandEnded` then `HandStarted`; `EndHand` emits `StepEnded` for each open step, innermost first, and no `HandEnded` — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1610).
- Amendment: `Apply`, `Advance`, `Paid`, `SetUp`, `Settle` and `NextHand` at the wrong wait return `ErrNotNow` naming both waits; an open ask also wraps `ErrWaiting`, so the review's `ErrWaiting` tests stand — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1610).
- Amendment: a non-`OnTurn` move is offered to any player still in, and an `OnTurn` move is not offered to a player whose go is over — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1610).
- Amendment: `Check` requires winner and tie rules only when the game has a `settle` step (it replaces the rule keyed on `Pot`) — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1610).

## Found

- `scripts/check-knowledge-map.sh` fails for any new module not drawn in `play/knowledge/map.md`; the issue lists no map file, reported as a gap — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1610).
- `make lint` lints only core and events; the module was linted with `golangci-lint run ./...` inside `play/game` (0 issues) — [Makefile](https://github.com/KirkDiggler/rpg-toolkit/blob/0186093f/Makefile#L48).

- `Offered` lists nothing while an ask is open; `Fold` and `Add` stay allowed and folding the asked player cancels the ask, the lead's call — [review of PR 2865](https://github.com/KirkDiggler/rpg-toolkit/pull/2865).
- Running the steps showed the six words and five tests are enough for Lady's Favor with the amendment's fields; one pressure point: `round` ends a go only by an `OnTurn` move, so a round of non-OnTurn moves never ends by itself and needs `EndHand` or an `Until` — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1610).

## Mistaken

- The first version accepted a per-player pot and a settle-step game with no winner rule, and listed moves `Apply` refused; the review caught all three and three surviving mutants, now killed by tests — [review of PR 2865](https://github.com/KirkDiggler/rpg-toolkit/pull/2865).
- A first shell command with a failed `cd` wrote five test files into the workspace root; moved into the module before any commit, nothing was committed from there — [rpg-project#1610](https://github.com/KirkDiggler/rpg-project/issues/1610).

## Done means, real output

```
$ env -C play/game go test -race -count=1 ./...
ok  	github.com/KirkDiggler/rpg-toolkit/play/game	1.066s
$ env -C play/game go vet ./...
(no output)
$ env -C play/game golangci-lint run ./...
0 issues.
$ scripts/check-knowledge-map.sh
✓ all 32 modules appear exactly once, in the nearest of 3 knowledge maps (. play rulebooks/dnd5e)
```

Mutants re-run against the review's three survivors (holds as `>=`, players-left as `>=`, `When` not cloned) and the amendment's: a repeat that always ends, a turns `Until` ignored, per-hand scores not reset (per-player and shared), once-per-hand marks not cleared, every move offered, Apply of another step's move, a round go that never ends, the remainder lost at settle. Each fails a test.

Gaps reported: [map file gap](https://github.com/KirkDiggler/rpg-project/issues/1610) (not blocking; resolved by the lead's instruction). Tag `play/game/v0.1.0` is cut by the merge, not by this PR.

Issue: https://github.com/KirkDiggler/rpg-project/issues/1610 · Story: https://github.com/KirkDiggler/rpg-project/issues/1605

— mini-game agent (sonnet), on behalf of KirkDiggler
