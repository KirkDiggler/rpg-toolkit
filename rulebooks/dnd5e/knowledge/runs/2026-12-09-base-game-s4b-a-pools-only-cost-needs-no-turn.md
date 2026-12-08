# Run — 2026-12-09 — base game S4b a cost that names only pools is paid with no turn

Slice [rpg-project#1630](https://github.com/KirkDiggler/rpg-project/issues/1630) of story [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605). Base: `rpg-toolkit` `main` at [`47495d6d`](https://github.com/KirkDiggler/rpg-toolkit/commit/47495d6d).

One line per entry. Every line ends with a link.

## Shipped

- `SpendProfile.namesOnlyPools` beside `movesNothing`, read by the gate's `check`: an out-of-fight payer is refused for the turn only when the price touches it; a pools-only cost is paid and its amounts still checked — [rpg-project#1630](https://github.com/KirkDiggler/rpg-project/issues/1630).
- `Ledger.InCombat`'s doc, the gate's comment and the monster's `InCombat` doc say what the refusal protects now: a price counted against a turn — [rpg-project#1630](https://github.com/KirkDiggler/rpg-project/issues/1630).
- The `resolution` pin move and the unstamped `seekerWithCopper` are the follow-up pull request, which needs the new `rulebooks/dnd5e` tag — [rpg-project#1630](https://github.com/KirkDiggler/rpg-project/issues/1630).

## Decided

- A reaction, a counted capacity, a grant of capacity or of a slot, and a `Requires` stay refused out of a fight, and a pool in the same cost does not make it payable (refused whole, the pool unspent) — ruling 30 on [rpg-project#851](https://github.com/KirkDiggler/rpg-project/issues/851).
- The predicate is closed: `Pools` is the one field allowed to be set, found by reflection, so a field added to `SpendProfile` later counts as touching the turn until someone decides otherwise, set beside a pool or alone: `movesNothing` walks the struct the same way, so such a field is never read as a free action — [rpg-project#1630](https://github.com/KirkDiggler/rpg-project/issues/1630).

## Found

- The brief's step 1 (explicit `len(...) == 0` list) would have failed OPEN on a new field; the reflection form fails closed, and `TestEveryFieldOfASpendProfileButPoolsTouchesTheTurn` walks the struct so the next field is covered the day it lands — [rpg-project#1630](https://github.com/KirkDiggler/rpg-project/issues/1630).
- Only one existing test flipped: the ki row of `character` `TestASheetOutOfCombatCannotPay`. Every other "not in combat" test is the sheet's own answer (`ActivateAbility`, `AvailableAbilities`, `CanReact`, `RefreshForTurn`) and does not go through the gate — [inventory comment](https://github.com/KirkDiggler/rpg-project/issues/1630#issuecomment-7525873311).
- Production costs that are pools only and now payable out of a fight: the table door's coin and a game's uses (`tableplay/door.go`) and a free give-effect (`features/status_named_ability.go` with no slot); every spell and the other features carry a slot — [inventory comment](https://github.com/KirkDiggler/rpg-project/issues/1630#issuecomment-7525873311).
- `resolution` whole module green with a scratch `replace` onto this branch, and a character with no economy paying coin through `resolution.Pay` passes with the economy stamp removed; `encounter` whole module green under `-race` — scratch copy, never committed.
- `session` on `main` does not build against the head of `rulebooks/dnd5e` (`table_move.go:289: unknown field Wallets in struct literal of type tableplay.DealInput`); it pins v0.283.4. Run against v0.283.4 with this change's gate and predicate patched in, `session` is green (without `-race`) — [rpg-project#1630](https://github.com/KirkDiggler/rpg-project/issues/1630).
- The first version closed only the beside-a-pool case: `movesNothing` was an open list, so a new field set alone read as free and was paid in and out of a fight (the reviewer's probe). `TestAFieldNobodyClassifiedSetAloneIsNotFree` failed to build on `undefined: noFieldSet`; `movesNothing` now walks the struct — [rpg-toolkit#2878](https://github.com/KirkDiggler/rpg-toolkit/pull/2878).
- Red proof: `TestAPoolOnlyCostOutOfCombatIsRefusedForTheAmount` failed on `"no action economy to pay from: not in combat" does not contain "20 needed"`; the fail-closed test failed to build on `undefined: onlyFieldSet` — [rpg-toolkit commits 2959116a, a40abd7a](https://github.com/KirkDiggler/rpg-toolkit/pull/2878).
- `rulebooks/dnd5e` `go test -race -count=1`, `golangci-lint run ./...` and `go mod tidy` all pass; `scripts/check-knowledge-map.sh` and `scripts/check-decisions.sh` pass, and no ADR states the old rule — [rpg-project#1630](https://github.com/KirkDiggler/rpg-project/issues/1630).

## Mistaken

- The character-level tests were written after the gate change, so the flipped ki row was the first thing to turn red rather than a `test(red):` commit before the code; the history shows the green commit then the flip and the new sheet tests, in that order — [rpg-toolkit commit 3c3e6d0c](https://github.com/KirkDiggler/rpg-toolkit/pull/2878).
- The inventory comment on the issue misspells one test name (`TestOutOfCombatIsARefusedNotAMalformedCall`; it is `...ARefusalNot...`) — [comment](https://github.com/KirkDiggler/rpg-project/issues/1630#issuecomment-7525873311).

— mini-game agent (sonnet), on behalf of KirkDiggler
