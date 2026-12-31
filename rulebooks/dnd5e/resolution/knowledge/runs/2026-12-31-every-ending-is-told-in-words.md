# Run — 2026-12-31 — Classes to level 3: every ending is told in words

Slice [rpg-project#2059](https://github.com/KirkDiggler/rpg-project/issues/2059) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), resolution's half.

- The rulebook half is [rpg-toolkit#3235](https://github.com/KirkDiggler/rpg-toolkit/pull/3235) and [rpg-toolkit#3237](https://github.com/KirkDiggler/rpg-toolkit/pull/3237). It is pinned at its tag, `rulebooks/dnd5e` v0.339.4, which also carries the capacity table, the monk's Open Hand row, the rule that a subclass with no row is not offered, and Flurry of Blows's rulebook half. At that rulebook the full suite is green with no fixture besides the monk's needing a change: only two tests advance a character, the berserker (which answers its subclass) and the monk.
- The encounter half is [rpg-toolkit#3232](https://github.com/KirkDiggler/rpg-toolkit/pull/3232) (`encounter` v0.349.4).
- Module `rulebooks/dnd5e/resolution` only.

## Shipped

- **Every ending resolution tells carries the rulebook's words for it**, from `status.Game.EndedWords`, on its `Description`, beside the reason id:
  - the call's `Ended`;
  - each rest's and departure's `Ended`;
  - a concentration break's `Removed`.

  `PlaceEnded` gains a `Description`, filled the same way. Resolution builds no words itself, from an id or otherwise (`courier.endedWords`).
- **A giving's ending is worded by its giving.** `goneRecord.GivenBy` names the giving for every status that ended while it was heard. Only one that ended *by* it (`given`) passes it on. A Command recast while another giving is heard is worded "a new casting took its place", not by the giving.
- **A wordless ending is refused, loudly.** An ending the game cannot word fails the call with `ErrBadStep`, naming the holder. It is never told blank or by its id. The one caller-supplied reason is a contest's `StatusEnding.Reason`, and it is refused when the rulebook has no line for it.
- **The host's own reasons are the rulebook's.**
  - `ReasonClosed` is now `status.ReasonClosed`.
  - The remade giving's `"restarted"` is now `status.ReasonRestarted`.
  - Both are worded there.
- **One row per ending door:**
  - lapse, no combat activity, fight end, drop to 0, short rest, departure, and `members_empty` under a link: the berserker's doors table;
  - long rest;
  - a concentration break's removals;
  - a giving ending another status ("Lifted was given to its holder", by the world author's name);
  - a giving remade without a receiver;
  - a status held inert, ended by a departure;
  - a place closed;
  - a place whose count ran out;
  - the refusal.
- **Two fixtures that the pins turn red are fixed in the tests only:**
  - the monk answers its Monastic Tradition (the Way of the Open Hand) at level 3, which rpg-toolkit#3226 requires;
  - the Fog Cloud fixture's host says the fog veils no one. A host with no `Veils` leaves a place unsaid, and a rule across an unsaid place cannot answer (rpg-project#2050).

## Found

- **An inert status still ends, and is told** (rpg-toolkit#3237's second review). A world status whose entry left the list loads inert and keeps its link, so a departure or a keeper's end over its link still ends it. `goneRecord.Inert` (from `status.InertOf` on the copy that left) is passed to `EndedWords`, which words it by the reason's line. The row carries the title the inert load gives it, its id. Pinned red first by `TestAnInertStatusEndedByADepartureIsToldInWords`. Mutant killed: inert not recorded.

- **`given_<status>` stays, and is named.** A plain `given` with a typed giver needs a giver field on status-ended in encounter, and then session, api, protos and web reading it. That is not small. The words already name the giver for a reader, so the reason id is left as it is, a follow-up.
- **An empty `Ended` stays nil.** The doors used to copy `endedResults` with `append(nil, …)`, which turned an empty list into nil. `endedResults` now returns nil when nothing ended (`TestACastHoldingNoStatusesCrossesQuietly` holds it).
- **Mutants**, each tried and restored. All were killed:
  - removal without words;
  - a place without words;
  - `GivenBy` passed for every reason;
  - `GivenBy` never passed;
  - the refusal swallowed;
  - a break's removals without words;
  - an empty `Ended` that is not nil.
- **A contest's removal reason is refused up front** (rpg-toolkit#3240's review). The reason is supplied by the caller. Before this change, a reason the rulebook cannot word was refused only at the end of the call, as `ErrBadStep`, which session does not map, so rpg-api would answer `codes.Internal`. `validateRemoval` now asks the same `EndedWords` before the save is rolled and refuses with `ErrBadAction`. Everything the owner strips ends for the same reason. Every reason a single status words itself is also in the shared table, so asking about the owner answers for all of them. Pinned red first in `TestARemovalWithAReasonNoOneCanWordIsRefused`. Mutants killed: the check skipped; the wrong sentinel.
- **Two survivors, named, not built.** Depart (`depart.go`, the `endedResults` error) and the short rest (`short_rest.go`, the same) both survive when the refusal is swallowed. No reachable input makes either refuse: their reasons are the rulebook's own (`departed`, `rested`). Killing them would take an injected game that cannot word those reasons.
