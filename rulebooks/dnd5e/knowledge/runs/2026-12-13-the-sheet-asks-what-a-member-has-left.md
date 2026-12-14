# Run — 2026-12-13 — Status wiring S3: the sheet asks what a member has left

Slice [rpg-project#1762](https://github.com/KirkDiggler/rpg-project/issues/1762) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`771f39e3d01247f454b9588b44a70414961cdfd7`](https://github.com/KirkDiggler/rpg-toolkit/commit/771f39e3d01247f454b9588b44a70414961cdfd7).

## Shipped

- Character combat abilities and undescribed features that take a turn slot refuse activation when the character cannot act; their menu and worn-grant rows show the same reason, such as “You are Asleep; you cannot act.” The status reference names the sheet's own activation road; nothing is released — [slice](https://github.com/KirkDiggler/rpg-project/issues/1762).

## Decided

- The sheet's own activation road asks the same `SlotsLeft` answer as the ledger: `canUseAbilityByActionType` asks it for the menu and features, and the combat bridge uses that helper to refuse the status before invoking the ability; ordinary exhaustion keeps the existing words · options: mask the economy copy handed to each ability, which would write masked slots back on success, or put a check in each ability · because: one answer, never a spend; the bridge's copy is for real spends and writes back only real state — [slice](https://github.com/KirkDiggler/rpg-project/issues/1762).

## Found

- Positive-first tests reproduced Dodge, bonus Dash, Patient Defense and Deflect Missiles succeeding while Asleep, and a worn cloak still offering Second Wind; the free Reckless Attack and a free combat-bridge control keep their slots through the status ending — [slice](https://github.com/KirkDiggler/rpg-project/issues/1762).
- Creatures have no counterpart to the character sheet's self-activation; production driven Dash and Disengage name a price at the resolution door and pay it through `Monster.SlotsLeft`, not a raw account, while a low-level caller may still request a formally costless driven Disengage — [driven validation at base](https://github.com/KirkDiggler/rpg-toolkit/blob/771f39e3d01247f454b9588b44a70414961cdfd7/rulebooks/dnd5e/resolution/resolve.go#L1032-L1046).

## Mistaken

- The first slice left the sheet's own road open because neither its raw availability check nor the combat ability's spending copy asked the ledger; review of the later slice traced the bypass, and this slice's red tests reproduced it — [review note 1](https://github.com/KirkDiggler/rpg-toolkit/pull/3025#issuecomment-7665700877).
