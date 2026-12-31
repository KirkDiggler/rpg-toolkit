# Run — 2026-12-31 — Classes to level 3: a giving names its cause, an ending its words (encounter half)

This run covers the encounter half of [rpg-project#2057](https://github.com/KirkDiggler/rpg-project/issues/2057) (origin and deepening) and [rpg-project#2059](https://github.com/KirkDiggler/rpg-project/issues/2059) (an ending's words), part of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949).

- Base: `rpg-toolkit` `main` at [`5d89ad95e`](https://github.com/KirkDiggler/rpg-toolkit/commit/5d89ad95e).
- Module: `rulebooks/dnd5e/encounter` only.
- The rests-on comment was posted before any code ([comment](https://github.com/KirkDiggler/rpg-project/issues/2057#issuecomment-8248014112)).

## Shipped

- **`ActivationResult.Origin *ResultOrigin{Kind, ID, Link}`**, on status-given only.
  - It holds the rules' origin, verbatim, and the link of the held copy whose step gave it.
  - `nil` writes no key, which means "not said".
  - A set origin with no Kind or no ID is refused (`ErrInvalidData`).
  - An empty Link writes no key: a door gave it.
- **`ActivationResult.Deepened *ResultDeepened{Resource, Before, After}`**, on status-given only.
  - `nil` means the giving put a copy on.
  - Resource is required. Before and After are always written, so a 0 is a stated 0.
  - Amount, Before and After on the result itself stay refused on a giving, so a count is read in one place.
- **`Description` on status-ended**: allowed, written with `omitempty`, and the Reason id is kept beside it.
- Origin and Deepened are refused on every other kind, status-ended included: an ending's reason already says why it ended.

## Decided

- **Words allowed, not required (#2059).** Requiring them now would refuse every ending told today:
  - every resolution and session caller;
  - every rest and fight-end door;
  - this module's own area membership (`makeSightAreaTransition`), which has no words to give and must not invent any (law C1).

  The staging:
  1. this PR allows the words;
  2. the rulebook words every reason, with a sweep;
  3. resolution copies the words and refuses a wordless ending in its own test;
  4. a later encounter PR may require Description, once an area's ending has a source of words.
- **A pointer per cause, not flat fields.** A zero struct cannot tell "not said" from "said empty", so each cause is a pointer. A count is a stated number inside a set deepening, never a bare zero on the result.
- **No Max.** The table asked for "level 2", and resource, before and after say that. Max (and the rulebook's `Reached`) has no reader yet, so it is not carried.

## Proof

- **Per-observer truth, at the doors** (`result_cause_test.go`):
  - With billy's giving's cause set or not, alice's and bob's View and story are byte-identical. They are not told billy's giving.
  - With alice's ending's words set or not, billy's View and story are byte-identical.
- **Main against head, nothing new set.** This was a throwaway probe, not committed. One fight scene ran three result doors: TellGiven to a player, to a monster and to a player out of sight; TellEnded; and TellActivationResults with a giver and a given. For four members, the View and story at every step were byte-identical, 113 lines. The saved data was identical except the random entry ids.
- **Old records.** That probe's data, saved at main, loads at head. Every member's story reads, and a re-save is byte-identical to main's bytes. Nothing in encounter decodes a result payload, so an old record can neither panic nor drift.
- **Mutants**, each tried and restored. All were killed:
  - the origin, the deepening or the words dropped from the payload;
  - each half-said check dropped, and the cause check not called;
  - origin or deepening allowed on other kinds;
  - a zero count omitted;
  - an empty link written;
  - the origin or the words key always written;
  - words required on an ending.
- Two older pins changed on purpose:
  - the closed-shape field list gains Origin and Deepened, and the cause types are held to primitives;
  - "condition removed forbids description" becomes "forbids origin".

## Next, not built here

- **Resolution:**
  - put the rulebook's words for an ending on `goneRecord.removal()` and on `PlaceEnded` (its own type), as the #2059 comment lays out;
  - word the `given_<status>` ending it composes today.
- **Session:**
  - copy `From` into `Origin` (Kind and ID as the rules' origin strings, `FromLink` as Link) and `Deepened` into `Deepened` at each of the five places it builds a status-given result;
  - copy an ending's words into `Description`.

  Session copies and derives nothing.
- **This module:** require Description on status-ended once every writer has words, area membership included.
