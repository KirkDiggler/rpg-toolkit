# Run — 2026-12-03 — A thing is given, carried S2b a lenient load keeps what it cannot read

Issue [rpg-project#1453](https://github.com/KirkDiggler/rpg-project/issues/1453) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`418ea774`](https://github.com/KirkDiggler/rpg-toolkit/commit/418ea774).

## Shipped

- `character.LoadFromData` refuses a sheet whose inventory has a row that owns something this build cannot read, instead of dropping it — [rpg-project#1453](https://github.com/KirkDiggler/rpg-project/issues/1453).

## Decided

- The lenient load refuses rather than carrying the row through, because `Load` takes parsed data (a newer build's unknown fields are gone before it is called) and carrying needs a hidden list every reader must skip — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1453#issuecomment-7360355248).
- A row that owns nothing (a count of nought or less, a row that is neither shape) is still dropped with a warning, because there is no thing to lose — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1453#issuecomment-7360355248).

## Found

- The only lenient caller outside tests is `rpg-api` finalizing a draft; the session, the resolution module and the server's view load strictly — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1453#issuecomment-7360355248).
- A lenient load also dropped a rulebook row whose catalogue id it did not know, and a later copy of a repeated authored id, before this change — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1453#issuecomment-7360355248).

## Mistaken

- none observed — [PR](https://github.com/KirkDiggler/rpg-toolkit/pull).
