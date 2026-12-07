# Run — 2026-12-08 — a status that is given is told

Part of [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448), slice [rpg-project#1601](https://github.com/KirkDiggler/rpg-project/issues/1601); the gap it closes is [rpg-project#1580](https://github.com/KirkDiggler/rpg-project/issues/1580); the door it calls is `Encounter.TellGiven` of [rpg-project#1600](https://github.com/KirkDiggler/rpg-project/issues/1600).

## Shipped

- `giveStatusGroup` tells each giving it lands through `Encounter.TellGiven`, in the landing's `Record` step (after the sheets are saved): one condition-applied entry naming the holder, by the status's own name, with the detail `starts over` when a second giving started the count over. Every road (a line, a prop's option, a thing's due status, a creature's state) passes there.
- `testdata/a-status-that-is-given-walk.yaml` (cut from the runs-out site: statuses with no words of their own, one ignored at a second giving, one started over; a line giving to the speaker and one to the creature spoken to) and `a_status_that_is_given_test.go`.
- Pin: encounter `v0.331.1` to `v0.332.0`; tidy moved nothing else.

## Decided

- A status that holds nothing puts nothing on a sheet, so it has no condition to address and no ending: it is not told.
- The address told is the holder's entry whose source is the application; a second giving that starts over lands no new entry, so it is read off the holder's own sheet with `conditions.HeldAddresses`, the one reader of that package this module may reach.

## Found

- `Effects` of a give-status answer is empty for a second giving that starts over, so the address cannot come from the answer then.
- No existing test pinned a story's beats or counts after a status was given: the whole suite passed with the telling in, once it used only the allowed reader of `conditions`.

## Mistaken

- My first form read `conditions.LinkedConditionData` directly, which `TestSessionConstructsNoCheck` refuses; found by a trial run before the first commit.
