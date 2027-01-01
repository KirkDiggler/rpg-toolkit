# Run — 2027-01-01 — a count is its holder's

This run builds Kirk's ruling 23a for story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949): the encounter keys a status lapse by holder as well as by application and count. It starts from `main` at [`1cac9e453`](https://github.com/KirkDiggler/rpg-toolkit/commit/1cac9e453) and touches the `rulebooks/dnd5e/encounter` module only.

It is a key fix only, under Kirk's caution on clocks ("it's not a tick, it's not a clock anything, it's a turn or a round ended"). It adds no new clock, no new kind of timer, and no out-of-fight machinery.

## The flaw

- `lapseKey(application, count)` had no holder in it.
- `armLapse` stored by that key, so a second holder's arm replaced the first holder's timer.
- `ClearStatusLapse` refused "count … is held by X, not Y".
- `ScaleStatusLapseInput` could not name a holder.
- Session passes a status's link as `Application`. So every status given to several holders under one link shared one timer.

This was live for authored places. Each occupant's marker, given under the place's link, starts a `touched` count outside a fight, and only the last occupant's timer survived. It would also hit Song of Rest's hearers, Turned, and authored statuses given by a multi-target cast.

## Shipped

- **The key is `{application, count, holder}`** (`lapseKey(member, place, application, count)`).
  - The application and the count are each NUL-escaped and terminated.
  - The holder follows, as `m<member>` or `p<place>`, so a member and a place of one name never alias.
  - The holder comes last. Timers due in one round therefore pop by application, then count, then holder. A single holder's order is exactly as before.
  - `lapsesData` sorts by the same key.
- **`ArmStatusLapse`** replaces only the same holder's timer.
- **`ClearStatusLapse`**:
  - Stop-one takes the named member's count. Another holder's count of the same name is not hers, and is left running with no error.
  - The clear-all form (no member, no count) still takes every holder's timers of the application. Casts and concentration use it.
- **`ScaleStatusLapseInput` gains `Member` and `Place`, and exactly one is required.** An empty holder cannot name a timer now, and guessing one would scale someone else's, so it is refused in words.
- **Restore** refuses one holder's application/count listed twice. Two holders of one pair load as two timers.
- **Docs:** the data, input and output docs say an application may be shared by several holders, each with its own timer.

## Saved shape

`StatusLapseData` is unchanged: it already carried `Member` and `Place`. A saved run loads exactly as before. Replay and reconnect code never reads the key. It is built from the saved record at load, so nothing persisted or replayed is keyed the old way.

The #3315 evidence code (`2027-01-01-keyed-reconnect-evidence.md`) does not touch lapses.

## Tests

`status_lapse_holder_internal_test.go` and one `WorldRoundSuite` case cover the following. All were red at `main` except the clear-all.

- Two holders of one application and count each lapse at their own round.
- Re-arming one holder's count replaces only hers.
- Stopping one holder's count leaves the other.
- Scaling one holder's count leaves the other.
- Scaling needs exactly one holder.
- **The live flaw:** two occupants of a place, with app `pit` and count `touched`, each lapse. At `main` only bob's did.
- The clear-all takes every holder's timers.
- Every holder's timer is saved and loaded, and one holder's pair listed twice is refused.
- Pop order is application, count, holder.
- Keys never alias holders.
- A place and a member holding one pair are two holders (`WorldRoundSuite`).

## What existing tests changed

- **One expectation changed, as the ruling requires.** `TestStatusLapseStopOneCountRefusesAnotherHolder` pinned the refusal "held by "bob", not "alice"". It is now `TestStatusLapseStopOneCountLeavesAnotherHoldersCount`: stopping alice's count stops nothing, and bob's lapses on time.
- **Inputs only:** nine existing `ScaleStatusLapse` calls now name their holder (`Member: "bob"`, or `Place: wrPit`). Every expected output is unchanged.

## What session must change

- `land.go:546`: `ScaleStatusLapseInput` must carry `Member: encounter.MemberID(change.Member)`. Without it, every scale is refused.
- `land.go:480` (the clear) and `:540` (the arm) already pass `change.Member`. They need no change, and a clear for one holder is no longer refused while another holds the count.
- `statuses.go:698` and `places_authored.go:191` use the clear-all, which is unchanged.
- `places_authored.go:131` arms with `Place`, which is unchanged.

Measured by pointing session at this encounter and running its tests:

- unchanged session: the scale tests fail (land suite, coffee rounds, drunk);
- with the one line: the same result as against `main`'s encounter.

Five session tests fail against `main`'s encounter too: the beat family, the castle transcript, two next-turn late joiners, and the gatehouse example. Session's encounter bump owes those anyway; they are not this change.

## Not here

- `placeLinked`'s doc (`resolution/courier_carry.go`) says a place's count "can be lapsed by its holder, link and name". With this change that becomes true. It lives in the resolution module, so it is untouched here.
- The architecture drawing (`docs/architecture/draw/two_clocks.go`) lists `ScaleStatusLapseInput`'s fields without the holder. It is its own module and is not updated here.
