# Run — 2026-12-17 — Loot is the one call: placed item sightings

Slice [rpg-project#1839](https://github.com/KirkDiggler/rpg-project/issues/1839) of story [rpg-project#1824](https://github.com/KirkDiggler/rpg-project/issues/1824). Base: `rpg-toolkit` `main` at [`91c05e97f`](https://github.com/KirkDiggler/rpg-toolkit/commit/91c05e97ffb452104b1a3d4ea02012d766d8ee94).

## Shipped

- The truth atlas flags standing item placements as lootable; a member's atlas keeps fixed placements, while their prop sightings carry current, remembered, and observed-empty item testimony — [encounter PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Flootable-is-told).
- The two-room tests exercise sight through a door, absence after loot, remembered geometry, the distinct holdable flag, and testimony through a checkpoint; the module README describes the two reads — [encounter PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Flootable-is-told).

## Decided

- `Lootable` is presence of an item binding, distinct from `Holdable`; the flag carries no grant data and neither changes Loot's rules nor says a Loot attempt will succeed — [slice §2](https://github.com/KirkDiggler/rpg-project/issues/1839).
- The lead kept the loot controls and moved the item-floor assertions to member sightings, using the truth atlas for global removal; the baseline checkpoint control uses a placed holdable, with a separate lootable round trip once the engine produces lootable sightings — [reported control gap](https://github.com/KirkDiggler/rpg-project/issues/1839#issuecomment-7785239820).

## Found

- F1–F6 hold on `origin/main`; the two placed `Holdable` checks that choose fixed layout versus observation are `permits` and `appendMutablePresences` — [base check](https://github.com/KirkDiggler/rpg-project/issues/1839#issuecomment-7785214286).
- Existing prop testimony persists as an opaque payload: the remembered lootable placement round-trips after the live item has gone, without adding a field to `data.go` — [encounter PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Flootable-is-told).
- The custom-item fixture adds `knowledge_changed: true` to sighted entries 5 and 6 and a `cloak-on-the-peg` holding to each viewer; the revised test pins both differences and compares the rest of the story, checkpoint, and Hold reply exactly — [full-gate finding](https://github.com/KirkDiggler/rpg-project/issues/1839#issuecomment-7785420389).

## Mistaken

- An unused fixture import stopped the first baseline control command before the root package compiled; removed the import, then ran the baseline controls and saw the four intended behavioral failures separately — [encounter PR](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr+head%3Afeat%2Flootable-is-told).
- The focused filter missed the old custom-item control; the full gate surfaced its outdated byte-equivalence premise before the push — [full-gate finding](https://github.com/KirkDiggler/rpg-project/issues/1839#issuecomment-7785420389).
