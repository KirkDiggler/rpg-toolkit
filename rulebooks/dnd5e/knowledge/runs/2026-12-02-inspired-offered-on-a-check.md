# Run — 2026-12-02 — Roll windows S Inspired offered on a check

Slice [rpg-project#1412](https://github.com/KirkDiggler/rpg-project/issues/1412) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`65260e99`](https://github.com/KirkDiggler/rpg-toolkit/commit/65260e99).

## Shipped

- Inspired subscribes to `PostCheckRollOfferChain` and offers its die on the holder's own ability check, as Guided does — [rpg-toolkit#2686](https://github.com/KirkDiggler/rpg-toolkit/pull/2686).

## Decided

- No roll kind is added and `AssessAction` is unchanged, because no frame is built for a check and nothing asks an assess function about one — [issue comment](https://github.com/KirkDiggler/rpg-project/issues/1412#issuecomment-7330655347).
- The check handler tests only the checker's id, the shape Guided uses, because a check event carries no frame — [https://github.com/KirkDiggler/rpg-toolkit/pull/2686](https://github.com/KirkDiggler/rpg-toolkit/pull/2686).
- Two offers on one check are gathered in the order their conditions were applied to the bus, pinned both ways — [https://github.com/KirkDiggler/rpg-toolkit/pull/2686](https://github.com/KirkDiggler/rpg-toolkit/pull/2686).

## Found

- A taken offer ends Inspired on its ref and holder whatever roll it joined, so taking on a check needs no change to `onOfferTaken` — [issue comment](https://github.com/KirkDiggler/rpg-project/issues/1412#issuecomment-7330655347).
- No `session` or `resolution` test makes an Inspired member run an ability check; none changes when the pin moves — [issue comment](https://github.com/KirkDiggler/rpg-project/issues/1412#issuecomment-7330655347).

## Mistaken

- The first edits and test runs went to the shared `rpg-toolkit` checkout instead of the worktree, because a `cd` dropped the `.worktrees/` segment; they were moved into the worktree, the shared files restored, and every gate re-run in the worktree — [https://github.com/KirkDiggler/rpg-toolkit/pull/2686](https://github.com/KirkDiggler/rpg-toolkit/pull/2686).
