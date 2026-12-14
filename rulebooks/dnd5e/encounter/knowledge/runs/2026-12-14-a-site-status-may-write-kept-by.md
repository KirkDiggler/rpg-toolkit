# Run — 2026-12-14 — a site’s status may write kept_by

Slice [rpg-project#1779](https://github.com/KirkDiggler/rpg-project/issues/1779) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`6c92d8c82`](https://github.com/KirkDiggler/rpg-toolkit/commit/6c92d8c820e732f3b5a5f9cd60a593f8bb135b98).

## Shipped

- The site loader recognizes `kept_by`, refuses it at its own path if the status omits `changes` or its value is not one word, and carries it unchanged in the authored JSON — [rpg-project#1779](https://github.com/KirkDiggler/rpg-project/issues/1779).
- The loader’s comments and the encounter authoring reference explain the shape check and leave interpretation to the rules — [rpg-project#1779](https://github.com/KirkDiggler/rpg-project/issues/1779).

## Decided

- The loader accepts `kept_by` at a status’s top level and judges only that it is one word on a status with changes · options: ask the host for the list of top-level words with a new `LoadInput` capability; accept any unknown top-level word and leave it to the rules · because: the file owns the settled list of top-level words and the rules own their values, one new word does not warrant a capability, and an open list lets a misspelt `maintenence` through to a later, worse refusal — [rpg-project#1779](https://github.com/KirkDiggler/rpg-project/issues/1779).
- Site read-back keeps its existing status sentence; the host’s separate status read-back gets “kept up by the one who gave it” from `status.Say` — [rpg-project#1779, read-back](https://github.com/KirkDiggler/rpg-project/issues/1779).

## Found

- The declaration is a `StatusSpec` map marshaled whole by `statusesOf`, and line grants copy its raw JSON into `GrantedStatus.Grant.Status`; no compiled field is needed — [rpg-project#1779](https://github.com/KirkDiggler/rpg-project/issues/1779).
- The tests first refuse `kept_by` as an unknown word, then show canonical carry-through, exact-path shape refusals, acceptance of `somebody-else` at this layer, and unchanged site read-back; the existing picture and castle hash controls stay green — [rpg-project#1779](https://github.com/KirkDiggler/rpg-project/issues/1779).

## Mistaken

- none observed — [rpg-project#1779](https://github.com/KirkDiggler/rpg-project/issues/1779).
