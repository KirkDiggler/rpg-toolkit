# Run — 2026-12-31 — Classes to level 3: a fight ends when the hunt is given up

Slice [rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `main` at [`280204845`](https://github.com/KirkDiggler/rpg-toolkit/commit/280204845). Kirk's rulings: "author would choose how long until the machine gives up but yeah combat is over when they go back to their patrol" and "seeing an enemy can start a fight. we have to ensure we can do things" ([#2066](https://github.com/KirkDiggler/rpg-project/issues/2066)).

## Shipped

- `DissolveByUnseen` (`unseen`) and the sealed `ByUnseen()`: a fight ends when its hunt is given up. The hunt is any member's live sight of an opponent, or a driven member's place for one (Known or Lost); a player's memory is read only in a fight with no driven member ([unseen.go](../../unseen.go)).
- The count is a set of members who ended a quiet turn, saved as `BubbleInitiativeData.QuietTurns` beside `StruckThisTurn`; a saved name the fight does not hold is refused at load ([data.go](../../data.go)).
- The decision moved from `noticeDown` to the three places a turn ends, through one `closeTurnBoundary`: the hunt read, one last look (`refreshSight`) before ending, the turn's boundaries without the next turn's start, then the dissolve ([unseen.go](../../unseen.go), [clocks.go](../../clocks.go)).
- `classify` reads `Reacquired` beside `FirstContact`: a ghost seen again is contact, spotted and mutual form, the drop does not ([trigger.go](../../trigger.go)).
- `BenchmarkEndTurnInAFight`: one EndTurn in a fight of 2, 8 and 24 a side, lit, and dark with a blow each turn ([unseen_bench_internal_test.go](../../unseen_bench_internal_test.go)).

## Decided

- **Live sight is read for every member, players included.** Kirk's "we have to ensure we can do things": a player who sees a goblin that has given her up keeps the fight she can act in, instead of standing beside an enemy with no fight ([unseen_internal_test.go](../../unseen_internal_test.go), `TestOneSideSeeingKeepsItGoing`).
- **A fight with no driven member keeps the whole-round rule**: every member's memory is read, so it ends after a round with nobody placing anybody and no blow ([unseen_internal_test.go](../../unseen_internal_test.go), `TestAFightWithNoDrivenMemberReadsEveryMemory`).
- **Castle pins moved by ruling, two only**: #668's "back to the loop" is now "the fight ends at the crossing", and the tree record's third phase is the `post` table's `enemy: none` row on the world clock ([castle_king_pursuit_test.go](../../castletest/castle_king_pursuit_test.go), [castle_king_bundles_test.go](../../castletest/castle_king_bundles_test.go)). The hidden-hero finding became a rule test ([castle_king_hidden_hero_test.go](../../castletest/castle_king_hidden_hero_test.go)).
- **Two transcripts moved by the reacquire ruling**: the vault chase forms a fight when the goblin comes through the gate and sees her again, and the tomb watch's alice joins cormac's fight when she sees the goblin again ([chase_test.go](../../chase_test.go), [tombwatch_test.go](../../tombwatch_test.go)).

## Found

- **The false premise is gone.** A player's sighting is corrected by her own look (`prop_observation.go`) and by a witnessed relocation (`relocate.go`); in the gatehouse what keeps her ghost of gate-1 is geometry. Now the hero's ghost stays and the fight ends a round after gate-1 gives up ([castle_king_hidden_hero_test.go](../../castletest/castle_king_hidden_hero_test.go)).
- **The guard returns past her if she moves.** Pacing beside her hiding place, gate-1's walk home from the search's end saw her and a fight formed; waiting in hiding, he reached the crossing and held it ([castle_king_pursuit_test.go](../../castletest/castle_king_pursuit_test.go)).
- **No warning channel in dungeonspec.** `Compiled`, `Validate` and the single-room decode carry errors only, so the load-time warning for a chasing table with no `search` row is not built ([compile.go](../../dungeonspec/compile.go)).
- **A blow at a creature in no fight still forms nothing** (probe: after a decision end in plain sight, a miss and a hit form no fight); that is rpg-toolkit#3269's ([#3269](https://github.com/KirkDiggler/rpg-toolkit/pull/3269)).
- Mutants, each tried and restored, all 16 killed: every memory read; no whole-round rule; live sight dropped; channel filter dropped; driven read without contact; no reset on a hunt; a count for the set; no last look; the turn start kept; `KeepTurnOrder` ignored; struck ignored; the load unchecked; no reacquire; Unknown counted; the last look's hunt ignored; the opposed filter dropped ([unseen_internal_test.go](../../unseen_internal_test.go)).
- Probes against this head: resolution 2084 pass / 0 fail, identical to `main`. Session (`feat/1949-session-integration`) 4238 / 2 against its base 4240 / 0: the two are `TestNextTurnR8LateJoinerEndsAtRoundWrapAsBuilt` and `TestNextTurnDodgingD7LateJoinerEndsAtRoundWrapAsBuilt`. Alice walking back into the sparrer's sight now joins on the step that regains it (a reacquired opponent), so the walk stops there instead of `AdmitWalk` joining her before the next step; `JoinedCombat` is false and every other line of both tests holds. Session's to re-pin at its integration ([walkentry.go](../../walkentry.go)).
- Cost, medians of 5×400 ops against `main` at `280204845`: wall time within noise lit (−7% to −3%) and dark at 2 and 8 a side; allocations +2.8% to +7.9% lit, +8.2% to +24.4% dark with blows ([unseen_bench_internal_test.go](../../unseen_bench_internal_test.go)).
- Dark with blows at 24 a side is NOT within noise: +7.8% here, +17% in the review's run, with ranges that barely overlap there ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3276#pullrequestreview-6579239395)). The goblins' turn ends each read participation and the hunt, because a player's blow covers only the turn it landed in.

## Mistaken

- I wrote that a player's memory stays Known for the rest of the run, from one comment in `memory.go`; three writers of Unknown exist. What caught it: `git grep LocationUnknown` over every writer ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3276#pullrequestreview-6577068790)).
- The first count was a number, and a leaver let it end a fight before a remaining member's turn ([review](https://github.com/KirkDiggler/rpg-toolkit/pull/3276#pullrequestreview-6577068790)).
