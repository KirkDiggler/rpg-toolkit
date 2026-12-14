# Run — 2026-12-15 — a status’s count is named and can be scaled

Slice [rpg-project#1790](https://github.com/KirkDiggler/rpg-project/issues/1790) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`681cc8e1e`](https://github.com/KirkDiggler/rpg-toolkit/commit/681cc8e1e344f9a6bd397e25001b1d003b7f9cac).

## Shipped

- The encounter arms a timer per application and count, saves its count when nonempty, and removes every count when its application is cleared or its holder leaves — [rpg-project#1790](https://github.com/KirkDiggler/rpg-project/issues/1790).
- `ScaleStatusLapse` shortens the remaining world rounds without advancing time; a zero result removes the timer and immediately signals `StatusLapsed` with its count and optional host cause — [rpg-project#1790](https://github.com/KirkDiggler/rpg-project/issues/1790).

## Decided

- The former one-timer-per-application decision becomes one timer per application and count, and a running timer can be scaled · options: the host invents a second application ID for a second count (clearing cannot find it and a stale one could end a later giving); the host clears and re-arms to scale (it has to read and compute the rounds left and announce a zero result itself) · because: the timer table already owns due rounds and the announcing of lapses — [rpg-project#1790](https://github.com/KirkDiggler/rpg-project/issues/1790).
- Announcing an immediate lapse follows R5 like the clock verbs: validate before mutation, delete before announcing, and discard the encounter unsaved if announcing fails — [encounter atomicity at base](https://github.com/KirkDiggler/rpg-toolkit/blob/681cc8e1e344f9a6bd397e25001b1d003b7f9cac/rulebooks/dnd5e/encounter/doc.go#L564-L594).

## Found

- The same saved timer slice flows through `ToData`, `WorldView`, and checkpoint snapshots; the head-piece round trip needs no new projection field, and the old format with a timer but no `count` key loads and fires as before — [rpg-project#1790](https://github.com/KirkDiggler/rpg-project/issues/1790).
- The session announcer reads lapse fields individually; neither its player view nor the server exposes remaining status rounds, and this slice adds no such read — [rpg-project#1790](https://github.com/KirkDiggler/rpg-project/issues/1790).

## Mistaken

- none observed — [rpg-project#1790](https://github.com/KirkDiggler/rpg-project/issues/1790).
