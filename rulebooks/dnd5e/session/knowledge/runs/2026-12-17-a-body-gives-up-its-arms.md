# Run — 2026-12-17 — Loot is the one call: a body gives up its arms

Slice [rpg-project#1846](https://github.com/KirkDiggler/rpg-project/issues/1846) of [rpg-project#1824](https://github.com/KirkDiggler/rpg-project/issues/1824). Base: `rpg-toolkit` `main` at [`1c310d97b`](https://github.com/KirkDiggler/rpg-toolkit/commit/1c310d97b).

## Shipped

- Adopted the released encounter weapon lists; changed only the encounter pin and its checksum rows, and renamed the keys in 29 session fixtures — [adoption commit](https://github.com/KirkDiggler/rpg-toolkit/commit/5805b30c4).
- Seated the surviving authored arms and explicit template armor as body-loot grants without changing the living sheet; exercised persisted inventory, repeated loot, private delivery, mixed custom and rulebook loot, and a creature looting a body — [slice §2 and §5](https://github.com/KirkDiggler/rpg-project/issues/1846).

## Decided

- The lead ruled to use the stock goblin as the plain guard, keep its no-drop test green before and after, and inject synthetic base armor only in mutant (c) — [fixture ruling](https://github.com/KirkDiggler/rpg-project/issues/1846#issuecomment-7794024205).
- The lead ruled to keep exact custom-control assertions, remove dedicated fixtures' unused authored daggers, and prove mixed loot on the new site — [custom controls ruling](https://github.com/KirkDiggler/rpg-project/issues/1846#issuecomment-7794222455).

## Found

- Human is the only derivable catalogue base, has no armor, and attacks unarmed if its author names no weapon; constructed monster sheets keep AC but not an armor ref — [base inventory](https://github.com/KirkDiggler/rpg-project/issues/1846#issuecomment-7794024205).
- Equipment grants live on persisted member records, separate from the sheet-based equipment and conditions capabilities; the existing loot path already validates and delivers full refs — [base checks](https://github.com/KirkDiggler/rpg-project/issues/1846#issuecomment-7793957336).

## Mistaken

- The initial follow-up attacks treated a downed defender as resetting the player's turn; the selector correctly refused a spent action. The played test now advances the relevant player turns, and the creature-loot test explicitly uses a neutral world-clock setup — [slice §5](https://github.com/KirkDiggler/rpg-project/issues/1846).
- The first control inventory missed that three dedicated fixtures armed their custom-item bearers; the focused pass exposed the extra dagger in exact assertions. The fixtures now inherit unarmed strike and the assertions are unchanged — [control inventory](https://github.com/KirkDiggler/rpg-project/issues/1846#issuecomment-7794222455).
