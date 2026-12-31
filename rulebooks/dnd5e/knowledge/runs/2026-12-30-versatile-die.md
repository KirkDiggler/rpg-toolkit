# Run — 2026-12-30 — classes to level 3 s52: a versatile weapon in two hands

Slice [rpg-project#2023](https://github.com/KirkDiggler/rpg-project/issues/2023) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`43a4ff226`](https://github.com/KirkDiggler/rpg-toolkit/commit/43a4ff226).

## Shipped

- With the other hand empty, a versatile weapon is wielded in two hands and rolls its versatile die. `AssembleAttack` decides this from one reading of the other hand, `Character.otherHand`, which also gives the weapon context its off-hand weapon. The attack, the off-hand attack and the bonus melee attack all get the same answer. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).
- The sheet's main-hand damage is read from the pools the main-hand attack rolls, so the sheet and the swing cannot disagree. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).

## Decided

- Ruled by the lead: an empty other hand means two hands BY DEFAULT, and anything held there means one. The rules give the grip to the wielder; the choice is filed as [rpg-project#2041](https://github.com/KirkDiggler/rpg-project/issues/2041) (a wield preference stored with the equipment, read by `gripOf`), not built, and code that picks the better grip is refused. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).
- `AssembleAttackInput.TwoHanded` is removed. It was a caller's choice that no caller made, and it could have put a weapon in two hands beside a shield. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).
- Only a versatile weapon takes the free hand. A one-handed weapon beside an empty hand stays in one hand, so Dueling still reads it. An unarmed strike is never in two hands, so Great Weapon Fighting never rerolls a fist. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).

## Found

- The versatile die was in the data and read correctly by `DamageForGrip`, but it was asked only through a flag that no caller set. Meanwhile the sheet decided the grip for itself, so a longsword showed 1d10 and rolled 1d8. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).
- A monk weapon never takes the Martial Arts die, because `status.Use.Dice` only replaces. Levels 1–3 are unaffected. Filed as [rpg-project#2036](https://github.com/KirkDiggler/rpg-project/issues/2036).
- No thrown attack is assembled today: a spear or trident swings as melee. When a thrown door is built, it must pass one hand. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).
- An other hand whose slot names an item the inventory does not hold is not empty, so the weapon stays in one hand; a test pins it. See [rpg-toolkit#3206](https://github.com/KirkDiggler/rpg-toolkit/pull/3206).
- Resolution's `statusOtherHand` reads the other slot itself, so the claim that nothing else reads the hands was not true; it is noted on rpg-project#2041. See [rpg-toolkit#3206](https://github.com/KirkDiggler/rpg-toolkit/pull/3206).
- The full re-pin cost, from the review: resolution 3 failures, session 20. See [rpg-toolkit#3206](https://github.com/KirkDiggler/rpg-toolkit/pull/3206).
- `session` and `resolution` pin this module. Their fixtures with a longsword and an empty off hand (session's `armedFighter`) roll 1d10 after their re-pin. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).

## Mistaken

- The premise "with an empty hand nothing is given up" came from the lead's ruling, and it was wrong: a Dueling fighter with a versatile weapon and no shield gives up +2 (1d8 + 2 became 1d10). The code and the docs first repeated it as fact. They now say two hands is the default and name its cost. See [rpg-toolkit#3206](https://github.com/KirkDiggler/rpg-toolkit/pull/3206).
- The Great Weapon Fighting comment called its reading of the grip a departure from 5e. Once a versatile weapon could be in two hands, that was no longer true, and the comment is corrected. See [rpg-toolkit#3206](https://github.com/KirkDiggler/rpg-toolkit/pull/3206).

- Two module tests pinned the bug: a longsword beside an empty hand asserted 1d8. They were updated to state the grip. See [rpg-project#2023 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2023#issuecomment-8241879519).
