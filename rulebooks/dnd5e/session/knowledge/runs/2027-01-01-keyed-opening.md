# Run — 2027-01-01 — Personal Story: keyed opening by recipient

Slice [rpg-toolkit#3301](https://github.com/KirkDiggler/rpg-toolkit/issues/3301) of story [rpg-project#1924](https://github.com/KirkDiggler/rpg-project/issues/1924). Validation base: `feat/1949-session-integration` at [`8f9e919d9d5013d780cf25ec484603633523825f`](https://github.com/KirkDiggler/rpg-toolkit/commit/8f9e919d9d5013d780cf25ec484603633523825f), the draft head of [#3211](https://github.com/KirkDiggler/rpg-toolkit/pull/3211).

## Shipped

- The `feat/story-keyed-stack` review changes add a private projection over original Record entries and authorized Story, with four focused tests and the session README; no dependency or compatibility changes are part of this stack layer — [stacked PR #3313](https://github.com/KirkDiggler/rpg-toolkit/pull/3313).

## Decided

- Validate on the integration stack without downgrading its encounter v0.350.0 pin (peeled tag `3879ef990c20848d99f15aed0e0816f0dfed2075` contains #3299); keep the child draft and retarget it to main before the parent merges, then reconcile and rerun gates after the parent lands — [compatibility update](https://github.com/KirkDiggler/rpg-toolkit/issues/3301#issuecomment-8272529924).
- The source link validates provenance only; authorized Story controls attributed action and retains `Via`, while personal looks use only the selected seat's receipts. Live and catch-up transport are not wired in this layer — [projection scope](https://github.com/KirkDiggler/rpg-toolkit/issues/3301#issuecomment-8270181752).

## Found

- On the exact stack base, five formerly failing selectors, four keyed-opening tests and the beat-literal guard pass together under race (42.847s); fresh `go test -race -count=1 -timeout 25m ./...` passes (session 1343.434s, workbench 1.515s), lint reports 0 issues, and the architecture check verifies 187 proof names — [validation checkpoint #3301](https://github.com/KirkDiggler/rpg-toolkit/issues/3301).
- An earlier open door in the same concealment can disclose the secret without a second keyed look; neither that missing look nor later-command wake provenance is reconstructed. Receipt loss without surviving proof and first-light or trimmed floor are not inferred; reveal-seat filtering with pending reaction cells is outside the demonstrated coverage — [encounter review carry-forward](https://github.com/KirkDiggler/rpg-toolkit/issues/3301#issuecomment-8269689550).

## Mistaken

- No new implementation mistake observed in the stack replay; the original pin-only incompatibility remains documented separately — [blocked main-based attempt](https://github.com/KirkDiggler/rpg-toolkit/issues/3301#issuecomment-8271045442).
