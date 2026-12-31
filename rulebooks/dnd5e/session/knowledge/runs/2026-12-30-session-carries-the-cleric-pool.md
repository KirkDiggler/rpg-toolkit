# Run — 2026-12-30 — One resource pool, cleric uses part 3: session carries the cleric pool

Slice [rpg-project#2007](https://github.com/KirkDiggler/rpg-project/issues/2007) of story [rpg-project#1947](https://github.com/KirkDiggler/rpg-project/issues/1947). Base: `rpg-toolkit` `main` at [`7f8d5f19c`](https://github.com/KirkDiggler/rpg-toolkit/commit/7f8d5f19c).

## Shipped

- `session` pins `rulebooks/dnd5e` v0.337.4 and resolution at rpg-toolkit#3190's pushed head `a41a9fbbf` (a pseudo-version until its tag), with no production change — [rpg-toolkit#3193](https://github.com/KirkDiggler/rpg-toolkit/pull/3193).
- After #3190 merged, `origin/main` was merged in (no rebase, no conflict, nothing under `session` changed on main) and resolution re-pinned to its real tag `v0.117.4`; the full suite and every gate re-ran green — [rpg-toolkit#3193](https://github.com/KirkDiggler/rpg-toolkit/pull/3193).
- Every cleric fixture reads and writes the use on the sheet pool; `testdata/drafted_tempest_cleric.json` is regenerated through the real draft beside two drafted Light clerics — [commit 16973de5b](https://github.com/KirkDiggler/rpg-toolkit/commit/16973de5b).
- Six tests in `cleric_pool_test.go` prove the price line, the take, the empty pool, the reload, both rests and the status row through session's verbs; the session component page carries them — [rpg-toolkit#3193](https://github.com/KirkDiggler/rpg-toolkit/pull/3193).

## Decided

- The long rest is tested through Join's first-admission rest, because the rest verb takes no long rest (R13) — [gap](https://github.com/KirkDiggler/rpg-project/issues/2007#issuecomment-8239148822).
- Session states no count: the status row carries none and `CharacterState` gains no resource row; the count is the host's sheet — [gap](https://github.com/KirkDiggler/rpg-project/issues/2007#issuecomment-8239149083).
- Hand-built holders take the domain's pool row copied from the drafted cleric of that domain (`withDomainPool`), so no fixture states a size; `domainReaction` drops its Wisdom argument with the count — [rpg-toolkit#3193](https://github.com/KirkDiggler/rpg-toolkit/pull/3193).
- The no-use-left test drafts a Wisdom 8 Light cleric (one use) and spends it through the verbs, rather than editing a stored sheet to 0 — [rpg-toolkit#3193](https://github.com/KirkDiggler/rpg-toolkit/pull/3193).
- The short-rest test lays a spent pool (1 of 3) on the stored sheet after the launch, as `RestSuite` lays every sheet: a reaction cannot be spent out of a fight and a rest cannot be taken in one — [rpg-toolkit#3193](https://github.com/KirkDiggler/rpg-toolkit/pull/3193).
- The pool in `places_pit_test` is 1 of 1, the same one use its status used to be given, so its assertion keeps its number — [rpg-toolkit#3193](https://github.com/KirkDiggler/rpg-toolkit/pull/3193).

## Found

- At the pin, 83 tests failed and every failure was a fixture: 82 hand-built clerics whose feature reads a sheet pool they lacked, and the old Tempest save refused for `"uses"` — [rests-on](https://github.com/KirkDiggler/rpg-project/issues/2007#issuecomment-8239143752).
- The react row's price line already rendered a payer pool as charges with the rulebook's name (`castCostComponents`), so the use shows with no session change — [rests-on](https://github.com/KirkDiggler/rpg-project/issues/2007#issuecomment-8239143752).
- After the port no reader of `status.NumberUses` or `StatusesAtLevelInput.Scores` is left in session — [rpg-toolkit#3193](https://github.com/KirkDiggler/rpg-toolkit/pull/3193).
- The regenerated Tempest save differs from the old one only by the deleted `reset_type` rows and the status's `"uses"` — [rpg-toolkit#3193](https://github.com/KirkDiggler/rpg-toolkit/pull/3193).

## Mistaken

- The new tests were written after the fixture port, since nothing launched before it; their failure was shown by running them on `origin/main`'s pins instead — [rpg-toolkit#3193](https://github.com/KirkDiggler/rpg-toolkit/pull/3193).
