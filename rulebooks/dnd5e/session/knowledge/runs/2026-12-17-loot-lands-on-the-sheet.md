# Run — 2026-12-17 — Loot S2: Loot lands on the sheet

Slice [rpg-project#1835](https://github.com/KirkDiggler/rpg-project/issues/1835) of story [rpg-project#1824](https://github.com/KirkDiggler/rpg-project/issues/1824). Base: `rpg-toolkit` `main` at [`6226e0560`](https://github.com/KirkDiggler/rpg-toolkit/commit/6226e056044952b1df4422ebe9a845d233eeca88).

## Shipped

- Session pins encounter `v0.342.0`; a placed longsword leaves the floor and enters the sheet as one weapon, then sells through the existing Trade verb; a quiver lands as two `arrows-20` inventory units — [slice example](https://github.com/KirkDiggler/rpg-project/issues/1835).
- `ToolNames` and `ItemNames` advertise full refs; one catalogue lookup checks the ref for Loot, `CheckContent` and held rulebook tools. The same lock still accepts a copy of its own site's custom item — [slice](https://github.com/KirkDiggler/rpg-project/issues/1835).

## Decided

- Tools accept both the catalogue's `tools` ref and the carried `equipment` ref for item grants; a bare rulebook id has no fallback. Invalid or mismatched refs are refused by name rather than accepted by id alone — [slice](https://github.com/KirkDiggler/rpg-project/issues/1835).
- Target selection stays in encounter. Both target kinds use the same delivery; rulebook grants use the catalogue type, id and count, and custom grants keep their existing stamped copy path — [slice](https://github.com/KirkDiggler/rpg-project/issues/1835).

## Found

- The same demo merchant used by `TradeTestSuite` can be placed on the loot test site with `PlaceNPC`; no vendor implementation is needed. Unknown targets still return `loot: no such member`; body loot, hold, keys, trade and custom locks pass the focused controls before and after — [slice](https://github.com/KirkDiggler/rpg-project/issues/1835).
- Red first: the item tables and resolver had no catalogue answers; the load rejected real refs, the content check tried to compile absent blocks, Loot treated the full ref as an authored id, and the lock refused the tool holder and used the raw ref in the refusal — [slice](https://github.com/KirkDiggler/rpg-project/issues/1835).
- Restored mutants: ignoring `Count` failed `TestLootPlacedQuiverLandsTwoOnTheSheet`; rolling all ways failed `TestAShutToolWayIsNeverTheOneAppliedEvenWhenItIsTheBetter`; removing the type check failed `TestRulebookItemByRefNamesTheRefItRefuses/wrong_type` — [slice](https://github.com/KirkDiggler/rpg-project/issues/1835).

## Mistaken

- The first red pass also caught fixture setup errors: required room fields were absent, a placed prop id was prefixed like a door id, and the unknown-target assertion expected the id in a deliberately generic refusal. The fixture and assertion were corrected before changing delivery — [slice](https://github.com/KirkDiggler/rpg-project/issues/1835).
