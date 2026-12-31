# Run — 2026-12-30 — classes to level 3 s57: a monk weapon and the Martial Arts die

Slice [rpg-project#2036](https://github.com/KirkDiggler/rpg-project/issues/2036) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), the `rulebooks/dnd5e` half. Base: `rpg-toolkit` `main` at [`6cf1216b2`](https://github.com/KirkDiggler/rpg-toolkit/commit/6cf1216b2).

## Shipped

- `status.Use` gains an at-least die: `DiceAtLeast`, stepped by `DiceAtLeastBy`, filled, folded by `UseOf`, read by a world status's giving, and given words. See [rpg-project#2036 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2036#issuecomment-8244749139).
- `Use.DamageDice(own)` is the one place the dice a weapon rolls under a Use are decided, in two stages. A replacement becomes the weapon's normal damage. Then the at-least die is rolled instead if it is higher by average; on a tie the normal damage is kept. See [fix round](https://github.com/KirkDiggler/rpg-toolkit/pull/3219#issuecomment-8246228272).
- `UseOf` keeps a replacement and an at-least die side by side. Two at-least dice fold to the higher (the first given on a tie). Two different replacements stay a conflict, as on main. See [fix round](https://github.com/KirkDiggler/rpg-toolkit/pull/3219#issuecomment-8246228272).
- `Fill`'s missing number is `status.ErrNoNumber`, in the same words, so resolution's projection can refuse the one attack that needed it. See [fix round](https://github.com/KirkDiggler/rpg-toolkit/pull/3219#issuecomment-8246228272).
- Martial Arts says it in one effect for the unarmed strike and every monk weapon, with Dexterity, the die growing at 5, 11 and 17. See [rpg-project#2036 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2036#issuecomment-8244749139).

## Decided

- One mechanism, widened: `Use` was already the "die a feature gives on a weapon" (Shillelagh's 1d8). Not stopped for a ruling. See [rpg-project#2036 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2036#issuecomment-8244749139).
- The at-least die is its own field, not a flag on `Dice`. A resolution that has not learned it ignores it rather than replacing a quarterstaff's two-handed 1d8 with 1d4. The unarmed strike now answers with the at-least die too, so resolution's unarmed tests fail loudly at its bump until it is honoured: run against this branch's pushed commit, `TestFrameTestSuite/TestMonkUnarmedHitRollsItsDamageDieOnce` and `TestProjectionSuite/TestAProjectedAttackIsAsTheStatusesWieldIt` fail, and nothing else does. See [rpg-project#2036 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2036#issuecomment-8244749139).
- The higher die is the default, and the rule's choice is the player's. It belongs with rpg-project#2041's wield preference; nothing is built for it. See [rpg-project#2036 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2036#issuecomment-8244749139).

## Found

- A non-monk holding `martial_arts` now cannot read the die on a monk weapon ("no number called monk_level"). The place that decides what that costs is resolution's `wieldAll`, which today fails the whole sheet on any error but a use conflict. Resolution's half: refuse that one attack on `errors.Is(err, status.ErrNoNumber)`. See [review 6570805276](https://github.com/KirkDiggler/rpg-toolkit/pull/3219#pullrequestreview-6570805276).

- `character.mainHandDamage` (the equipment display line) is status-blind. It already disagrees with the attack for Shillelagh, and would show a level-5 monk's dagger as 1d4 where the attack rolls 1d6. `ProjectCharacter` shows the wielded attack and agrees by construction. Named for a ruling, not changed. See [rpg-project#2036 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2036#issuecomment-8244749139).
- Resolution's `status_facts.go` re-derives "monk weapon" inline beside `weapons.IsMonkWeapon`. At the re-pin it should call the one. See [rpg-project#2036 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2036#issuecomment-8244749139).
- The monk's level 3 asks for no Monastic Tradition yet, and `Advance` refuses one ("monk level 3 requires no choices, but 1 were supplied"; the grammar too). See [rpg-project#2036](https://github.com/KirkDiggler/rpg-project/issues/2036).

## Mistaken

- The character-level suite (`martial_arts_die_test.go`) was written after the status change, not before it. It was shown failing against main's Martial Arts data afterwards: the "martial arts as it was on main" mutant turns `TestTheDieOvertakesAWeaponsOwnAsItGrows` red. Its levels 1–3 test cannot fail on main's data, by the rule itself: nothing changes there. The fix is to write every door's test before the first production edit, the character door included, rather than stopping at the package being edited. See [rpg-project#2036](https://github.com/KirkDiggler/rpg-project/issues/2036).
- The first head folded a replacement and an at-least die as a conflict, and let the replacement win outright where both were set. On main, a monk's club under a die-only world status rolled 1d10; at that head it was Unavailable at every level, 1–3 included. The rule's own words ("in place of the normal damage") make them two stages. No test held a replacement and an at-least die from two statuses together on one weapon; the one test that combined them pinned the wrong answer. The fix adds the reviewer's two cases at the character door, and the composition at the status door. See [review 6570805276](https://github.com/KirkDiggler/rpg-toolkit/pull/3219#pullrequestreview-6570805276).
- The PR body called the tie mutant (`>=`) equivalent because "equal averages are equal dice". That is false: 2d4 and 1d9 both average 5. A tie between different dice is now pinned. See [review 6570805276](https://github.com/KirkDiggler/rpg-toolkit/pull/3219#pullrequestreview-6570805276).
