# Run — 2026-12-02 — a run that closes keeps nothing up

Slice [rpg-project#1430](https://github.com/KirkDiggler/rpg-project/issues/1430) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`e5f67ebc`](https://github.com/KirkDiggler/rpg-toolkit/commit/e5f67ebc).

## Shipped

- A run that closes by an ending puts every player through depart in the commit that closes it, before the seats clear, so the stored sheets of a closed run hold no cast and no cast-kept condition — [rpg-project#1430](https://github.com/KirkDiggler/rpg-project/issues/1430).
- A leaver whose leaving ends a hold they were its last target of now has the effects taken off their own stored sheet; before, only the caster's sheet was written — [rpg-project#1430](https://github.com/KirkDiggler/rpg-project/issues/1430).
- Four tests on the speak hall with an ending and a real Guidance cast — [rpg-project#1430](https://github.com/KirkDiggler/rpg-project/issues/1430).

## Decided

- The departure runs in `commitAt`, once (End sets a flag), and a refusal fails the commit with nothing written, as Exit and End do; the removals are not told as beats because the encounter is closed — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1430#issuecomment-7335384708).

## Found

- `leaverChanged` ignored effects a hold's break took off the leaver, so Exit of the member a cast is on left the die on their sheet; fixed in depart.go — [rpg-project#1430](https://github.com/KirkDiggler/rpg-project/issues/1430).
- Other ways a stored sheet can hold a cast whose holder is not in hand: a run the host abandons without End (its seats stay, documented); a crash between the departed sheets' saves and the run's save on an unfenced repository; a member who is removed from the run by anything but Exit and End — none found besides those — [rpg-project#1430](https://github.com/KirkDiggler/rpg-project/issues/1430).

## Mistaken

- My first reading of the failing fighter assertion blamed the ending path; the cause was `leaverChanged`, found by exiting the target alone — [rpg-project#1430](https://github.com/KirkDiggler/rpg-project/issues/1430).
