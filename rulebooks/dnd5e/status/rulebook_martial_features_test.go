// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

// The old tests of brutal critical, reckless attack, unarmored defense,
// improved critical and martial arts, and where each went. "ported" names
// the suite method below; "courier" is the courier's (task 5) to deliver;
// "machinery" pins the old bus, chain, frame, constructor or stored shape,
// which law 24 deletes; "lost" is behaviour the new status does not have.
//
// conditions/brutal_critical_test.go (10 test methods):
//
//	TestBrutalCriticalAddsExtraDieLevel9               ported: TestExtraDiceByBarbarianLevel; the rolled faces: courier (C2)
//	TestBrutalCriticalAddsExtraDiceLevel13             ported: TestExtraDiceByBarbarianLevel; faces: courier
//	TestBrutalCriticalAddsExtraDiceLevel17             ported: TestExtraDiceByBarbarianLevel; faces: courier
//	TestBrutalCriticalIgnoresNonCriticalHits           ported: TestNothingOnANonCritical
//	TestBrutalCriticalOnlyAffectsOwnAttacks            courier: Damage is the holder's own dealing
//	TestBrutalCriticalWorksWithDifferentWeaponDice     ported: TestTheDieIsTheWeapons; "inherits the marked weapon type": courier (untyped bonus)
//	TestBrutalCriticalRemoveUnsubscribes               machinery: bus subscriptions
//	TestBrutalCriticalToJSON                           ported: TestBrutalCriticalSaves
//	TestCalculateExtraDice                             ported: TestExtraDiceByBarbarianLevel (the whole table)
//	TestBrutalCriticalRefusesAHolderWithNoBarbarianLevels ported: TestBrutalCriticalRefusesNoBarbarianLevel
//
// conditions/reckless_attack_test.go (21 test methods):
//
//	TestNewRecklessAttackCondition                     machinery: constructor
//	TestApply                                          machinery: bus
//	TestApplyTwiceFails                                ported: TestRecklessGivenAgainChangesNothing (Again Ignore)
//	TestRemove                                         machinery: bus
//	TestRemoveWhenNotApplied                           machinery: bus
//	TestGrantsAdvantageOnOwnMeleeAttacks               ported: TestRecklessOwnMeleeAttacks
//	TestNoAdvantageOnRangedAttacks                     ported: TestRecklessOwnMeleeAttacks
//	TestEnemiesGetAdvantageAgainstBarbarian            ported: TestRecklessAttackedHasAdvantage
//	TestEnemyRangedAlsoGetsAdvantage                   ported: TestRecklessAttackedHasAdvantage
//	TestBothAdvantageWhenBarbarianAttacksSelf          ported: TestRecklessAttackedHasAdvantage (each side answers; raising both events for one swing is the courier's)
//	TestNoAdvantageOnOpportunityAttacks                ported: TestRecklessOwnMeleeAttacks
//	TestNoEffectOnUnrelatedAttacks                     courier: a status hears only its holder's events
//	TestRemovedOnTurnStart                             ported: TestRecklessEnds
//	TestNotRemovedOnOtherTurnStart                     ported: TestRecklessEnds
//	TestToJSON                                         ported: TestRecklessSavesAndLoads
//	TestLoadJSON                                       ported: TestRecklessSavesAndLoads
//	TestRoundTripSerialization                         ported: TestRecklessSavesAndLoads
//	TestLoaderIntegration                              ported: TestRecklessSavesAndLoads (Game.Load is the loader)
//	TestChainStageOrdering                             machinery: chain stages
//	TestTargetAdvantageAgreesWithTheHeldRule           ported: TestRecklessAskAndHearAgree (law 14)
//	TestTargetFrameOmittingRecklessFailsTheAttack      machinery: frame holdings (R13); the courier asks what the target holds
//
// conditions/unarmored_defense_test.go and _cast_test.go (12 test methods):
//
//	TestUnarmoredDefenseSecondaryAbility               ported: TestUnarmoredDefenseReadsTheGivenModifier + TestUnarmoredDefenseNeedsItsVariant
//	TestAMonkWithAShieldLosesUnarmoredDefenseAndABarbarianKeepsIt ported: TestUnarmoredDefenseAndAShield
//	TestAStoredUnarmoredDefenseWithoutAKnownVariantFailsLoadJSON ported: TestUnarmoredDefenseNeedsItsVariant (holes left empty; a wrong value is not refused: lost)
//	TestUnarmoredDefenseApplyRemove                    machinery: bus; the second Apply: Again Ignore (TestMartialSetSuite)
//	TestUnarmoredDefenseACChainIntegration             ported: TestUnarmoredDefenseReadsTheGivenModifier (13 + WIS 2 = 15)
//	TestUnarmoredDefenseIgnoredWhenWearingArmor        ported: TestUnarmoredDefenseInArmor
//	TestUnarmoredDefenseToJSON                         ported: TestUnarmoredDefenseSaves (member and source: courier's address)
//	TestABarbarianReadsCONOffTheCast                   ported: TestUnarmoredDefenseReadsTheGivenModifier
//	TestAMonkReadsWISOffTheCast                        ported: TestUnarmoredDefenseReadsTheGivenModifier
//	TestNoCastRefusesTheFold                           ported: TestUnarmoredDefenseRefusesAMissingModifier
//	TestACastWithoutThisCharacterRefusesTheFold        ported: TestUnarmoredDefenseRefusesAMissingModifier (which sheet the numbers come from: courier)
//	TestAnArmouredHolderNeedsNoCast                    ported: TestUnarmoredDefenseInArmor
//
// conditions/improved_critical_test.go (7 test methods):
//
//	TestNewImprovedCriticalCondition                   ported: TestImprovedCriticalOn19 (the feature gives 19); "explicit threshold 18": TestImprovedCriticalFromTheGiving
//	TestApplyAndRemove                                 machinery: bus; "fails to apply twice": Again Ignore (TestMartialSetSuite)
//	TestCriticalThresholdModification                  ported: TestImprovedCriticalOnlyLowers; "other characters": courier
//	TestSerialization                                  ported: TestImprovedCriticalSaves; "threshold 0 defaults to 19": TestImprovedCriticalFromTheGiving (a giving without crit_from is refused, never read as 0)
//	TestLoader                                         ported: TestImprovedCriticalSaves
//	TestFactory                                        ported: TestImprovedCriticalFromTheGiving ("creates with default" = TestImprovedCriticalOn19)
//	TestIntegrationWithAttackChain                     ported: TestImprovedCriticalOn19
//
// conditions/martial_arts_test.go (7 test methods):
//
//	TestApplyAndRemove                                 machinery: bus; the second Apply: Again Ignore (TestMartialSetSuite)
//	TestOverrideDieScalesWithMonkLevel                 ported: TestMartialArtsDieByMonkLevel
//	TestOverrideRefusesWithoutMonkLevels               ported: TestMartialArtsRefusesNoMonkLevel
//	TestOverrideByWeapon                               ported: TestMartialArtsByWeapon (which item is unarmed or a monk weapon: courier facts)
//	TestMonkWeaponDetection                            courier: FacetMonkWeapon is the courier's reading of the weapons catalogue
//	TestMartialArtsFoldLeavesTheRolledDieAlone         ported: TestMartialArtsAnswersOnlyTheAssembly
//	TestSerialization                                  ported: TestMartialArtsSaves

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// MartialFeaturesSuite asks and fires brutal critical, reckless attack,
// unarmored defense, improved critical and martial arts at the status level.
type MartialFeaturesSuite struct{ suite.Suite }

func TestMartialFeaturesSuite(t *testing.T) { suite.Run(t, new(MartialFeaturesSuite)) }

// martialCrit is a weapon's critical damage.
var martialCrit = facts{status.FacetWeapon: status.Yes, status.FacetCritical: status.Yes, status.FacetType: status.Slashing}

// saved is held's first status saved and loaded again from the family's game.
func (s *MartialFeaturesSuite) saved(held status.Held) (status.Data, status.Status) {
	data, err := status.ToData(held[0])
	s.Require().NoError(err)
	loaded, err := martialGame(s.T()).Load(&status.LoadInput{Saved: data})
	s.Require().NoError(err)
	return data, loaded.Status
}

func (s *MartialFeaturesSuite) TestExtraDiceByBarbarianLevel() {
	barbarian := martialTake(s.T(), martialBrutalCriticalID, nil)
	for level, want := range map[int][]string{
		1: {}, 8: {}, 9: {"1d8"}, 12: {"1d8"}, 13: {"2d8"}, 16: {"2d8"}, 17: {"3d8"}, 20: {"3d8"},
	} {
		dos := martialFilled(s.T(), barbarian, status.Damage, martialCrit, map[string]int{"barbarian_level": level, "weapon_die": 8})
		t := status.Tally(status.Of[status.Bonus](dos))
		s.Equal(want, t.Kept, "barbarian %d: rolled once, not doubled by the critical", level)
		s.Empty(t.Dice, "barbarian %d", level)
		s.Zero(t.Amount, "barbarian %d", level)
	}
}

func (s *MartialFeaturesSuite) TestTheDieIsTheWeapons() {
	barbarian := martialTake(s.T(), martialBrutalCriticalID, nil)
	dos := martialFilled(s.T(), barbarian, status.Damage, martialCrit, map[string]int{"barbarian_level": 9, "weapon_die": 12})
	s.Equal([]string{"1d12"}, status.Tally(status.Of[status.Bonus](dos)).Kept, "a greataxe's d12")
	s.Empty(status.Tally(status.Of[status.Bonus](dos)).Typed, "the damage's own type")
}

func (s *MartialFeaturesSuite) TestNothingOnANonCritical() {
	barbarian := martialTake(s.T(), martialBrutalCriticalID, nil)
	f := facts{status.FacetWeapon: status.Yes, status.FacetCritical: status.No}
	s.Equal(map[string]effects.State{"extra dice": effects.DoesNotApply}, martialStates(barbarian.Ask(event(status.Damage, f))))
	s.Equal(map[string]effects.State{"extra dice": effects.DoesNotApply},
		martialStates(barbarian.Ask(event(status.Damage, facts{status.FacetWeapon: status.No, status.FacetCritical: status.Yes}))),
		"not on a spell's critical")
	s.Equal(map[string]effects.State{"extra dice": effects.Depends},
		martialStates(barbarian.Ask(event(status.Damage, facts{status.FacetWeapon: status.Yes}))), "an unknown critical depends")
}

func (s *MartialFeaturesSuite) TestBrutalCriticalRefusesNoBarbarianLevel() {
	barbarian := martialTake(s.T(), martialBrutalCriticalID, nil)
	_, err := status.Fill(asked(barbarian, event(status.Damage, martialCrit)), map[string]int{"fighter_level": 9, "weapon_die": 12})
	s.EqualError(err, `no number called "barbarian_level"`)
	_, err = status.Fill(asked(barbarian, event(status.Damage, martialCrit)), map[string]int{"barbarian_level": 9})
	s.EqualError(err, `no number called "weapon_die"`)
}

func (s *MartialFeaturesSuite) TestBrutalCriticalSaves() {
	data, loaded := s.saved(martialTake(s.T(), martialBrutalCriticalID, nil))
	s.Equal(status.Data{ID: martialBrutalCriticalID}, data, "no level and no dice are stored")
	s.Equal(martialBrutalCriticalID, loaded.Name)
}

func (s *MartialFeaturesSuite) TestRecklessOwnMeleeAttacks() {
	barbarian := martialTake(s.T(), martialRecklessAttackID, nil)
	attack := func(f facts) map[string]effects.State {
		return martialStates(barbarian.Ask(event(status.Attack, f)))
	}
	melee := facts{status.FacetReach: status.Melee, status.FacetOpportunity: status.No}
	s.Equal(map[string]effects.State{"reckless": effects.Applies}, attack(melee))
	s.Equal(status.ModeAdvantage, rollMode(asked(barbarian, event(status.Attack, melee))))
	s.Equal(map[string]effects.State{"reckless": effects.DoesNotApply},
		attack(facts{status.FacetReach: status.Ranged, status.FacetOpportunity: status.No}), "not ranged")
	s.Equal(map[string]effects.State{"reckless": effects.DoesNotApply},
		attack(facts{status.FacetReach: status.Melee, status.FacetOpportunity: status.Yes}), "not an opportunity attack")
	s.Equal(map[string]effects.State{"reckless": effects.Depends},
		attack(facts{status.FacetReach: status.Melee}), "depends on the kind of attack")
	s.Equal(map[string]effects.State{"reckless": effects.Applies},
		attack(facts{status.FacetReach: status.Melee, status.FacetOpportunity: status.No, status.FacetAbility: status.Dex}),
		"no Strength check, as the old rule")
}

func (s *MartialFeaturesSuite) TestRecklessAttackedHasAdvantage() {
	barbarian := martialTake(s.T(), martialRecklessAttackID, nil)
	for _, reach := range []effects.Value{status.Melee, status.Ranged} {
		s.Equal(status.ModeAdvantage, rollMode(asked(barbarian, event(status.Attacked, facts{status.FacetReach: reach}))), string(reach))
	}
	s.Empty(status.Of[status.Mode](asked(barbarian, event(status.Damaged, nil))), "only attacks against it")
}

func (s *MartialFeaturesSuite) TestRecklessAskAndHearAgree() {
	barbarian := martialTake(s.T(), martialRecklessAttackID, nil)
	answers := barbarian.Ask(event(status.Attacked, facts{status.FacetReach: status.Melee}))
	s.Equal(map[string]effects.State{"exposed": effects.Applies}, martialStates(answers))
	dos, _, _ := barbarian.Hear(event(status.Attacked, facts{status.FacetReach: status.Melee}))
	s.Equal(answers[0].Do, dos)
	s.Equal([]status.Mode{{Toward: status.ModeAdvantage, Label: "Target is reckless"}}, status.Of[status.Mode](dos), "exactly one advantage")
}

func (s *MartialFeaturesSuite) TestRecklessEnds() {
	for _, ending := range []effects.Subject{status.TurnStart, status.ShortRest, status.LongRest} {
		barbarian := martialTake(s.T(), martialRecklessAttackID, nil)
		_, after, gone := martialHear(barbarian, ending, nil)
		why := status.ReasonRested
		if ending == status.TurnStart {
			why = status.ReasonNextTurn
		}
		s.Equal([]effects.Gone{{Status: martialRecklessAttackID, Why: why}}, gone, string(ending))
		s.Empty(after)
	}
	barbarian := martialTake(s.T(), martialRecklessAttackID, nil)
	for _, other := range []effects.Subject{status.OtherTurnStart, status.TurnEnd, status.OtherTurnEnd} {
		_, after, gone := martialHear(barbarian, other, nil)
		s.Empty(gone, string(other))
		s.Equal([]string{martialRecklessAttackID}, heldNames(after), string(other))
	}
}

func (s *MartialFeaturesSuite) TestRecklessGivenAgainChangesNothing() {
	barbarian := martialTake(s.T(), martialRecklessAttackID, nil)
	dos, after, gone := took(s.T(), barbarian, given(s.T(), martialGame(s.T()), martialRecklessAttackID, nil))
	s.Empty(dos)
	s.Empty(gone)
	s.Equal(barbarian, after)
}

func (s *MartialFeaturesSuite) TestRecklessSavesAndLoads() {
	data, loaded := s.saved(martialTake(s.T(), martialRecklessAttackID, nil))
	s.Equal(status.Data{ID: martialRecklessAttackID}, data)
	_, _, gone := status.Held{loaded}.Hear(event(status.TurnStart, nil))
	s.Equal([]effects.Gone{{Status: martialRecklessAttackID, Why: status.ReasonNextTurn}}, gone, "the loaded one still ends at turn start")
}

// unarmored is unarmored defense given as variant gives it.
func (s *MartialFeaturesSuite) unarmored(variant string) status.Held {
	with := map[string]any{"mod": "con_mod", "with_shield": "yes"}
	if variant == "monk" {
		with = map[string]any{"mod": "wis_mod", "with_shield": "no"}
	}
	return martialTake(s.T(), martialUnarmoredDefenseID, with)
}

// ac is the holder's armor class from the sheet's own and its statuses'
// answers to an armor class event with f, numbers filled first.
func (s *MartialFeaturesSuite) ac(held status.Held, f facts, sheet int, numbers map[string]int) int {
	said := martialFilled(s.T(), held, status.ArmorClass, f, numbers)
	n, err := status.ArmorClassOf(sheet, said, numbers)
	s.Require().NoError(err)
	return n
}

func (s *MartialFeaturesSuite) TestUnarmoredDefenseReadsTheGivenModifier() {
	bare := facts{status.FacetArmored: status.No, status.FacetShield: status.No}
	numbers := map[string]int{"dex_mod": 2, "con_mod": 3, "wis_mod": -1}
	s.Equal(15, s.ac(s.unarmored("barbarian"), bare, 12, numbers), "12 (10 + DEX) + CON 3, not WIS")
	numbers = map[string]int{"dex_mod": 3, "con_mod": 4, "wis_mod": 2}
	s.Equal(15, s.ac(s.unarmored("monk"), bare, 13, numbers), "13 (10 + DEX) + WIS 2, not CON")
}

func (s *MartialFeaturesSuite) TestUnarmoredDefenseAndAShield() {
	shielded := facts{status.FacetArmored: status.No, status.FacetShield: status.Yes}
	bare := facts{status.FacetArmored: status.No, status.FacetShield: status.No}
	numbers := map[string]int{"con_mod": 3, "wis_mod": 1}
	s.Equal(12, s.ac(s.unarmored("monk"), shielded, 12, numbers), "a shielded monk gets nothing")
	s.Equal(13, s.ac(s.unarmored("monk"), bare, 12, numbers), "a shieldless monk adds WIS")
	s.Equal(15, s.ac(s.unarmored("barbarian"), shielded, 12, numbers), "a shielded barbarian keeps CON")
	s.Equal(map[string]effects.State{"unarmored": effects.Depends},
		martialStates(s.unarmored("barbarian").Ask(event(status.ArmorClass, facts{status.FacetArmored: status.No}))),
		"departure: the shield is read for the barbarian too, so an unknown shield depends")
}

func (s *MartialFeaturesSuite) TestUnarmoredDefenseInArmor() {
	armored := facts{status.FacetArmored: status.Yes, status.FacetShield: status.No}
	for _, variant := range []string{"barbarian", "monk"} {
		held := s.unarmored(variant)
		s.Empty(asked(held, event(status.ArmorClass, armored)), variant)
		n, err := status.ArmorClassOf(16, asked(held, event(status.ArmorClass, armored)), nil)
		s.Require().NoError(err, "an armored holder needs no numbers")
		s.Equal(16, n, variant)
	}
}

func (s *MartialFeaturesSuite) TestUnarmoredDefenseRefusesAMissingModifier() {
	bare := facts{status.FacetArmored: status.No, status.FacetShield: status.No}
	_, err := status.Fill(asked(s.unarmored("monk"), event(status.ArmorClass, bare)), map[string]int{"dex_mod": 3})
	s.EqualError(err, `no number called "wis_mod"`, "no WIS, and 13 would be a wrong armor class")
	_, err = status.Fill(asked(s.unarmored("barbarian"), event(status.ArmorClass, bare)), nil)
	s.EqualError(err, `no number called "con_mod"`)
}

func (s *MartialFeaturesSuite) TestUnarmoredDefenseNeedsItsVariant() {
	g := martialGame(s.T())
	for name, with := range map[string]map[string]any{
		"nothing":       nil,
		"no shield say": {"mod": "con_mod"},
		"no modifier":   {"with_shield": "no"},
	} {
		_, err := g.Give(&status.GiveInput{ID: martialUnarmoredDefenseID, With: with})
		s.Error(err, name)
		_, err = g.Load(&status.LoadInput{Saved: status.Data{ID: martialUnarmoredDefenseID, With: with}})
		s.Error(err, name)
	}
}

func (s *MartialFeaturesSuite) TestUnarmoredDefenseSaves() {
	data, loaded := s.saved(s.unarmored("barbarian"))
	s.Equal(status.Data{ID: martialUnarmoredDefenseID, With: map[string]any{"mod": "con_mod", "with_shield": "yes"}}, data)
	n, err := status.ArmorClassOf(12, martialFilled(s.T(), status.Held{loaded}, status.ArmorClass,
		facts{status.FacetArmored: status.No, status.FacetShield: status.Yes}, map[string]int{"con_mod": 2}), nil)
	s.Require().NoError(err)
	s.Equal(14, n, "the loaded barbarian still adds CON with a shield")
}

// champion is improved critical given with crit_from from.
func (s *MartialFeaturesSuite) champion(from int) status.Held {
	return martialTake(s.T(), martialImprovedCriticalID, map[string]any{status.NumberCritFrom: from})
}

func (s *MartialFeaturesSuite) TestImprovedCriticalOn19() {
	champion := s.champion(19)
	from := status.CritFrom(martialFilledFor(s.T(), champion, status.Attack, nil, nil))
	s.Equal(19, from)
	for roll, crit := range map[int]bool{18: false, 19: true, 20: true} {
		s.Equal(crit, roll >= from, "a natural %d", roll)
	}
	s.Equal(19, status.CritFrom(martialFilledFor(s.T(), champion, status.Attack, facts{status.FacetWeapon: status.No}, nil)),
		"departure kept: a spell attack too")
}

// The threshold is the giving's crit_from: 18 for Superior Critical; a
// giving without it is refused when the range is read.
func (s *MartialFeaturesSuite) TestImprovedCriticalFromTheGiving() {
	s.Equal(18, status.CritFrom(martialFilledFor(s.T(), s.champion(18), status.Attack, nil, nil)))
	_, err := martialGame(s.T()).Give(&status.GiveInput{ID: martialImprovedCriticalID})
	s.ErrorContains(err, `reads "crit_from", which only its giving supplies`, "never read as 0, and never from an event")
}

func (s *MartialFeaturesSuite) TestImprovedCriticalOnlyLowers() {
	champion := s.champion(19)
	_, champion, _ = took(s.T(), champion, status.Status{Name: "superior", Again: effects.Ignore, Effects: []status.Effect{
		{On: []effects.Subject{status.Attack}, Do: []status.Do{status.CritRange{From: 18}}},
	}})
	s.Equal(18, status.CritFrom(martialFilledFor(s.T(), champion, status.Attack, nil, nil)), "a lower threshold already there is kept")
}

func (s *MartialFeaturesSuite) TestImprovedCriticalSaves() {
	data, loaded := s.saved(s.champion(19))
	s.Equal(status.Data{ID: martialImprovedCriticalID, With: map[string]any{status.NumberCritFrom: 19}}, data)
	s.Equal(19, status.CritFrom(martialFilledFor(s.T(), status.Held{loaded}, status.Attack, nil, nil)))
}

// wield is what martial arts answers to an attack assembled with f, at
// monk level level.
func (s *MartialFeaturesSuite) wield(f facts, level int) status.Use {
	monk := martialTake(s.T(), martialMartialArtsID, nil)
	return useOf(s.T(), status.Of[status.Use](martialFilled(s.T(), monk, status.Wield, f, map[string]int{"monk_level": level})))
}

var (
	martialUnarmed     = facts{status.FacetUnarmed: status.Yes, status.FacetMonkWeapon: status.No}
	martialMonkWeapon  = facts{status.FacetUnarmed: status.No, status.FacetMonkWeapon: status.Yes}
	martialOtherWeapon = facts{status.FacetUnarmed: status.No, status.FacetMonkWeapon: status.No}
)

// The Martial Arts die grows with monk level, and it is the same die, by
// the same one answer, for an unarmed strike and a monk weapon: the die or
// the weapon's own, whichever is higher (rpg-project#2036).
func (s *MartialFeaturesSuite) TestMartialArtsDieByMonkLevel() {
	for level, die := range map[int]string{1: "1d4", 2: "1d4", 3: "1d4", 4: "1d4", 5: "1d6", 10: "1d6", 11: "1d8", 16: "1d8", 17: "1d10", 20: "1d10"} {
		s.Equal(status.Use{Ability: []effects.Value{status.Dex}, DiceAtLeast: die}, s.wield(martialUnarmed, level), "unarmed, level %d", level)
		s.Equal(status.Use{Ability: []effects.Value{status.Dex}, DiceAtLeast: die}, s.wield(martialMonkWeapon, level), "a monk weapon, level %d", level)
	}
}

func (s *MartialFeaturesSuite) TestMartialArtsRefusesNoMonkLevel() {
	monk := martialTake(s.T(), martialMartialArtsID, nil)
	_, err := status.Fill(asked(monk, event(status.Wield, martialUnarmed)), map[string]int{"fighter_level": 5})
	s.EqualError(err, `no number called "monk_level"`, "no monk level is never read as level one")
}

func (s *MartialFeaturesSuite) TestMartialArtsByWeapon() {
	s.Equal(status.Use{Ability: []effects.Value{status.Dex}, DiceAtLeast: "1d4"}, s.wield(martialUnarmed, 1), "an unarmed strike")
	s.Equal(status.Use{Ability: []effects.Value{status.Dex}, DiceAtLeast: "1d4"}, s.wield(martialMonkWeapon, 1),
		"a monk weapon: the Martial Arts die, or its own when that is higher")
	s.Equal(status.Use{}, s.wield(martialOtherWeapon, 1), "a greataxe, a longbow or no weapon at all")
}

func (s *MartialFeaturesSuite) TestMartialArtsAnswersOnlyTheAssembly() {
	monk := martialTake(s.T(), martialMartialArtsID, nil)
	s.Empty(monk.Ask(event(status.Damage, facts{status.FacetUnarmed: status.Yes})), "nothing on the damage: the rolled die is left alone")
	s.Empty(monk.Ask(event(status.Attack, facts{status.FacetUnarmed: status.Yes})), "nothing on the attack roll: settled at assembly")
}

func (s *MartialFeaturesSuite) TestMartialArtsSaves() {
	data, _ := s.saved(martialTake(s.T(), martialMartialArtsID, nil))
	s.Equal(status.Data{ID: martialMartialArtsID}, data, "the monk level is the sheet's, never stored")
}
