# Run — 2026-12-31 — Classes to level 3: a base combat action describes itself, Hide first

Slice [rpg-project#2033](https://github.com/KirkDiggler/rpg-project/issues/2033) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: [rpg-toolkit#3224](https://github.com/KirkDiggler/rpg-toolkit/pull/3224)'s branch (rpg-project#2027) with `main` `d4fc24855` merged in. Module `rulebooks/dnd5e` only.

## Shipped

- `actions.Described` is the one question an ability that describes itself answers, `Definition(owner)`. `features.Described` embeds it.
- `Character.AbilityDefinition` asks the features first, then the combat abilities. The first holder of the ref answers.
- `Hide.Definition` is one action, giving `HideGiving()`. That is the same body as "Cunning Action: Hide", which costs a bonus action.
- `describedAs(ability, effect)` builds any base action's description from the action itself (ref, name, words, its slot as its price) and its body.
- The sweep `TestEveryTestTheRulebookHandsOutIsHidesCheck` now reads a combat ability's own description. Its carriers are three: the base Hide's description is the new one.
- Two Frenzy pins from rpg-toolkit#3215's closure:
  - a saved name names the description;
  - the entry's values and check are reached through `ValidateParameters` and `DescribeFromRef`, not only validate-by-ref.

- After rpg-toolkit#3224's review:
  - the base Hide's prose no longer says "hidden from creatures that can't see you", the opposite of its check. It says only what follows a pass, and whom it is against is the check's words.
  - the sweep reads every combat ability the loader builds (by reflection over `refs.CombatAbilities`) and every `Definition` one hands out, not a hand list read only for `StatusGiven`. A carrier through Dodge's `Definition` is killed.
  - Cunning Action's `Options` drops a `Validate` that could never fire.
- After rpg-toolkit#3220's review: `long_rest` reads "during a long rest", apart from the finish's "when it finishes a long rest". Its doc names Sneak Attack's once-per, which resets on it, where it said "gives nothing back".

## Decided

- **Kept bigger than the reviewer's ~25-line sketch, on purpose.** The sketch uses an anonymous interface in `AbilityDefinition` and builds Hide's description inline. This change names the question once, as `actions.Described` (the issue's Path step 1: one name for one question, which `features.Described` embeds), and builds through `describedAs`. That builder is what makes Dodge and Disengage one line each, and a test already builds Dodge's description through it.

- **The interface moves to `combat/actions`.** `features` imports `combatabilities`, so `combatabilities` cannot name `features.Described`. The issue's fallback is one name for one question.
- **"The same body" is `HideGiving()`, not a shared builder.** #3224 built the body as `HideGiving()` and Cunning Action's price as `features.hideAsABonusAction`. The two descriptions share the effect and its check, and only the price differs (`SpendProfile.Differs`: "spends 1 action where the other spends 1 bonus action").
- **The old `Hide.Activate` stays** until rpg-project#2032. `ActivateAbility` still answers for it.

## Found

- **Every sheet at levels 1 to 3**: each class created through the Draft and advanced with its first answers. Measured before and after this change:
  - Every sheet lists exactly the rows it listed.
  - Every sheet gains one described row, `hide`, and loses none.
  - 27 sheets are reachable. Advance refuses the rest today (bard 3, druid 2, ranger 2, sorcerer 3, rogue 3, wizard 2), because each asks for something no content answers yet: a spell with no options, or a subclass with no grants.
- **Resolution `main` with a replace to this rulebook**: the ally's sheet's `AbilityDefinition(hide)`, resolved by `NewAction`:
  - rolls Stealth against the watchers;
  - 15 + 2 = 17 beats 15 and 12 and gives `hidden`;
  - 12 + 2 = 14 misses 15 and gives nothing;
  - the action is spent either way, and the bonus action is not.

  This was a throwaway test and was not kept. With the same replace, resolution's suite fails only on:
  - #3224's two base-Hide activation tests;
  - `TestMonkUnarmedHitRollsItsDamageDieOnce` and `TestAProjectedAttackIsAsTheStatusesWieldIt`. These also fail against `main` without this PR (from rpg-toolkit#3219), so whichever resolution PR next pins past `v0.337.20` carries them.
- **Session's integration branch** (rpg-toolkit#3211 at `244f3da49`, resolution v0.117.12) with a replace to this rulebook and **no session code** changed. A level 2 rogue beside a skeleton presses the base Hide row:
  - it goes down the described branch (the old branch at that resolution would refuse it);
  - the action is spent and the bonus action is not;
  - face 20 gives `hidden`, face 1 gives nothing.

  So rpg-project#2030's "zero session code" holds for the branch and the gated result. What it does not get yet is the check told: `ActivateOutput` carries no `Check`, and no `checked` beat is recorded. That is the mapping of `ActivationOutcome.Check` (rpg-project#2029), which is not on that head. Session's whole suite is green with this rulebook and without it. This was a throwaway test and was not kept.
- **Mutants**, each tried and restored, all killed:
  - combat abilities asked before features;
  - the price a bonus action;
  - Hide without its check;
  - Dodge given a `Definition` (the sheet then describes two base actions);
  - the builder's name fixed to Hide;
  - the builder's words dropped;
  - the builder's validation dropped;
  - Frenzy's saved name ignored;
  - Frenzy's entry check accepting everything;
  - Frenzy's values table dropped;
  - Frenzy's fixed bonus dropped.

## Gaps, named and not built

- **Dodge and Disengage**: one `Definition` method each, `describedAs(d, d.StatusGiven())`. `TestTheBuilderDescribesAnyBaseActionFromItself` already builds Dodge's.
- **Dash**: no body, only a price that banks the owner's speed. Its `Definition` reads the owner's speed, as `dashAndDisengage` does, and refuses a speed of 0. The description is `OnlyItsPrice`, which resolution already resolves for Step of the Wind's Dash.
- **Help**: the body is `describedAs(h, h.StatusGiven())` (`helped` on another). It needs:
  - session's described branch to offer Help's adjacent allies (`helpReachFeet`), which today are its old branch's;
  - resolution's action door to fill `helped`'s giver.

  Both are to be read, not assumed.
