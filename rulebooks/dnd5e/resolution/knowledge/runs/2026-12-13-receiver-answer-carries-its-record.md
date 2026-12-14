# Run — 2026-12-13 — Status wiring: a receiver's answer carries its record

Slice [rpg-project#1780](https://github.com/KirkDiggler/rpg-project/issues/1780) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`936a7dd98`](https://github.com/KirkDiggler/rpg-toolkit/commit/936a7dd98a2c3887101868b43524b30e33330f74).

## Shipped

- `GiveStatusReceiverOutcome.Address` names the record actually held after the give in both forms of single give and in group gives, including repeat and restart; no effect or ending is added. Sheet-backed tests cover kept and ordinary self-gives, a monster, two keepers, and the no-address cases — [rpg-project#1780](https://github.com/KirkDiggler/rpg-project/issues/1780).

## Decided

- A receiver's answer carries the address of its own record · options: have the caller form the address from the application ID (this would leak record addressing into session and its architecture check refuses that), or put renewed records back in `Effects` (that would describe a restart as fresh delivery) · because: resolution already says what happened to each receiver in the answer — [rpg-project#1780](https://github.com/KirkDiggler/rpg-project/issues/1780).
- Name the receiver's benefit for a giver-kept status, including self-use, and the receiver's coordinator whose source is the application ID for an ordinary status · option: name the benefit for every status · because: an ordinary status's telling and ending are already paired on the application's record — [rpg-project#1780](https://github.com/KirkDiggler/rpg-project/issues/1780).

## Found

- The ordinary receiver holds two linked records, not one. On a self-give both possible coordinator roles resolve to the giver's ID, so the machine reads the declared role once from the already validated library at compile time. Final receipt projection reads conditions by application and role on the actual resolved sheet, including clean sheets; it does not construct a condition address — [rpg-project#1780](https://github.com/KirkDiggler/rpg-project/issues/1780).
- Base session and API had no receipt readers at `origin/main` and `origin/dev` respectively; the adoption slice consumes this field. The whole-receipt equality controls now clear only `Address` on copies so they still assert all prior fields unchanged, while the new tests assert `Address` against the stored record — [rpg-project#1780](https://github.com/KirkDiggler/rpg-project/issues/1780).

## Mistaken

- The brief treated an ordinary receiver as having one record and additive fields as invisible to whole-value equality. The base sheet and tests showed both assumptions were false; the lead ruled on record identity and the narrow control adjustment before implementation — [rpg-project#1780](https://github.com/KirkDiggler/rpg-project/issues/1780).
