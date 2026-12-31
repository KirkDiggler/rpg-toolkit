# Run — 2026-12-31 — a short rest leaves the fight first

Base: `main` at `fbf69c87e`. Issue [rpg-project#2064](https://github.com/KirkDiggler/rpg-project/issues/2064); reachability in the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2064#issuecomment-8249001791).

## Shipped

- `restInOrder` is the one order both rests take: leave the fight, hear each hearing, recover. The long rest hears `LongRest` then `LongRestFinished`; the short rest hears `ShortRest` (no finish twin).
- A short-rester holding an economy hears a grant: refused and told once, and the economy is gone (`TestAGrantHeardAtAShortRestFromAFightIsStillRefused`, red on main: the grant banked).
- The frenzied long rest is pinned at 5 → 5 and 6 → 5 beside 0, 1, 2.

## Found

- Reachable: a member leaves a fight that goes on by a stance settle (`encounter/flip.go`) or a participation transfer (`encounter/standing.go`), and nothing clears the economy: session clears on `FightsEnded` and on a priced world action only, and `Rest` does neither.
- Short-rest matrix, main against head: fighter, monk, warlock and barbarian at level 2; with and without an economy; with each rulebook status (296 of 896 cases are refused alike on both, statuses that need a With); spending 0 or 2 hit dice. The 600 that rest differ only in the economy: cleared at head in all 300 that held one. Hit points, hit dice, pools, refilled, held statuses, endings, refusals and givings are identical. Moving the short rest's hearing before its recovery changed no number for the rulebook's own statuses. It does change a world status that lowers the maximum until a short rest: a level-1 wizard at 1 HP, winded (maximum 8 lowered by 5), spending one hit die that rolls 3, ends at 6 hear-first and at 3 recover-first. Pinned in the next resolution PR (rpg-toolkit#3242, `TestAMaximumLoweredUntilTheShortRestIsWholeBeforeHitDiceHeal`); the matrix above did not cover that case, so the order went unpinned here.

## Mistaken

- A mutant recovering the short rest before its hearing cannot be told from the fix: no rulebook status heard at a short rest reads what its recovery sets. The long rest's order test kills the shared mutant.
