# Run — 2026-12-31 — Classes to level 3: a fight nobody in it sees or holds a place for ends

Slice [rpg-project#2066](https://github.com/KirkDiggler/rpg-project/issues/2066) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `main` at [`2de638325`](https://github.com/KirkDiggler/rpg-toolkit/commit/2de638325).

**What it does NOT do, first.** It does not end a hidden hero's fight. A player's own sight memory is never rewritten (`memory.go`: only a driven creature's `toward` loses one), so a player who saw an opponent keeps the fight for the rest of the run. `castletest/TestFindingAHiddenHerosFightNeverEnds` pins it as a finding; Kirk's question is on [#2066](https://github.com/KirkDiggler/rpg-project/issues/2066).

## Shipped

- `DissolveByUnseen` (`unseen`) and the sealed `ByUnseen()`, beside decision, defeat and stance ([unseen.go](../../unseen.go)).
- A per-fight count, saved beside the initiative totals (`BubbleInitiativeData.UnseenTurns`, `StruckThisTurn`; a negative count is refused at load). It grows at each of the three places a turn ends, a blow on or by a member clears it, and `noticeDown` reads it at each turn boundary, never under `KeepTurnOrder` ([standing.go](../../standing.go)).
- `placesAnOpponent`: one read of the member's own sight testimony of an opposed member in contact, which counts while it is not Unknown ([unseen.go](../../unseen.go)).
- `lightsUp`/`lightUp`/`lightsOut`, a test sight for scenes whose fight is formed by hand ([testsight_internal_test.go](../../testsight_internal_test.go)).

## Decided

- **(ii), the lead's pick for Kirk to overturn:** a place held (Known or Lost) keeps the fight, and Unknown lets it end. This is the pursuit rows' own read ([#668](https://github.com/KirkDiggler/rpg-project/issues/668) R3), and it keeps every ruled pin ([#2066](https://github.com/KirkDiggler/rpg-project/issues/2066)).
- **(i), "nobody perceives right now", was not built:** it moves #668's checklist, #679 R10 and #661 ([#2066](https://github.com/KirkDiggler/rpg-project/issues/2066)).
- **One read, not two:** a member in sight right now holds Known testimony of it, so "perceives" adds nothing beyond "holds a place" ([unseen_internal_test.go](../../unseen_internal_test.go), `TestOneSideSeeingKeepsItGoing`).
- **The hand-formed scenes were fixed in their setup only, never an assertion.** Each formed a fight across a sealed wall with nobody able to see, which no play reaches. They now share one room in the dark and see once formed ([join_internal_test.go](../../join_internal_test.go), [status_lapse_internal_test.go](../../status_lapse_internal_test.go)).

## Found

- The lead's "narrowed to monsters that do not hunt" was wrong: the hero's memory of gate-1 stays Known for eight rounds after gate-1 gives up, and the fight stays on turns. That sentence is withdrawn ([castle finding test](../../castletest/castle_king_hidden_hero_finding_test.go)).
- Counting only driven members' memories would end that fight, but it moves #668's walk home on turns and the guard's tree record. That goes to Kirk ([#2066](https://github.com/KirkDiggler/rpg-project/issues/2066)).
- A pair who saw each other and gave each other up do not re-form on sight; a pair who never saw each other do (first contact) ([unseen_internal_test.go](../../unseen_internal_test.go)).
- Mutants, each tried and restored, all 16 killed:
  - `>` for `>=`;
  - no reset on a place;
  - Lost not counted;
  - the opposed filter dropped;
  - the contact filter dropped;
  - struck ignored;
  - no blow;
  - the count not saved;
  - struck not saved;
  - `KeepTurnOrder` ignored;
  - each of the three turn ends uncounted;
  - the blow counted only on the actor;
  - a negative load allowed;
  - no dissolve ([unseen_internal_test.go](../../unseen_internal_test.go)).
- Benchmarks, base against head, medians of five. No benchmark ends a turn, so these measure the boundary's quick no-count exit. Wall time is noisy (±35%). The worst rise is `CastleMove4Cells`, +6.8% time and +4 allocs (+0.01%); allocations elsewhere are within +0.06%, apart from one noisy +4.77% (`SessionStyles/live/games=1`) ([status.md](../../../../../docs/status.md)).

## Mistaken

- My edges note said a last-known cell does not count; under (ii) it does, and I corrected it on [#2066](https://github.com/KirkDiggler/rpg-project/issues/2066).
