# Run — 2026-12-30 — resource pool, the cleric's uses part 1: the rulebook

Slice [rpg-project#1964](https://github.com/KirkDiggler/rpg-project/issues/1964) of story [rpg-project#1947](https://github.com/KirkDiggler/rpg-project/issues/1947). Base: `rpg-toolkit` `main` at [`169b161ae`](https://github.com/KirkDiggler/rpg-toolkit/commit/169b161ae).

## Shipped

- The Light and Tempest domains' level 1 subclass rows bring `warding_flare` and `wrath_of_the_storm`, sized by `wisdom_modifier_at_least_1`, one line, a long rest fills all — [`b0b51cff5`](https://github.com/KirkDiggler/rpg-toolkit/commit/b0b51cff5).
- `classes.GetPoolsForClassAndSubclass` answers a class's and its subclass's pools; `buildClassResources`, `sizeRowPools` and `resizeClassResources` ask it with the sheet's subclass — [`b0b51cff5`](https://github.com/KirkDiggler/rpg-toolkit/commit/b0b51cff5).
- `status.PoolCost` (`pool`) names pools on the payer in an offer's cost; `SplitCost` returns turn, payer pools and held; `Game.Check` refuses a pool amount that is not whole and above zero; `pool` is refused as a status id where `turn` is — [`b0b51cff5`](https://github.com/KirkDiggler/rpg-toolkit/commit/b0b51cff5).
- Warding Flare and Wrath of the Storm hold no count and cost `{turn: {reaction: 1}, pool: {<key>: 1}}`; the giving carries no number; the features report the sheet's pool; `status.Game.UsesOf` is deleted — [`b0b51cff5`](https://github.com/KirkDiggler/rpg-toolkit/commit/b0b51cff5).
- Owed wording: both features in `TestEveryFeatureWithAPoolNamesAPoolItsClassesRowsBring`, `TestSheetKeeperSuite` on the character page and in the run record `2026-12-30-class-pool-is-the-engine-pool.md`, `Character.LongRest` godoc and the renamed `TestShortRestSpendsHitDiceAndFillsOnlyPoolsWithAShortRestLine` — [rpg-toolkit#3185](https://github.com/KirkDiggler/rpg-toolkit/pull/3185).

## Decided

- `GetPoolsForLevel` stays the class-only half (it is `GetPoolsForClassAndSubclass(class, "", level)`), because it keeps its signature and the class-only pins that ask a class's rows alone; the issue gave the builder this choice — [Path step 1](https://github.com/KirkDiggler/rpg-project/issues/1964).
- Class and subclass rows are merged in level order with a class row before a subclass row of the same level, so "a later row's key replaces an earlier one" holds across both lists; the issue said "later row" without saying how the two lists interleave — [rpg-toolkit#3185](https://github.com/KirkDiggler/rpg-toolkit/pull/3185).
- A subclass brings its pools only to its own class (`classes.Data.Subclasses`), so the sheet's one subclass never adds a domain pool to another class in its record; not dictated by the issue — [rpg-toolkit#3185](https://github.com/KirkDiggler/rpg-toolkit/pull/3185).
- The two subclass rows share one private helper, `classes.domainReactionUses(key)`; a private helper inside a named file — [build-slice "report a gap"](https://github.com/KirkDiggler/rpg-project/blob/main/.agents/skills/build-slice/SKILL.md).
- The check's pool-amount refusal reads a number as the status's text reads it back (a whole `float64`); anything else is refused in the same words — [rpg-toolkit#3185](https://github.com/KirkDiggler/rpg-toolkit/pull/3185).
- `status.NumberUses` and `StatusesAtLevelInput.Scores` are kept with godoc saying nothing in the rulebook reads them — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1964#issuecomment-8237847312).

## Found

- All seven Rests-on facts held at `169b161ae` — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1964#issuecomment-8237529171).
- Giving the two domains rows makes `classes.SubclassHasGrants` true for them; advancement reads it only for a subclass chosen above class level 1, and the cleric chooses at 1, so no offer changes — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1964#issuecomment-8237529171).
- A status saved before this change with `"uses"` in `With` or `Have` is refused when the status rulebook loads it (`warding_flare: given "uses", which the status has no hole, resource or number for`); the character's own `Load` and `LoadFromData` keep the held data and do not refuse. Session's `testdata/drafted_tempest_cleric.json` is such a save — [rpg-toolkit#3185](https://github.com/KirkDiggler/rpg-toolkit/pull/3185).
- `docs/ideas/statuses-are-data/design.md` row R26 ("Warding Flare's and Wrath's uses live in the status's own pool") now describes what this slice replaced — [rpg-project#1964](https://github.com/KirkDiggler/rpg-project/issues/1964).
- Twelve mutants of the new code were each killed and reverted: the Light row sized by `{N: 2}` (`TestSubclassPoolSuite/TestTheLightAndTempestDomainsBringTheirReactionsUses`, `TestClericPoolsSuite/TestAReactionDomainClericHoldsItsPoolFull`); a short-rest line on the pool (the same two, `TestAShortRestLeavesItSpentAndALongRestFillsIt`); `pool` accepted as a rulebook id (`TestCourierSuite/TestNewGameRefusesIDs`), a world id (the same) and by `CompileStatus` (`TestCompileStatusWordsSuite/TestReservedIDsAreRefused`); `SplitCost` leaving the pool under held (`TestCourierSuite/TestPoolCosts`, both cleric port spend tests); the feature requiring a status holder (`TestClericReactionStatusSuite/TestEachReportsTheOwnersPool`); a Tempest cleric given the Light pool (`TestSubclassPoolSuite/TestTheLightAndTempestDomainsBringTheirReactionsUses`, `TestClericPoolsSuite` six tests); zero or negative pool costs accepted (`TestCourierSuite/TestPoolCosts`); another class's subclass bringing pools (`TestSubclassPoolSuite/TestASubclassOfAnotherClassBringsNothing`); the resize asking with no subclass (`TestClericPoolsSuite/TestALevelUpMeetsItFull`); the giving keeping a uses number (`TestClericPoolsSuite/TestTheHeldStatusCarriesNoCount` and fifteen others) — [rpg-toolkit#3185](https://github.com/KirkDiggler/rpg-toolkit/pull/3185).

## Mistaken

- none observed
