# Run — 2026-12-16 — The next-turn label says what happens outside a fight

Slice [rpg-project#1831](https://github.com/KirkDiggler/rpg-project/issues/1831) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`200f56cb90782a6e09294c0a01c0f06eb34e0fb1`](https://github.com/KirkDiggler/rpg-toolkit/commit/200f56cb90782a6e09294c0a01c0f06eb34e0fb1).

## Shipped

- The released `next turn` label and `SayPart` sentence now name the outside-fight world round; only those two production strings changed — [rpg-project#1831](https://github.com/KirkDiggler/rpg-project/issues/1831).
- Updated two exact wording pins and regenerated six story transcripts; the status and effects READMEs describe the shipped count and its two existing limits — [rpg-project#1831](https://github.com/KirkDiggler/rpg-project/issues/1831), [rpg-project#1803](https://github.com/KirkDiggler/rpg-project/issues/1803).

## Found

- The session's played tests pin one Wait, the sixth walk step at speed 30, the holder's turn in a fight, and the next world rise if the fight ends first; the architecture page already describes this and quotes neither changed string — [rpg-toolkit#3070](https://github.com/KirkDiggler/rpg-toolkit/pull/3070).
- No downstream literal wording pin needs a change; the API authoring handler test compares every served field with the current `status.Words()` instead of a copied table — [`status_words_test.go:39–52`](https://github.com/KirkDiggler/rpg-api/blob/bb70cdaceb3235ba0459d4e7499bb51e296b561d/internal/handlers/dnd5e/authoring/v1alpha1/status_words_test.go#L39-L52).

## Mistaken

- None observed — [rpg-project#1831](https://github.com/KirkDiggler/rpg-project/issues/1831).
