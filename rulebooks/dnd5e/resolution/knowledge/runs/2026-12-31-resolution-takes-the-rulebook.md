# Run — 2026-12-31 — Classes to level 3: resolution takes rulebook v0.347.0 and asks checks proficient

Story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Resolution's half of [rpg-toolkit#3300](https://github.com/KirkDiggler/rpg-toolkit/pull/3300) (Bardic Inspiration on saves, ten minutes), [rpg-toolkit#3305](https://github.com/KirkDiggler/rpg-toolkit/pull/3305) (Jack of All Trades) and [rpg-toolkit#3302](https://github.com/KirkDiggler/rpg-toolkit/pull/3302) (the cleric's rulebook parts). Base: `main` at `9f8616e0d`. Module `rulebooks/dnd5e/resolution` only.

## Shipped

- **Pins:**
  - `rulebooks/dnd5e` v0.341.0 → v0.347.0 (`9f8616e0d`);
  - `rulebooks/dnd5e/encounter` v0.349.9 → v0.350.0 (`3879ef990`, the hearing read, #3303).

  No other require line moved. The encounter bump forces nothing.
- **The check question asks `proficient`:**
  - `statusCheckEvent` fills it through `status.CheckFacts(ability, proficient)`, the question the sheet asks too (`character.Character.CheckBonuses`).
  - `checkProficient` answers Yes when the approach names a skill the checker is proficient or expert in. It answers No for an untrained skill and for a bare ability.
  - A character answers from `SkillProficiency`; a monster from the skills its block lists with a bonus.
  - All three check doors build their event there: `check_status.go` (MakeCheck), `roll_status.go` (RollSkill) and `effect_check.go` (an effect's check gate). Resolution has no contested ability check: `contest.go` is a save contest.
- **The bonus needed no new code.** A Check answer's flat `Bonus` already joins the test through `pendingTest.addBonus`, named by the status's title, so the roll reads "Jack of All Trades +1" as the sheet does.

## Tests

- **Jack, at each door.** A level-2 bard (STR +3, DEX +2, proficiency +2) holding Jack:
  - **MakeCheck:** untrained Athletics carries `Jack of All Trades +1`; trained Athletics does not; a bare Strength check does.
  - **RollSkill:** the same, untrained and trained.
  - **An effect's Stealth gate:** untrained 9 + 2 + 1, named; trained 9 + 2 + 2, not named.
  - **A monster** holding Jack: Insight (not on its block) carries it; Perception (on its block) does not.
- **The sheet and the roll agree.** For the same bard, `SkillChecks`' modifier equals the check's total less the die, and the bonuses named match (Athletics, Perception, Stealth).
- **Initiative.** That bard's sheet initiative names Jack +1, beside DEX +2. Resolution rolls no initiative; session's initiative seam asks this same sheet answer.
- **Inspiration, now true:**
  - offered on a save, the die joins once and is spent;
  - declined on a save, the die is kept;
  - a fight's end leaves it (the boundary row was "fight end ends inspired");
  - its `inspiration` count lapsing ends it, expired, while another count or another link does not.
- **Failing first.** Each Jack test fails without the fact with "jack_of_all_trades cannot answer "check": proficient is missing". The fixture check fails when the bard holds no Jack.
  `TestStatusFactsSuite/TestADexterityCheck` pinned the old facts; it now pins `CheckFacts(dex, false)`.
- **Mutants**, each tried and restored. All 8 killed:
  - character inverted, always Yes, always No;
  - monster never, or any listed skill;
  - bare ability Yes;
  - the fact always Yes, always No.

## Found

- **`combatabilities/hide.go` rolls Stealth without asking Check.** It calls `GetSkillModifier` directly, so a Jack holder's Hide there adds no Jack. It is named here and not widened: it lives in the root module.
- **Unread fields, unreachable at this pin:**
  - no rulebook cast declares `Affects` or a `Ceiling`;
  - the status word `heal_to` is held back (refused at compile), so no world `Heal.Ceiling` arrives;
  - nothing in the rulebook gives `turned`. A world that gave it would reach Obey with the word "turned", which Obey refuses in words (`obey.go`, "is not a word anything knows how to obey"), failing closed.

  Reading them is the next piece: the cast's affects, hearing, the ceiling through `Heal.Regains` (#3302 review m3), Obey carrying "turned", and reaction offers asking `react`.
- **#3302 review m1:** `Heal.Regains` should treat heal-to as `Amount == 0 && AmountFrom == ""`, to agree with SayDo. That is a rulebook fix, not this module's.
