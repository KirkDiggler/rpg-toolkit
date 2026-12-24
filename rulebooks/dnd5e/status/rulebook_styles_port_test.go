// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

// StylesPortSuite ports the old fighting-style conditions' assertions
// (rulebooks/dnd5e/conditions/fighting_style_*_test.go, and the rows of
// weapon_effect_rules_test.go and attack_effect_rules_test.go that test
// them) to the statuses of rulebook_styles.go, asked and fired at the status
// level.
//
// The ledger: every old assertion-bearing test function, and where it went.
//
//	fighting_style_archery_test.go
//	  TestNewFightingStyleArcheryCondition        machinery: the old constructor and IsApplied; Give is TestEachIsGivenByItsRefID
//	  TestApplyAndRemove                          ported: TestGivenAgainReplacesAndEndedByTheSheet (the double Apply error is the instance's
//	                                                bus guard; a second giving at the sheet's door replaces)
//	  TestAddsToRangedAttacks                     ported: TestArcheryAddsToRangedWeaponAttacks
//	  TestDoesNotAddToMeleeAttacks                ported: TestArcheryLeavesOtherAttacksAlone
//	  TestDoesNotAddToOtherCharacterAttacks       ported: TestArcheryLeavesOtherAttacksAlone (an attack on the holder is Attacked);
//	                                                that another's attack never reaches the holder's Attack is the courier's
//	  TestToJSON                                  machinery: the old ToJSON (ref id and member id); the ref id is Name, TestEachIsGivenByItsRefID;
//	                                                who holds it is the courier's
//	fighting_style_defense_test.go
//	  TestNewFightingStyleDefenseCondition        machinery, as for archery
//	  TestApplyAndRemove                          ported: TestGivenAgainReplacesAndEndedByTheSheet
//	  TestAddsACWhenWearingArmor                  ported: TestDefense
//	  TestDoesNotAddACWithoutArmor                ported: TestDefense
//	  TestDoesNotAddToOtherCharacters             courier: ArmorClass is asked of the holder's own statuses only; TestDefense asserts
//	                                                that nothing else the holder hears gets the +1
//	  TestToJSON                                  machinery, as for archery
//	fighting_style_dueling_test.go
//	  TestNewFightingStyleDuelingCondition        machinery, as for archery
//	  TestApplyAndRemove                          ported: TestGivenAgainReplacesAndEndedByTheSheet
//	  TestAddsDamageWithOneHandedWeapon           ported: TestDuelingAddsTwoWithOneBlade (+2 of the damage's own type);
//	                                                "not doubled on a critical" is a flat amount, which C2 never doubles: courier
//	  TestDoesNotAddWithTwoHandedWeapon           ported: TestDuelingNeedsOneBladeAlone
//	  TestDoesNotAddWithOffHandWeapon             ported: TestDuelingNeedsOneBladeAlone
//	  TestDoesNotAddWithShieldInOffHand           ported: TestDuelingAddsTwoWithOneBlade (the old name says "does not"; its assertion is +2)
//	  TestDoesNotAddWithUnarmedStrike             ported: TestDuelingNeedsOneBladeAlone
//	  TestDoesNotAddWithNoWeaponRef               ported: TestDuelingNeedsOneBladeAlone (no weapon is FacetWeapon No)
//	  TestToJSON                                  machinery, as for archery
//	fighting_style_great_weapon_fighting_test.go
//	  TestNewFightingStyleGreatWeaponFightingCondition  machinery, as for archery
//	  TestApplyAndRemove                          ported: TestGivenAgainReplacesAndEndedByTheSheet
//	  TestRerolls1sAnd2s                          ported in part: TestGreatWeaponFightingRerollsTheWeaponsLowDice answers
//	                                                Reroll{Below: 2, Weapon: true}; rolling the dice, the trace, the subtotal and the
//	                                                reroll's source are the courier's (C2)
//	  TestDoesNotRerollHigherValues               courier: which faces Below 2 rerolls is C2's to roll
//	  TestRerollsMarkedPrimaryWhenWeaponPoolsShareType  courier: Reroll.Weapon names the weapon's own dice; finding them is C2
//	  TestRerollsCurrentFacesAfterAnExistingReroll      courier: C2 (the faces as they stand)
//	  TestRollerErrorLeavesTheCallerTraceUnmutated      courier: C2 (the roller)
//	  TestNilPrimaryDiceTraceFailsClosed          courier: C2 (a malformed trace)
//	  TestRerollsEveryLowFaceButOnlyKeptOnesMoveTheSubtotal  courier: C2 (kept dice)
//	  TestToJSON                                  machinery, as for archery
//	fighting_style_protection_test.go
//	  TestNewFightingStyleProtectionCondition     machinery, as for archery
//	  TestApplyAndRemove                          ported: TestGivenAgainReplacesAndEndedByTheSheet
//	  TestImposesDisadvantageOnNearbyAlly         ported: TestProtectionSpendsTheReactionForDisadvantage; the Mode reaching the
//	                                                attacker's roll is the courier's (see the report: a Mode answered on
//	                                                other_attacked itself, not on a Choice)
//	  TestAllyBeyondFiveFeetIsNotProtected        ported: TestProtectionNeedsItAll
//	  TestUnknownDistanceFailsTheAttack           ported: TestProtectionDependsOnWhatIsMissing (Depends; refusing the firing is C5)
//	  TestUnplacedProtectorIsNotEligible          courier: an unplaced protector is beside_holder No, a protector no frame can
//	                                                place is the fact left out (Depends); both asserted in TestProtectionNeedsItAll and
//	                                                TestProtectionDependsOnWhatIsMissing, the reading of a frame is the facts maker's
//	  TestUnknownMeleeFailsTheAttack              ported: TestProtectionDependsOnWhatIsMissing
//	  TestNoShieldMeansNoProtection               ported: TestProtectionNeedsItAll (no shield refuses though the distance is unknown)
//	  TestNoReactionMeansNoProtection             ported: TestProtectionNeedsItAll
//	  TestDoesNotProtectSelf                      ported: TestProtectionNeverForTheHoldersOwnAttacks (an attack on the holder is Attacked)
//	  TestDoesNotTriggerOnOwnAttack               ported in part: TestProtectionNeverForTheHoldersOwnAttacks (the holder's attack is
//	                                                Attack); that other_attacked is never fired at the attacker is the courier's
//	  TestDoesNotProtectAgainstRangedAttacks      ported: TestProtectionNeedsItAll
//	  TestToJSON                                  machinery, as for archery
//	fighting_style_two_weapon_fighting_test.go
//	  TestNewFightingStyleTwoWeaponFightingCondition  machinery, as for archery
//	  TestApplyAndRemove                          ported: TestGivenAgainReplacesAndEndedByTheSheet
//	  TestAddsDamageToOffHandAttack               ported: TestTwoWeaponFightingAddsAPositiveModifier; "not doubled": flat, C2
//	  TestDoesNotAddANegativeModifierTwice        ported: TestTwoWeaponFightingAddsAPositiveModifier (the bonus fills to 0)
//	  TestDoesNotAddToMainHandAttack              ported: TestTwoWeaponFightingOnlyOnTheOffHand
//	  TestDoesNotAddToOtherCharacter              courier: another's damage is never the holder's Damage
//	  TestToJSON                                  machinery, as for archery
//	weapon_effect_rules_test.go
//	  TestDueling                                 ported: TestDuelingAddsTwoWithOneBlade, TestDuelingNeedsOneBladeAlone,
//	                                                TestDuelingDependsOnWhatIsMissing
//	  TestDuelingKeepsAThrownDagger               ported: TestDuelingAddsTwoWithOneBlade
//	  TestGreatWeaponFighting                     ported: TestGreatWeaponFightingRerollsTheWeaponsLowDice
//	  TestGreatWeaponFightingLeavesAOneHandedSwingAlone  ported: TestGreatWeaponFightingRerollsTheWeaponsLowDice
//	  TestTwoWeaponFighting                       ported: TestTwoWeaponFightingAddsAPositiveModifier, TestTwoWeaponFightingOnlyOnTheOffHand
//	  TestTwoWeaponFightingAddsTheAnswersModifier ported: TestTwoWeaponFightingAddsAPositiveModifier (Fill reads ability_mod)
//	  TestTwoWeaponFightingNeedsAWeaponPool       ported: TestTwoWeaponFightingOnlyOnTheOffHand (FacetWeapon No)
//	  TestWeaponDamageHandlersRejectAZeroFrame    courier: a frame with no facts is an event with none; each style Depends,
//	                                                TestEachDependsOnAnEmptyEvent; refusing the firing is C5
//	  TestWeaponPoolRulesFailClosedWithoutAPrimaryPool  courier: the primary weapon component is the courier's to find (C2 and
//	                                                the once-per-hit gap in the report)
//	attack_effect_rules_test.go
//	  TestArcheryAnswersFromTheWeapon             ported: TestArcheryLeavesOtherAttacksAlone and TestArcheryAddsToRangedWeaponAttacks (the
//	                                                old reasons are the old rule's words; the leaf's are asserted instead)
//	  TestArcheryExecutionAgreesWithItsAnswer     ported: law 14, Ask and Hear are one walk: TestArcheryAddsToRangedWeaponAttacks asks
//	                                                and fires the same event
//	  the effects listing at :291                 machinery: AssessActionEffects; Rows is TestArcheryAddsToRangedWeaponAttacks
//	applied_twice_test.go, action_bearing_test.go machinery: the old registry and the sheet's door, shared by every condition; the
//	                                                door's replacement is the Again evidence (rulebook_styles.go)

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The style ids, as the old conditions' refs name them.
const (
	stylesArchery    = "fighting_style_archery"
	stylesDefense    = "fighting_style_defense"
	stylesDueling    = "fighting_style_dueling"
	stylesGreat      = "fighting_style_great_weapon_fighting"
	stylesProtection = "fighting_style_protection"
	stylesTwoWeapon  = "fighting_style_two_weapon_fighting"
)

// stylesTurn is the bench's turn (kinds_data_test.go benchReactions): an
// action and a reaction, back at the start of the holder's turn. No family
// ports it; protection spends its reaction.
const stylesTurn = `{"again": "replace", "resources": {"action": {"max": 1, "start": 1}, "reaction": {"max": 1, "start": 1}},
  "effects": [{"on": ["turn_start"], "fill": {"action": "all", "reaction": "all"}}]}`

type StylesPortSuite struct {
	suite.Suite
	game *status.Game
}

func TestStylesPortSuite(t *testing.T) { suite.Run(t, new(StylesPortSuite)) }

func (s *StylesPortSuite) SetupTest() {
	g, err := status.NewGame(&status.GameInput{
		Rulebook: status.StylesStatuses(),
		Site:     map[string]json.RawMessage{"turn": json.RawMessage(stylesTurn)},
	})
	s.Require().NoError(err)
	s.game = g
}

// holding is a fighter holding the statuses called ids, in order.
func (s *StylesPortSuite) holding(ids ...string) status.Held {
	var held status.Held
	for _, id := range ids {
		_, held, _ = held.Take(given(s.T(), s.game, id, nil))
	}
	return held
}

// stylesStates is what each answer of held to e says, as "status/effect: state".
func stylesStates(held status.Held, e effects.Event) []string {
	out := []string{}
	for _, a := range held.Ask(e) {
		line := a.Status + "/" + a.Effect + ": " + string(a.State)
		if a.Why != "" {
			line += " (" + a.Why + ")"
		}
		out = append(out, line)
	}
	return out
}

func (s *StylesPortSuite) TestTheSetIsSound() {
	s.Empty(s.game.Check())
}

// Protection works from the holder's turn; a game of the styles alone says
// so, and says nothing else.
func (s *StylesPortSuite) TestProtectionNeedsATurn() {
	g, err := status.NewGame(&status.GameInput{Rulebook: status.StylesStatuses()})
	s.Require().NoError(err)
	s.Equal([]string{`fighting_style_protection: effect 0 works from "turn", which the game does not have`}, messages(g.Check()))
}

func (s *StylesPortSuite) TestEachIsGivenByItsRefID() {
	titles := map[string]string{
		stylesArchery: "Archery", stylesDefense: "Defense", stylesDueling: "Dueling",
		stylesGreat: "Great Weapon Fighting", stylesProtection: "Protection", stylesTwoWeapon: "Two-Weapon Fighting",
	}
	for id, title := range titles {
		st := given(s.T(), s.game, id, nil)
		s.Equal(id, st.Name)
		s.Equal(title, st.Title, id)
		s.Equal(effects.Replace, st.Again, id)
		s.Empty(st.Ends, "%s never ends by itself", id)
	}
	s.Equal("Adds 2 to attack rolls you make with ranged weapons.", given(s.T(), s.game, stylesArchery, nil).Detail)
}

// No style ends by itself; a second giving replaces the first, and the
// sheet ends one by taking it off.
func (s *StylesPortSuite) TestGivenAgainReplacesAndEndedByTheSheet() {
	ids := []string{stylesArchery, stylesDefense, stylesDueling, stylesGreat, stylesProtection, stylesTwoWeapon}
	held := s.holding(ids...)
	for _, subject := range []effects.Subject{status.ShortRest, status.LongRest, status.TurnStart, status.TurnEnd,
		status.FightEnd, status.RunEnd, status.Damaged, status.DroppedToZero} {
		var gone []effects.Gone
		_, held, gone = held.Hear(event(subject, nil))
		s.Empty(gone, string(subject))
	}
	s.Equal(ids, heldNames(held))

	for _, id := range ids {
		_, after, gone := held.Take(given(s.T(), s.game, id, nil))
		s.Equal([]effects.Gone{{Status: id, Why: effects.Replaced}}, gone, id)
		s.Len(after, len(ids), "%s: one is held, not two", id)
	}

	_, after, gone := held.Leave(func(st status.Status) bool { return st.Name == stylesDueling }, effects.Ended)
	s.Equal([]effects.Gone{{Status: stylesDueling, Why: effects.Ended}}, gone)
	s.NotContains(heldNames(after), stylesDueling)
}

// An event that carries no facts (the old zero frame) decides none of the
// weapon styles: each depends.
func (s *StylesPortSuite) TestEachDependsOnAnEmptyEvent() {
	held := s.holding(stylesArchery, stylesDueling, stylesGreat, stylesTwoWeapon)
	s.Equal([]string{"fighting_style_archery/steady aim: depends (weapon_kind is missing)"}, stylesStates(held, event(status.Attack, nil)))
	s.Equal([]string{
		"fighting_style_dueling/one blade: depends (weapon_kind is missing)",
		"fighting_style_great_weapon_fighting/two hands: depends (weapon_kind is missing)",
		"fighting_style_two_weapon_fighting/off hand: depends (weapon is missing)",
	}, stylesStates(held, event(status.Damage, nil)))
	s.Empty(asked(held, event(status.Damage, nil)), "a depends is never fired")
}

func (s *StylesPortSuite) TestArcheryAddsToRangedWeaponAttacks() {
	held := s.holding(stylesArchery)
	bow := event(status.Attack, facts{status.FacetWeapon: status.Yes, status.FacetWeaponKind: status.Ranged, status.FacetReach: status.Ranged})
	s.Equal([]status.Row{{Who: "fighter", Status: stylesArchery, Title: "Archery", State: effects.Applies, Does: "+2"}},
		status.Rows("fighter", held, held.Ask(bow)))
	s.Equal(2, bonusAmount(asked(held, bow)), "what is shown is what fires")
}

func (s *StylesPortSuite) TestArcheryLeavesOtherAttacksAlone() {
	held := s.holding(stylesArchery)
	for name, f := range map[string]facts{
		"melee":         {status.FacetWeapon: status.Yes, status.FacetWeaponKind: status.Melee, status.FacetReach: status.Melee},
		"thrown dagger": {status.FacetWeapon: status.Yes, status.FacetWeaponKind: status.Melee, status.FacetReach: status.Ranged},
		"spell attack":  {status.FacetWeapon: status.No, status.FacetReach: status.Ranged},
	} {
		s.Empty(asked(held, event(status.Attack, f)), name)
		s.Equal(effects.DoesNotApply, held.Ask(event(status.Attack, f))[0].State, name)
	}
	ranged := facts{status.FacetWeapon: status.Yes, status.FacetWeaponKind: status.Ranged}
	s.Empty(asked(held, event(status.Attacked, ranged)), "an attack on the holder")
	s.Empty(asked(held, event(status.Damage, ranged)), "the attack roll only")
	s.Equal([]string{"fighting_style_archery/steady aim: depends (weapon_kind is missing)"},
		stylesStates(held, event(status.Attack, facts{status.FacetWeapon: status.Yes})))
}

func (s *StylesPortSuite) TestDefense() {
	held := s.holding(stylesDefense)
	ac := func(f facts) int {
		n, err := status.ArmorClassOf(10, asked(held, event(status.ArmorClass, f)), nil)
		s.Require().NoError(err)
		return n
	}
	s.Equal(11, ac(facts{status.FacetArmored: status.Yes}), "armored")
	s.Equal(10, ac(facts{status.FacetArmored: status.No}), "unarmored")
	s.Equal([]string{"fighting_style_defense/armored: depends (armored is missing)"}, stylesStates(held, event(status.ArmorClass, nil)))
	for _, subject := range []effects.Subject{status.Attack, status.Attacked, status.Damage, status.Save} {
		s.Empty(asked(held, event(subject, facts{status.FacetArmored: status.Yes})), string(subject))
	}
}

// stylesBlade is a one-handed melee weapon's damage facts with changes.
func stylesBlade(changes facts) facts {
	f := facts{status.FacetWeapon: status.Yes, status.FacetWeaponKind: status.Melee, status.FacetUnarmed: status.No,
		status.FacetReach: status.Melee, status.FacetHands: status.One, status.FacetOtherHand: status.Empty, status.FacetType: status.Slashing}
	for k, v := range changes {
		f[k] = v
	}
	return f
}

func (s *StylesPortSuite) TestDuelingAddsTwoWithOneBlade() {
	held := s.holding(stylesDueling)
	for name, f := range map[string]facts{
		"longsword":          stylesBlade(nil),
		"longsword + shield": stylesBlade(facts{status.FacetOtherHand: status.Shield}),
		"thrown dagger":      stylesBlade(facts{status.FacetReach: status.Ranged, status.FacetType: status.Piercing}),
	} {
		s.Equal([]status.Do{status.Bonus{Amount: 2}}, asked(held, event(status.Damage, f)), "%s: +2 of the damage's own type", name)
	}
}

func (s *StylesPortSuite) TestDuelingNeedsOneBladeAlone() {
	held := s.holding(stylesDueling)
	twoHanded := stylesBlade(facts{status.FacetHands: status.Two})
	delete(twoHanded, status.FacetOtherHand) // the facts maker leaves the other hand out of a two-handed grip
	for name, f := range map[string]facts{
		"two-handed":      twoHanded,
		"off-hand weapon": stylesBlade(facts{status.FacetOtherHand: status.Weapon}),
		"unarmed strike":  stylesBlade(facts{status.FacetUnarmed: status.Yes}),
		"no weapon":       stylesBlade(facts{status.FacetWeapon: status.No}),
		"ranged weapon":   stylesBlade(facts{status.FacetWeaponKind: status.Ranged}),
	} {
		s.Empty(asked(held, event(status.Damage, f)), name)
		s.Equal(effects.DoesNotApply, held.Ask(event(status.Damage, f))[0].State, name)
	}
	s.Empty(asked(held, event(status.Attack, stylesBlade(nil))), "damage, not the attack roll")
}

func (s *StylesPortSuite) TestDuelingDependsOnWhatIsMissing() {
	held := s.holding(stylesDueling)
	for _, fact := range []effects.Facet{status.FacetWeaponKind, status.FacetOtherHand, status.FacetHands, status.FacetUnarmed} {
		f := stylesBlade(nil)
		delete(f, fact)
		s.Equal([]string{"fighting_style_dueling/one blade: depends (" + string(fact) + " is missing)"},
			stylesStates(held, event(status.Damage, f)))
	}
}

func (s *StylesPortSuite) TestGreatWeaponFightingRerollsTheWeaponsLowDice() {
	held := s.holding(stylesGreat)
	greatsword := stylesBlade(facts{status.FacetHands: status.Two})
	delete(greatsword, status.FacetOtherHand)
	s.Equal([]status.Do{status.Reroll{Below: 2, Weapon: true}}, asked(held, event(status.Damage, greatsword)),
		"a 1 or a 2 on the weapon's own dice, once")

	s.Empty(asked(held, event(status.Damage, stylesBlade(nil))), "one-handed keeps its low faces")
	s.Empty(asked(held, event(status.Damage, stylesBlade(facts{status.FacetHands: status.Two, status.FacetWeaponKind: status.Ranged}))),
		"a ranged weapon")
	s.Empty(asked(held, event(status.Attack, greatsword)), "damage, not the attack roll")

	unread := stylesBlade(facts{status.FacetHands: status.Two})
	delete(unread, status.FacetWeaponKind)
	s.Equal([]string{"fighting_style_great_weapon_fighting/two hands: depends (weapon_kind is missing)"},
		stylesStates(held, event(status.Damage, unread)))
	grip := stylesBlade(nil)
	delete(grip, status.FacetHands)
	s.Equal([]string{"fighting_style_great_weapon_fighting/two hands: depends (hands is missing)"},
		stylesStates(held, event(status.Damage, grip)))
}

// stylesOtherAttacked is a melee attack on someone beside the holder, the
// holder with a shield in hand, with changes.
func stylesOtherAttacked(changes facts) effects.Event {
	f := facts{status.FacetReach: status.Melee, status.FacetBesideHolder: status.Yes, status.FacetShield: status.Yes,
		status.FacetTarget: "ally-1", status.FacetAttacker: "goblin-1"}
	for k, v := range changes {
		f[k] = v
	}
	return event(status.OtherAttacked, f)
}

// stylesReactions is how many reactions the held turn has.
func stylesReactions(held status.Held) int {
	for _, st := range held {
		if st.Name == "turn" {
			return st.Resources["reaction"].Have
		}
	}
	return -1
}

func (s *StylesPortSuite) TestProtectionSpendsTheReactionForDisadvantage() {
	held := s.holding("turn", stylesProtection)
	dos, held, gone := held.Hear(stylesOtherAttacked(nil))
	s.Equal([]status.Do{status.Mode{Toward: status.ModeDisadvantage}}, dos, "the attacker's roll, never asked")
	s.Empty(gone)
	s.Equal(0, stylesReactions(held), "the reaction is spent")

	s.Equal([]string{"fighting_style_protection/shield raised: does not apply (\"reaction\" has 0, and 1 was wanted)"},
		stylesStates(held, stylesOtherAttacked(nil)), "one reaction a turn")
	_, held, _ = held.Hear(event(status.TurnStart, nil))
	s.Equal(status.ModeDisadvantage, rollMode(asked(held, stylesOtherAttacked(nil))), "back on the holder's turn")

	// The old code reads neither sight nor allegiance.
	s.Equal(status.ModeDisadvantage, rollMode(asked(held, stylesOtherAttacked(facts{status.FacetSeen: status.No, status.FacetTargetAlly: status.No}))))
}

func (s *StylesPortSuite) TestProtectionNeedsItAll() {
	held := s.holding("turn", stylesProtection)
	for name, e := range map[string]effects.Event{
		"beyond 5 feet": stylesOtherAttacked(facts{status.FacetBesideHolder: status.No}),
		"ranged attack": stylesOtherAttacked(facts{status.FacetReach: status.Ranged}),
		"no shield":     stylesOtherAttacked(facts{status.FacetShield: status.No}),
	} {
		dos, after, _ := held.Hear(e)
		s.Empty(dos, name)
		s.Equal(1, stylesReactions(after), "%s: an untaken reaction is not spent", name)
	}

	noDistance := stylesOtherAttacked(facts{status.FacetShield: status.No})
	delete(noDistance.Facts, status.FacetBesideHolder)
	s.Equal(effects.DoesNotApply, held.Ask(noDistance)[0].State, "no shield refuses though the distance is unknown")

	spent := s.holding("turn", stylesProtection)
	_, spent, _ = spent.Hear(stylesOtherAttacked(nil))
	s.Empty(asked(spent, stylesOtherAttacked(nil)), "no reaction left")

	alone := s.holding(stylesProtection)
	s.Equal([]string{`fighting_style_protection/shield raised: does not apply ("turn" is not held)`},
		stylesStates(alone, stylesOtherAttacked(nil)))
}

func (s *StylesPortSuite) TestProtectionDependsOnWhatIsMissing() {
	held := s.holding("turn", stylesProtection)
	for _, fact := range []effects.Facet{status.FacetBesideHolder, status.FacetReach, status.FacetShield} {
		e := stylesOtherAttacked(nil)
		delete(e.Facts, fact)
		s.Equal([]string{"fighting_style_protection/shield raised: depends (" + string(fact) + " is missing)"}, stylesStates(held, e))
		_, after, _ := held.Hear(e)
		s.Equal(1, stylesReactions(after), "%s: a depends spends nothing", fact)
	}
}

func (s *StylesPortSuite) TestProtectionNeverForTheHoldersOwnAttacks() {
	held := s.holding("turn", stylesProtection)
	f := stylesOtherAttacked(nil).Facts
	for _, subject := range []effects.Subject{status.Attacked, status.Attack} {
		dos, after, _ := held.Hear(event(subject, f))
		s.Empty(dos, string(subject))
		s.Equal(1, stylesReactions(after), string(subject))
	}
}

// stylesOffHand is an off-hand weapon's damage with the attack's ability
// modifier.
func stylesOffHand(offHand effects.Value, mod int) effects.Event {
	return effects.Event{Subject: status.Damage,
		Facts:   facts{status.FacetWeapon: status.Yes, status.FacetOffHand: offHand, status.FacetType: status.Piercing},
		Numbers: map[string]int{"ability_mod": mod}}
}

func (s *StylesPortSuite) TestTwoWeaponFightingAddsAPositiveModifier() {
	held := s.holding(stylesTwoWeapon)
	filled := func(mod int) []status.Do {
		e := stylesOffHand(status.Yes, mod)
		dos, err := status.Fill(asked(held, e), e.Numbers)
		s.Require().NoError(err)
		return dos
	}
	s.Equal([]status.Do{status.Bonus{Amount: 3}}, filled(3), "the modifier, of the damage's own type")
	s.Equal([]status.Do{status.Bonus{}}, filled(-2), "a negative modifier is never added again")
	s.Equal([]status.Do{status.Bonus{}}, filled(0))

	_, err := status.Fill(asked(held, stylesOffHand(status.Yes, 3)), nil)
	s.EqualError(err, `no number called "ability_mod"`, "no modifier is never read as nothing")
}

func (s *StylesPortSuite) TestTwoWeaponFightingOnlyOnTheOffHand() {
	held := s.holding(stylesTwoWeapon)
	s.Empty(asked(held, stylesOffHand(status.No, 3)), "the main hand")
	noPool := stylesOffHand(status.Yes, 3)
	noPool.Facts[status.FacetWeapon] = status.No
	s.Empty(asked(held, noPool), "no weapon damage")
	s.Empty(asked(held, effects.Event{Subject: status.Attack, Facts: stylesOffHand(status.Yes, 3).Facts}), "damage, not the attack roll")
	missing := stylesOffHand(status.Yes, 3)
	delete(missing.Facts, status.FacetOffHand)
	s.Equal([]string{"fighting_style_two_weapon_fighting/off hand: depends (off_hand is missing)"}, stylesStates(held, missing))
}
