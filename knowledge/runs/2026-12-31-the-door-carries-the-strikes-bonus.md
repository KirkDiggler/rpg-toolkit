# Run — 2026-12-31 — the door carries the strike's bonus

Base: `main` at `38d1ca254`.

Issue [rpg-project#2061](https://github.com/KirkDiggler/rpg-project/issues/2061), the review of rpg-toolkit#3233: the door's die, damage type and ability matched the strike, but its bonus did not. Archery's +2 to hit, Rage's and Dueling's +2 damage and Two-Weapon Fighting's off-hand modifier are added at the roll and were not in the row. Separately, one status that could not answer one attack failed the whole call.

## Shipped

- `WieldedAttack.Bonuses` lists what the wielder's own statuses add at the roll whatever the target, each as `WieldedBonus{Roll, Status, Title, Bonus}`. `AttackBonus()` and `DamageBonus()` total the flat amounts, typed parts included. `Definition` keeps the die, the ability and the bonus that follows the ability, and its doc now says only that.
- One decision. `wieldedAttack` returns the wielded attack and its `heldBonuses`. The door reads them. The strike keeps them on the machine (`m.held`), and its attack and damage hearings take each decided bonus's amount from them (`fromTheWield`). The hearing still decides whether the effect fired, so a status that left before the roll is not rolled.
- The line, written in `wield_bonus.go`. A bonus is decided at the wield when its effect applies to the attack asked as an ordinary attack, with no target and no roll. A when that reads the target (an ally beside it, a hurt or dodging target, being seen) or the roll (mode, critical, the damage rolled) Depends there and is left to the strike's own hearing. Why there: a row is read before anyone picks a target or rolls, so it can only truthfully say what holds against every target on every roll. Sneak Attack is the "more on a hit" a host says in the status's own words, never a number.
- The question is an ordinary attack (opportunity "no"). An opportunity strike rolls only what its own hearing fired, so a bonus on "opportunity: no" shows on the row and is not rolled by an opportunity attack. This is pinned.
- One row cannot fail every row. `wieldOne` makes `ErrStatusCannotAnswer` that row's refusal, as it already did for `ErrUseConflict` and `ErrNoNumber`. A monk holding a Shillelagh club: the club's row is the player's choice, the Martial Arts bonus strike is refused with `weapon_slot is missing`, and the call stands. The strike of the bonus attack is refused in the same words.
- The courier names which effect did each do (`sourced.At`, kept through a freeze), so the strike can tell a decided bonus from one only the hearing found.
- The 5,872-row instrument, rebuilt as a test: `TestTheDoorSaysWhatTheStrikeRolls`.
  - Sheets: 12 classes at levels 1 to 5, each level's questions answered with first options (38 sheets).
  - Hands: empty, every weapon alone, five light pairs, three weapons with a shield.
  - Variants: plain, raging, every other fighting style, Shillelagh on a held club or quarterstaff.
  - Attacks: every attack the sheet can make.
  - Each attack goes through `WieldAttacks` and a real strike at a wolf, compared on die, type, ability modifier, attack bonus and damage bonus.
  - Result: 7,554 rows, 0 mismatches, 55 refused alike, 910 carrying a status bonus.

- From rpg-toolkit#3238's review: the short rest's order (hear, then recover) is pinned by `TestAMaximumLoweredUntilTheShortRestIsWholeBeforeHitDiceHeal`, the twin of the long rest's. A world status lowers the maximum by 5 until a short rest. A level-1 wizard at 1 HP spends one hit die that rolls 3 and ends at 6. The surviving mutant from #3238 (the short rest alone recovering first) now dies on it at 3. The #3238 run record's "changed no number" is corrected: it holds only for the rulebook's own statuses.

## Found

- **On main, the same instrument fails.**
  - Shimmed, with the door's bonus taken as the definition's alone: 910 rows disagree (80 to hit, all Archery; 830 damage: Rage, Dueling, Two-Weapon Fighting).
  - 15 calls fail outright: every monk holding a Shillelagh club or quarterstaff, on the Martial Arts bonus strike.
- **Shillelagh is not the bug.** Its when names the hand it is bound to, and that is right. The gap is resolution's facts maker: an attack made from no hand leaves `weapon_slot` out, so "no hand" reads the same as "hand not known". Filed as [rpg-project#2070](https://github.com/KirkDiggler/rpg-project/issues/2070). Until it is fixed, the row is refused (and only that row).
- **Monster rows are named, not built.** The input is still `Character`. A participant-shaped input (exactly one of character or monster) is what monster and summoned-creature rows need. The cast already attaches monsters, and `wieldedAttack` takes a wielder id, so the change is the input and the attach, not the decision.
- **Mutants.**
  - The decided amount +1 in `heldBonuses`: the door pins and the strike-only tests (Berserker's bonus attack, Rage on a two-type weapon, a magic weapon's +1, the fighter walks) fail together, while the instrument stays at zero. Both moved.
  - The strike ignoring the wield (`fromTheWield` off) is equivalent alone, because the values are the same. With the +1 it gives 910 disagreeing rows.
  - Also killed: deciding nothing; no other hand in the question; cannot-answer failing the call; the damage type on the wrong roll; typed amounts left out of the total; opportunity left out of the question.
- **Not covered by this PR.** rpg-api and session do not read `Bonuses` yet. Both readers in session (the row and `attachEffects`) are the integration branch's, per the review.

## Mistaken

- I first asked the question with opportunity left out. A when on "opportunity: no" then Depended, and the row lost a bonus a normal strike rolls. An ordinary attack is what a row describes, and the strike's hearing already keeps an opportunity attack honest. The world-status pin kills the old version.
