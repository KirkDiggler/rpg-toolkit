// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

// Raging's old tests (conditions/raging_test.go, raging_assessment_test.go,
// composed_raging_test.go; 52 test functions), and where each went.
// "ported" names the suite method below that sets up the same situation as
// facts and asserts the same outcome. "courier" means the outcome is the
// courier's (task 5) to deliver, not the status's; "machinery" means the
// test pins the old bus, chain, frame or stored shape, which law 24 deletes;
// "lost" means the old behaviour is not in the new status (see the godoc on
// martialRaging).
//
//	TestRagingConditionTracksAttackAttempts            ported: TestAnAttackHitOrMissKeepsIt; "other actor": courier (a status hears only its holder's events)
//	TestRagingConditionSustainsOnMissedAttack          ported: TestAnAttackHitOrMissKeepsIt
//	TestRagingConditionTracksDamage                    ported: TestBeingDamagedKeepsIt
//	TestTheTurnARageStartedIsNotChecked                ported: TestTheTurnItStartedIsNotChecked; the round anchor: lost (nothing reads the round)
//	TestRagingConditionEndsWithoutCombatActivity       ported: TestAQuietTurnEndsIt
//	TestRagingConditionContinuesWithCombatActivity     ported: TestActivityKeepsItForOneTurnOnly (flags cleared = the kept mark spent; TurnsActive 1 = rounds 9)
//	TestRagingConditionEndsAfter10Rounds               ported: TestTenRoundsLapseIt
//	TestRagingConditionUsesMarkedWeaponType            courier: the bonus is untyped (the damage's own type); which type a damage event carries is the courier's (C2, G10)
//	TestRagingConditionDamageBonusRequiresSTRMelee     ported: TestTheBonusNeedsStrengthMeleeWeapon
//	TestRagingConditionDamageBonusAppliesToSTRMelee    ported: TestTheBonusOnStrengthMelee
//	TestRagingConditionAddsDamageBonus                 ported: TestTheBonusOnStrengthMelee; the component totals: courier
//	TestRagingConditionOnlyAffectsOwnAttacks           courier: Damage is the holder's own dealing; another's damage is never a Damage for this holder
//	TestRagingConditionRejectsDoubleApply              ported: TestASecondRageChangesNothing (Again Ignore; the old error was the instance's)
//	TestRagingConditionEndsOnRest                      ported: TestARestEndsIt
//	TestRagingConditionIgnoresOtherCharacterRest       courier: rests are routed to their holder
//	TestRagingConditionEndsOnCombatEnd                 ported: TestTheFightEndingEndsIt
//	TestRagingConditionIgnoresOtherCharacterCombatEnd  courier: FightEnd is routed to the fight's members
//	TestRagingConditionAppliesResistanceToPhysicalDamage ported: TestBludgeoningPiercingSlashingAreHalved
//	TestRagingConditionResistanceUsesComponentTypes    ported: TestEachComponentIsAskedByItsType (one Damaged per component: courier, G10)
//	TestRagingConditionDoesNotResistNonPhysicalDamage  ported: TestOtherTypesLandWhole
//	TestRagingConditionResistanceOnlyAffectsOwnCharacter courier: Damaged is routed to its holder
//	TestARagingAttackersBonusFoldsOnTheDealtFoldOnly   ported: TestTheBonusIsOnDamageOnly
//	TestRemoveContinuesOnStaleSubscription             machinery: bus subscriptions
//	TestRagingConditionGrantsAdvantageOnSTRSaves       ported: TestAdvantageOnStrengthSavesAndChecks; "other characters": courier
//	TestRagingConditionGrantsAdvantageOnSTRChecks      ported: TestAdvantageOnStrengthSavesAndChecks (Athletics→str is the courier's skill mapping); "other characters": courier
//	TestARageThatMISSESATurnEndStillExpiresOnTime      ported: TestTenRoundsLapseIt (the host counts world rounds; no turn end is needed)
//	TestTheDurationIsRelativeToWhenTheRageStarted      ported: TestTenRoundsLapseIt (the count starts on the giving)
//	TestTurnsActiveIsDerivedAndStillWhatTheClientRenders courier: the host keeps the round count; TestNothingOfTheCountIsSaved pins that the status holds none
//	TestARoundlessTurnEndDoesNotGrantPerpetualGrace    ported: TestTheTurnItStartedIsNotChecked + TestAQuietTurnEndsIt (no turn end carries a round here)
//	TestAnUnanchoredRageAnchorsAsSoonAsARoundArrives   lost: no anchor, no round
//	TestARoundGoingBACKWARDSEndsTheRage                lost: nothing reads the round; "clock_reset" is gone (FightEnd still ends it)
//	TestARoundlessTurnEndDoesNotREADAsAClockReset      lost with the clock reset; a turn end after an attack keeps it (TestActivityKeepsItForOneTurnOnly)
//	TestANegativeRoundNeverBecomesTheAnchor            lost: no anchor; the grace is spent by any first turn end (TestTheTurnItStartedIsNotChecked)
//	TestRageEndsWhenTheBarbarianDropsToZero            ported: TestDroppingToZeroEndsIt
//	TestRageSurvivesDamageThatDoesNotDropTheBarbarian  ported: TestBeingDamagedKeepsIt; "only positive damage sustains": lost, pinned by TestAnyHurtKeepsIt; other members' damage: courier
//	TestASavingThrowFrameFoldsOnTheDamageChain         ported: TestSaveDamageIsResistedToo (the sneak attack half: rulebook_martial_sneak_test.go TestNotOnASpellsDamage)
//	TestRagingRuleAppliesToMeleeStrengthWeapon         ported: TestTheBonusOnStrengthMelee
//	TestRagingRuleBonusScalesWithBarbarianLevel        feature: the level table moves to the rage feature, which gives damage_bonus; TestTheBonusIsTheGivenNumber
//	TestRagingRuleCannotInventMissingBarbarianLevels   ported: TestNoDamageBonusIsRefused (a Fill error, where the old row said Depends)
//	TestRagingRuleDoesNotApplyToDexterity              ported: TestTheBonusNeedsStrengthMeleeWeapon
//	TestRagingRuleKnownNegatives                       ported: TestTheBonusNeedsStrengthMeleeWeapon; "other actor": courier
//	TestRagingRuleDependsWhenAbilityUnknown            ported: TestTheBonusDependsOnAnUnknownAbility
//	TestRagingHandlerAddsWhenFrameSaysStrengthMelee    ported: TestTheBonusOnStrengthMelee + TestDealingDamageDoesNotKeepIt
//	TestRagingHandlerSkipsWhenFrameSaysDexterity       ported: TestTheBonusNeedsStrengthMeleeWeapon
//	TestRagingHandlerFailsWhenRuleDepends              ported: TestTheBonusDependsOnAnUnknownAbility (Hear fires nothing; refusing the event is the courier's, C5)
//	TestRagingHandlerRefusesMissingClassLevels         ported: TestNoDamageBonusIsRefused
//	TestRagingHandlerRejectsZeroFrame                  courier: a frame with no actor is the courier's to refuse
//	TestSharedRagingCreationHasIndependentStateAndOrigin ported: TestTwoGivingsAreIndependent; origin: courier (the giving's link and $giver); the fixed bonus: TestTheBonusIsTheGivenNumber
//	TestStrictRestorePreservesProgressAndRefusesOldOrIncompleteState ported: TestSavedAndLoadedKeepsItsProgress; old stored shapes: machinery (R2, nothing old is read)
//	TestCreationRefusesAmbiguousOrMissingBindings      ported: TestNoDamageBonusIsRefused (a missing damage_bonus); machinery for origin/SourceRef
//	TestFourInformationRowsDoNotApplyAllBenefitsToAnAttack ported: TestAnUnknownAttackAppliesNothing
//	TestCanonicalDataCarriesStringRefsForReaders       ported: TestSavedAndLoadedKeepsItsProgress (Data.ID is the ref string)

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// MartialRagingSuite asks and fires raging at the status level.
type MartialRagingSuite struct {
	suite.Suite
	held status.Held
}

func TestMartialRagingSuite(t *testing.T) { suite.Run(t, new(MartialRagingSuite)) }

func (s *MartialRagingSuite) SetupTest() {
	s.held = martialTake(s.T(), martialRagingID, map[string]any{status.NumberDamageBonus: 2})
}

// hear is the barbarian hearing subject with f; it keeps what is held.
func (s *MartialRagingSuite) hear(subject effects.Subject, f facts) []effects.Gone {
	_, held, gone := martialHear(s.held, subject, f)
	s.held = held
	return gone
}

// strengthMelee is the facts of a Strength melee weapon attack's damage.
var martialStrengthMelee = facts{status.FacetReach: status.Melee, status.FacetWeapon: status.Yes, status.FacetAbility: status.Str}

func (s *MartialRagingSuite) TestTheTurnItStartedIsNotChecked() {
	s.Empty(s.hear(status.TurnEnd, nil), "the turn a rage started is not checked; RAW would end it here")
	s.Equal([]string{martialRagingID}, heldNames(s.held))
}

func (s *MartialRagingSuite) TestAQuietTurnEndsIt() {
	s.Require().Empty(s.hear(status.TurnEnd, nil), "precondition: the first turn end is the graced one")
	s.Equal([]effects.Gone{{Status: martialRagingID, Why: status.ReasonNoCombatActivity}}, s.hear(status.TurnEnd, nil),
		"no attack and no damage since the last turn end")
	s.Empty(s.held)
}

func (s *MartialRagingSuite) TestAnAttackHitOrMissKeepsIt() {
	s.hear(status.TurnEnd, nil)
	s.hear(status.Attack, facts{status.FacetReach: status.Melee}) // the attack is heard before any hit or miss
	s.Empty(s.hear(status.TurnEnd, nil), "an attack attempt, hit or miss, keeps the rage")

	s.hear(status.Attacked, nil)
	s.Equal([]effects.Gone{{Status: martialRagingID, Why: status.ReasonNoCombatActivity}}, s.hear(status.TurnEnd, nil),
		"being attacked is not the holder attacking")
}

func (s *MartialRagingSuite) TestBeingDamagedKeepsIt() {
	s.hear(status.TurnEnd, nil)
	s.hear(status.Hurt, facts{status.FacetType: status.Slashing})
	s.Empty(s.hear(status.TurnEnd, nil), "damage that does not drop the barbarian keeps the rage")
	s.Equal([]string{martialRagingID}, heldNames(s.held))
}

// Departure from the old code: it counted only positive damage applied to
// the holder. Any Hurt the holder hears keeps it here, whatever the
// damage comes to. Damaged, a question asked per component, never keeps
// it.
func (s *MartialRagingSuite) TestAnyHurtKeepsIt() {
	s.hear(status.TurnEnd, nil)
	_, held, _ := s.held.Hear(effects.Event{Subject: status.Hurt, Facts: facts{status.FacetType: status.Fire}, Numbers: map[string]int{"damage": 0}})
	s.held = held
	s.Empty(s.hear(status.TurnEnd, nil), "a Hurt of 0 keeps it; the old code did not")

	s.hear(status.Damaged, facts{status.FacetType: status.Slashing})
	s.Equal([]effects.Gone{{Status: martialRagingID, Why: status.ReasonNoCombatActivity}}, s.hear(status.TurnEnd, nil),
		"damaged is asked, never heard: it keeps nothing")
}

func (s *MartialRagingSuite) TestDealingDamageDoesNotKeepIt() {
	s.hear(status.TurnEnd, nil)
	s.hear(status.Damage, martialStrengthMelee)
	s.Equal([]effects.Gone{{Status: martialRagingID, Why: status.ReasonNoCombatActivity}}, s.hear(status.TurnEnd, nil),
		"the damage fold does not sustain rage; the attack does")
}

func (s *MartialRagingSuite) TestActivityKeepsItForOneTurnOnly() {
	s.hear(status.Attack, nil)
	s.Empty(s.hear(status.TurnEnd, nil))
	s.Equal([]effects.Gone{{Status: martialRagingID, Why: status.ReasonNoCombatActivity}}, s.hear(status.TurnEnd, nil),
		"the attack is spent at the turn end it kept the rage through")
}

// Ten world rounds from the giving: the host keeps the count the giving
// starts and fires Lapsed when it runs out, whatever turn ends the rage
// heard (the old anchor's behaviour, restored).
func (s *MartialRagingSuite) TestTenRoundsLapseIt() {
	dos, held, gone := took(s.T(), status.Held{}, given(s.T(), martialGame(s.T()), martialRagingID, map[string]any{status.NumberDamageBonus: 2}))
	s.Require().Empty(gone)
	s.Equal([]status.Do{status.Count{Name: "rage", Rounds: 10}}, dos, "the giving starts the host's count")
	for turn := 1; turn <= 20; turn++ {
		_, held, _ = martialHear(held, status.Attack, nil)
		_, held, gone = martialHear(held, status.TurnEnd, nil)
		s.Require().Empty(gone, "turn ends do not count it down: turn end %d", turn)
	}
	_, held, gone = martialHear(held, status.Lapsed, facts{status.FacetCount: "other"})
	s.Empty(gone, "another count running out is not the rage's")
	_, held, gone = martialHear(held, status.Lapsed, facts{status.FacetCount: "rage"})
	s.Equal([]effects.Gone{{Status: martialRagingID, Why: status.ReasonExpired}}, gone)
	s.Empty(held)
}

func (s *MartialRagingSuite) TestNothingOfTheCountIsSaved() {
	s.hear(status.Attack, nil)
	s.hear(status.TurnEnd, nil)
	saved, err := status.ToData(s.held[0])
	s.Require().NoError(err)
	s.Empty(saved.Have, "the rounds are the host's count, not the status's")
}

func (s *MartialRagingSuite) TestARestEndsIt() {
	for _, rest := range []effects.Subject{status.ShortRest, status.LongRest} {
		held := martialTake(s.T(), martialRagingID, map[string]any{status.NumberDamageBonus: 2})
		_, after, gone := martialHear(held, rest, nil)
		s.Equal([]effects.Gone{{Status: martialRagingID, Why: status.ReasonRested}}, gone, string(rest))
		s.Empty(after)
	}
}

func (s *MartialRagingSuite) TestTheFightEndingEndsIt() {
	s.Equal([]effects.Gone{{Status: martialRagingID, Why: status.ReasonFightEnded}}, s.hear(status.FightEnd, nil))
}

func (s *MartialRagingSuite) TestDroppingToZeroEndsIt() {
	s.Equal([]effects.Gone{{Status: martialRagingID, Why: status.ReasonDroppedToZero}}, s.hear(status.DroppedToZero, nil),
		"a barbarian at 0 hit points is not raging")
	s.Empty(s.held)
}

func (s *MartialRagingSuite) TestOtherCreaturesTurnsDoNotEndIt() {
	s.hear(status.TurnEnd, nil)
	for _, subject := range []effects.Subject{status.OtherTurnEnd, status.OtherTurnStart, status.TurnStart, status.OtherTurnEnd} {
		s.Empty(s.hear(subject, nil), string(subject))
	}
	s.Equal([]string{martialRagingID}, heldNames(s.held), "only the holder's own turn ends check it")
}

func (s *MartialRagingSuite) TestASecondRageChangesNothing() {
	s.hear(status.TurnEnd, nil)
	dos, after, gone := took(s.T(), s.held, given(s.T(), martialGame(s.T()), martialRagingID, map[string]any{status.NumberDamageBonus: 2}))
	s.Empty(dos)
	s.Empty(gone)
	s.Equal(s.held, after, "the first rage keeps its rounds and has spent its grace")
}

func (s *MartialRagingSuite) TestTwoGivingsAreIndependent() {
	other := martialTake(s.T(), martialRagingID, map[string]any{status.NumberDamageBonus: 2})
	s.hear(status.TurnEnd, nil)
	_, _, gone := martialHear(other, status.TurnEnd, nil)
	s.Empty(gone, "the other holder's grace is its own, unspent")
}

func (s *MartialRagingSuite) TestSavedAndLoadedKeepsItsProgress() {
	s.hear(status.TurnEnd, nil)
	saved, err := status.ToData(s.held[0])
	s.Require().NoError(err)
	s.Equal(martialRagingID, saved.ID, "the saved id is the ref string readers know")
	s.Empty(saved.Have)
	s.Empty(saved.Marks, "the grace is spent")

	g := martialGame(s.T())
	loaded, err := g.Load(&status.LoadInput{Saved: saved})
	s.Require().NoError(err)
	_, _, gone := status.Held{loaded.Status}.Hear(event(status.TurnEnd, nil))
	s.Equal([]effects.Gone{{Status: martialRagingID, Why: status.ReasonNoCombatActivity}}, gone, "reloading does not grant a second grace")

	for _, bad := range []status.Data{
		{ID: martialRagingID, Have: map[string]int{"turns_active": 1}},
		{ID: martialRagingID, Have: map[string]int{"rounds": 11}},
	} {
		_, err := g.Load(&status.LoadInput{Saved: bad})
		s.Error(err, "%v", bad.Have)
	}
}

func (s *MartialRagingSuite) TestAdvantageOnStrengthSavesAndChecks() {
	for _, subject := range []effects.Subject{status.Save, status.Check} {
		s.Equal(status.ModeAdvantage, rollMode(asked(s.held, event(subject, facts{status.FacetAbility: status.Str}))), string(subject))
		s.Empty(asked(s.held, event(subject, facts{status.FacetAbility: status.Con})), "%s: not on another ability", subject)
		s.Empty(asked(s.held, event(subject, facts{status.FacetAbility: status.Dex})), "%s: not on another ability", subject)
	}
}

func (s *MartialRagingSuite) TestTheBonusOnStrengthMelee() {
	answers := s.held.Ask(event(status.Damage, martialStrengthMelee))
	s.Equal(map[string]effects.State{"hits harder": effects.Applies}, martialStates(answers))
	dos := martialFilledFor(s.T(), s.held, status.Damage, martialStrengthMelee, nil)
	t := status.Tally(status.Of[status.Bonus](dos))
	s.Equal(2, t.Amount, "+2, as given")
	s.Empty(t.Dice, "a flat bonus: nothing a critical doubles")
	s.Empty(t.Typed, "the damage's own type")
}

// The bonus is the damage_bonus given with the rage: the rage feature's
// level table (2, 3 at 9th, 4 at 16th) or an NPC or item rage's fixed
// number. The status reads no class level.
func (s *MartialRagingSuite) TestTheBonusIsTheGivenNumber() {
	for _, bonus := range []int{2, 3, 4, 5} {
		held := martialTake(s.T(), martialRagingID, map[string]any{status.NumberDamageBonus: bonus})
		dos := martialFilledFor(s.T(), held, status.Damage, martialStrengthMelee, map[string]int{"barbarian_level": 1})
		s.Equal(bonus, bonusAmount(dos), "given %d", bonus)
	}
}

func (s *MartialRagingSuite) TestNoDamageBonusIsRefused() {
	_, err := martialGame(s.T()).Give(&status.GiveInput{ID: martialRagingID})
	s.ErrorContains(err, `reads "damage_bonus", which only its giving supplies`, "a missing bonus is never read as zero")
}

func (s *MartialRagingSuite) TestTheBonusNeedsStrengthMeleeWeapon() {
	for name, f := range map[string]facts{
		"DEX melee (finesse)": {status.FacetReach: status.Melee, status.FacetWeapon: status.Yes, status.FacetAbility: status.Dex},
		"STR ranged (thrown)": {status.FacetReach: status.Ranged, status.FacetWeapon: status.Yes, status.FacetAbility: status.Str},
		"DEX ranged":          {status.FacetReach: status.Ranged, status.FacetWeapon: status.Yes, status.FacetAbility: status.Dex},
		"no weapon (a spell)": {status.FacetReach: status.Melee, status.FacetWeapon: status.No, status.FacetAbility: status.Str},
	} {
		answers := s.held.Ask(event(status.Damage, f))
		s.Require().Len(answers, 1, name)
		s.Equal(effects.DoesNotApply, answers[0].State, name)
		s.NotEmpty(answers[0].Why, name)
		s.Empty(asked(s.held, event(status.Damage, f)), "%s: no rage bonus", name)
	}
}

func (s *MartialRagingSuite) TestTheBonusDependsOnAnUnknownAbility() {
	f := facts{status.FacetReach: status.Melee, status.FacetWeapon: status.Yes}
	answers := s.held.Ask(event(status.Damage, f))
	s.Equal([]status.Answer{{Status: martialRagingID, Effect: "hits harder", State: effects.Depends, Why: "ability is missing", Facet: status.FacetAbility,
		Alternative: -1, Do: answers[0].Do}}, answers)
	dos, _, _ := s.held.Hear(event(status.Damage, f))
	s.Empty(dos, "a Depends is never fired")

	f[status.FacetReach] = status.Ranged
	s.Equal(effects.DoesNotApply, s.held.Ask(event(status.Damage, f))[0].State, "a known negative wins over the unknown ability")
}

func (s *MartialRagingSuite) TestTheBonusIsOnDamageOnly() {
	s.Empty(status.Of[status.Resistance](asked(s.held, event(status.Damage, martialStrengthMelee))),
		"dealing damage asks nothing of the holder's resistance")
	s.Empty(status.Of[status.Bonus](asked(s.held, event(status.Damaged, facts{status.FacetType: status.Slashing}))),
		"taking damage adds no bonus")
}

func (s *MartialRagingSuite) TestBludgeoningPiercingSlashingAreHalved() {
	for _, kind := range []effects.Value{status.Bludgeoning, status.Piercing, status.Slashing} {
		s.Equal(5, status.Taken(10, asked(s.held, event(status.Damaged, facts{status.FacetType: kind}))), string(kind))
	}
}

func (s *MartialRagingSuite) TestOtherTypesLandWhole() {
	for _, kind := range []effects.Value{status.Fire, status.Cold, status.Lightning, status.Thunder, status.Acid,
		status.Poison, status.Necrotic, status.Radiant, status.Force, status.Psychic} {
		said := asked(s.held, event(status.Damaged, facts{status.FacetType: kind}))
		s.Empty(said, string(kind))
		s.Equal(10, status.Taken(10, said), string(kind))
	}
}

func (s *MartialRagingSuite) TestEachComponentIsAskedByItsType() {
	slashing := status.Taken(8, asked(s.held, event(status.Damaged, facts{status.FacetType: status.Slashing})))
	fire := status.Taken(7, asked(s.held, event(status.Damaged, facts{status.FacetType: status.Fire})))
	s.Equal(4+7, slashing+fire, "slashing 8 halves to 4; fire 7 lands whole")
}

func (s *MartialRagingSuite) TestSaveDamageIsResistedToo() {
	said := asked(s.held, event(status.Damaged, facts{status.FacetType: status.Bludgeoning, status.FacetBy: status.BySave}))
	s.Equal(5, status.Taken(10, said), "the raging target resists bludgeoning whatever dealt it")
}

func (s *MartialRagingSuite) TestAnUnknownAttackAppliesNothing() {
	answers := s.held.Ask(event(status.Damage, nil))
	s.Equal(map[string]effects.State{"hits harder": effects.Depends}, martialStates(answers))
	s.Empty(s.held.Ask(event(status.Attack, nil)), "nothing of raging answers the attack roll itself")
}
