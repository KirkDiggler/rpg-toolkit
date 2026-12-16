# Run — 2026-12-17 — Loot: the session tells which placements are lootable

Slice [rpg-project#1841](https://github.com/KirkDiggler/rpg-project/issues/1841) of story [rpg-project#1824](https://github.com/KirkDiggler/rpg-project/issues/1824). Base: `rpg-toolkit` `main` at [`f02308649`](https://github.com/KirkDiggler/rpg-toolkit/commit/f02308649aca253e703acbed4520f59ac7a0d558).

## Shipped

- Session pins encounter `v0.343.0` and carries `Lootable` through `projectAtlasPlaced` to the authored atlas and member prop sightings — [encounter provider](https://github.com/KirkDiggler/rpg-toolkit/pull/3079).
- A launched storeroom test site verifies a sword sighting, fixed plinth, observed-empty space after Loot, and no disclosure across the wall; the session README describes the split — [slice](https://github.com/KirkDiggler/rpg-project/issues/1841).

## Decided

- `lootable` says Loot can be tried by placement ID, not what the grant is or whether the attempt succeeds. The member atlas stays fixed; only encounter's testimony says what that member observed — [slice](https://github.com/KirkDiggler/rpg-project/issues/1841).
- Keep Loot, inventory delivery, trade, doors, and resume unchanged; the session only carries the new field — [slice](https://github.com/KirkDiggler/rpg-project/issues/1841).

## Found

- All five base facts held. The existing played loot floor helper already combined the atlas with non-empty sightings, so its assertions passed on the new pin without moving their yardstick — [base check](https://github.com/KirkDiggler/rpg-project/issues/1841#issuecomment-7785989035).
- On the old pin the sword was fixed layout; neither the new live sighting nor the observed-empty sighting existed. The widening case failed because Alice lacked testimony, not because Bob received it. On the new pin alone, the played sighting still lacked `lootable` — [slice tests](https://github.com/KirkDiggler/rpg-project/issues/1841).
- Omitting the copy and copying `Holdable` instead each failed `TestSeenLootablePlacementIsASightingNotFixedLayout`; both mutants were restored. The played loot, sale, tool-door and holdable controls passed before and after — [slice tests](https://github.com/KirkDiggler/rpg-project/issues/1841).

- The player-path golden gains 135 `lootable: false` keys, one per placed shape in nine cell reveals. Removing those lines from the new normalized transcript reproduced the base byte-for-byte. The golden update was lead-authorized after the first module gate exposed it — [gate finding](https://github.com/KirkDiggler/rpg-project/issues/1841#issuecomment-7786185852).

## Mistaken

- The first fixture run omitted the required wall `openings` list; the loader refused it before play. An explicit empty list let the wall fixture reach the behavior assertions before the implementation changed — [played fixture scope](https://github.com/KirkDiggler/rpg-project/issues/1841).
