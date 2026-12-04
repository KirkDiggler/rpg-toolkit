# Run — 2026-12-05 — items, coins and keys: a second giving of a status that starts over, in the session

Slice [rpg-project#1572](https://github.com/KirkDiggler/rpg-project/issues/1572) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`e2ac5d9d`](https://github.com/KirkDiggler/rpg-toolkit/commit/e2ac5d9d).

## Shipped

- `askStatus` hands `CompileOutput.Again` in as `GiveStatusInput.Again`; an answer that is `AlreadyHeld` and `StartedOver` is a giving the session carries out again (room asked first, heal landed, when-given acts for the caller, count set through `armOrClear`), one that is `AlreadyHeld` alone is skipped as before; a site and six tests; no pin moved — [rpg-project#1572](https://github.com/KirkDiggler/rpg-project/issues/1572).

## Decided

- One method, `askedStatus.given`, is the single reading of "a giving the session carries out", used by the room check, the due ahead-check, the pre-pay ask and the landing loop, so no place reads `AlreadyHeld` alone — [Rests on, F2](https://github.com/KirkDiggler/rpg-project/issues/1572#issuecomment-7426732574).
- `armOrClear` is called unchanged for a second giving that starts over: a count replaces the first's, no count clears it — [rpg-project#1572 Decided before filing](https://github.com/KirkDiggler/rpg-project/issues/1572).

## Found

- A three-round tonic used two rounds in is used again with the first count already due: the status is given afresh and shows its words twice at the pins, so the issue's test 2 as worded passes before any change; the test uses the second tonic one round in — [rpg-project#1572](https://github.com/KirkDiggler/rpg-project/issues/1572).
- A rest tells a status that ends as one condition-removed entry named by the status (`Reason: rested`) at the pins, and the ref is still `dnd5e:conditions:linked-effects` — [Rests on, F6](https://github.com/KirkDiggler/rpg-project/issues/1572#issuecomment-7426732574).

## Mistaken

- A first copy of the site lost its header and keys to a text replace that matched the word `statuses:` inside a comment; the site was rebuilt and loads — [rpg-project#1572](https://github.com/KirkDiggler/rpg-project/issues/1572).
