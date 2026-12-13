# Run — 2026-12-14 — Status work: a member who cannot notice catches no words

Slice [rpg-project#1769](https://github.com/KirkDiggler/rpg-project/issues/1769) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`44ec1ef3`](https://github.com/KirkDiggler/rpg-toolkit/commit/44ec1ef35d34e93d8f1e8d5cc99ce1689aab9f2a).

## Shipped

- `SheetFacts.CannotNotice` carries the sheet's ordered display names and refuses blank names; `perceive` uses its existing sheet response to leave a held listener's live speech facets empty, with the speaker's own case first — [slice](https://github.com/KirkDiggler/rpg-project/issues/1769).
- The new fixture proves the all-false facets, absent catcher/beat/voice/wakes/fact/carrier recognition, and the unchanged speaker, other holds, down, noise and zero-sight controls — [slice](https://github.com/KirkDiggler/rpg-project/issues/1769).

## Decided

- A member who cannot notice perceives nothing of a spoken line, as a down member does, and this module asks the fact nowhere else · options: asking it at every sense here; treating a passive Perception of zero as catching no words (a world NPC has zero and catches words today) · because: sight and noise already read the host's two answers, and words are the one sense that reads neither — [slice](https://github.com/KirkDiggler/rpg-project/issues/1769).

## Found

- The spoken-to creature's direct judgment asks neither the speech facets nor `CannotNotice`; a fresh `Speak` is instead refused by the existing sight requirement when the host answers zero for that target. With an intentionally inconsistent sight answer it catches no words but can still hold the direct judgment; only catcher-based carrier recognition is suppressed here, and prop narration stays unchanged — [slice](https://github.com/KirkDiggler/rpg-project/issues/1769).
- A roll-window landing reuses the facets recorded when the line was said for a bystander who later loses notice or goes down; a down addressee instead makes `Speak` refuse at the line door, and the separately live down filter on carrier recognition is unchanged — [recorded scene at base](https://github.com/KirkDiggler/rpg-toolkit/blob/44ec1ef35d34e93d8f1e8d5cc99ce1689aab9f2a/rulebooks/dnd5e/encounter/rollscene.go#L294-L307).

## Mistaken

- None observed — [slice](https://github.com/KirkDiggler/rpg-project/issues/1769).
