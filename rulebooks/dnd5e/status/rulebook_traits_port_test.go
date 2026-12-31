// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

// The monster traits' old tests (rulebooks/dnd5e/conditions/trait_*_test.go),
// each ported to a method below or entered here with why it cannot be
// asserted at the status level.
//
// Ported (old test → method):
//
//	TestImmunityAnswersOnTheIncomingFold          → TestImmunityTakesNoneOfItsType (the total; see ledger for the rest)
//	TestImmunityDoesNotAffectOtherDamageTypes     → TestImmunityLeavesOtherTypes
//	TestImmunityIgnoresOtherTargets               → TestImmunityIsOnlyItsHoldersAnswer
//	TestImmunityCanBeRemoved                      → TestImmunityEndsOnlyWhenEnded
//	TestTwoImmunitiesAnswerOneHitOfBothTypes      → TestTwoImmunitiesAnswerOneHitOfBothTypes
//	TestVulnerabilityAnswersOnTheIncomingFold     → TestVulnerabilityDoublesItsType (the total)
//	TestVulnerabilityDoesNotAffectOtherDamageTypes → TestVulnerabilityLeavesOtherTypes
//	TestVulnerabilityIgnoresOtherTargets          → TestVulnerabilityIsOnlyItsHoldersAnswer
//	TestVulnerabilityCanBeRemoved                 → TestVulnerabilityEndsOnlyWhenEnded
//	TestTwoVulnerabilitiesAnswerOneHitOfBothTypes → TestTwoVulnerabilitiesAnswerOneHitOfBothTypes
//	TestPackTacticsGrantsAdvantage                → TestPackTacticsGrantsAdvantage
//	TestPackTacticsWithoutAnAllyAdjacent          → TestPackTacticsWithoutAnAllyBeside
//	TestPackTacticsFailsWhenTheFrameCannotAnswer  → TestPackTacticsDependsWhenTheFactIsMissing (C5: Depends, the firing refused)
//	TestPackTacticsIgnoresOtherAttackers          → TestPackTacticsIsOnlyTheHoldersOwnAttack
//	TestPackTacticsCanBeRemoved                   → TestPackTacticsEndsOnlyWhenEnded
//	TestUndeadFortitudeCanBeRemoved               → TestUndeadFortitudeEndsOnlyWhenEnded
//	TestRoundTripsThroughTheLoader (nimble)       → TestNimbleEscapeSavesAndLoads
//	TestTheFactIsReadOffTheStoredSheet (nimble)   → TestNimbleEscapeIsReadByName
//	TestDescriptorRenders (nimble)                → TestNimbleEscapeTitleAndDetail
//	TestApplyTwiceIsRefusedAndRemoveReleases      → TestNimbleEscapeASecondGivingChangesNothing
//
// Ledgered (old test → why not at the status level):
//
//	TestImmunityAnswersOnTheIncomingFold, TestVulnerabilityAnswersOnTheIncomingFold
//	    (the DamageMultiplier record: Category, Source ref/name/owner,
//	    Factor, StageFinal key; and "the dealt damage is untouched") —
//	    machinery: the old chain's fold record. At the status level the
//	    answer is the kind and Taken; the dealt amount is the courier's (C3:
//	    it replaces "damage" with the taken amount before the target hears).
//	TestPackTacticsDoesNotCountANeutralOrUnsidedMember — courier: who is an
//	    ally is read by the facts maker (resolution statusBesideTarget, an
//	    allied stance only); the status reads ally_beside_target. Its
//	    status-level half (ally_beside_target no → nothing) is in
//	    TestPackTacticsWithoutAnAllyBeside.
//	TestPackTacticsReachIsFiveFeet — courier: the distance within one cell
//	    is measured by the facts maker (besideAnswer); the status reads
//	    ally_beside_target only.
//	TestUndeadFortitudeSavesOnSuccess, TestUndeadFortitudeFailsOnLowRoll,
//	TestUndeadFortitudeIgnoresRadiantDamage, TestUndeadFortitudeIgnoresCriticalHits
//	    — could not fail: published to a topic the trait does not hear. They
//	    publish DamageChain; the trait subscribes DamageReceivedTopic
//	    (trait_undead_fortitude.go Apply), so the trait never runs, the
//	    mock roller is never read, and the one assertion, one damage
//	    component after the chain, holds whatever the trait does. The old
//	    trait also discards its save (`_ = total >= dc`). The intended rule
//	    is asserted fresh: TestUndeadFortitudeAsksASaveOnLethalDamage,
//	    TestUndeadFortitudePassLeavesItAtOne, TestUndeadFortitudeFailLeavesTheDamage,
//	    TestUndeadFortitudeNotOnRadiant, TestUndeadFortitudeNotOnACritical,
//	    TestUndeadFortitudeNotOnDamageThatLeavesItStanding,
//	    TestUndeadFortitudeDependsOnMissingFacts.
//	TestFactoryBlobIsTheTraitsOwnBlob (nimble) — machinery: the old factory
//	    JSON (MustNimbleEscapeJSON) against ToJSON; a status's saved form is
//	    Data, covered by TestNimbleEscapeSavesAndLoads.

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TraitsSuite asks and fires the monster traits at the status level.
type TraitsSuite struct {
	suite.Suite
	game *status.Game
}

func TestTraitsSuite(t *testing.T) { suite.Run(t, new(TraitsSuite)) }

func (s *TraitsSuite) SetupTest() {
	g, err := status.NewGame(&status.GameInput{Rulebook: rulebookFamily(s.T(), rulebookTraits)})
	s.Require().NoError(err)
	s.game = g
}

// traitsHeld is a creature holding the named traits, each given with with.
func (s *TraitsSuite) traitsHeld(gives ...traitsGiving) status.Held {
	var held status.Held
	for _, g := range gives {
		_, held, _ = took(s.T(), held, given(s.T(), s.game, g.id, g.with))
	}
	return held
}

// traitsGiving is one giving of a trait.
type traitsGiving struct {
	id   string
	with map[string]any
}

// traitsImmune and traitsVulnerable are givings to one damage type.
func traitsImmune(t status.DamageType) traitsGiving {
	return traitsGiving{"immunity", map[string]any{"type": string(t)}}
}

func traitsVulnerable(t status.DamageType) traitsGiving {
	return traitsGiving{"vulnerability", map[string]any{"type": string(t)}}
}

// traitsTaken is one component of damage as held takes it.
func traitsTaken(held status.Held, t status.DamageType, amount int) int {
	return status.Taken(amount, asked(held, event(status.Damaged, facts{status.FacetType: t})))
}

func (s *TraitsSuite) TestTheSetIsSound() {
	s.Empty(s.game.Check())
	names := []string{}
	for _, st := range rulebookFamily(s.T(), rulebookTraits) {
		names = append(names, st.Name)
	}
	s.Equal([]string{"immunity", "vulnerability", "pack_tactics", "undead_fortitude", "nimble_escape"}, names,
		"named by the old refs' ids")
}

// None of the traits ends by itself: rests, turns and fights pass them by.
func (s *TraitsSuite) TestNoTraitEndsByItself() {
	held := s.traitsHeld(traitsImmune(status.Poison), traitsVulnerable(status.Fire),
		traitsGiving{"pack_tactics", nil}, traitsGiving{"undead_fortitude", nil}, traitsGiving{"nimble_escape", nil})
	for _, on := range []effects.Subject{status.ShortRest, status.LongRest, status.TurnEnd, status.FightEnd, status.DroppedToZero} {
		var gone []effects.Gone
		_, held, gone = held.Hear(event(on, nil))
		s.Empty(gone, string(on))
	}
	s.Equal([]string{"immunity", "vulnerability", "pack_tactics", "undead_fortitude", "nimble_escape"}, heldNames(held))
}

// --- immunity ---

func (s *TraitsSuite) TestImmunityNeedsItsType() {
	_, err := s.game.Give(&status.GiveInput{ID: "immunity"})
	s.EqualError(err, `immunity: nothing given for "$type"`)
}

func (s *TraitsSuite) TestImmunityTakesNoneOfItsType() {
	monster := s.traitsHeld(traitsImmune(status.Poison))
	s.Equal([]status.Do{status.Immunity{Label: "Immunity", Type: status.Poison}}, asked(monster, event(status.Damaged, facts{status.FacetType: status.Poison})))
	s.Equal(0, traitsTaken(monster, status.Poison, 9))
}

func (s *TraitsSuite) TestImmunityLeavesOtherTypes() {
	monster := s.traitsHeld(traitsImmune(status.Poison))
	s.Empty(asked(monster, event(status.Damaged, facts{status.FacetType: status.Slashing})))
	s.Equal(9, traitsTaken(monster, status.Slashing, 9))
	s.Empty(asked(monster, event(status.Damage, facts{status.FacetType: status.Poison})), "not on damage it deals")
}

// The old trait checked the target's id; here only the holder hears its own
// Damaged, and a creature without the trait takes it all.
func (s *TraitsSuite) TestImmunityIsOnlyItsHoldersAnswer() {
	other := s.traitsHeld(traitsVulnerable(status.Fire))
	s.Equal(9, traitsTaken(other, status.Poison, 9))
}

func (s *TraitsSuite) TestImmunityEndsOnlyWhenEnded() {
	monster := s.traitsHeld(traitsImmune(status.Poison))
	_, monster, gone := monster.Leave(func(st status.Status) bool { return st.Name == "immunity" }, effects.Ended)
	s.Equal([]effects.Gone{{Status: "immunity", Why: effects.Ended}}, gone)
	s.Equal(9, traitsTaken(monster, status.Poison, 9), "an ended trait answers nothing")
}

// Animated Armor: poison and psychic. The courier fires one Damaged per
// component and takes each on its own.
func (s *TraitsSuite) TestTwoImmunitiesAnswerOneHitOfBothTypes() {
	armor := s.traitsHeld(traitsImmune(status.Poison), traitsImmune(status.Psychic))
	s.Equal([]string{"immunity", "immunity"}, heldNames(armor), "stacked: one giving per type")
	s.Equal(0, traitsTaken(armor, status.Poison, 5)+traitsTaken(armor, status.Psychic, 5))
	s.Equal(5, traitsTaken(armor, status.Slashing, 5), "a third component of another type still lands")
}

// Two givings of one type both answer, and the damage is still nothing (the
// old fold refused the duplicate and failed the damage).
func (s *TraitsSuite) TestTheSameImmunityTwiceIsStillNothing() {
	monster := s.traitsHeld(traitsImmune(status.Poison), traitsImmune(status.Poison))
	s.Equal([]status.Do{status.Immunity{Label: "Immunity", Type: status.Poison}, status.Immunity{Label: "Immunity", Type: status.Poison}}, asked(monster, event(status.Damaged, facts{status.FacetType: status.Poison})))
	s.Equal(0, traitsTaken(monster, status.Poison, 9))
}

// An untyped component leaves the type out: the trait depends and the
// courier refuses the firing.
func (s *TraitsSuite) TestImmunityDependsOnAnUntypedComponent() {
	monster := s.traitsHeld(traitsImmune(status.Poison))
	said := monster.Ask(event(status.Damaged, nil))
	s.Require().NotEmpty(said)
	s.Equal(effects.Depends, said[0].State)
	s.Equal("type is missing", said[0].Why)
	s.Empty(asked(monster, event(status.Damaged, nil)))
}

// --- vulnerability ---

func (s *TraitsSuite) TestVulnerabilityDoublesItsType() {
	monster := s.traitsHeld(traitsVulnerable(status.Bludgeoning))
	s.Equal([]status.Do{status.Vulnerability{Label: "Vulnerability", Type: status.Bludgeoning}}, asked(monster, event(status.Damaged, facts{status.FacetType: status.Bludgeoning})))
	s.Equal(18, traitsTaken(monster, status.Bludgeoning, 9))
}

func (s *TraitsSuite) TestVulnerabilityLeavesOtherTypes() {
	monster := s.traitsHeld(traitsVulnerable(status.Bludgeoning))
	s.Empty(asked(monster, event(status.Damaged, facts{status.FacetType: status.Slashing})))
	s.Equal(9, traitsTaken(monster, status.Slashing, 9))
}

func (s *TraitsSuite) TestVulnerabilityIsOnlyItsHoldersAnswer() {
	other := s.traitsHeld(traitsImmune(status.Poison))
	s.Equal(9, traitsTaken(other, status.Bludgeoning, 9))
}

func (s *TraitsSuite) TestVulnerabilityEndsOnlyWhenEnded() {
	monster := s.traitsHeld(traitsVulnerable(status.Bludgeoning))
	_, monster, gone := monster.Leave(func(st status.Status) bool { return st.Name == "vulnerability" }, effects.Ended)
	s.Equal([]effects.Gone{{Status: "vulnerability", Why: effects.Ended}}, gone)
	s.Equal(9, traitsTaken(monster, status.Bludgeoning, 9))
}

func (s *TraitsSuite) TestTwoVulnerabilitiesAnswerOneHitOfBothTypes() {
	monster := s.traitsHeld(traitsVulnerable(status.Bludgeoning), traitsVulnerable(status.Fire))
	s.Equal(20, traitsTaken(monster, status.Bludgeoning, 5)+traitsTaken(monster, status.Fire, 5), "each 5 doubles to 10")
}

// Immunity wins over vulnerability on the same component, as Taken reads it.
func (s *TraitsSuite) TestImmunityOverVulnerability() {
	monster := s.traitsHeld(traitsVulnerable(status.Fire), traitsImmune(status.Fire))
	s.Equal(0, traitsTaken(monster, status.Fire, 9))
}

// --- pack tactics ---

func (s *TraitsSuite) TestPackTacticsGrantsAdvantage() {
	wolf := s.traitsHeld(traitsGiving{"pack_tactics", nil})
	s.Equal(status.ModeAdvantage, rollMode(asked(wolf, event(status.Attack, facts{status.FacetAllyBesideTarget: status.Yes}))))
	s.Equal([]status.Row{{ID: "wolf-1:pack_tactics#0:packmate beside", Who: "wolf-1", Status: "pack_tactics", Title: "Pack Tactics",
		Detail: "Has advantage on an attack roll against a creature when at least one of its allies is within 5 feet of that creature.",
		State:  effects.Applies, Does: "advantage", To: "to the attack roll", Takes: status.TakesNow,
		Why: "An ally of the attacker is within 5 feet of the target"}},
		rowsAt("wolf-1", wolf, event(status.Attack, facts{status.FacetAllyBesideTarget: status.Yes})))
}

func (s *TraitsSuite) TestPackTacticsWithoutAnAllyBeside() {
	wolf := s.traitsHeld(traitsGiving{"pack_tactics", nil})
	s.Empty(asked(wolf, event(status.Attack, facts{status.FacetAllyBesideTarget: status.No})))
	s.Empty(asked(wolf, event(status.Attack, facts{status.FacetEnemyBesideTarget: status.Yes, status.FacetAllyBesideTarget: status.No})),
		"the target's own ally beside it is no packmate")
}

func (s *TraitsSuite) TestPackTacticsDependsWhenTheFactIsMissing() {
	wolf := s.traitsHeld(traitsGiving{"pack_tactics", nil})
	said := wolf.Ask(event(status.Attack, nil))
	s.Equal([]status.Answer{{Status: "pack_tactics", Effect: "packmate beside", State: effects.Depends,
		Why: "ally_beside_target is missing", Facet: status.FacetAllyBesideTarget, Alternative: -1, Do: []status.Do{status.Mode{Toward: status.ModeAdvantage, Label: "Pack Tactics - ally adjacent to target"}}}}, said)
	s.Empty(asked(wolf, event(status.Attack, nil)), "never fired on a depends")
}

// Another creature's attack is its own Attack; the wolf being attacked is
// Attacked, which pack tactics does not hear.
func (s *TraitsSuite) TestPackTacticsIsOnlyTheHoldersOwnAttack() {
	wolf := s.traitsHeld(traitsGiving{"pack_tactics", nil})
	s.Empty(wolf.Ask(event(status.Attacked, facts{status.FacetAllyBesideTarget: status.Yes})))
	s.Empty(wolf.Ask(event(status.Damage, facts{status.FacetAllyBesideTarget: status.Yes})), "not on its damage")
}

func (s *TraitsSuite) TestPackTacticsEndsOnlyWhenEnded() {
	wolf := s.traitsHeld(traitsGiving{"pack_tactics", nil})
	_, wolf, gone := wolf.Leave(func(st status.Status) bool { return st.Name == "pack_tactics" }, effects.Ended)
	s.Equal([]effects.Gone{{Status: "pack_tactics", Why: effects.Ended}}, gone)
	s.Empty(asked(wolf, event(status.Attack, facts{status.FacetAllyBesideTarget: status.Yes})))
}

func (s *TraitsSuite) TestPackTacticsASecondGivingChangesNothing() {
	wolf := s.traitsHeld(traitsGiving{"pack_tactics", nil})
	dos, after, gone := took(s.T(), wolf, given(s.T(), s.game, "pack_tactics", nil))
	s.Empty(dos)
	s.Empty(gone)
	s.Equal([]string{"pack_tactics"}, heldNames(after))
}

// --- undead fortitude ---

// traitsLethal is a blow that drops the holder to 0, not from a critical
// hit, radiant or not.
func traitsLethal(radiant effects.Value) facts {
	return facts{status.FacetRadiant: radiant, status.FacetCritical: status.No, status.FacetType: status.Slashing}
}

func (s *TraitsSuite) TestUndeadFortitudeAsksASaveOnLethalDamage() {
	zombie := s.traitsHeld(traitsGiving{"undead_fortitude", nil})
	dos := asked(zombie, event(status.DroppedToZero, traitsLethal(status.No)))
	filled, err := status.Fill(dos, map[string]int{"damage": 10})
	s.Require().NoError(err)
	s.Equal([]status.Do{status.AskSave{To: "holder", Ability: status.Con, DC: 15, For: "undead fortitude"}}, filled, "DC 5 + the blow's 10")

	filled, err = status.Fill(dos, map[string]int{"damage": 0})
	s.Require().NoError(err)
	s.Equal([]status.Do{status.AskSave{To: "holder", Ability: status.Con, DC: 5, For: "undead fortitude"}}, filled, "never below 5")

	_, err = status.Fill(dos, nil)
	s.EqualError(err, `no number called "damage"`)

	mixed := traitsLethal(status.No)
	delete(mixed, status.FacetType) // a blow of two types carries no single type
	s.Equal(dos, asked(zombie, event(status.DroppedToZero, mixed)), "the type is not read")
}

func (s *TraitsSuite) TestUndeadFortitudePassLeavesItAtOne() {
	zombie := s.traitsHeld(traitsGiving{"undead_fortitude", nil})
	dos, after, gone := zombie.Hear(event(status.SaveResult, facts{status.FacetFor: "undead fortitude", status.FacetSave: status.Passed}))
	s.Equal([]status.Do{status.LeaveAt{HP: 1}}, dos, "joins the pending blow")
	s.Empty(gone, "it holds on for the next blow")
	s.Equal([]string{"undead_fortitude"}, heldNames(after))
}

func (s *TraitsSuite) TestUndeadFortitudeFailLeavesTheDamage() {
	zombie := s.traitsHeld(traitsGiving{"undead_fortitude", nil})
	s.Empty(asked(zombie, event(status.SaveResult, facts{status.FacetFor: "undead fortitude", status.FacetSave: status.Failed})))
	s.Empty(asked(zombie, event(status.SaveResult, facts{status.FacetFor: "concentration", status.FacetSave: status.Passed})),
		"another save's pass is not its own")
}

func (s *TraitsSuite) TestUndeadFortitudeNotOnRadiant() {
	zombie := s.traitsHeld(traitsGiving{"undead_fortitude", nil})
	said := zombie.Ask(event(status.DroppedToZero, traitsLethal(status.Yes)))
	s.Require().Len(said, 1)
	s.Equal(effects.DoesNotApply, said[0].State, "any radiant in the blow denies the save")
	s.Empty(asked(zombie, event(status.DroppedToZero, traitsLethal(status.Yes))))
}

func (s *TraitsSuite) TestUndeadFortitudeNotOnACritical() {
	zombie := s.traitsHeld(traitsGiving{"undead_fortitude", nil})
	lethal := traitsLethal(status.No)
	lethal[status.FacetCritical] = status.Yes
	s.Empty(asked(zombie, event(status.DroppedToZero, lethal)))
}

func (s *TraitsSuite) TestUndeadFortitudeNotOnDamageThatLeavesItStanding() {
	zombie := s.traitsHeld(traitsGiving{"undead_fortitude", nil})
	for _, subject := range []effects.Subject{status.Damaged, status.Hurt} {
		f := traitsLethal(status.No)
		f[status.FacetToZero] = status.Yes
		s.Empty(asked(zombie, event(subject, f)), "%s: only dropped_to_zero asks (the old trait rolled on every hit)", subject)
	}
}

// A fact the courier does not supply is never read as "no": the save
// depends, and is not asked.
func (s *TraitsSuite) TestUndeadFortitudeDependsOnMissingFacts() {
	zombie := s.traitsHeld(traitsGiving{"undead_fortitude", nil})
	for _, missing := range []effects.Facet{status.FacetRadiant, status.FacetCritical} {
		f := traitsLethal(status.No)
		delete(f, missing)
		said := zombie.Ask(event(status.DroppedToZero, f))
		s.Require().Len(said, 1, string(missing))
		s.Equal(effects.Depends, said[0].State, string(missing))
		s.Equal(string(missing)+" is missing", said[0].Why)
		s.Empty(asked(zombie, event(status.DroppedToZero, f)), string(missing))
	}
}

func (s *TraitsSuite) TestUndeadFortitudeEndsOnlyWhenEnded() {
	zombie := s.traitsHeld(traitsGiving{"undead_fortitude", nil})
	_, zombie, gone := zombie.Leave(func(st status.Status) bool { return st.Name == "undead_fortitude" }, effects.Ended)
	s.Equal([]effects.Gone{{Status: "undead_fortitude", Why: effects.Ended}}, gone)
	s.Empty(asked(zombie, event(status.DroppedToZero, traitsLethal(status.No))))
}

// --- nimble escape ---

func (s *TraitsSuite) TestNimbleEscapeSavesAndLoads() {
	goblin := given(s.T(), s.game, "nimble_escape", nil)
	data, err := status.ToData(goblin)
	s.Require().NoError(err)
	s.Equal(status.Data{ID: "nimble_escape"}, data)
	loaded, err := s.game.Load(&status.LoadInput{Saved: data})
	s.Require().NoError(err)
	s.Equal(goblin, loaded.Status)
}

// The turn driver reads the trait by name off what the goblin holds; it
// answers nothing on any event.
func (s *TraitsSuite) TestNimbleEscapeIsReadByName() {
	goblin := s.traitsHeld(traitsGiving{"nimble_escape", nil})
	s.Equal([]string{"nimble_escape"}, heldNames(goblin))
	for _, on := range []effects.Subject{status.Sheet, status.Can, status.LeavingReach, status.TurnStart} {
		s.Empty(goblin.Ask(event(on, nil)), string(on))
	}
	other := s.traitsHeld(traitsGiving{"pack_tactics", nil})
	s.NotContains(heldNames(other), "nimble_escape")
}

func (s *TraitsSuite) TestNimbleEscapeTitleAndDetail() {
	goblin := given(s.T(), s.game, "nimble_escape", nil)
	s.Equal("Nimble Escape", goblin.Title)
	s.Equal("Can take the Disengage action as a bonus action on each of its turns.", goblin.Detail)
	s.NotContains(goblin.Detail, "Hide", "the Hide half is not represented")
}

func (s *TraitsSuite) TestNimbleEscapeASecondGivingChangesNothing() {
	goblin := s.traitsHeld(traitsGiving{"nimble_escape", nil})
	dos, after, gone := took(s.T(), goblin, given(s.T(), s.game, "nimble_escape", nil))
	s.Empty(dos)
	s.Empty(gone)
	s.Equal([]string{"nimble_escape"}, heldNames(after))

	_, after, gone = after.Leave(func(st status.Status) bool { return st.Name == "nimble_escape" }, effects.Ended)
	s.Equal([]effects.Gone{{Status: "nimble_escape", Why: effects.Ended}}, gone)
	s.Empty(after)
	_, after, _ = took(s.T(), after, given(s.T(), s.game, "nimble_escape", nil))
	s.Equal([]string{"nimble_escape"}, heldNames(after), "an ended trait can be given again")
}

// The titles the old descriptors displayed.
func (s *TraitsSuite) TestTitles() {
	for id, title := range map[string]string{
		"pack_tactics": "Pack Tactics", "undead_fortitude": "Undead Fortitude",
	} {
		s.Equal(title, given(s.T(), s.game, id, nil).Title, id)
	}
	s.Equal("Poison Immunity", given(s.T(), s.game, "immunity", map[string]any{"type": "poison"}).Title, "titled by the type it was given")
	s.Equal("Fire Vulnerability", given(s.T(), s.game, "vulnerability", map[string]any{"type": "fire"}).Title)
	saved, err := status.ToData(given(s.T(), s.game, "immunity", map[string]any{"type": "radiant"}))
	s.Require().NoError(err)
	loaded, err := s.game.Load(&status.LoadInput{Saved: saved})
	s.Require().NoError(err)
	s.Equal("Radiant Immunity", loaded.Status.Title, "a load gives it again, titled again")
}

// The animated armor's two immunities, asked about a piercing hit, read
// apart: each row names the type it answers.
func (s *TraitsSuite) TestTwoImmunitiesReadApart() {
	armor := s.traitsHeld(traitsImmune(status.Poison), traitsImmune(status.Psychic))
	rows := rowsAt("armor-1", armor, event(status.Damaged, facts{status.FacetType: status.Piercing}))
	s.Require().Len(rows, 2)
	s.Equal("no poison damage", rows[0].Does)
	s.Equal("no psychic damage", rows[1].Does)
	s.Equal("It is piercing damage", rows[0].Why)
	s.NotEqual(rows[0].Title+rows[0].Does+rows[0].Why, rows[1].Title+rows[1].Does+rows[1].Why)
	s.Equal("Poison Immunity", rows[0].Title, "what the row is, without its Does")
	s.Equal("Psychic Immunity", rows[1].Title)

	var titles []string
	for _, row := range status.RulebookGame().View(armor) {
		titles = append(titles, row.Title)
	}
	s.Equal([]string{"Poison Immunity", "Psychic Immunity"}, titles, "the sheet's rows, each copy its own")

	answers := armor.Ask(event(status.Damaged, facts{status.FacetType: status.Piercing}))
	s.Equal("It is piercing damage", status.WhyInWords(answers[1], ""), "to the holder")
	s.Equal("It is piercing damage", status.WhyInWords(answers[1], "Animated Armor"), "and to anyone else: the damage names no one")
}
