# Run — 2026-12-27 — The root runs on statuses

[rpg-toolkit#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136), the root module's half of [rpg-project#1932](https://github.com/KirkDiggler/rpg-project/issues/1932) (statuses are data). Base: `rpg-toolkit` `main` at [`48f7f158`](https://github.com/KirkDiggler/rpg-toolkit/commit/48f7f158). The leaf, `mechanics/effects`, is [#3135](https://github.com/KirkDiggler/rpg-toolkit/pull/3135), merged and pinned at its tag `mechanics/effects/v0.10.0`. The courier, the session and the encounter move in their own pull requests: [#3137](https://github.com/KirkDiggler/rpg-toolkit/pull/3137), [#3139](https://github.com/KirkDiggler/rpg-toolkit/pull/3139) and [#3138](https://github.com/KirkDiggler/rpg-toolkit/pull/3138).

## Shipped

- The `conditions` package is deleted, and everything that held a condition with it: a character and a monster hold statuses; a sheet saved with the old `conditions` key is refused by the strict load and dropped by the lenient one — [`bd24011f`](https://github.com/KirkDiggler/rpg-toolkit/commit/bd24011fb), [`7d0da34f`](https://github.com/KirkDiggler/rpg-toolkit/commit/7d0da34f9).
- The monster trait attach, the legacy reaction handlers, the feature bus lifecycle, the AC chain and the `effects` part vocabulary are deleted — [`2bd1b101`](https://github.com/KirkDiggler/rpg-toolkit/commit/2bd1b1012), [`b292686a`](https://github.com/KirkDiggler/rpg-toolkit/commit/b292686a8), [`dcb207e3`](https://github.com/KirkDiggler/rpg-toolkit/commit/dcb207e3e), [`e1764689`](https://github.com/KirkDiggler/rpg-toolkit/commit/e17646890).
- A moment's rows say what bears, what is carried and what ends; a row names its giver; a status that cannot be read has one row — [`1f544838`](https://github.com/KirkDiggler/rpg-toolkit/commit/1f5448386), [`2f8ea81e`](https://github.com/KirkDiggler/rpg-toolkit/commit/2f8ea81e9).
- A spell remembers who it reached; a spell's lasting is rounds on its caster's clock — [`4b1c1e3a`](https://github.com/KirkDiggler/rpg-toolkit/commit/4b1c1e3a5), [`92466ed0`](https://github.com/KirkDiggler/rpg-toolkit/commit/92466ed04).
- An author places fog or fire (`occupants`, `obscures`, `ends_on: doused`), released, with thin smoke as the rulebook's light obscurement — [`b17a428a`](https://github.com/KirkDiggler/rpg-toolkit/commit/b17a428a7), [`4697c9d1`](https://github.com/KirkDiggler/rpg-toolkit/commit/4697c9d1e), [`bd63e46e`](https://github.com/KirkDiggler/rpg-toolkit/commit/bd63e46e1), [`f0c500b2`](https://github.com/KirkDiggler/rpg-toolkit/commit/f0c500b23).
- A thing gives a status by its id; a held status that stops a giving refuses it before payment; a status on no list is refused as `Give` refuses it — [`706dff15`](https://github.com/KirkDiggler/rpg-toolkit/commit/706dff157), [`7a8f8f28`](https://github.com/KirkDiggler/rpg-toolkit/commit/7a8f8f283), [`b8d697a1`](https://github.com/KirkDiggler/rpg-toolkit/commit/b8d697a15).
- A roll's source and a held status's category say "status"; `status.Address` replaces `events.ConditionAddress`; a frame lists `HeldStatus` — [`3da85b16`](https://github.com/KirkDiggler/rpg-toolkit/commit/3da85b168), [`a69e0c23`](https://github.com/KirkDiggler/rpg-toolkit/commit/a69e0c233), [`345586d8`](https://github.com/KirkDiggler/rpg-toolkit/commit/345586d8c), [`94cf0842`](https://github.com/KirkDiggler/rpg-toolkit/commit/94cf08425).
- A status's ref is `refs.Statuses`, `dnd5e:statuses:<id>`; refs naming no status are gone — [`79431694`](https://github.com/KirkDiggler/rpg-toolkit/commit/79431694a).
- A cleric domain's reaction has one count of uses, the status's pool — [`fdce6e89`](https://github.com/KirkDiggler/rpg-toolkit/commit/fdce6e89a).
- A cast effect and a hit give statuses and only statuses: `ConditionApplication`, `AttackProfile.OnHit` and `CastEffect`'s condition half are removed — [`66bc3fdd`](https://github.com/KirkDiggler/rpg-toolkit/commit/66bc3fddf), [`af76b1cc`](https://github.com/KirkDiggler/rpg-toolkit/commit/af76b1ccd).
- `relocate` is written alone and sets its holder down where the giving says; author text that starts with `$` is refused — [`6ef004b6`](https://github.com/KirkDiggler/rpg-toolkit/commit/6ef004b61).
- A world entry that does not compile is had, keeps no record, and fails every door loudly with `ErrBroken` — [`ca117a2c`](https://github.com/KirkDiggler/rpg-toolkit/commit/ca117a2c3).
- The review round: the architecture drawings of deleted shapes are retired or redrawn to the code, the status page and README are rewritten, every README example is compiled and given by `readme_test.go`, a notice at zero feet in thin smoke is dimmed, and `InertOf` says it reads prose — [#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136).

- The leaf's tag is pinned: the root reads its own JSON for `once_per` (one event or a list) and for a pool amount (a number, `all`, or a name), since the leaf has none; `Decode` takes the status's name, so the leaf's check, which refuses a nameless status first, sees it named; every rulebook status names only declared resources (`TestEveryResourceNamedIsDeclared`) — [#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136).
- An ending whose When depends on a fact the moment did not carry, which the leaf now answers, is a row of its own: `(may end:<ending>)`, State depends, Does "may end", Takes now, Why what it depends on; a sheet read fails on one as it fails on an effect that depends — [#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136).

## Decided

Calls made on the operator's behalf, by the team lead or by this builder with the team lead's yes; none is the operator's own ruling unless it says so.

- The operator's ruling: there are no site statuses; a game's statuses are the rulebook's and the world's list — [rpg-project#1932](https://github.com/KirkDiggler/rpg-project/issues/1932).
- The operator's ruling, 2026-12-25: thin smoke follows the rulebook; a spell's lasting is rounds on its caster's clock — [rpg-project#1932](https://github.com/KirkDiggler/rpg-project/issues/1932), [`bd63e46e`](https://github.com/KirkDiggler/rpg-toolkit/commit/bd63e46e1), [`92466ed0`](https://github.com/KirkDiggler/rpg-toolkit/commit/92466ed04).
- A relocate's place is the giving's (`PlaceHole`), not the status's: proposed by this builder, taken by the team lead; a site's `apply_status` naming the place is the encounter builder's — [`6ef004b6`](https://github.com/KirkDiggler/rpg-toolkit/commit/6ef004b61).
- `checkShape` stands a relocate's hole in as its own name, so a status compiles before any giving names a place: an unrequested change, reported, and kept by the team lead — [`6ef004b6`](https://github.com/KirkDiggler/rpg-toolkit/commit/6ef004b61).
- `Has` stays true for a broken entry, so its giving fails loudly rather than a host dropping it silently — [`ca117a2c`](https://github.com/KirkDiggler/rpg-toolkit/commit/ca117a2c3).
- A second giving that replaces reports the leaf's `effects.Replaced`; no rulebook `ReasonReplaced` is added — [`af76b1cc`](https://github.com/KirkDiggler/rpg-toolkit/commit/af76b1ccd).
- `combat.DefaultMeleeReach` stays: the courier's trial reads it for leaving reach — [#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136).
- An ending that depends is worded, never dropped: a row says the status may end and on what, as the leaf's fix asked — [#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136).
- `Decode` takes the name rather than checking a nameless status with a stand-in: the status it returns is the named one its caller gives — [#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136).
- Drawings that only the courier's or the encounter's renames break (`two-clocks`, `where-an-ending-is-told`) stay as they are for those modules' builders — [#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136).

## Found

- The draw check stopped at the first deleted package: eleven drawings drew the `conditions` and `effects` packages, `status.CompileOutput` or the condition events, and a twelfth drew `CastProfile.Maintenance` — [#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136).
- The README's examples, compiled for the first time, caught two of this builder's own: `fade_out` and `fade_in` are written alone, and words outside a fade are refused — [#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136).
- `InertOf` reads its reason from a status's `Detail`, because the leaf's `Status` has no field for it; a field is the leaf's to add — [#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136).
- Three group and not-own wraps of `ErrBroken` in `world.compile` cannot be reached by any input and are untested — [`ca117a2c`](https://github.com/KirkDiggler/rpg-toolkit/commit/ca117a2c3).
- The session trial branch still calls `status.Compile`, which is gone; that is its builder's — [#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136).

## Mistaken

- The first relocate made every compile fail, "relocate names no place", because `checkShape` stood the hole in as nil; caught by the suite before the push — [`6ef004b6`](https://github.com/KirkDiggler/rpg-toolkit/commit/6ef004b61).
- `status/README.md` and `doc.go` were kept append-only across the run, and grew into a page whose top half described the deleted package, with three refused examples and 38 broken links; the review asked for the rewrite — [#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136).
- A notice at zero feet in thin smoke was undimmed for an observer with no blindsight (`in.Feet > feet` with a zero reach) — [#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136).
