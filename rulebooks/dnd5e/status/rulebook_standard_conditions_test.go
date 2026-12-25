// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

// The standard family's old tests, and where each went (law 25). A test
// named in the left column is either ported as a method of
// StandardConditionsSuite (named in the right column) or ledgered with why
// it cannot be asserted at the status level. "Courier" means the thing is
// what resolution does around the status (task 5); "machinery" means the
// old condition object, its bus, registry, loader or factory, which law 24
// deletes with no equivalent in the new shape.
//
// conditions/prone_test.go
//
//	TestApplyAndRemove                         machinery: bus subscription; holding is Held.Take/Leave (TestProneAttacks covers the held answer)
//	TestApplyRejectsANilBus                    machinery: no bus
//	TestProneAttackerRollsAtDisadvantage       TestProneAttacks
//	TestAttackerWithinFiveFeetGetsAdvantage    TestProneAttacks
//	TestAttackerBeyondFiveFeetGetsDisadvantage TestProneAttacks
//	TestTheBoundaryIsOneSquare                 courier: within_5ft is the courier's to measure (DistanceCells <= AdjacentCells); the status reads the fact
//	TestDiagonalAdjacencyIsWithinFiveFeet      courier: as above
//	TestNoDistanceFailsTheAttack               TestProneUnknownDistanceDepends (the refusal itself is the courier's, C5)
//	TestAnUnplacedAttackerFailsTheAttack       TestProneUnknownDistanceDepends (an unplaced creature leaves within_5ft out)
//	TestAnUnplacedProneCreatureFailsTheAttack  TestProneUnknownDistanceDepends
//	TestAnUnrelatedAttackIsUntouched           TestProneAnUnrelatedAttackIsNotHeard (who hears an attack is the courier's: the attacker hears Attack, the target Attacked)
//	TestRemovedProneStopsModifyingAttacks      TestProneEnds
//	TestRemoveWithANilBusUsesTheAppliedOne     machinery: bus
//	TestAFailedRemoveLeavesTheConditionApplied machinery: bus unsubscription
//	TestRoundTripsThroughTheLoader             TestEachIsTheSameAfterASaveAndALoad
//	TestCreatesFromItsRef                      TestEachIsGivenByItsOldRef
//	TestWorksThroughAScopedView                machinery: scoped event bus
//
// conditions/poisoned_test.go
//
//	TestPoisonedIsRegisteredAndReadableByItsId TestEachIsGivenByItsOldRef, TestEachKeepsItsOldTitleAndDetail
//
// conditions/dodging_test.go
//
//	TestNewDodgingCondition                    machinery: constructor
//	TestApply                                  machinery: bus
//	TestRemove                                 machinery: bus
//	TestAttackChainDisadvantage                TestDodgingAttacksAgainstIt
//	TestSavingThrowChainAdvantage              TestDodgingDexSaves
//	TestTurnStartRemoval                       TestDodgingEnds
//	TestToJSON                                 TestEachIsTheSameAfterASaveAndALoad
//	TestAHandWrittenDodgingIsRefusedOnLoad     machinery: the self-kept record's loader; the new shape keeps a rulebook status as a Go value, never as stored parts (law 18)
//	TestDodgingFromItsRefWithNoConfigIsRefused machinery: the factory's config
//	TestTheStoredRefIsAnObject                 machinery: the old blob's ref shape; Data saves the id as a string (law 21)
//	TestAnAttackerIsToldWhyDodgingApplies      TestDodgingIsToldByItsTitle (the old sentence "The target is dodging" has no word: a row says the title)
//	TestTheWishedFileSaysTheRegistrysParts     machinery: testdata/wished/dodging.json against the registry's parts
//	TestAReasonOnAnEntryNotToldFromItsPartsIsRefused machinery: told_from_parts
//
// conditions/disengaging_test.go
//
//	TestNewDisengagingCondition                machinery: constructor
//	TestApplyAndRemove                         machinery: bus
//	TestPreventsOpportunityAttacks             TestDisengagingCancelsLeavingReach
//	TestDoesNotAffectOtherCharactersMovement   TestDisengagingCancelsLeavingReach (only the mover hears leaving_reach; whose move it is is the courier's)
//	TestRemovedOnTurnEnd                       TestDisengagingEnds
//	TestNotRemovedOnOtherCharactersTurnEnd     TestDisengagingEnds
//	TestToJSON                                 TestEachIsTheSameAfterASaveAndALoad
//	TestJSONRoundTrip                          TestEachIsTheSameAfterASaveAndALoad
//	TestCreateFromRef                          TestEachIsGivenByItsOldRef
//
// conditions/hidden_test.go
//
//	TestNewHiddenCondition                     machinery: constructor
//	TestApply                                  machinery: bus; apply-twice: TestAGivingAgainLeavesOne
//	TestRemove                                 machinery: bus
//	TestAttackChain_HiddenCharacterAttacks     TestHiddenAttacksThenEnds
//	TestAttackChain_HiddenCharacterIsTargeted  TestHiddenAttacksAgainstIt
//	TestAttackChain_UnrelatedAttackIsUntouched courier: who hears an attack (as prone's)
//	TestToJSON                                 TestEachIsTheSameAfterASaveAndALoad
//	TestLoaderRoundTrip                        TestEachIsTheSameAfterASaveAndALoad
//	TestFactoryRoundTrip                       TestEachIsGivenByItsOldRef
//
// conditions/helped_test.go
//
//	TestNewHelpedCondition                     machinery: constructor
//	TestApply                                  machinery: bus; apply-twice: TestAGivingAgainLeavesOne
//	TestRemove                                 machinery: bus
//	TestAttackChain_AllyAttackGetsAdvantageAndConsumes TestHelpedNextAttackThenEnds (SourceID=helper: the helper rides as the giving's "giver", TestHelpedNamesItsHelper)
//	TestAttackChain_OtherCharacterAttackIsUntouched courier: who hears an attack
//	TestTurnStartRemoval_SafetyNetAtHelpersTurn TestHelpedEndsAtItsHelpersTurn
//	TestToJSON                                 TestEachIsTheSameAfterASaveAndALoad
//	TestLoaderRoundTrip                        TestEachIsTheSameAfterASaveAndALoad
//	TestFactoryRoundTrip                       TestEachIsGivenByItsOldRef, TestHelpedNeedsItsHelper
//
// conditions/opportunity_attack_test.go
//
//	TestApplyAndRemove                         machinery: bus
//	TestPublishesTriggerWhenReadyAndLeavingReach TestOpportunityAttackSwings (the trigger is now an offer; the yes carries the swing)
//	TestTheOpportunityTriggerCarriesItsDetail  TestEachKeepsItsOldTitleAndDetail
//	TestADownedReactorTakesNoOpportunityAttack courier: "not down" is the courier's gate before it raises left_reach
//	TestNoTriggerWhenReadinessOff              courier: readiness (gamectx.IsReactionReady)
//	TestPreventionIsNotThisConditionsToApply   TestOpportunityAttackIsNotDisengagingsToStop (the mover's stop is on its own status; the courier then raises nothing)
//	TestNoTriggerOnSelfMovement                courier: left_reach is raised only for someone else's move
//	TestNoTriggerWhenStillInReach              courier: the reach geometry (fixed 5 ft) decides whether left_reach is raised
//	TestNoTriggerWhenMoverNeverInReach         courier: as above
//	TestJSONRoundTrip                          TestEachIsTheSameAfterASaveAndALoad
//	TestJSONShapeContainsRef                   machinery: the old blob's ref shape
//	TestFogBlockedSightPreventsOpportunityAttack TestOpportunityAttackNeedsSight
//
// conditions/opportunity_attack_meter_test.go (the reaction is now the
// offer's cost under the turn's economy; keeping and refreshing it, and not
// asking someone who cannot pay, is the courier's and the sheet's)
//
//	TestASecondEnemyFleeingTheSameTurnGetsAway courier: the door pays the offer's reaction on the yes; the second offer cannot be paid
//	TestARefreshedReactionSwingsAgain          courier: the sheet refreshes the reaction; TestOpportunityAttackSwings shows the status itself never runs out
//	TestAnotherMembersTurnStartDoesNotRefreshIt courier: meter
//	TestACharacterWithAReactionLeftIsOfferedOneUntilItIsGone courier: meter
//	TestACharacterWithNoReactionLeftDoesNotSwing courier: meter gate
//	TestAMonsterWithAReactionLeftIsOfferedOneUntilItIsGone courier: meter
//	TestAReactionSpentElsewhereIsStillSpent    courier: meter
//	TestACharactersReactionSpentElsewhereIsStillSpent courier: meter
//	TestATriggerNobodyTakesCostsNothing        TestOpportunityAttackSwings: a no swings nothing, and the cost is paid only on a yes (Offer)
//	TestAReactorNobodyCanLookUpDoesNotReact    courier: the cast lookup
//	TestAFailedSubscribeLeavesItUnapplied      machinery: bus
//	TestOpportunityTriggerCarriesItsName       TestEachKeepsItsOldTitleAndDetail
//	TestARemovedConditionOffersNothing         TestOpportunityAttackRemovedSwingsNoMore
//
// Shared old tests that name these conditions, for what they assert of them:
//
//	conditions/applied_twice_test.go TestEveryBearingConditionAppliedTwiceLeavesOne TestAGivingAgainLeavesOne
//	conditions/rest_test.go TestTemporaryConditionsEndOnRest  TestEachEndsOnAnyRestOrNot
//	conditions/long_rest_registry_test.go (rest outcomes: removed, or retained for poisoned and opportunity attack) TestEachEndsOnAnyRestOrNot
//	conditions/target_held_test.go (prone's and hidden's held rules) TestProneAttacks, TestHiddenAttacksAgainstIt
//	status/poisoned_test.go and status/poisoned_stories_test.go (poisoned through conditions.PrepareApplication) not ported here: they test the author-words compiler's path into conditions, which moves with task 3; TestPoisoned* below assert the same behaviour of the status
//	the rest (loader, registry, display, ref contract, wished, holds, action bearing, effect rows) machinery: the registry and the old effect rows

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StandardConditionsSuite asks and fires the standard conditions and
// actions, written as Go values, at the status level.
type StandardConditionsSuite struct {
	suite.Suite
	game *status.Game
}

func TestStandardConditionsSuite(t *testing.T) { suite.Run(t, new(StandardConditionsSuite)) }

// The ids: the bare id of each old ref.
var (
	standardProneID       = refs.Conditions.Prone().ID
	standardPoisonedID    = refs.Conditions.Poisoned().ID
	standardDodgingID     = refs.Conditions.Dodging().ID
	standardDisengagingID = refs.Conditions.Disengaging().ID
	standardHiddenID      = refs.Conditions.Hidden().ID
	standardHelpedID      = refs.Conditions.Helped().ID
	standardOAID          = refs.Conditions.OpportunityAttack().ID
)

// standardWith is what each status is given with in these tests.
func standardWith(id string) map[string]any {
	if id == standardHelpedID {
		return map[string]any{status.GiverHole: "cleric"}
	}
	return nil
}

func (s *StandardConditionsSuite) SetupTest() {
	g, err := status.NewGame(&status.GameInput{Rulebook: rulebookFamily(s.T(), rulebookStandard)})
	s.Require().NoError(err)
	s.game = g
}

// holding is one creature holding the status called id.
func (s *StandardConditionsSuite) holding(id string) status.Held {
	var held status.Held
	_, held, gone := took(s.T(), held, given(s.T(), s.game, id, standardWith(id)))
	s.Require().Empty(gone)
	return held
}

// answer is the state of the one answer of held's status effect called
// effect to e.
func (s *StandardConditionsSuite) answer(held status.Held, e effects.Event, effect string) status.Answer {
	for _, a := range held.Ask(e) {
		if a.Effect == effect {
			return a
		}
	}
	s.Failf("no answer", "no effect %q answered %s", effect, e.Subject)
	return status.Answer{}
}

func (s *StandardConditionsSuite) TestTheSetIsSound() {
	s.Empty(s.game.Check())
}

func (s *StandardConditionsSuite) TestEachIsGivenByItsOldRef() {
	for _, id := range []string{standardProneID, standardPoisonedID, standardDodgingID, standardDisengagingID,
		standardHiddenID, standardHelpedID, standardOAID} {
		st := given(s.T(), s.game, id, standardWith(id))
		s.Equal(id, st.Name)
	}
	s.Equal("prone", standardProneID, "the bare id, not the whole ref")
}

func (s *StandardConditionsSuite) TestEachKeepsItsOldTitleAndDetail() {
	want := map[string][2]string{
		standardProneID:       {"Prone", "A prone creature's attacks have disadvantage; attacks against it from within 5 feet have advantage, otherwise disadvantage."},
		standardPoisonedID:    {"Poisoned", "Disadvantage on attack rolls and ability checks."},
		standardDodgingID:     {"Dodging", "Attack rolls against a dodging creature have disadvantage, and it has advantage on Dexterity saving throws."},
		standardDisengagingID: {"Disengaging", ""},
		standardHiddenID:      {"Hidden", "A hidden creature's attacks have advantage, and attacks against it have disadvantage. Attacking ends it."},
		standardHelpedID:      {"Helped", "Your next attack roll has advantage."},
		standardOAID:          {"Opportunity Attack", "Use your reaction to make one melee attack against a creature that leaves your reach."},
	}
	for id, td := range want {
		st := given(s.T(), s.game, id, standardWith(id))
		s.Equal(td[0], st.Title, id)
		s.Equal(td[1], st.Detail, id)
	}
}

// Each is the same status after a save and a load, holes and all.
func (s *StandardConditionsSuite) TestEachIsTheSameAfterASaveAndALoad() {
	for _, id := range []string{standardProneID, standardPoisonedID, standardDodgingID, standardDisengagingID,
		standardHiddenID, standardHelpedID, standardOAID} {
		held := s.holding(id)
		held[0].Link = "giving#1"
		data, err := status.ToData(held[0])
		s.Require().NoError(err, id)
		loaded, err := s.game.Load(&status.LoadInput{Saved: data})
		s.Require().NoError(err, id)
		s.Equal(held[0], loaded.Status, id)
	}
}

// A second giving leaves one held, the first ended Replaced, for every one
// the old keeper replaced at the same address; poisoned overlaps.
func (s *StandardConditionsSuite) TestAGivingAgainLeavesOne() {
	for _, id := range []string{standardProneID, standardDodgingID, standardDisengagingID,
		standardHiddenID, standardHelpedID, standardOAID} {
		held := s.holding(id)
		_, held, gone := took(s.T(), held, given(s.T(), s.game, id, standardWith(id)))
		s.Equal([]effects.Gone{{Status: id, Why: effects.Replaced}}, gone, id)
		s.Equal([]string{id}, heldNames(held), id)
	}

	held := s.holding(standardPoisonedID)
	_, held, gone := took(s.T(), held, given(s.T(), s.game, standardPoisonedID, nil))
	s.Empty(gone, "poisoned overlaps")
	s.Equal([]string{standardPoisonedID, standardPoisonedID}, heldNames(held))
	s.Equal(status.ModeDisadvantage, rollMode(asked(held, event(status.Attack, nil))))
	s.Equal(effects.DoesNotApply, held.Ask(event(status.Attack, nil))[1].State, "the later poisoning does not add")
}

// Every rest ends each but poisoned and the opportunity attack, which the
// old code retained.
func (s *StandardConditionsSuite) TestEachEndsOnAnyRestOrNot() {
	for _, rest := range []effects.Subject{status.ShortRest, status.LongRest} {
		for _, id := range []string{standardProneID, standardDodgingID, standardDisengagingID, standardHiddenID, standardHelpedID} {
			_, after, gone := s.holding(id).Hear(event(rest, nil))
			s.Equal([]effects.Gone{{Status: id, Why: ruleWhy(rest)}}, gone, "%s on %s", id, rest)
			s.Empty(after)
		}
		for _, id := range []string{standardPoisonedID, standardOAID} {
			_, after, gone := s.holding(id).Hear(event(rest, nil))
			s.Empty(gone, "%s keeps through %s", id, rest)
			s.Equal([]string{id}, heldNames(after))
		}
	}
}

// --- prone

func (s *StandardConditionsSuite) TestProneAttacks() {
	prone := s.holding(standardProneID)
	s.Equal(status.ModeDisadvantage, rollMode(asked(prone, event(status.Attack, facts{status.FacetReach: status.Melee}))), "its own melee")
	s.Equal(status.ModeDisadvantage, rollMode(asked(prone, event(status.Attack, facts{status.FacetReach: status.Ranged}))), "its own shot")

	s.Equal(status.ModeAdvantage, rollMode(asked(prone, event(status.Attacked, facts{status.FacetWithin5ft: status.Yes}))), "stood over")
	s.Equal(status.ModeDisadvantage, rollMode(asked(prone, event(status.Attacked, facts{status.FacetWithin5ft: status.No}))), "from afar")

	// Reach is never read as distance: a point-blank shot is within 5 feet,
	// a glaive at ten feet is not.
	s.Equal(status.ModeAdvantage, rollMode(asked(prone, event(status.Attacked,
		facts{status.FacetReach: status.Ranged, status.FacetWithin5ft: status.Yes}))))
	s.Equal(status.ModeDisadvantage, rollMode(asked(prone, event(status.Attacked,
		facts{status.FacetReach: status.Melee, status.FacetWithin5ft: status.No}))))
}

func (s *StandardConditionsSuite) TestProneUnknownDistanceDepends() {
	prone := s.holding(standardProneID)
	e := event(status.Attacked, facts{status.FacetReach: status.Melee})
	s.Equal(effects.Depends, s.answer(prone, e, "stood over").State)
	s.Equal(effects.Depends, s.answer(prone, e, "shot at lying down").State)
	s.Contains(s.answer(prone, e, "stood over").Why, string(status.FacetWithin5ft))
	s.Empty(asked(prone, e), "nothing is fired on a depends")
}

func (s *StandardConditionsSuite) TestProneAnUnrelatedAttackIsNotHeard() {
	prone := s.holding(standardProneID)
	s.Empty(asked(prone, event(status.Damage, facts{status.FacetWithin5ft: status.Yes})))
	s.Empty(asked(prone, event(status.Save, nil)))
}

func (s *StandardConditionsSuite) TestProneEnds() {
	_, after, gone := s.holding(standardProneID).Hear(event(status.StoodUp, nil))
	s.Equal([]effects.Gone{{Status: standardProneID, Why: status.ReasonStoodUp}}, gone)
	s.Empty(asked(after, event(status.Attack, nil)), "stood up: no disadvantage")

	for _, keeps := range []effects.Subject{status.TurnStart, status.TurnEnd, status.Attack, status.Attacked} {
		_, _, gone := s.holding(standardProneID).Hear(event(keeps, facts{status.FacetWithin5ft: status.Yes}))
		s.Empty(gone, string(keeps))
	}
}

// --- poisoned

func (s *StandardConditionsSuite) TestPoisonedAttacksAndChecksOnly() {
	poisoned := s.holding(standardPoisonedID)
	s.Equal(status.ModeDisadvantage, rollMode(asked(poisoned, event(status.Attack, nil))))
	s.Equal(status.ModeDisadvantage, rollMode(asked(poisoned, event(status.Check, facts{status.FacetAbility: status.Wis}))))
	s.Empty(asked(poisoned, event(status.Save, facts{status.FacetAbility: status.Con})), "nothing on saves")
	s.Empty(asked(poisoned, event(status.Attacked, nil)), "nothing on attacks against it")
}

func (s *StandardConditionsSuite) TestPoisonedEndsWhenGivenAntidoteOnly() {
	held := s.holding(standardPoisonedID)
	_, held, gone := held.Hear(event(status.Given, facts{status.FacetStatus: "coffee"}))
	s.Empty(gone)
	for _, keeps := range []effects.Subject{status.TurnStart, status.TurnEnd} {
		_, held, gone = held.Hear(event(keeps, nil))
		s.Empty(gone, string(keeps))
	}

	// Both overlapping poisonings end on one antidote.
	_, held, _ = took(s.T(), held, given(s.T(), s.game, standardPoisonedID, nil))
	_, held, gone = held.Hear(event(status.Given, facts{status.FacetStatus: "antidote"}))
	s.Equal([]effects.Gone{{Status: standardPoisonedID, Why: status.ReasonCured}, {Status: standardPoisonedID, Why: status.ReasonCured}}, gone)
	s.Empty(held)
}

// Its length is its giver's: ending its link ends it, with Ended.
func (s *StandardConditionsSuite) TestPoisonedLastsAsLongAsItsLink() {
	held := s.holding(standardPoisonedID)
	held[0].Link = "viper#1"
	_, held, gone := held.Leave(func(st status.Status) bool { return st.Link == "viper#1" }, effects.Ended)
	s.Equal([]effects.Gone{{Status: standardPoisonedID, Link: "viper#1", Why: effects.Ended}}, gone)
	s.Empty(held)
}

// --- dodging

func (s *StandardConditionsSuite) TestDodgingAttacksAgainstIt() {
	dodging := s.holding(standardDodgingID)
	for _, reach := range []effects.Value{status.Melee, status.Ranged} {
		s.Equal(status.ModeDisadvantage, rollMode(asked(dodging, event(status.Attacked, facts{status.FacetReach: reach}))), string(reach))
	}
	s.Equal(status.ModeDisadvantage, rollMode(asked(dodging, event(status.Attacked, nil))), "reads no sight")
	s.Empty(asked(dodging, event(status.Attack, nil)), "its own attacks are untouched")
}

func (s *StandardConditionsSuite) TestDodgingDexSaves() {
	dodging := s.holding(standardDodgingID)
	s.Equal(status.ModeAdvantage, rollMode(asked(dodging, event(status.Save, facts{status.FacetAbility: status.Dex}))))
	s.Empty(asked(dodging, event(status.Save, facts{status.FacetAbility: status.Str})))
	s.Equal(effects.Depends, s.answer(dodging, event(status.Save, nil), "dex saves").State)
}

func (s *StandardConditionsSuite) TestDodgingEnds() {
	held := s.holding(standardDodgingID)
	for _, keeps := range []effects.Subject{status.OtherTurnStart, status.TurnEnd, status.Attacked} {
		var gone []effects.Gone
		_, held, gone = held.Hear(event(keeps, facts{status.FacetWhose: "goblin"}))
		s.Empty(gone, string(keeps))
	}
	_, held, gone := held.Hear(event(status.TurnStart, nil))
	s.Equal([]effects.Gone{{Status: standardDodgingID, Why: status.ReasonNextTurn}}, gone, "its own next turn")
	s.Empty(held)
}

func (s *StandardConditionsSuite) TestDodgingIsToldByItsTitle() {
	dodging := s.holding(standardDodgingID)
	detail := "Attack rolls against a dodging creature have disadvantage, and it has advantage on Dexterity saving throws."
	s.Equal([]status.Row{
		{ID: "fighter:dodging#0:harder to hit", Who: "fighter", Status: standardDodgingID, Title: "Dodging", Detail: detail,
			State: effects.Applies, Does: "disadvantage", To: "to attack rolls against it", Takes: status.TakesNow},
		{ID: "fighter:dodging#0:dex saves", Who: "fighter", Status: standardDodgingID, Title: "Dodging", Detail: detail,
			State: status.NotBearing, Does: "advantage", To: "to its saving throws", Takes: status.TakesNow},
	}, rowsAt("fighter", dodging, event(status.Attacked, nil)), "its save advantage is carried, not asked")
}

// --- disengaging

func (s *StandardConditionsSuite) TestDisengagingCancelsLeavingReach() {
	disengaging := s.holding(standardDisengagingID)
	s.Equal([]status.Do{status.Stop{}}, asked(disengaging, event(status.LeavingReach, facts{status.FacetAttacker: "goblin"})))
	s.Empty(asked(disengaging, event(status.LeftReach, nil)), "someone else leaving its reach is not its to stop")
}

func (s *StandardConditionsSuite) TestDisengagingEnds() {
	held := s.holding(standardDisengagingID)
	for _, keeps := range []effects.Subject{status.OtherTurnEnd, status.TurnStart, status.LeavingReach} {
		var gone []effects.Gone
		_, held, gone = held.Hear(event(keeps, facts{status.FacetWhose: "goblin"}))
		s.Empty(gone, string(keeps))
	}
	_, held, gone := held.Hear(event(status.TurnEnd, nil))
	s.Equal([]effects.Gone{{Status: standardDisengagingID, Why: status.ReasonExpired}}, gone)
	s.Empty(held)
}

// --- hidden

func (s *StandardConditionsSuite) TestHiddenAttacksThenEnds() {
	hidden := s.holding(standardHiddenID)
	attack := event(status.Attack, facts{status.FacetReach: status.Ranged})
	s.Equal(status.ModeAdvantage, rollMode(asked(hidden, attack)), "asked before the attack fires")

	dos, after, gone := hidden.Hear(attack)
	s.Equal(status.ModeAdvantage, rollMode(dos), "the attack that ends it keeps its advantage")
	s.Equal([]effects.Gone{{Status: standardHiddenID, Why: status.ReasonConsumed}}, gone)
	s.Empty(after)
}

func (s *StandardConditionsSuite) TestHiddenAttacksAgainstIt() {
	hidden := s.holding(standardHiddenID)
	attacked := event(status.Attacked, facts{status.FacetSeen: status.Yes})
	dos, after, gone := hidden.Hear(attacked)
	s.Equal(status.ModeDisadvantage, rollMode(dos), "no sight is read")
	s.Empty(gone, "being attacked does not end it")
	s.Equal([]string{standardHiddenID}, heldNames(after))
}

// --- helped

func (s *StandardConditionsSuite) TestHelpedNextAttackThenEnds() {
	helped := s.holding(standardHelpedID)
	s.Equal(status.ModeAdvantage, rollMode(asked(helped, event(status.Attack, nil))))
	s.Empty(asked(helped, event(status.Check, nil)), "helping a check is not built")
	s.Empty(asked(helped, event(status.Attacked, nil)))

	dos, after, gone := helped.Hear(event(status.Attack, nil))
	s.Equal(status.ModeAdvantage, rollMode(dos))
	s.Equal([]effects.Gone{{Status: standardHelpedID, Why: status.ReasonConsumed}}, gone, "used up")
	s.Empty(asked(after, event(status.Attack, nil)), "the next attack has none")
}

func (s *StandardConditionsSuite) TestHelpedNamesItsHelper() {
	helped := s.holding(standardHelpedID)
	s.Equal(map[string]any{status.GiverHole: "cleric"}, helped[0].Given)
}

func (s *StandardConditionsSuite) TestHelpedNeedsItsHelper() {
	_, err := s.game.Give(&status.GiveInput{ID: standardHelpedID})
	s.EqualError(err, standardHelpedID+`: nothing given for "$giver"`)
}

func (s *StandardConditionsSuite) TestHelpedEndsAtItsHelpersTurn() {
	held := s.holding(standardHelpedID)
	_, held, gone := held.Hear(event(status.OtherTurnStart, facts{status.FacetWhose: "rogue"}))
	s.Empty(gone, "an ally's turn")
	_, held, gone = held.Hear(event(status.TurnStart, nil))
	s.Empty(gone, "its own turn")
	_, held, gone = held.Hear(event(status.OtherTurnStart, facts{status.FacetWhose: "cleric"}))
	s.Equal([]effects.Gone{{Status: standardHelpedID, Why: status.ReasonExpired}}, gone, "the helper's turn")
	s.Empty(held)
}

// --- opportunity attack

// standardOAOffer is the opportunity attack's offer: one attack for the
// turn's reaction.
var standardOAOffer = status.Offer{To: "holder", For: "opportunity attack",
	Costs: effects.Cost{status.TurnCost: {status.CostReaction: 1}},
	Label: "Opportunity Attack",
	Says:  "Use your reaction to make one melee attack against a creature that leaves your reach."}

// standardOAYes is the holder's answer to the offer, fired back with the
// left_reach facts: the mover as the target.
func standardOAYes(answer effects.Value) effects.Event {
	return event(status.Choice, facts{status.FacetSeen: status.Yes, status.FacetTarget: "goblin-1",
		status.FacetFor: "opportunity attack", status.FacetChoice: answer})
}

func (s *StandardConditionsSuite) TestOpportunityAttackSwings() {
	oa := s.holding(standardOAID)
	left := event(status.LeftReach, facts{status.FacetSeen: status.Yes, status.FacetTarget: "goblin-1"})
	for range 2 {
		var dos []status.Do
		var gone []effects.Gone
		dos, oa, gone = oa.Hear(left)
		s.Equal([]status.Do{standardOAOffer}, dos, "offered, at the cost of the turn's reaction")
		s.Empty(gone)
		dos, oa, gone = oa.Hear(standardOAYes(status.Yes))
		s.Equal([]status.Do{status.MakeAttack{To: "target", Reach: status.Melee, Opportunity: true}}, dos,
			"the yes swings, melee, as an opportunity attack (the default chooser's answer keeps the old autofire)")
		s.Empty(gone)
	}
	s.Empty(asked(oa, standardOAYes(status.No)), "a no swings nothing")
	turn, rest := status.SplitCost(standardOAOffer.Costs)
	s.Equal(map[string]int{status.CostReaction: 1}, turn, "the door prices the reaction through the sheet")
	s.Empty(rest, "nothing held pays")
	s.Equal([]string{standardOAID}, heldNames(oa), "held for good")
}

func (s *StandardConditionsSuite) TestOpportunityAttackNeedsSight() {
	oa := s.holding(standardOAID)
	s.Empty(asked(oa, event(status.LeftReach, facts{status.FacetSeen: status.No})), "fog")
	s.Equal(effects.Depends, s.answer(oa, event(status.LeftReach, nil), "swing").State, "unknown sight depends")
}

func (s *StandardConditionsSuite) TestOpportunityAttackIsNotDisengagingsToStop() {
	oa := s.holding(standardOAID)
	s.Empty(asked(oa, event(status.LeavingReach, nil)), "the reactor never hears the mover's leaving_reach")
	s.Equal([]status.Do{standardOAOffer}, asked(oa, event(status.LeftReach, facts{status.FacetSeen: status.Yes, status.FacetTarget: "goblin-1"})))
}

func (s *StandardConditionsSuite) TestOpportunityAttackRemovedSwingsNoMore() {
	_, after, _ := s.holding(standardOAID).Leave(func(status.Status) bool { return true }, effects.Ended)
	s.Empty(asked(after, event(status.LeftReach, facts{status.FacetSeen: status.Yes, status.FacetTarget: "goblin-1"})))
	s.Empty(asked(after, standardOAYes(status.Yes)), "nor a yes still in flight")
}

// --- blinded

// Blinded takes seeing away, not noticing: its holder's passive Perception
// stands, it perceives only as far as its blindsight reaches, its attacks
// have disadvantage and attacks against it advantage; two blindings
// stand side by side and blind no more than one.
func (s *StandardConditionsSuite) TestBlinded() {
	id := refs.Conditions.Blinded().ID
	blinded := s.holding(id)
	s.Equal("Blinded", blinded[0].Title)
	read, err := status.ReadSheet(blinded, status.SheetFacts{})
	s.Require().NoError(err)
	s.Equal(map[effects.Value][]string{status.CanSee: {id}}, read.Cannot, "it takes seeing and nothing else")
	s.Equal(14, read.PassivePerception(14), "it still notices")
	s.Equal(0, read.SightFeet(120), "no blindsight: it perceives nothing")
	s.Equal(status.ModeDisadvantage, rollMode(asked(blinded, event(status.Attack, nil))))
	s.Equal(status.ModeAdvantage, rollMode(asked(blinded, event(status.Attacked, nil))))
	s.Empty(blinded[0].Ends, "how long is its giver's, through the link")

	_, twice, gone := took(s.T(), blinded, given(s.T(), s.game, id, nil))
	s.Empty(gone, "blinded overlaps")
	s.Equal([]string{id, id}, heldNames(twice))
	s.Equal(status.ModeDisadvantage, rollMode(asked(twice, event(status.Attack, nil))))
}
