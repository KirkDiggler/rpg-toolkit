# Run — 2026-12-05 — A status is due: an ability that gives a status

Slice [rpg-project#1555](https://github.com/KirkDiggler/rpg-project/issues/1555) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at `3e5ffaa0`.

## Shipped

- An effect whose body is a status an author defined is paid like any ability, refused while its user holds the application, and says in `Output.DueStatuses` that the status is due; it gives nothing itself — [https://github.com/KirkDiggler/rpg-project/issues/1555](https://github.com/KirkDiggler/rpg-project/issues/1555).
- `ActionInput.StatusApplicationID` carries the application the session names; the module pins dnd5e `v0.274.0` (tidy moved only that line and two `go.sum` lines) — [https://github.com/KirkDiggler/rpg-project/issues/1555](https://github.com/KirkDiggler/rpg-project/issues/1555).

## Decided

- The refusal while held reads `already holding <the definition's name>`: Rage's form is the rules' lower-cased condition name, and a status's name lower-cased reads wrong ("already bull's strength"), so the rules' own fallback form is used — [https://github.com/KirkDiggler/rpg-project/issues/1555](https://github.com/KirkDiggler/rpg-project/issues/1555).
- The machine says what is due through a step wrapper and one ask in `resolveOn` beside `usedUpItems`, because `Output` is built in exactly one place and a refused or failed use returns no output at all — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1555#issuecomment-7421757340).
- A status effect used by someone who is not in the run is `ErrBadAction`, as a gift is, so nothing is said to be due to nobody — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1555#issuecomment-7421757340).
- `DueStatus` carries no source ref: the session handed the definition in and knows it; `CharacterID` is the one who gave it — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1555#issuecomment-7421757340).

## Found

- A linked application's stored conditions carry no top-level `ref` key, so `conditionRefs` reads an empty list for a sheet that holds a given status; `savedConditions` (the raw blobs) is the reader that shows them — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1555#issuecomment-7421757340).
- Asking for the due statuses before the charge cannot be caught by any test here: an unpaid use returns no output, so the position of the ask carries nothing the output could show — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1555#issuecomment-7421757340).

## Mistaken

- The tonic block first said `ability: str`, which the status compiler refuses (`strength`); the first run of the tests showed it — [https://github.com/KirkDiggler/rpg-project/issues/1555](https://github.com/KirkDiggler/rpg-project/issues/1555).
