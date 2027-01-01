// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

// The old tests of this family's conditions (rulebooks/dnd5e/conditions),
// and where each went. A test not named below as ported is in this ledger,
// with why it cannot be asserted at the status level. "courier" means the
// courier that raises events and carries out steps does it (the plan's task
// 5); "machinery" means the test is of the old registry, loader, bus or
// struct, which the status form does not have.
//
// | old test | where it went, or why not |
// |---|---|
// | blessed_test.go TestRoundTripAndDisplay | ported: TestTitlesAndDetails (display); the JSON round trip, the ConditionAddress and the origin ref are machinery: a held status is saved by Game.Load's Data, tested in kinds_saved_test.go |
// | blessed_test.go TestRequiresRecipientAndValidOrigin | machinery: the recipient, source id and source spell are the courier's giving (Apply To "targets", the casting's link); the status has no holes to refuse |
// | blessed_test.go TestAddsAnUnresolvedDieToAttacksAndSavesOnly | ported: TestBlessedAddsAnUnrolledDieToAttacksAndSavesOnly; the RollSource (spell ref, "Bless", caster id) on the contribution is the courier's to write |
// | blessed_test.go TestTwoBlessesDoNotStackAndBaneRemainsIndependent | ported: TestTwoBlessesOverlapAndBaneStandsApart |
// | baned_test.go TestBanedConditionRoundTripAndRegistration | ported: TestTitlesAndDetails; the round trip, address and registration are machinery, as for blessed |
// | baned_test.go TestBanedConditionRequiresRecipientAndValidOrigin | machinery, as for blessed |
// | baned_test.go TestBanedConditionDescribesUnresolvedAttackAndSavePenalty | ported: TestBanedTakesAnUnrolledDieFromAttacksAndSaves |
// | baned_test.go TestDescribeSelectedRollContributionsKeepsOldestPerConditionGroup | ported: TestTwoBanesKeepTheOldest |
// | named_linked_test.go TestNamedBlessAndBaneCreateOnlyCurrentLinkedData | machinery: linked parts, their canonical comparison and the loader's refusal of changed parts; a rulebook status is a Go value never saved with the game (game.go), so its definition cannot be changed in a save |
// | named_linked_test.go TestNamedBlessAndBaneRefuseHistoricalDataAndCreation | machinery: old saved shapes; release wipes stored data |
// | named_rest_test.go TestNamedRecipientRestEndsOnlyThatAttachment | partly ported: TestConcentrationSpellsEndOnEitherRestAndWithTheirLink (a rest ends only the resting holder's blessed); the coordinator's live-member count, "only the last child's loss ends the shared hold", is the courier's (LinkEnded with FacetLeft) |
// | registry_test.go TestBlessAndBaneAreCreatedFromARef | ported: TestTheSetIsSound gives each by its bare id |
// | action_effects_test.go TestSecondBlessDoesNotApplyWithReason | ported: TestTwoBlessesOverlapAndBaneStandsApart (the second answers DoesNotApply with its why, through Rows) |
// | shield_of_faith_test.go TestProtectionSurvivesReloadDoesNotStackAndEndsIndependently | ported: TestShieldOfFaith; "does not change another creature" is the courier's (it asks ArmorClass of the holder's own statuses only); the reload is machinery |
// | shield_of_faith_test.go TestRequiresRecipientCasterAndCanonicalSpell | machinery: the constructor's refusals |
// | faerie_fire_test.go TestRepeatedAttacksRespectFrameSightAfterReloadAndRemoval | ported: TestFaerieFire; "unknown sight fails the attack" is now Depends at the status (asserted), and failing the attack on it is the courier's (inventory: fail closed on unknown fact); an attack on another creature is the courier's routing |
// | target_held_test.go TestFaerieFireHeldRuleAppliesWhenActorSeesTarget | ported: TestFaerieFire |
// | target_held_test.go TestFaerieFireHeldRuleDependsWhenSightUnknown | ported: TestFaerieFire |
// | target_held_test.go TestFaerieFireHeldRuleDoesNotApplyWhenActorCannotSee | ported: TestFaerieFire |
// | target_held_test.go TestFaerieFireHandlerReadsFrameSight | ported: TestFaerieFire (sight is the event's fact) |
// | target_held_test.go TestFaerieFireHandlerFailsWhenSightUnknown | courier: failing the attack on Depends |
// | target_held_test.go TestAssessTargetHeldEffectsListsBearingHeldEffects, TestTargetDefencesYieldNoRow, TestExecutionRefusesAFrameOmittingTheHandlersOwnAddress | machinery: the held-rule rows and addresses of the old information layer, many conditions at once; Rows replaces them |
// | divine_favor_test.go TestWeaponHitsReloadCriticalAndTeardown | ported: TestDivineFavor (the bonus, its type, crit doubling left on, teardown by link); rolling the faces and doubling them on a crit is the courier's (C2); the reload is machinery |
// | divine_favor_test.go TestExcludesSpellsAndOtherAttackersWithoutRolling | ported: TestDivineFavor (spell damage, and the holder being damaged); another attacker's damage is never fired at this holder's Damage: courier routing |
// | divine_favor_test.go TestRollFailurePropagates | courier: the status rolls nothing (C2) |
// | attack_effect_rules_test.go TestDivineFavorAnswersFromTheWeaponPool | ported: TestDivineFavor (applies, does not apply, depends); the saving-throw frame is not a Damage event at all |
// | weapon_effect_rules_test.go TestWeaponPoolRulesFailClosedWithoutAPrimaryPool | courier: the primary weapon component is the courier's to find |
// | guided_test.go TestItOffersOnTheHoldersOwnCheck | ported: TestGuidedOffersAfterTheHoldersCheck; the offer's ref, name and die are the courier's to show (the status names it by For) |
// | guided_test.go TestItOffersOnAnyCheck | ported: TestGuidedOffersAfterTheHoldersCheck (no ability in the when) |
// | guided_test.go TestItOffersNothingOnSomebodyElsesCheck | courier: Rolled is fired only at the roller's statuses |
// | guided_test.go TestItNeverTouchesTheCheckChain | ported: TestGuidedOffersAfterTheHoldersCheck (nothing on Check) |
// | guided_test.go TestTakingItSpendsItOnce | ported: TestGuidedIsSpentOnlyWhenTaken |
// | guided_test.go TestAnotherMembersSpendLeavesThisDieAlone | courier: a Choice is fired back only at the offering status |
// | guided_test.go TestAnotherOffersSpendLeavesThisDieAlone | ported: TestGuidedIsSpentOnlyWhenTaken |
// | guided_test.go TestALongRestTakesIt, TestSomebodyElsesLongRestLeavesIt | ported: TestRestsEndTheDice; another's rest is the courier's routing |
// | guided_test.go TestApplyingTwiceIsRefused | ported: TestADieIsRefusedASecond (refused, rpg-project#1932) |
// | guided_test.go TestRequiresRecipientCasterAndCanonicalSource, TestRoundTripsThroughJSON, TestTheFactoryBuildsItFromItsCounterpartKey, TestTheFactoryRefusesAWrongSourceSpell | machinery: constructor, saved shape and factory |
// | offer_descriptions_test.go TestInspiredGuidedResistanceOffersDescribed (three suites) | ported: each Offer carries its Says (TestGuidedOffersAfterTheHoldersCheck, TestResistanceOffersAfterTheHoldersSave, TestInspiredOffersOnAttacksChecksAndSaves, TestOffersComeInTheOrderGiven); inspired's names attack rolls, ability checks and saving throws, all of which it fires on (rpg-project#1949) |
// | resistance_test.go (every test) | mirrored as guided's, for saves: TestResistanceOffersAfterTheHoldersSave, TestResistanceIsSpentOnlyWhenTaken, TestRestsEndTheDice, TestADieIsRefusedASecond; the same tests go to the courier or machinery as guided's |
// | inspired_test.go TestItOffersOnTheHoldersOwnRoll | ported: TestInspiredOffersOnAttacksChecksAndSaves |
// | inspired_test.go TestItOffersNothingOnSomebodyElsesRoll | courier: routing of Rolled |
// | inspired_test.go TestItNeverTouchesTheAttackChain | ported: TestInspiredOffersOnAttacksChecksAndSaves (nothing on Attack) |
// | inspired_test.go TestTakingItSpendsItOnce | ported: TestInspiredIsSpentOnlyWhenTaken |
// | inspired_test.go TestAnotherMembersSpendLeavesThisDieAlone | courier: routing of Choice |
// | inspired_test.go TestAnotherOffersSpendLeavesThisDieAlone | ported: TestInspiredIsSpentOnlyWhenTaken |
// | inspired_test.go TestItEndsWithTheFight | reversed (rpg-project#1949, 2014: ten minutes): TestInspiredLastsTenMinutesNotTheFight |
// | inspired_test.go TestSomebodyElsesFightEndingLeavesIt | courier: FightEnd is fired at those in the fight |
// | inspired_test.go TestApplyingTwiceIsRefused | ported: TestInspiredIsRefusedASecondDie (refused, rpg-project#1932) |
// | inspired_test.go TestRoundTripsThroughJSON | machinery: saved shape |
// | inspired_test.go TestFactoryRefusesAGrantWithNoGranter, TestItRefusesToApplyWithNoBardBehindTheDie | courier: the giver is "$giver", which the courier fills; inspired reads no giver. What a giving must fill is $die: TestInspiredNeedsItsDie |
// | inspired_test.go TestItAppliesWhenTheBardIsNamed | ported: TestInspiredNeedsItsDie (given with its die) |
// | inspired_check_test.go TestItOffersOnTheHoldersOwnCheck, TestAnAttackRollIsStillOffered | ported: TestInspiredOffersOnAttacksChecksAndSaves |
// | inspired_check_test.go TestTakingItOnACheckSpendsIt, TestDecliningItOnACheckKeepsIt | ported: TestInspiredIsSpentOnlyWhenTaken |
// | inspired_check_test.go TestItOffersNothingOnSomebodyElsesCheck | courier: routing of Rolled |
// | inspired_check_test.go TestGuidedAndInspiredOnOneCheckAreGatheredInTheOrderTheyWereApplied | ported: TestOffersComeInTheOrderGiven |
// | action_effects_test.go TestInspiredAnswersLaterChoiceOnHoldersAttack | ported: TestInspiredOffersOnAttacksChecksAndSaves (an Offer, never a bonus, on Rolled); "LaterChoice" participation and its benefit line are the courier's rows |
// | action_effects_test.go TestInspiredDoesNotApplyToAnothersAttack | courier: routing |
// | action_effects_test.go TestInspiredOfferHandlerFailsOnZeroFrame, TestInspiredOfferHandlerFailsOnUnrecognisedRollKind | ported in part: TestInspiredOffersOnAttacksChecksAndSaves (a missing roll kind answers Depends and offers nothing); failing the roll is the courier's |
// | action_effects_test.go TestAssessingSpendsNothing | ported: TestInspiredIsSpentOnlyWhenTaken (Ask leaves the die in hand) |
// | applied_twice, display, status_names, ref_contract, held_addresses, action_bearing, describe_parts, instance_detail, linked_data, linked_description tests | machinery: registry-wide tables over every old condition; the display names they pin are TestTitlesAndDetails |

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The bare ids of this family (the ID of each old ref), as the statuses are named.
const (
	spellscreatureBlessed       = "blessed"
	spellscreatureBaned         = "baned"
	spellscreatureShieldOfFaith = "shield_of_faith"
	spellscreatureFaerieFire    = "faerie_fire"
	spellscreatureDivineFavor   = "divine_favor"
	spellscreatureGuided        = "guided"
	spellscreatureResistance    = "resistance"
	spellscreatureInspired      = "inspired"
	spellscreatureBardicDie     = "bardic inspiration"
	spellscreatureGuidanceFor   = "guidance"
	spellscreatureResistanceFor = "resistance"
)

// SpellscreatureSuite gives and fires the spells and inspiration that sit
// on a creature, written as Go values in rulebook_spellscreature.go.
type SpellscreatureSuite struct {
	suite.Suite
	game *status.Game
}

func TestSpellscreatureSuite(t *testing.T) { suite.Run(t, new(SpellscreatureSuite)) }

func (s *SpellscreatureSuite) SetupTest() {
	g, err := status.NewGame(&status.GameInput{Rulebook: rulebookFamily(s.T(), rulebookSpellscreature)})
	s.Require().NoError(err)
	s.game = g
}

// give is the status called id given with with, under link.
func (s *SpellscreatureSuite) give(id string, with map[string]any, link string) status.Status {
	st := given(s.T(), s.game, id, with)
	st.Link = link
	return st
}

// holding is what one creature holds after taking each of sts in order.
func (s *SpellscreatureSuite) holding(sts ...status.Status) status.Held {
	var held status.Held
	for _, st := range sts {
		_, held, _ = took(s.T(), held, st)
	}
	return held
}

// inspired is inspired given with a d6.
func (s *SpellscreatureSuite) inspired() status.Status {
	return s.give(spellscreatureInspired, map[string]any{"die": "1d6"}, "")
}

// choice is the answer to the offer for, yes or no, fired back.
func spellscreatureChoice(forWhat effects.Value, answer effects.Value) effects.Event {
	return event(status.Choice, facts{status.FacetFor: forWhat, status.FacetChoice: answer})
}

// rolled is the holder's d20 of kind rolled and seen.
func spellscreatureRolled(kind effects.Value) effects.Event {
	return event(status.Rolled, facts{status.FacetRollKind: kind})
}

func (s *SpellscreatureSuite) TestTheSetIsSound() {
	s.Empty(s.game.Check())
	for _, id := range []string{spellscreatureBlessed, spellscreatureBaned, spellscreatureShieldOfFaith,
		spellscreatureFaerieFire, spellscreatureDivineFavor, spellscreatureGuided, spellscreatureResistance} {
		s.Equal(id, given(s.T(), s.game, id, nil).Name, "given by its bare id")
	}
	s.Equal(spellscreatureInspired, s.inspired().Name)
}

func (s *SpellscreatureSuite) TestTitlesAndDetails() {
	for id, want := range map[string][2]string{
		spellscreatureBlessed:       {"Blessed", "Adds 1d4 to attack rolls and saving throws. Multiple Bless effects do not add extra dice to the same roll."},
		spellscreatureBaned:         {"Baned", "Subtracts 1d4 from attack rolls and saving throws. Multiple Bane effects do not subtract extra dice from the same roll."},
		spellscreatureShieldOfFaith: {"Shield of Faith", "Adds 2 to your Armor Class while the caster keeps concentrating."},
		spellscreatureFaerieFire:    {"Faerie Fire", "Attack rolls against an outlined creature have advantage if the attacker can see it."},
		spellscreatureDivineFavor:   {"Divine Favor", "Your weapon attacks deal an extra 1d4 radiant damage."},
		spellscreatureGuided:        {"Guidance", "Holds a Guidance die. After seeing your ability check roll you may add it; the die is spent only when you take it."},
		spellscreatureResistance:    {"Resistance", "Holds a Resistance die. After seeing your saving throw roll you may add it; the die is spent only when you take it."},
	} {
		st := given(s.T(), s.game, id, nil)
		s.Equal(want[0], st.Title, id)
		s.Equal(want[1], st.Detail, id)
	}
	inspired := s.inspired()
	s.Equal("Bardic Inspiration", inspired.Title)
	s.Equal("Holds a Bardic Inspiration die for ten minutes. After seeing your attack roll, ability check or saving throw you may add it; the die is spent only when you take it.", inspired.Detail)
}

func (s *SpellscreatureSuite) TestBlessedAddsAnUnrolledDieToAttacksAndSavesOnly() {
	target := status.Held{s.give(spellscreatureBlessed, nil, "bless#1")}
	for _, on := range []effects.Subject{status.Attack, status.Save} {
		t := status.Tally(status.Of[status.Bonus](asked(target, event(on, nil))))
		s.Equal([]string{"1d4"}, t.Dice, string(on))
		s.Zero(t.Amount, string(on))
	}
	for _, on := range []effects.Subject{status.Check, status.Damage, status.Rolled} {
		s.Empty(asked(target, event(on, nil)), "nothing on %s", on)
	}
}

func (s *SpellscreatureSuite) TestTwoBlessesOverlapAndBaneStandsApart() {
	target := s.holding(
		s.give(spellscreatureBlessed, nil, "bless#a"),
		s.give(spellscreatureBlessed, nil, "bless#b"),
		s.give(spellscreatureBaned, nil, "bane#1"),
	)
	t := status.Tally(status.Of[status.Bonus](asked(target, event(status.Save, nil))))
	s.Equal([]string{"1d4"}, t.Dice, "two blesses add one die")
	s.Equal([]string{"1d4"}, t.Minus, "bane still takes its own")

	blessDetail := "Adds 1d4 to attack rolls and saving throws. Multiple Bless effects do not add extra dice to the same roll."
	baneDetail := "Subtracts 1d4 from attack rolls and saving throws. Multiple Bane effects do not subtract extra dice from the same roll."
	s.Equal([]status.Row{
		{ID: "rogue:blessed@bless#a:bless", Who: "rogue", Status: spellscreatureBlessed, Title: "Blessed", Detail: blessDetail,
			State: effects.Applies, Does: "+1d4", To: "to the attack roll", Takes: status.TakesNow},
		{ID: "rogue:blessed@bless#b:bless", Who: "rogue", Status: spellscreatureBlessed, Title: "Blessed", Detail: blessDetail,
			State: effects.DoesNotApply, Does: "+1d4", To: "to the attack roll", Takes: status.TakesNow, Why: "Another one already applies to you"},
		{ID: "rogue:baned@bane#1:bane", Who: "rogue", Status: spellscreatureBaned, Title: "Baned", Detail: baneDetail,
			State: effects.Applies, Does: "-1d4", To: "to the attack roll", Takes: status.TakesNow},
	}, rowsAt("rogue", target, event(status.Attack, nil)))

	_, target = target.End(func(st status.Status) bool { return st.Link == "bless#a" })
	answers := target.Ask(event(status.Attack, nil))
	s.Equal(effects.Applies, answers[0].State, "removing the older bless exposes the other")
	s.Equal([]string{"bless#b", "bane#1"}, []string{target[0].Link, target[1].Link})
}

func (s *SpellscreatureSuite) TestBanedTakesAnUnrolledDieFromAttacksAndSaves() {
	target := status.Held{s.give(spellscreatureBaned, nil, "bane#1")}
	for _, on := range []effects.Subject{status.Attack, status.Save} {
		t := status.Tally(status.Of[status.Bonus](asked(target, event(on, nil))))
		s.Equal([]string{"1d4"}, t.Minus, string(on))
		s.Empty(t.Dice, string(on))
	}
	s.Empty(asked(target, event(status.Damage, nil)), "not on damage")
	s.Empty(asked(target, event(status.Check, nil)), "not on checks")
}

func (s *SpellscreatureSuite) TestTwoBanesKeepTheOldest() {
	target := s.holding(s.give(spellscreatureBaned, nil, "bane#a"), s.give(spellscreatureBaned, nil, "bane#b"))
	s.Equal([]string{"1d4"}, status.Tally(status.Of[status.Bonus](asked(target, event(status.Attack, nil)))).Minus)
	answers := target.Ask(event(status.Attack, nil))
	s.Equal([]effects.State{effects.Applies, effects.DoesNotApply}, []effects.State{answers[0].State, answers[1].State})

	_, target = target.End(func(st status.Status) bool { return st.Link == "bane#a" })
	s.Equal(effects.Applies, target.Ask(event(status.Attack, nil))[0].State, "the next one takes the group")
}

// Every concentration spell of the family ends on either rest and, by its
// link, when its caster stops concentrating.
func (s *SpellscreatureSuite) TestConcentrationSpellsEndOnEitherRestAndWithTheirLink() {
	for _, id := range []string{spellscreatureBlessed, spellscreatureBaned, spellscreatureShieldOfFaith,
		spellscreatureFaerieFire, spellscreatureDivineFavor} {
		for _, rest := range []effects.Subject{status.ShortRest, status.LongRest} {
			_, after, gone := status.Held{s.give(id, nil, "spell#1")}.Hear(event(rest, nil))
			s.Empty(after, "%s on %s", id, rest)
			s.Equal([]effects.Gone{{Status: id, Link: "spell#1", Why: ruleWhy(rest)}}, gone, "%s on %s", id, rest)
		}
		_, after, gone := status.Held{s.give(id, nil, "spell#1")}.Hear(event(status.FightEnd, nil))
		s.NotEmpty(after, "%s outlasts the fight: concentration holds it", id)
		s.Empty(gone)

		_, after, gone = status.Held{s.give(id, nil, "spell#1")}.Leave(func(st status.Status) bool { return st.Link == "spell#1" }, effects.Ended)
		s.Equal([]effects.Gone{{Status: id, Link: "spell#1", Why: effects.Ended}}, gone, "%s ends with its caster's concentration", id)
		s.Empty(after, id)
		if id == spellscreatureDivineFavor {
			continue // one per creature: given again, it replaces (TestGivenAgainReplaces)
		}
		held := s.holding(s.give(id, nil, "spell#1"), s.give(id, nil, "spell#2"))
		_, after, _ = held.Leave(func(st status.Status) bool { return st.Link == "spell#1" }, effects.Ended)
		s.Equal([]string{"spell#2"}, []string{after[0].Link}, "%s: the other caster's stays", id)
	}
}

// The link teardown as concentrating writes it: its last word ends the link
// on everyone, and the courier ends what carries it.
func (s *SpellscreatureSuite) TestConcentrationEndsTheLink() {
	concentrating := status.Status{
		Name: "concentrating", Again: effects.Replace,
		Ends:    []effects.Ending{{On: []effects.Subject{status.Damaged}, When: []effects.When{{status.FacetSave: {status.Failed}}}}},
		Effects: []status.Effect{{On: []effects.Subject{effects.Ends}, Do: []status.Do{status.End{Link: "bless#1", To: "everyone"}}}},
	}
	dos, _, _ := status.Held{concentrating}.Hear(event(status.Damaged, facts{status.FacetSave: status.Failed}))
	ends := status.Of[status.End](dos)
	s.Equal([]status.End{{Link: "bless#1", To: "everyone"}}, ends)

	fighter := s.holding(s.give(spellscreatureBlessed, nil, "bless#1"), s.give(spellscreatureBaned, nil, "bane#1"))
	_, fighter = fighter.End(func(st status.Status) bool { return st.Link == ends[0].Link })
	s.Equal([]string{spellscreatureBaned}, heldNames(fighter))
}

func (s *SpellscreatureSuite) TestShieldOfFaith() {
	ac := func(held status.Held, armored effects.Value) int {
		n, err := status.ArmorClassOf(18, asked(held, event(status.ArmorClass, facts{status.FacetArmored: armored})), nil)
		s.Require().NoError(err)
		return n
	}
	one := status.Held{s.give(spellscreatureShieldOfFaith, nil, "sof#1")}
	s.Equal(20, ac(one, status.Yes), "armored")
	s.Equal(20, ac(one, status.No), "unarmored")

	two := s.holding(s.give(spellscreatureShieldOfFaith, nil, "sof#1"), s.give(spellscreatureShieldOfFaith, nil, "sof#2"))
	s.Equal(20, ac(two, status.Yes), "two castings do not stack")
	_, two = two.End(func(st status.Status) bool { return st.Link == "sof#1" })
	s.Equal(20, ac(two, status.Yes), "the second caster's remains")
	_, two = two.End(func(st status.Status) bool { return st.Link == "sof#2" })
	s.Equal(18, ac(two, status.Yes))
	s.Empty(asked(one, event(status.Attacked, nil)), "nothing else")
}

func (s *SpellscreatureSuite) TestFaerieFire() {
	target := status.Held{s.give(spellscreatureFaerieFire, nil, "ff#1")}
	attacked := func(f facts) []status.Do {
		var dos []status.Do
		dos, target = target.Fire(event(status.Attacked, f))
		return dos
	}
	seen := facts{status.FacetHolderSeen: status.Yes}
	s.Equal(status.ModeAdvantage, rollMode(attacked(seen)))
	s.Equal(status.ModeAdvantage, rollMode(attacked(seen)), "attacks do not use it up")
	s.Equal(status.ModeNormal, rollMode(attacked(facts{status.FacetHolderSeen: status.No})), "unseen: no benefit")
	s.Equal([]string{spellscreatureFaerieFire}, heldNames(target), "and not removed")
	s.Equal(status.ModeAdvantage, rollMode(attacked(seen)), "resumes when sight returns")

	unknown := target.Ask(event(status.Attacked, nil))
	s.Equal(effects.Depends, unknown[0].State)
	s.Equal("holder_seen is missing", unknown[0].Why)
	s.Empty(attacked(nil), "Depends does nothing")
	unseen := target.Ask(event(status.Attacked, facts{status.FacetHolderSeen: status.No}))
	s.Equal(effects.DoesNotApply, unseen[0].State)

	s.Empty(asked(target, event(status.Attack, seen)), "not the holder's own attacks")
	_, target = target.End(func(st status.Status) bool { return st.Link == "ff#1" })
	s.Equal(status.ModeNormal, rollMode(attacked(seen)), "teardown revokes it")
}

func (s *SpellscreatureSuite) TestDivineFavor() {
	paladin := status.Held{s.give(spellscreatureDivineFavor, nil, "df#1")}
	hit := func(f facts) status.Tallied {
		return status.Tally(status.Of[status.Bonus](asked(paladin, event(status.Damage, f))))
	}
	for _, reach := range []effects.Value{status.Melee, status.Ranged} {
		for _, critical := range []effects.Value{status.No, status.Yes} {
			t := hit(facts{status.FacetWeapon: status.Yes, status.FacetReach: reach, status.FacetCritical: critical})
			s.Equal([]status.Bonus{{Dice: "1d4", Type: status.Radiant}}, t.Typed, "%s %s", reach, critical)
			s.False(t.Typed[0].NoCrit, "a critical doubles it, as the old code rolled two")
			s.Empty(t.Dice, "radiant, beside the weapon's damage")
		}
	}
	s.Empty(hit(facts{status.FacetWeapon: status.No}).Typed, "a spell attack's damage")
	spell := paladin.Ask(event(status.Damage, facts{status.FacetWeapon: status.No}))
	s.Equal(effects.DoesNotApply, spell[0].State)
	depends := paladin.Ask(event(status.Damage, nil))
	s.Equal(effects.Depends, depends[0].State, "save damage leaves weapon out")
	s.Equal("weapon is missing", depends[0].Why)
	s.Empty(asked(paladin, event(status.Damaged, facts{status.FacetWeapon: status.Yes})), "not when it is hurt")
	s.Empty(asked(paladin, event(status.Attack, facts{status.FacetWeapon: status.Yes})), "not on the attack roll")

	_, paladin = paladin.End(func(st status.Status) bool { return st.Link == "df#1" })
	s.Empty(hit(facts{status.FacetWeapon: status.Yes}).Typed, "teardown stops it")
}

func (s *SpellscreatureSuite) TestGuidedOffersAfterTheHoldersCheck() {
	rogue := status.Held{s.give(spellscreatureGuided, nil, "guidance#1")}
	offer := status.Offer{To: "holder", For: spellscreatureGuidanceFor, Label: "Guidance", Adds: "1d4", Says: "After seeing the roll, add the die to this ability check. It is spent only when you take it."}
	for _, ability := range []effects.Value{status.Dex, status.Int, status.Wis} {
		s.Equal([]status.Do{offer}, asked(rogue, event(status.Rolled, facts{status.FacetRollKind: status.RollCheck, status.FacetAbility: ability})),
			"any check: %s", ability)
	}
	s.Empty(offer.Costs, "offering and taking cost nothing at the payment; the yes drains")
	s.Empty(asked(rogue, spellscreatureRolled(status.RollSave)), "not a save")
	s.Empty(asked(rogue, spellscreatureRolled(status.RollAttack)), "not an attack")
	s.Equal(effects.Depends, rogue.Ask(event(status.Rolled, nil))[0].State)
	s.Empty(asked(rogue, event(status.Check, nil)), "never a bonus on the check itself")
	_, rogue = rogue.Fire(spellscreatureRolled(status.RollCheck))
	s.Equal(1, rogue[0].Resources["die"].Have, "offering spends nothing")
}

func (s *SpellscreatureSuite) TestGuidedIsSpentOnlyWhenTaken() {
	s.spentOnlyWhenTaken(s.give(spellscreatureGuided, nil, "guidance#1"), spellscreatureGuidanceFor, status.RollCheck, "1d4")
}

func (s *SpellscreatureSuite) TestResistanceOffersAfterTheHoldersSave() {
	rogue := status.Held{s.give(spellscreatureResistance, nil, "resistance#1")}
	offer := status.Offer{To: "holder", For: spellscreatureResistanceFor, Label: "Resistance", Adds: "1d4", Says: "After seeing the roll, add the die to this saving throw. It is spent only when you take it."}
	for _, ability := range []effects.Value{status.Str, status.Con, status.Wis} {
		s.Equal([]status.Do{offer}, asked(rogue, event(status.Rolled, facts{status.FacetRollKind: status.RollSave, status.FacetAbility: ability})),
			"any save: %s", ability)
	}
	s.Empty(asked(rogue, spellscreatureRolled(status.RollCheck)), "not a check")
	s.Empty(asked(rogue, spellscreatureRolled(status.RollAttack)), "not an attack")
	s.Empty(asked(rogue, event(status.Save, nil)), "never a bonus on the save itself")
}

func (s *SpellscreatureSuite) TestResistanceIsSpentOnlyWhenTaken() {
	s.spentOnlyWhenTaken(s.give(spellscreatureResistance, nil, "resistance#1"), spellscreatureResistanceFor, status.RollSave, "1d4")
}

// Bardic Inspiration is offered on the holder's attack roll, ability check
// and saving throw, as 2014 has it (rpg-project#1949): the save, where the
// old code left it out, is offered in the same shape as Resistance's.
func (s *SpellscreatureSuite) TestInspiredOffersOnAttacksChecksAndSaves() {
	fighter := status.Held{s.inspired()}
	offer := []status.Do{status.Offer{To: "holder", For: spellscreatureBardicDie, Label: "Bardic Inspiration", Adds: "1d6", Says: "After seeing the roll, add the die to this attack roll, ability check or saving throw. It is spent only when you take it."}}
	s.Equal(offer, asked(fighter, spellscreatureRolled(status.RollAttack)))
	s.Equal(offer, asked(fighter, spellscreatureRolled(status.RollCheck)))
	s.Equal(offer, asked(fighter, spellscreatureRolled(status.RollSave)), "a saving throw is offered too")
	s.Equal(effects.Depends, fighter.Ask(event(status.Rolled, nil))[0].State, "an unknown roll offers nothing")
	s.Empty(asked(fighter, event(status.Attack, nil)), "never on the attack itself")
	s.Equal(1, fighter[0].Resources["die"].Have)
}

func (s *SpellscreatureSuite) TestInspiredIsSpentOnlyWhenTaken() {
	s.spentOnlyWhenTaken(s.inspired(), spellscreatureBardicDie, status.RollAttack, "1d6")
	s.spentOnlyWhenTaken(s.inspired(), spellscreatureBardicDie, status.RollCheck, "1d6")
	s.spentOnlyWhenTaken(s.inspired(), spellscreatureBardicDie, status.RollSave, "1d6")
}

// spentOnlyWhenTaken is one die-holding status's offer, declined, another's
// taken, then taken: the die goes only with its own yes, joins the roll and
// ends the status.
func (s *SpellscreatureSuite) spentOnlyWhenTaken(st status.Status, forWhat effects.Value, kind effects.Value, die string) {
	held := status.Held{st}
	dos, held, gone := held.Hear(spellscreatureChoice(forWhat, status.No))
	s.Empty(dos, "declined")
	s.Empty(gone)
	s.Equal(1, held[0].Resources["die"].Have)

	dos, held, gone = held.Hear(spellscreatureChoice("some other offer", status.Yes))
	s.Empty(dos, "another offer taken")
	s.Empty(gone)

	dos, held, gone = held.Hear(event(status.Choice, facts{status.FacetFor: forWhat, status.FacetChoice: status.Yes, status.FacetRollKind: kind}))
	s.Equal([]string{die}, bonusDice(dos), "joins the pending roll")
	s.Equal([]effects.Gone{{Status: st.Name, Link: st.Link, Why: effects.Emptied}}, gone)
	s.Empty(held)
	s.Empty(asked(held, spellscreatureRolled(kind)), "nothing left to offer")
}

// Bardic Inspiration lasts ten minutes, as 2014 has it (rpg-project#1949):
// taken, it starts the host's count of 100 rounds, which the holder's clock
// keeps in a fight and out of one, as Rage's ten and a lasting spell's;
// the fight's end leaves it, and only its own count's lapse ends it,
// expired.
func (s *SpellscreatureSuite) TestInspiredLastsTenMinutesNotTheFight() {
	dos, held, gone := took(s.T(), nil, s.inspired())
	s.Empty(gone)
	s.Equal([]status.Do{status.Count{Name: "inspiration", Rounds: 100}}, dos, "the giving starts the host's count")

	_, held, gone = held.Hear(event(status.FightEnd, nil))
	s.Empty(gone, "the fight's end leaves it")
	s.Len(held, 1)

	_, held, gone = held.Hear(event(status.Lapsed, facts{status.FacetCount: "rage"}))
	s.Empty(gone, "another count's lapse leaves it")

	_, held, gone = held.Hear(event(status.Lapsed, facts{status.FacetCount: "inspiration"}))
	s.Empty(held)
	s.Equal([]effects.Gone{{Status: spellscreatureInspired, Why: status.ReasonExpired}}, gone)
}

// Guidance and Resistance are concentration's to end, not the fight's.
func (s *SpellscreatureSuite) TestTheFightEndsNoDie() {
	for _, id := range []string{spellscreatureGuided, spellscreatureResistance} {
		_, after, gone := status.Held{s.give(id, nil, "x#1")}.Hear(event(status.FightEnd, nil))
		s.NotEmpty(after, "%s is concentration's to end, not the fight's", id)
		s.Empty(gone)
	}
}

func (s *SpellscreatureSuite) TestRestsEndTheDice() {
	for _, st := range []status.Status{s.give(spellscreatureGuided, nil, ""), s.give(spellscreatureResistance, nil, ""), s.inspired()} {
		for _, rest := range []effects.Subject{status.ShortRest, status.LongRest} {
			_, after, gone := status.Held{st}.Hear(event(rest, nil))
			s.Empty(after, "%s on %s", st.Name, rest)
			s.Equal([]effects.Gone{{Status: st.Name, Why: status.ReasonRested}}, gone)
		}
	}
}

func (s *SpellscreatureSuite) TestGivenAgainReplaces() {
	for _, again := range []status.Status{s.give(spellscreatureDivineFavor, nil, "df#2")} {
		first := again
		first.Link = "first"
		_, held, gone := took(s.T(), status.Held{first}, again)
		s.Equal([]effects.Gone{{Status: again.Name, Link: "first", Why: effects.Replaced}}, gone, again.Name)
		s.Equal([]string{again.Link}, []string{held[0].Link}, again.Name)
	}
}

// A creature holds one Guidance die and one Resistance die at a time: a
// second is refused before it is paid for, in its own words, and given
// anyway the leaf keeps the first, under its own link.
func (s *SpellscreatureSuite) TestADieIsRefusedASecond() {
	for id, words := range map[string]string{spellscreatureGuided: "already guided", spellscreatureResistance: "already holding a Resistance die"} {
		first := s.give(id, nil, "first")
		saved, err := status.ToData(first)
		s.Require().NoError(err)
		said, refused, err := s.game.RefusesGiving([]status.Data{saved}, id)
		s.Require().NoError(err)
		s.True(refused, id)
		s.Equal(words, said)
		_, held, gone := took(s.T(), status.Held{first}, s.give(id, nil, "second"))
		s.Empty(gone, id)
		s.Equal([]string{"first"}, []string{held[0].Link}, "%s: the first die stays", id)
		s.Len(held, 1, id)
	}
}

// A creature holds one inspiration die at a time: a second is refused
// before it is paid for, in its own words, and given anyway the leaf
// keeps the first die.
func (s *SpellscreatureSuite) TestInspiredIsRefusedASecondDie() {
	first := s.inspired()
	saved, err := status.ToData(first)
	s.Require().NoError(err)
	words, refused, err := s.game.RefusesGiving([]status.Data{saved}, spellscreatureInspired)
	s.Require().NoError(err)
	s.True(refused)
	s.Equal("already inspired", words)
	_, refused, err = s.game.RefusesGiving(nil, spellscreatureInspired)
	s.Require().NoError(err)
	s.False(refused, "the first die is given")

	_, held, gone := took(s.T(), status.Held{first}, s.give(spellscreatureInspired, map[string]any{"die": "1d8"}, ""))
	s.Empty(gone)
	s.Len(held, 1)
	s.Equal([]string{"1d6"}, bonusDice(asked(held, spellscreatureChoice(spellscreatureBardicDie, status.Yes))), "the first die stays")
}

func (s *SpellscreatureSuite) TestInspiredNeedsItsDie() {
	_, err := s.game.Give(&status.GiveInput{ID: spellscreatureInspired})
	s.EqualError(err, spellscreatureInspired+`: nothing given for "$die"`)

	d8 := status.Held{s.give(spellscreatureInspired, map[string]any{"die": "1d8"}, "")}
	s.Equal([]string{"1d8"}, bonusDice(asked(d8, spellscreatureChoice(spellscreatureBardicDie, status.Yes))))
}

func (s *SpellscreatureSuite) TestOffersComeInTheOrderGiven() {
	guided := s.give(spellscreatureGuided, nil, "guidance#1")
	check := spellscreatureRolled(status.RollCheck)
	s.Equal([]status.Do{
		status.Offer{To: "holder", For: spellscreatureGuidanceFor, Label: "Guidance", Adds: "1d4", Says: "After seeing the roll, add the die to this ability check. It is spent only when you take it."},
		status.Offer{To: "holder", For: spellscreatureBardicDie, Label: "Bardic Inspiration", Adds: "1d6", Says: "After seeing the roll, add the die to this attack roll, ability check or saving throw. It is spent only when you take it."},
	}, asked(s.holding(guided, s.inspired()), check))
	s.Equal([]status.Do{
		status.Offer{To: "holder", For: spellscreatureBardicDie, Label: "Bardic Inspiration", Adds: "1d6", Says: "After seeing the roll, add the die to this attack roll, ability check or saving throw. It is spent only when you take it."},
		status.Offer{To: "holder", For: spellscreatureGuidanceFor, Label: "Guidance", Adds: "1d4", Says: "After seeing the roll, add the die to this ability check. It is spent only when you take it."},
	}, asked(s.holding(s.inspired(), guided), check))
}

// A status's contribution names who gave it: the Bless d4 on bob's save is
// carol's, the caster's, and stays hers through a save and a load; a status
// nothing named a giver for is its holder's own.
func (s *SpellscreatureSuite) TestAContributionNamesItsGiver() {
	blessed := s.give(spellscreatureBlessed, map[string]any{status.GiverHole: "carol"}, "bless#1")
	s.Equal("carol", status.SourceOf(blessed, "bob"))

	saved, err := status.ToData(blessed)
	s.Require().NoError(err)
	held, err := s.game.LoadHeld([]status.Data{saved})
	s.Require().NoError(err)
	s.Equal("carol", status.SourceOf(held[0], "bob"), "the giver survives the save")

	s.Equal("bob", status.SourceOf(s.give(spellscreatureBlessed, nil, "bless#2"), "bob"), "nothing named a giver")
}

// An offer's words name the die it adds, as given (a level-5 bard's d8
// fills $die), and say it is chosen after seeing the roll.
func (s *SpellscreatureSuite) TestAnOfferSaysItsDie() {
	inspired := status.Held{s.give(spellscreatureInspired, map[string]any{"die": "1d8"}, "")}
	dos := asked(inspired, spellscreatureRolled(status.RollAttack))
	s.Require().Len(dos, 1)
	s.Equal("offers Bardic Inspiration (+1d8): After seeing the roll, add the die to this attack roll, ability check or saving throw. It is spent only when you take it.",
		status.SayDo(dos[0]))
	guided := status.Held{s.give(spellscreatureGuided, nil, "guidance#1")}
	dos = asked(guided, spellscreatureRolled(status.RollCheck))
	s.Require().Len(dos, 1)
	s.Equal("offers Guidance (+1d4): After seeing the roll, add the die to this ability check. It is spent only when you take it.", status.SayDo(dos[0]))
}
