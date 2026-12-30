# Run — 2026-12-30 — One resource pool S5 refill lines

Slice [rpg-project#1976](https://github.com/KirkDiggler/rpg-project/issues/1976) of story [rpg-project#1947](https://github.com/KirkDiggler/rpg-project/issues/1947). Base: `rpg-toolkit` `main` at [`485275094`](https://github.com/KirkDiggler/rpg-toolkit/commit/485275094).

## Shipped

- `pools.Refill{On, Fill}`, `Resource.Refills`, `Pool.Raised(event, numbers)`, and `Check` refusing a bad line — [f44186fc](https://github.com/KirkDiggler/rpg-toolkit/commit/f44186fc932e11d0fd35d1e44a576d185210eacb), [rpg-toolkit#3167](https://github.com/KirkDiggler/rpg-toolkit/pull/3167).
- `doc.go` says a resource may carry refill lines and an event is only a name; the mechanics component page gains "A pool's refill lines" with a seven-row proof table — [a09114a9](https://github.com/KirkDiggler/rpg-toolkit/commit/a09114a9afbc011d336a00cec89b8322214cd22a).

## Decided

Choices the issue did not dictate, each made by the builder and open to review:

- `Apply` returns a copy on its refusals (`*Undeclared`, `*Short`) too, not `p` itself, because step 5 says the returned pool shares no `Refills` slice with `p`; `TestApplySharesNoLinesWithThePoolHandedIn` holds all three paths — [pools.go at f44186fc](https://github.com/KirkDiggler/rpg-toolkit/blob/f44186fc932e11d0fd35d1e44a576d185210eacb/mechanics/effects/pools/pools.go).
- On a pool `Check` would refuse for two lines on one event, `Raised` fills by the first such line; the godoc says so — [pools.go at f44186fc](https://github.com/KirkDiggler/rpg-toolkit/blob/f44186fc932e11d0fd35d1e44a576d185210eacb/mechanics/effects/pools/pools.go).
- `Check` checks the lines of a resource sized by `From` too; per resource it checks the size first, then the lines in written order — [pools.go at f44186fc](https://github.com/KirkDiggler/rpg-toolkit/blob/f44186fc932e11d0fd35d1e44a576d185210eacb/mechanics/effects/pools/pools.go).
- The refusal sentences: `has a refill line that names no event`, `refills on %q by an amount that sets more than one of n, all and from`, `refills on %q by %d, a negative number`, `has two refill lines on %q` — [pools.go at f44186fc](https://github.com/KirkDiggler/rpg-toolkit/blob/f44186fc932e11d0fd35d1e44a576d185210eacb/mechanics/effects/pools/pools.go).
- A nil pool raised is nil, as a nil pool applied is — [pools.go at f44186fc](https://github.com/KirkDiggler/rpg-toolkit/blob/f44186fc932e11d0fd35d1e44a576d185210eacb/mechanics/effects/pools/pools.go).
- The test strings `long_rest`, `short_rest` and `half` follow the issue's Tests list; whether the rulebook-word ban covers test data is reported as a gap — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1976#issuecomment-8232737190).

## Found

- `Raised` takes the same fill arithmetic as `Apply` (`Amount.upTo(Max-Have)`), so on a pool `Check` would refuse for `Have` above `Max` a fill lowers `Have`, as `Apply`'s does; neither is reached on a checked pool — [pools.go at f44186fc](https://github.com/KirkDiggler/rpg-toolkit/blob/f44186fc932e11d0fd35d1e44a576d185210eacb/mechanics/effects/pools/pools.go).
- Nine deliberate mutants of the new code each fail at least one `RefillSuite` test: no cap at `Max`, ignoring `On`, a shallow clone, no duplicate-line check, `N` uncounted in the more-than-one check, no negative-`N` check, a `From`-sized resource skipping its lines, `Apply` returning `p` on refusal, `Raised` cloning shallowly — [rpg-toolkit#3167](https://github.com/KirkDiggler/rpg-toolkit/pull/3167).
- `TestAFullResourceStaysFull` passes against an identity stub of `Raised`; it earns its place by failing the no-cap mutant — [rpg-toolkit#3167](https://github.com/KirkDiggler/rpg-toolkit/pull/3167).

## Mistaken

- The mechanics page named one rulebook word while saying the package knows none; it now says "no rulebook word" without naming one — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3167#discussion_r5102512707).
- The proof row "`Apply` leaves the pool handed in alone" read only the returned lines, so a write-through in `Apply`'s fill loop survived; the test now compares the whole resource after a fill, a drain, a short and an undeclared change — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3167#discussion_r5102512721).
- "The first of two lines on one event fills" was decided and documented but untested (deleting the `break` survived); a subtest now pins it — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3167#discussion_r5102512733).
- `Raised`'s godoc left unstated that a resource still sized by `From` fills nothing and that a negative named number is 0; both are stated and tested, and `Apply`'s godoc states the negative number too — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3167#discussion_r5102512750).
- "Check checks the size first, then the lines" was decided but unpinned; one subtest now pins it — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3167).
