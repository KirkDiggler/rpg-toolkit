# Run — 2026-12-14 — the session asks the keeper sentinel

Part 2 of [rpg-project#1782](https://github.com/KirkDiggler/rpg-project/issues/1782), in [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`64514b20450c848e77366c1a190ac58508691ab7`](https://github.com/KirkDiggler/rpg-toolkit/commit/64514b20450c848e77366c1a190ac58508691ab7).

## Shipped

- Session reads resolution's `ErrNoStatusKeeperSheet` at the giving boundary and preserves `ErrNoSheet` for the host; a private marker selects the table's keeper label, and other rules refusals keep the old no-application path — [rpg-project#1782](https://github.com/KirkDiggler/rpg-project/issues/1782).

## Decided

- The session asks resolution's named refusal and matches no sentence · options: keeping the suffix match guarded by tests · because: one module does not read another's sentence — [rpg-project#1782](https://github.com/KirkDiggler/rpg-project/issues/1782).

## Found

- Pinning resolution `v0.112.0` changed only its requirement and checksums; both session suites passed before the session read the new sentinel — [resolution PR](https://github.com/KirkDiggler/rpg-toolkit/pull/3041).
- In an ordinary `tipsy` table move, removing the receiver's sheet before the move stopped at discovery and removing it during the save roll stopped at witness recording; neither committed a status refusal. Missing receiver admission is `ErrBadParticipant`, not the missing-keeper signal. Neither trial produced the requested red — [rpg-project#1782](https://github.com/KirkDiggler/rpg-project/issues/1782).

## Mistaken

- Reading the answer to the hold on PR #3039 exposed that the table gave the keeper label to every rules refusal translated as `ErrNoSheet`, not just the keeper's — [rpg-toolkit#3039](https://github.com/KirkDiggler/rpg-toolkit/pull/3039).
