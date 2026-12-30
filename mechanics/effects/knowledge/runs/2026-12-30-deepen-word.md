# Run — 2026-12-30 — deepen-1 the leaf's fifth Again, Deepen

Slice [rpg-project#1997](https://github.com/KirkDiggler/rpg-project/issues/1997) of [rpg-project#1991](https://github.com/KirkDiggler/rpg-project/issues/1991), story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`369ecd303`](https://github.com/KirkDiggler/rpg-toolkit/commit/369ecd303). The tag is minted at merge (a minor bump from `v0.10.1`) and named on the issue then.

## Shipped

- `Again` gains `Deepen`. `Status` gains `Deepens Deepening{Resource string; By pools.Amount}`. `Check` refuses:
  - Deepen with no Deepens;
  - Deepens without Deepen, a fleeting status included;
  - an undeclared resource;
  - `All`, `From`, or an `N` below 1.

  The "again is not set" message names five words — [rpg-project#1997](https://github.com/KirkDiggler/rpg-project/issues/1997).
- `Held.Take` (and so `Give`) deepens when one copy of the name is held: the first such copy's resource fills by the amount, up to its Max. No copy is added, nothing fires (not even Taken) and nothing ends. The giving's Link, Given and resources are dropped. With none held, the status is added as with Stack — [rpg-project#1997](https://github.com/KirkDiggler/rpg-project/issues/1997).
- `Held.Deepens(given) (Deepened, bool, error)` reports what Take does. `Deepened{Status, Link, Resource string; Before, After, Max int}` names the held copy, never the giving's link, and its Max is the held copy's, which capped the fill. Two readings, both false for the zero `Deepened`:
  - `Unchanged()`: the copy was already at Max.
  - `Reached()`: this giving brought the copy to Max from below.

  [rpg-project#1997](https://github.com/KirkDiggler/rpg-project/issues/1997), [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3184).
- `Deepens` and `Take` share every refusal: a giving whose resource is still sized by `From` is refused by both, with the same error — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3184).
- **Ending by link, as it is today**, is pinned by `TestEndingByLinkTakesBackNoShareOfADeepenedCount` and said in the `Deepen` and `Take` docs. A deepened copy keeps the first giving's link. Ending that link ends the whole status, whoever deepened it. Ending a later giving's link takes nothing back — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3184).
- `doc.go` lists the fifth word.

## Decided

- **The report is a query beside Take, not a new return value.** `Take`'s signature stays, so resolution's one caller (`takeStatus`) builds unchanged on re-pin. `Take` and `Deepens` read the same internal `deepening`, so the report and the taking cannot disagree. This is the same promise `Ask`/`Hear` make — [rpg-project#1997 "What the leaf reports"](https://github.com/KirkDiggler/rpg-project/issues/1997).
- **The cap is the held copy's own Max, through `pools.Pool.Apply`.** The arithmetic is not repeated in the leaf.
- **A held copy that does not declare the resource fails Take**, leaving `h` unchanged. Take's only error until now was an unresolved size, and a silent no-op would hide a definition drift.
- **With two held copies the first is deepened.** Take never makes two; a caller-built pair is the only way to get one, and dnd5e's `heldOnce` is deepen-2's.
- **A giving at Max still deepens** (`true`, `Unchanged()`). It is not refused, so a door tells "unchanged" rather than "already held".
- **The first version's `AtMax()` is renamed** to `Unchanged()`, with `Reached()` beside it. `AtMax` read as "is at Max now": it answered false for 5 to 6 of 6, and true for the zero report. `Unchanged` says what a door tells ("nothing changed"). `Reached` is the moment #3177 and G2 care about, so a door does not re-derive it. Both test `Resource != ""`, so the zero report claims nothing — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3184).
- **No per-link share is built.** "Each link's share of a deepened count" is named as a later opt-in on the status, and nothing here forecloses it: a share recorded on the held copy and drained on its link's ending, rather than the whole copy ending. Sickening Radiance is the rule that wants it ("any levels of exhaustion caused by this spell go away when the spell ends") — [rpg-project#1997](https://github.com/KirkDiggler/rpg-project/issues/1997), carried to rpg-project#1999 beside D1.

## Found

- Every rests-on fact held at `369ecd303` — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1997#issuecomment-8237613770).
- **Re-pin, measured.** I pointed `rulebooks/dnd5e` at this tree with a throwaway `replace`, then restored it. `go test ./...` fails exactly two tests, both pinning the old "again is not set" message:
  - `status` `TestGameCheckSuite/TestEachStatusIsReadToo` (`kinds_check_test.go:118`);
  - `TestDecodeSuite/TestTheLeafsRefusals` (`kinds_decode_test.go:41`).

  `go vet ./...` is clean in `resolution` and `session` with the same replace. The review ran session's full test suite on the same re-pin, and it passes. No switch outside the leaf names every Again.
- **Behaviour the next slices own:** resolution's courier `take` assumes a given status is appended as the newest copy (`courier_carry.go:404-463`). For a Deepen status that is wrong; deepen-3's P3 owns it. dnd5e's `statusData` does not carry `Deepens` yet (deepen-2 F4). No rulebook status uses Deepen until deepen-2.
- **Mutants**, each run on the working tree and restored:
  - Fill the giving appended as the newest copy rather than the held one: killed (7 deepen tests).
  - Drop the Max clamp in `pools.Apply`: killed (`TestDeepeningStopsAtMax`, `pools` `TestFillStopsAtMax`).
  - Fire Taken on the held copy: killed (`TestADeepeningGivingFiresNothing`, `TestGiveDeepensAsTakeDoes`).
  - Report the giving's link: killed (`TestADeepeningGivingFillsTheHeldCopy`, `TestDeepeningStopsAtMax`).
  - Drop the Deepens check: killed (8 cases of `TestCheckRefusesABadDeepen`).

## Mistaken

- The first version's doc said "the report and the taking cannot disagree" while `Take` alone refused an unresolved size, so `Deepens` answered true where `Take` errored. The review found it, and the check now lives in the shared step.
- `AtMax` was named for a reading it did not have (see Decided).
- The first version left the link question unsaid: what ending by link does to a deepened copy was on no list. The review named it with Sickening Radiance.

- The first run of the "newest copy" mutant matched a line that also appears in `Pay`, so it was refused and that run tested nothing. It was re-anchored on the deepen branch and rerun, and then it was killed.
