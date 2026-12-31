# Run — 2026-12-30 — classes to level 3 s52: a versatile weapon in two hands

Slice [rpg-project#2023](https://github.com/KirkDiggler/rpg-project/issues/2023) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`43a4ff226`](https://github.com/KirkDiggler/rpg-toolkit/commit/43a4ff226).

## Shipped

- With the other hand empty, a versatile weapon is wielded in two hands and rolls its versatile die. `AssembleAttack` decides this from one reading of the other hand, `Character.otherHand`, which also gives the weapon context its off-hand weapon. The attack, the off-hand attack and the bonus melee attack all get the same answer. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).
- The sheet's main-hand damage is read from the pools the main-hand attack rolls, so the sheet and the swing cannot disagree. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).

## Decided

- The rule is the lead's, for this lane: an empty other hand means two hands, and anything held there means one. No choice is built. "The wielder chooses one hand or two" is left, and nothing here forecloses it. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).
- `AssembleAttackInput.TwoHanded` is removed. It was a caller's choice that no caller made, and it could have put a weapon in two hands beside a shield. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).
- Only a versatile weapon takes the free hand. A one-handed weapon beside an empty hand stays in one hand, so Dueling still reads it. An unarmed strike is never in two hands, so Great Weapon Fighting never rerolls a fist. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).

## Found

- The versatile die was in the data and read correctly by `DamageForGrip`, but it was asked only through a flag that no caller set. Meanwhile the sheet decided the grip for itself, so a longsword showed 1d10 and rolled 1d8. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).
- A monk weapon never takes the Martial Arts die, because `status.Use.Dice` only replaces. Levels 1–3 are unaffected. Filed as [rpg-project#2036](https://github.com/KirkDiggler/rpg-project/issues/2036).
- No thrown attack is assembled today: a spear or trident swings as melee. When a thrown door is built, it must pass one hand. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).
- `session` and `resolution` pin this module. Their fixtures with a longsword and an empty off hand (session's `armedFighter`) roll 1d10 after their re-pin. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).

## Mistaken

- Two module tests pinned the bug: a longsword beside an empty hand asserted 1d8. They were updated to state the grip. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).
