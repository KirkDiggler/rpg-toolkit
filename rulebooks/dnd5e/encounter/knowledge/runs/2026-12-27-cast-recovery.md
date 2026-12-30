# Run — 2026-12-27 — Cast recovery

[Toolkit #3142](https://github.com/KirkDiggler/rpg-toolkit/pull/3142) for [#1944](https://github.com/KirkDiggler/rpg-project/issues/1944). Base: `main` at [`bd94a7ce7`](https://github.com/KirkDiggler/rpg-toolkit/commit/bd94a7ce7).

## Shipped

- RecordCast refreshes changed standing and merges sight deltas after noticeDown — [provider change](https://github.com/KirkDiggler/rpg-toolkit/commit/594e658aa).

## Decided

- Use RecordTrain’s perception path, not initiative as testimony, because a witness who lost sight must retain the old observation — [standing contract](https://github.com/KirkDiggler/rpg-project/issues/1944).

## Found

- The first current sight after Healing Word now agrees with Turn before the next action, and the lost witness regression retains DOWNED after reload — [walk](https://github.com/KirkDiggler/rpg-dnd5e-web/issues/1648#issuecomment-8140665071).

## Mistaken

- The original cast path noticed falls but left recovery invisible until a later refresh — [reproduction](https://github.com/KirkDiggler/rpg-project/issues/1944).
