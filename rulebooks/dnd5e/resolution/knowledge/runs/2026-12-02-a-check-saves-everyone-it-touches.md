# Run — 2026-12-02 — the front gate in the new pieces a check loads and saves everyone its outcome touches

Slice [rpg-project#1422](https://github.com/KirkDiggler/rpg-project/issues/1422) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`b1beba16`](https://github.com/KirkDiggler/rpg-toolkit/commit/b1beba16).

## Shipped

- `CheckInput.Others` and `CheckResumeInput.Others` attach the other participants beside the checker; `CheckOutput.DirtyCharacters` returns every sheet the check changed, built by `dirtyCharacters(cast)` — [rpg-project#1422](https://github.com/KirkDiggler/rpg-project/issues/1422).

## Decided

- The field is named `Others` and the cast is built by `castWithOthers`, as death saves, rests and departures already do — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1422#issuecomment-7333233486).
- `DirtyCharacter` stays the checker's own sheet and its doc points at `DirtyCharacters` — [rpg-project#1422](https://github.com/KirkDiggler/rpg-project/issues/1422).
- No refusal is added for a Guided condition no cast keeps up: the stored condition is the same bytes either way — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1422#issuecomment-7333233486).
- The two-question test uses a test-only die for the first question, because the pinned `rulebooks/dnd5e` does not offer Inspired on a check — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1422#issuecomment-7333288270).

## Found

- A spent Guidance die leaves the caster's coordinator in place when only the checker attaches, and the next bind of the caster fails with `requires missing member`; with the caster attached the coordinator ends by its `empty` part and the caster's sheet comes back to be saved — [rpg-project#1422](https://github.com/KirkDiggler/rpg-project/issues/1422).
- Inspired offers on a check only from `rulebooks/dnd5e` v0.258.0; this module pins v0.257.0 — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1422#issuecomment-7333288270).

## Mistaken

- none observed — [rpg-project#1422](https://github.com/KirkDiggler/rpg-project/issues/1422).
