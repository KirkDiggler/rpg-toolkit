// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

// Sneak attack's old tests (conditions/sneak_attack_test.go 23 test
// functions, sneak_attack_rule_test.go 17), and where each went. "ported"
// names the suite method below; "courier" is the courier's (task 5) to
// deliver; "machinery" pins the old bus, chain, frame, roller or stored
// shape, which law 24 deletes.
//
//	TestTheDamageLineNamesTheConditionRef              ported: TestTheAnswerNamesTheRef (the damage line itself: courier)
//	TestSneakAttackUsesMarkedWeaponType                courier: the bonus is untyped, the damage's own type (C2)
//	TestSneakAttackAddsDiceLevel1                      ported: TestDiceByRogueLevel; the rolled faces: courier (C2)
//	TestCriticalRollsSneakDiceTwice                    ported: TestACriticalDoublesTheDice (the bonus is not NoCrit; rolling twice: courier, C2)
//	TestSneakAttackAddsDiceLevel5                      ported: TestDiceByRogueLevel
//	TestSneakAttackOnlyOncePerTurn                     ported: TestOncePerHoldersTurnEnd
//	TestSneakAttackResetsOnTurnEnd                     ported: TestOncePerHoldersTurnEnd
//	TestSneakAttackUsedThisTurnPersistsAcrossJSONRoundTrip ported: TestTheUseIsSaved
//	TestSneakAttackUsedThisTurnFalseRoundTrips         ported: TestTheUseIsSaved
//	TestSneakAttackMeterResetsOnLongRest               ported: TestALongRestResetsItAShortRestDoesNot; another's rest: courier; the state-changed publish: machinery
//	TestSneakAttackMeterLongRestSubscribeFailureRollsBack machinery: bus subscriptions
//	TestSneakAttackRequiresFinesseWeapon               ported: TestTheWeaponNotTheAbility
//	TestSneakAttackWithStrengthFinesse                 ported: TestTheWeaponNotTheAbility
//	TestSneakAttackOnlyAffectsOwnAttacks               courier: Damage is the holder's own dealing
//	TestCalculateSneakAttackDice                       ported: TestDiceByRogueLevel (the whole table)
//	TestSneakAttackTriggersWithAdvantage               ported: TestAdvantageOrAnEnemyBesideTheTarget
//	TestSneakAttackTriggersWithAllyAdjacent            ported: TestAdvantageOrAnEnemyBesideTheTarget
//	TestSneakAttackDoesNotTriggerWhenAdjacentCreatureIsTheTargetsAlly ported: TestAdvantageOrAnEnemyBesideTheTarget (who counts as beside: courier, statusBesideTarget)
//	TestSneakAttackTriggersWhenAThirdFactionIsAdjacentToTheTarget ported: TestAdvantageOrAnEnemyBesideTheTarget (who counts: courier)
//	TestSneakAttackDoesNotTriggerWithoutConditions     ported: TestNeitherSpendsNothing
//	TestSneakAttackDoesNotTriggerWhenAllyTooFar        ported: TestAdvantageOrAnEnemyBesideTheTarget (distance: courier)
//	TestAnOldOneDieBlobRollsFromTheRoguesLevel         ported: TestDiceByRogueLevel (the level is read at the firing); the old blob: machinery (R2)
//	TestAHolderWithNoRogueLevelsFailsTheFold           ported: TestNoRogueLevelIsRefused
//	TestSneakAttackRuleAppliesWithKnownAdvantage       ported: TestAdvantageOrAnEnemyBesideTheTarget + TestDiceByRogueLevel
//	TestSneakAttackRuleAppliesWithEnemyOfTargetAdjacent ported: TestAdvantageOrAnEnemyBesideTheTarget
//	TestSneakAttackRuleNeutralAdjacentDoesNotQualify   ported: TestDependsUntilProven (beside no: DoesNotApply; unknown: Depends); stance reading: courier
//	TestSneakAttackRuleNoSideAdjacentDoesNotQualify    ported: TestDependsUntilProven; stance reading: courier
//	TestSneakAttackRuleIgnoresActorAdjacency           courier: enemy_beside_target never counts the attacker (statusBesideTarget)
//	TestSneakAttackRuleDependsWithoutProofWhenIncomplete ported: TestDependsUntilProven
//	TestSneakAttackRuleDoesNotApplyWhenCompleteWithoutAdvantageOrEnemy ported: TestNeitherSpendsNothing
//	TestSneakAttackRuleUsedThisTurn                    ported: TestOncePerHoldersTurnEnd
//	TestSneakAttackRuleReadsTheWeaponNotTheAbility     ported: TestTheWeaponNotTheAbility
//	TestSneakAttackRuleDependsWithoutTarget            ported: TestDependsUntilProven (an unknown target leaves enemy_beside_target out: courier)
//	TestSneakAttackRuleOtherActorAndNonWeapon          ported: TestNotOnASpellsDamage; other actor: courier
//	TestSneakAttackRuleRefusesInvalidFrame             courier: a frame the courier cannot read is its to refuse
//	TestSneakAttackSourceImportsNoGameContext          machinery: the old file's imports (rulebook_martial.go imports only the leaf)
//	TestSneakAttackHandlerNeedsNoGameContext           machinery: gamectx
//	TestSneakAttackHandlerNoOpWhenRuleDoesNotApply     ported: TestNeitherSpendsNothing
//	TestSneakAttackHandlerFailsWhenRuleDepends         ported: TestDependsUntilProven (Hear never fires a Depends; refusing the event: courier, C5)
//	TestSneakAttackHandlerRejectsZeroFrame             courier: frame validity

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// MartialSneakAttackSuite asks and fires sneak attack at the status level.
type MartialSneakAttackSuite struct {
	suite.Suite
	held status.Held
}

func TestMartialSneakAttackSuite(t *testing.T) { suite.Run(t, new(MartialSneakAttackSuite)) }

func (s *MartialSneakAttackSuite) SetupTest() {
	s.held = martialTake(s.T(), martialSneakAttackID, nil)
}

// martialSneaky is a finesse weapon's damage rolled with advantage.
func martialSneaky() facts {
	return facts{status.FacetWeapon: status.Yes, status.FacetFinesse: status.Yes, status.FacetWeaponKind: status.Melee,
		status.FacetMode: status.ModeAdvantage, status.FacetAbility: status.Dex, status.FacetType: status.Piercing}
}

// state is the sneak attack effect's state on a damage event with f.
func (s *MartialSneakAttackSuite) state(f facts) effects.State {
	answers := s.held.Ask(event(status.Damage, f))
	s.Require().NotEmpty(answers)
	return martialStates(answers)["sneak attack"]
}

// hear is the rogue hearing subject with f; it keeps what is held and
// returns what was done.
func (s *MartialSneakAttackSuite) hear(subject effects.Subject, f facts) []status.Do {
	dos, held, gone := martialHear(s.held, subject, f)
	s.Require().Empty(gone)
	s.held = held
	return dos
}

func (s *MartialSneakAttackSuite) TestTheAnswerNamesTheRef() {
	answers := s.held.Ask(event(status.Damage, martialSneaky()))
	s.Require().NotEmpty(answers)
	s.Equal(martialSneakAttackID, answers[0].Status)
	s.Equal("Sneak Attack", status.TitleOf(s.held, answers[0].Status))
}

func (s *MartialSneakAttackSuite) TestDiceByRogueLevel() {
	for level, want := range map[int]string{
		1: "1d6", 2: "1d6", 3: "2d6", 4: "2d6", 5: "3d6", 6: "3d6", 7: "4d6", 9: "5d6",
		11: "6d6", 13: "7d6", 15: "8d6", 17: "9d6", 19: "10d6", 20: "10d6",
	} {
		dos := martialFilled(s.T(), s.held, status.Damage, martialSneaky(), map[string]int{"rogue_level": level})
		s.Equal([]string{want}, bonusDice(dos), "rogue %d", level)
	}
}

func (s *MartialSneakAttackSuite) TestACriticalDoublesTheDice() {
	f := martialSneaky()
	f[status.FacetCritical] = status.Yes
	dos := martialFilled(s.T(), s.held, status.Damage, f, map[string]int{"rogue_level": 1})
	t := status.Tally(status.Of[status.Bonus](dos))
	s.Equal([]string{"1d6"}, t.Dice, "dice a critical doubles")
	s.Empty(t.Kept)
	s.Empty(t.Typed, "the weapon's own type")
}

func (s *MartialSneakAttackSuite) TestNoRogueLevelIsRefused() {
	_, err := status.Fill(asked(s.held, event(status.Damage, martialSneaky())), map[string]int{"fighter_level": 3})
	s.EqualError(err, `no number called "rogue_level"`, "nothing defaults the level")
}

func (s *MartialSneakAttackSuite) TestOncePerHoldersTurnEnd() {
	s.NotEmpty(s.hear(status.Damage, martialSneaky()), "the first attack")
	answers := s.held.Ask(event(status.Damage, martialSneaky()))
	s.Equal([]status.Answer{{Status: martialSneakAttackID, Effect: "sneak attack", State: effects.DoesNotApply,
		Why: "already done since the last turn_end or long_rest", Because: effects.CauseOncePer, Alternative: -1, Do: answers[0].Do}}, answers)
	s.Empty(s.hear(status.Damage, martialSneaky()), "not the second")

	for _, other := range []effects.Subject{status.OtherTurnStart, status.OtherTurnEnd, status.TurnStart, status.ShortRest} {
		s.hear(other, nil)
		s.Equal(effects.DoesNotApply, s.state(martialSneaky()), "%s does not reset it (departure: 5e is once per any turn)", other)
	}
	s.hear(status.TurnEnd, nil)
	s.Equal(effects.Applies, s.state(martialSneaky()), "the holder's own turn end resets it")
}

func (s *MartialSneakAttackSuite) TestALongRestResetsItAShortRestDoesNot() {
	s.hear(status.Damage, martialSneaky())
	s.hear(status.ShortRest, nil)
	s.Equal(effects.DoesNotApply, s.state(martialSneaky()), "a short rest does not reset it")
	s.hear(status.LongRest, nil)
	s.Equal(effects.Applies, s.state(martialSneaky()), "a long rest does")
	s.Equal([]string{martialSneakAttackID}, heldNames(s.held), "and keeps sneak attack")
}

func (s *MartialSneakAttackSuite) TestTheUseIsSaved() {
	g := martialGame(s.T())
	unused, err := status.ToData(s.held[0])
	s.Require().NoError(err)
	s.Equal(status.Data{ID: martialSneakAttackID}, unused, "unused: no mark")

	s.hear(status.Damage, martialSneaky())
	used, err := status.ToData(s.held[0])
	s.Require().NoError(err)
	s.Equal([]string{"once sneak attack"}, used.Marks)

	for name, tc := range map[string]struct {
		saved status.Data
		want  effects.State
	}{"used": {used, effects.DoesNotApply}, "unused": {unused, effects.Applies}} {
		loaded, err := g.Load(&status.LoadInput{Saved: tc.saved})
		s.Require().NoError(err, name)
		answers := status.Held{loaded.Status}.Ask(event(status.Damage, martialSneaky()))
		s.Equal(tc.want, martialStates(answers)["sneak attack"], name)
	}
}

func (s *MartialSneakAttackSuite) TestTheWeaponNotTheAbility() {
	strengthRapier := martialSneaky()
	strengthRapier[status.FacetAbility] = status.Str
	s.Equal(effects.Applies, s.state(strengthRapier), "a Strength finesse attack sneak attacks")

	bow := facts{status.FacetWeapon: status.Yes, status.FacetFinesse: status.No, status.FacetWeaponKind: status.Ranged,
		status.FacetReach: status.Ranged, status.FacetMode: status.ModeAdvantage}
	s.Equal(effects.Applies, s.state(bow), "a ranged weapon")

	thrownDagger := facts{status.FacetWeapon: status.Yes, status.FacetFinesse: status.No, status.FacetWeaponKind: status.Melee,
		status.FacetReach: status.Ranged, status.FacetMode: status.ModeAdvantage}
	s.Equal(effects.DoesNotApply, s.state(thrownDagger), "the weapon's category, not the delivery")

	dexClub := facts{status.FacetWeapon: status.Yes, status.FacetFinesse: status.No, status.FacetWeaponKind: status.Melee,
		status.FacetAbility: status.Dex, status.FacetMode: status.ModeAdvantage}
	s.Equal(effects.DoesNotApply, s.state(dexClub), "a club, even with Dexterity")
	s.Empty(s.hear(status.Damage, dexClub))

	unknown := facts{status.FacetWeapon: status.Yes, status.FacetWeaponKind: status.Melee, status.FacetMode: status.ModeAdvantage}
	s.Equal(effects.Depends, s.state(unknown), "depends on the attack's weapon")
}

func (s *MartialSneakAttackSuite) TestAdvantageOrAnEnemyBesideTheTarget() {
	finesse := facts{status.FacetWeapon: status.Yes, status.FacetFinesse: status.Yes, status.FacetWeaponKind: status.Melee}
	with := func(more facts) facts {
		out := facts{}
		for k, v := range finesse {
			out[k] = v
		}
		for k, v := range more {
			out[k] = v
		}
		return out
	}
	s.Equal(effects.Applies, s.state(with(facts{status.FacetMode: status.ModeAdvantage, status.FacetEnemyBesideTarget: status.No})))
	s.Equal(effects.Applies, s.state(with(facts{status.FacetMode: status.ModeNormal, status.FacetEnemyBesideTarget: status.Yes})),
		"another enemy of the target beside it, of any side hostile to the target")
	s.Equal(effects.Applies, s.state(with(facts{status.FacetMode: status.ModeDisadvantage, status.FacetEnemyBesideTarget: status.Yes})),
		"departure kept: the beside path does not read disadvantage")
	s.Equal(effects.DoesNotApply, s.state(with(facts{status.FacetMode: status.ModeNormal, status.FacetEnemyBesideTarget: status.No})),
		"the target's own ally, or an enemy too far, is not beside it")

	dos := martialFilled(s.T(), s.held, status.Damage, with(facts{status.FacetMode: status.ModeNormal, status.FacetEnemyBesideTarget: status.Yes}),
		map[string]int{"rogue_level": 5})
	s.Equal([]string{"3d6"}, bonusDice(dos))
}

func (s *MartialSneakAttackSuite) TestDependsUntilProven() {
	finesse := facts{status.FacetWeapon: status.Yes, status.FacetFinesse: status.Yes, status.FacetWeaponKind: status.Melee}
	normal := facts{status.FacetWeapon: status.Yes, status.FacetFinesse: status.Yes, status.FacetWeaponKind: status.Melee, status.FacetMode: status.ModeNormal}
	s.Equal(effects.Depends, s.state(normal), "no advantage and nobody proven beside the target")
	s.Equal(effects.Depends, s.state(finesse), "neither the mode nor who is beside is known")
	s.Empty(s.hear(status.Damage, normal), "a Depends is never fired")
	s.Equal(effects.Applies, s.state(martialSneaky()), "and spends nothing")
}

func (s *MartialSneakAttackSuite) TestNeitherSpendsNothing() {
	neither := facts{status.FacetWeapon: status.Yes, status.FacetFinesse: status.Yes, status.FacetWeaponKind: status.Melee,
		status.FacetMode: status.ModeNormal, status.FacetEnemyBesideTarget: status.No}
	s.Equal(effects.DoesNotApply, s.state(neither))
	s.Empty(s.hear(status.Damage, neither))
	saved, err := status.ToData(s.held[0])
	s.Require().NoError(err)
	s.Empty(saved.Marks, "not used")
}

func (s *MartialSneakAttackSuite) TestNotOnASpellsDamage() {
	spell := facts{status.FacetWeapon: status.No, status.FacetMode: status.ModeAdvantage, status.FacetBy: status.BySave}
	s.Equal(effects.DoesNotApply, s.state(spell), "sneak attack adds to weapon attacks, not to a spell's damage")
}
