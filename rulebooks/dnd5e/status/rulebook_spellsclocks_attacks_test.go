// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The attack-roll spells: blade ward, true strike, vicious mockery and
// guiding bolt.

// spellsclocksWeaponHit is a weapon attack's damage of kind, as its target
// hears it.
func spellsclocksWeaponHit(kind status.DamageType) facts {
	return facts{status.FacetWeapon: status.Yes, status.FacetBy: status.ByAttackRoll, status.FacetType: kind}
}

// taken is what the holder takes of amount, given what held says to the
// damage f describes.
func (s *SpellsclocksSuite) taken(held status.Held, amount int, f facts) int {
	return status.Taken(amount, asked(held, event(status.Damaged, f)))
}

// Ports BladeWard TestAWardedCasterTakesHalfFromAWeaponSwing.
func (s *SpellsclocksSuite) TestBladeWardHalvesAWeaponSwing() {
	ward := s.bladeWard()
	s.Equal(4, s.taken(ward, 9, spellsclocksWeaponHit(status.Slashing)), "9 slashing lands as 4")
	answers := ward.Ask(event(status.Damaged, spellsclocksWeaponHit(status.Slashing)))
	s.Require().Len(answers, 1)
	s.Equal(refs.Conditions.BladeWard().ID, answers[0].Status)
	s.Equal(effects.Applies, answers[0].State)
}

// Ports BladeWard TestItLeavesSavingThrowDamageAlone and
// TestTheFrameDecidesNotTheComponentStamp: how the damage arrived decides.
func (s *SpellsclocksSuite) TestBladeWardReadsHowTheDamageArrived() {
	ward := s.bladeWard()
	save := facts{status.FacetBy: status.BySave, status.FacetType: status.Slashing}
	s.Equal(9, s.taken(ward, 9, save), "a save's slashing, weapon unknown, is not a weapon attack")
	s.Equal(effects.DoesNotApply, ward.Ask(event(status.Damaged, save))[0].State)

	save[status.FacetWeapon] = status.Yes
	s.Equal(9, s.taken(ward, 9, save), "a weapon's damage by a save is not a weapon attack")
	s.Equal(4, s.taken(ward, 9, spellsclocksWeaponHit(status.Slashing)), "a weapon's damage by an attack roll is")
}

// Ports BladeWard TestItLeavesASpellAttackAlone.
func (s *SpellsclocksSuite) TestBladeWardLeavesASpellAttackAlone() {
	ward := s.bladeWard()
	spell := facts{status.FacetWeapon: status.No, status.FacetBy: status.ByAttackRoll, status.FacetType: status.Bludgeoning}
	s.Equal(9, s.taken(ward, 9, spell))
}

// Ports BladeWard TestAnUnknownWeaponPoolFailsTheFold: an unknown weapon
// fact depends, names the fact, and is never fired (the courier refuses
// the firing, C5).
func (s *SpellsclocksSuite) TestBladeWardDependsOnAnUnknownWeapon() {
	ward := s.bladeWard()
	unknown := facts{status.FacetBy: status.ByAttackRoll, status.FacetType: status.Slashing}
	answers := ward.Ask(event(status.Damaged, unknown))
	s.Require().Len(answers, 1)
	s.Equal(effects.Depends, answers[0].State)
	s.Equal("weapon is missing", answers[0].Why)
	s.Equal(9, s.taken(ward, 9, unknown))
}

// Ports BladeWard TestItLeavesNonPhysicalWeaponDamageAlone and
// TestItWardsEveryPhysicalType.
func (s *SpellsclocksSuite) TestBladeWardWardsOnlyPhysicalTypes() {
	ward := s.bladeWard()
	for _, kind := range []status.DamageType{status.Slashing, status.Piercing, status.Bludgeoning} {
		s.Equal(4, s.taken(ward, 9, spellsclocksWeaponHit(kind)), string(kind))
	}
	s.Equal(9, s.taken(ward, 9, spellsclocksWeaponHit(status.Fire)), "not fire")
}

// Ports BladeWard TestItLeavesSomebodyElsesDamageAlone: the ward reads
// the damage its holder takes, not the damage its holder deals.
func (s *SpellsclocksSuite) TestBladeWardLeavesDamageItsHolderDeals() {
	ward := s.bladeWard()
	s.Empty(asked(ward, event(status.Damage, spellsclocksWeaponHit(status.Slashing))))
}

// Ports BladeWard TestItSurvivesTheTurnItWasTracedOn.
func (s *SpellsclocksSuite) TestBladeWardSurvivesTheTurnItWasTracedOn() {
	ward := s.bladeWard()

	_, ward, gone := s.hear(ward, status.TurnEnd, nil)
	s.Empty(gone, "the casting turn's own end does not spend the ward")
	s.Equal(4, s.taken(ward, 9, spellsclocksWeaponHit(status.Slashing)), "still warding")

	_, ward, gone = s.hear(ward, status.TurnEnd, nil)
	s.Equal([]effects.Gone{{Status: refs.Conditions.BladeWard().ID, Why: effects.Emptied}}, gone,
		"the end of the caster's next turn ends it")
	s.Equal(9, s.taken(ward, 9, spellsclocksWeaponHit(status.Slashing)), "and the swing lands whole")
}

// Ports BladeWard TestSomebodyElsesTurnEndDoesNotSpendIt.
func (s *SpellsclocksSuite) TestBladeWardIgnoresOthersTurnEnds() {
	ward := s.bladeWard()
	for range 5 {
		_, ward, _ = s.hear(ward, status.OtherTurnEnd, facts{status.FacetWhose: "skeleton-1"})
	}
	s.Equal(2, s.left(ward, "turns"))
}

// Ports BladeWard TestCombatEndTakesIt.
func (s *SpellsclocksSuite) TestBladeWardEndsWithTheFight() {
	_, held, gone := s.hear(s.bladeWard(), status.FightEnd, nil)
	s.Empty(held)
	s.Equal([]effects.Gone{{Status: refs.Conditions.BladeWard().ID, Why: status.ReasonFightEnded}}, gone)
}

// Ports BladeWard TestItPersistsTheExactWireShape and
// TestTheFactoryBuildsItFromContentParameters.
func (s *SpellsclocksSuite) TestBladeWardSavesItsCount() {
	data, err := status.ToData(s.bladeWard()[0])
	s.Require().NoError(err)
	s.Equal(status.Data{ID: "blade_ward", With: map[string]any{status.NumberTurnEnds: 2}, Have: map[string]int{"turns": 2}}, data)
}

// Ports BladeWard TestAHandAuthoredBlobKeepsItsRemainingCount: judged by
// when the ward ends.
func (s *SpellsclocksSuite) TestBladeWardLoadedWithOneLeftEndsAtTheNextTurnEnd() {
	loaded, err := s.game.Load(&status.LoadInput{Saved: status.Data{ID: "blade_ward", With: map[string]any{status.NumberTurnEnds: 2}, Have: map[string]int{"turns": 1}}})
	s.Require().NoError(err)
	_, _, gone := s.hear(status.Held{loaded.Status}, status.TurnEnd, nil)
	s.Equal([]effects.Gone{{Status: "blade_ward", Why: effects.Emptied}}, gone)
}

// bladeWard is the caster holding blade ward for the content's two turn
// ends.
func (s *SpellsclocksSuite) bladeWard() status.Held {
	return s.hold(refs.Conditions.BladeWard().ID, map[string]any{status.NumberTurnEnds: 2})
}

// The ward lasts the turn ends it is given with: three given, it ends at
// the third.
func (s *SpellsclocksSuite) TestBladeWardLastsTheGivenTurnEnds() {
	ward := s.hold(refs.Conditions.BladeWard().ID, map[string]any{status.NumberTurnEnds: 3})
	var gone []effects.Gone
	for range 2 {
		_, ward, gone = s.hear(ward, status.TurnEnd, nil)
		s.Require().Empty(gone)
	}
	_, _, gone = s.hear(ward, status.TurnEnd, nil)
	s.Equal([]effects.Gone{{Status: "blade_ward", Why: effects.Emptied}}, gone)
	_, err := s.game.Give(&status.GiveInput{ID: "blade_ward"})
	s.EqualError(err, `blade_ward: resource "turns" is sized by "turn_ends", and nothing whole was given for it`)
}

// trueStrike is the caster holding true strike against goblin-1.
func (s *SpellsclocksSuite) trueStrike() status.Held {
	return s.hold(refs.Conditions.TrueStrike().ID, map[string]any{"target": "goblin-1", status.NumberTurnEnds: 2})
}

// Ports TrueStrike TestItAppendsAdvantageAgainstTheNamedTarget.
func (s *SpellsclocksSuite) TestTrueStrikeGivesAdvantageAgainstItsTargetOnce() {
	dos, held, gone := s.hear(s.trueStrike(), status.Attack, facts{status.FacetTarget: "goblin-1"})
	s.Equal(status.ModeAdvantage, rollMode(dos))
	s.Empty(held, "one attack, then gone")
	s.Equal([]effects.Gone{{Status: refs.Conditions.TrueStrike().ID, Why: effects.Emptied}}, gone)
}

// Ports TrueStrike TestItAppendsNothingAgainstAnybodyElse.
func (s *SpellsclocksSuite) TestTrueStrikeLeavesAnAttackOnAnybodyElse() {
	dos, held, gone := s.hear(s.trueStrike(), status.Attack, facts{status.FacetTarget: "orc-2"})
	s.Empty(dos)
	s.Empty(gone)
	s.Equal(1, s.left(held, "uses"), "an attack elsewhere does not spend it")
}

// The old attack rule's unknown target depends.
func (s *SpellsclocksSuite) TestTrueStrikeDependsOnAnUnknownTarget() {
	answers := s.trueStrike().Ask(event(status.Attack, nil))
	s.Require().Len(answers, 1)
	s.Equal(effects.Depends, answers[0].State)
	s.Equal("target is missing", answers[0].Why)
}

// In place of TrueStrike TestSomebodyElsesAttackIsUntouched (see the
// ledger): another creature attacked, which the caster may hear, does
// nothing.
func (s *SpellsclocksSuite) TestTrueStrikeIgnoresSomebodyElsesAttack() {
	dos, held, gone := s.hear(s.trueStrike(), status.OtherAttacked, facts{status.FacetTarget: "goblin-1", status.FacetAttacker: "fighter-2"})
	s.Empty(dos)
	s.Empty(gone)
	s.Equal(1, s.left(held, "uses"))
}

// True strike counts its caster's own turn ends (rpg-project#1932, blade
// ward's shape): given with two, the casting turn's end is the first and
// the end of the caster's next turn ends it. Another's turn end counts
// nothing (the old TestSomebodyElsesTurnEndDoesNothingEither).
func (s *SpellsclocksSuite) TestTrueStrikeEndsAtTheCastersNextTurnEnd() {
	held := s.trueStrike()
	_, held, gone := s.hear(held, status.OtherTurnEnd, facts{status.FacetWhose: "goblin-1"})
	s.Empty(gone)
	_, held, gone = s.hear(held, status.TurnEnd, nil)
	s.Empty(gone, "the casting turn's end")
	s.Equal(status.ModeAdvantage, rollMode(asked(held, event(status.Attack, facts{status.FacetTarget: "goblin-1"}))), "still good on the next turn")
	_, held, gone = s.hear(held, status.TurnEnd, nil)
	s.Empty(held)
	s.Equal([]effects.Gone{{Status: refs.Conditions.TrueStrike().ID, Why: status.ReasonExpired}}, gone, "the end of the caster's next turn")
	_, err := s.game.Give(&status.GiveInput{ID: refs.Conditions.TrueStrike().ID, With: map[string]any{"target": "goblin-1"}})
	s.ErrorContains(err, `"turn_ends"`, "a giving without its turn ends is refused")
}

// A caster outside a fight takes no turns, so true strike starts a
// one-round count as it is taken, which the host starts only for a holder
// outside a fight; its lapse ends it, expired. A lapse of another count
// does nothing.
func (s *SpellsclocksSuite) TestTrueStrikeOutsideAFightGoesAfterARound() {
	dos, held, gone := took(s.T(), nil, given(s.T(), s.game, refs.Conditions.TrueStrike().ID, map[string]any{"target": "goblin-1", status.NumberTurnEnds: 2}))
	s.Empty(gone)
	s.Contains(dos, status.Count{Name: "outside a fight", Rounds: 1, OutsideFight: true})
	_, held, gone = s.hear(held, status.Lapsed, facts{status.FacetCount: "rage", status.FacetHalved: status.No})
	s.Empty(gone)
	_, held, gone = s.hear(held, status.Lapsed, facts{status.FacetCount: "outside a fight", status.FacetHalved: status.No})
	s.Empty(held)
	s.Equal([]effects.Gone{{Status: refs.Conditions.TrueStrike().ID, Why: status.ReasonExpired}}, gone)
}

// True strike's length is its concentration: ending the casting's link
// ends it.
func (s *SpellsclocksSuite) TestTrueStrikeEndsWithItsLink() {
	held := s.trueStrike()
	held[0].Link = "true strike#1"
	_, after, gone := held.Leave(func(st status.Status) bool { return st.Link == "true strike#1" }, effects.Ended)
	s.Empty(after)
	s.Equal([]effects.Gone{{Status: refs.Conditions.TrueStrike().ID, Link: "true strike#1", Why: effects.Ended}}, gone)
}

// Ports TrueStrike TestItEndsWithTheFight.
func (s *SpellsclocksSuite) TestTrueStrikeEndsWithTheFight() {
	_, held, gone := s.hear(s.trueStrike(), status.FightEnd, nil)
	s.Empty(held)
	s.Equal([]effects.Gone{{Status: refs.Conditions.TrueStrike().ID, Why: status.ReasonFightEnded}}, gone)
}

// Ports TrueStrike TestItRoundTripsThroughJSON.
func (s *SpellsclocksSuite) TestTrueStrikeRoundTrips() {
	held := s.reload(s.trueStrike())
	s.Equal(map[string]any{"target": "goblin-1", status.NumberTurnEnds: 2}, held[0].Given)
	s.Equal(status.ModeAdvantage, rollMode(asked(held, event(status.Attack, facts{status.FacetTarget: "goblin-1"}))))
	s.Empty(asked(held, event(status.Attack, facts{status.FacetTarget: "orc-2"})))
}

// Ports TrueStrike TestTheFactoryRefusesACastWithNoTarget and
// TestTheFactoryBuildsItFromItsCounterpartKey.
func (s *SpellsclocksSuite) TestTrueStrikeIsGivenWithItsTarget() {
	_, err := s.game.Give(&status.GiveInput{ID: refs.Conditions.TrueStrike().ID})
	s.EqualError(err, `true_strike: nothing given for "$target"`)
	s.Equal(map[string]any{"target": "goblin-1", status.NumberTurnEnds: 2}, s.trueStrike()[0].Given)
}

// mocked is the creature vicious mockery landed on, from bard-1.
func (s *SpellsclocksSuite) mocked() status.Held {
	return s.hold(refs.Conditions.ViciousMockery().ID, map[string]any{"giver": "bard-1"})
}

// Ports ViciousMockery TestItImposesDisadvantageOnExactlyOneAttackRoll.
func (s *SpellsclocksSuite) TestViciousMockeryImposesDisadvantageOnce() {
	dos, held, gone := s.hear(s.mocked(), status.Attack, facts{status.FacetTarget: "fighter-1"})
	s.Equal(status.ModeDisadvantage, rollMode(dos))
	s.Equal([]effects.Gone{{Status: refs.Conditions.ViciousMockery().ID, Why: effects.Emptied}}, gone)
	s.Empty(asked(held, event(status.Attack, nil)), "the next roll is untouched")
}

// Ports ViciousMockery TestSomebodyElsesAttackIsUntouched: an attack on
// the mocked creature is not its own.
func (s *SpellsclocksSuite) TestViciousMockeryLeavesAttacksOnItsHolder() {
	dos, held, gone := s.hear(s.mocked(), status.Attacked, nil)
	s.Empty(dos)
	s.Empty(gone)
	s.Equal(1, s.left(held, "uses"))
}

// Ports ViciousMockery TestItEndsAtTheMockedCreaturesNextTurnEnd and
// TestTheBardsOwnTurnEndDoesNotEndIt.
func (s *SpellsclocksSuite) TestViciousMockeryEndsAtItsHoldersTurnEnd() {
	_, held, gone := s.hear(s.mocked(), status.OtherTurnEnd, facts{status.FacetWhose: "bard-1"})
	s.Empty(gone, "the bard's turn end does not end it")
	_, held, gone = s.hear(held, status.TurnEnd, nil)
	s.Empty(held)
	s.Equal([]effects.Gone{{Status: refs.Conditions.ViciousMockery().ID, Why: status.ReasonExpired}}, gone)
}

// Ports ViciousMockery TestItEndsWithTheFight.
func (s *SpellsclocksSuite) TestViciousMockeryEndsWithTheFight() {
	_, _, gone := s.hear(s.mocked(), status.FightEnd, nil)
	s.Equal([]effects.Gone{{Status: refs.Conditions.ViciousMockery().ID, Why: status.ReasonFightEnded}}, gone)
}

// Ports ViciousMockery TestItRoundTripsThroughJSON,
// TestItsSourceIsTheSpellAndItsSourceIDIsTheBard and
// TestTheFactoryBuildsItFromItsCounterpartKey: the bard rides in Given.
func (s *SpellsclocksSuite) TestViciousMockeryRoundTripsWithItsBard() {
	held := s.reload(s.mocked())
	s.Equal(map[string]any{"giver": "bard-1"}, held[0].Given)
	s.Equal(status.ModeDisadvantage, rollMode(asked(held, event(status.Attack, nil))))
}

// lit is a creature holding cleric-1's guiding bolt.
func (s *SpellsclocksSuite) lit() status.Held {
	return s.hold(refs.Conditions.GuidingBolt().ID, map[string]any{"giver": "cleric-1"})
}

// Ports TestGuidingBoltTargetConsumesOnceForAnyAttacker: asking (the old
// chain's assembly) spends nothing; the attack firing spends it.
func (s *SpellsclocksSuite) TestGuidingBoltSpendsOnceForAnyAttacker() {
	held := s.lit()
	s.Empty(asked(held, event(status.OtherAttacked, facts{status.FacetTarget: "other"})), "an attack on someone else")

	answers := held.Ask(event(status.Attacked, facts{status.FacetAttacker: "ally"}))
	s.Require().Len(answers, 1)
	s.Equal(effects.Applies, answers[0].State)
	s.Equal([]status.Do{status.Mode{Toward: status.ModeAdvantage}}, answers[0].Do)
	s.Equal(1, s.left(held, "uses"), "asking is not attacking")

	dos, held, gone := s.hear(held, status.Attacked, facts{status.FacetAttacker: "ally"})
	s.Equal(status.ModeAdvantage, rollMode(dos))
	s.Empty(gone, "attacked is still pending: a ward may stop the attack")
	s.Equal(1, s.left(held, "uses"))
	_, held, gone = s.hear(held, status.AttackProceeds, facts{status.FacetAttacker: "ally"})
	s.Equal([]effects.Gone{{Status: refs.Conditions.GuidingBolt().ID, Why: effects.Emptied}}, gone, "spent once the attack proceeds")
	s.Empty(asked(held, event(status.Attacked, nil)))
}

// An attack a sanctuary save stops never proceeds, so the target never
// hears attack_proceeds and the glow is kept for the next attack.
func (s *SpellsclocksSuite) TestGuidingBoltIsKeptByAStoppedAttack() {
	held := s.lit()
	_, held, gone := s.hear(held, status.Attacked, facts{status.FacetAttacker: "goblin-1"})
	s.Empty(gone)
	// the ward's save fails and the attack is lost: no attack_proceeds.
	dos, held, _ := s.hear(held, status.Attacked, facts{status.FacetAttacker: "ally"})
	s.Equal(status.ModeAdvantage, rollMode(dos), "the next attack still has advantage")
	_, held, gone = s.hear(held, status.AttackProceeds, facts{status.FacetAttacker: "ally"})
	s.Empty(held)
	s.Len(gone, 1)
}

// Ports TestGuidingBoltCasterClockSurvivesReload: the clock is the
// caster's turn ends, and survives a reload.
func (s *SpellsclocksSuite) TestGuidingBoltCountsTheCastersTurnEnds() {
	held := s.lit()
	_, held, _ = s.hear(held, status.TurnEnd, nil)
	s.Equal(2, s.left(held, "turns"), "the lit creature's own turn end")
	_, held, _ = s.hear(held, status.OtherTurnEnd, facts{status.FacetWhose: "fighter-1"})
	s.Equal(2, s.left(held, "turns"), "someone else's")
	_, held, _ = s.hear(held, status.OtherTurnEnd, facts{status.FacetWhose: "cleric-1"})
	s.Equal(1, s.left(held, "turns"), "the caster's")

	held = s.reload(held)
	s.Equal(1, s.left(held, "turns"))
	_, held, gone := s.hear(held, status.OtherTurnEnd, facts{status.FacetWhose: "cleric-1"})
	s.Empty(held)
	s.Equal([]effects.Gone{{Status: refs.Conditions.GuidingBolt().ID, Why: effects.Emptied}}, gone)
}

// Two casters' bolts stand side by side (the old address names the
// caster), and one attack spends both, as each old instance spent itself.
func (s *SpellsclocksSuite) TestGuidingBoltFromTwoCastersStacks() {
	_, held, _ := took(s.T(), s.lit(), given(s.T(), s.game, refs.Conditions.GuidingBolt().ID, map[string]any{"giver": "cleric-2"}))
	var givers []any
	for _, st := range held {
		givers = append(givers, st.Given["giver"])
	}
	s.Equal([]any{"cleric-1", "cleric-2"}, givers)
	_, held, gone := s.hear(held, status.Attacked, nil)
	s.Empty(gone)
	_, held, gone = s.hear(held, status.AttackProceeds, nil)
	s.Empty(held)
	bolt := effects.Gone{Status: refs.Conditions.GuidingBolt().ID, Why: effects.Emptied}
	s.Equal([]effects.Gone{bolt, bolt}, gone)
}

// Two casters' copies both stand (rpg-project#1932). Two Blade Wards
// overlap: one halves, never both. Two True Strikes stack: each against
// its own target, each spent on its own attack. Two Vicious Mockeries
// overlap: the first given puts disadvantage on the next attack and is
// spent; the second then waits for the attack after, until its own clock.
func (s *SpellsclocksSuite) TestTwoCastersCopiesBothStand() {
	ward := s.bladeWard()
	_, wards, gone := took(s.T(), ward, given(s.T(), s.game, "blade_ward", map[string]any{status.NumberTurnEnds: 2}))
	s.Empty(gone, "a second ward ends nothing")
	s.Len(wards, 2)
	s.Equal(5, s.taken(wards, 10, spellsclocksWeaponHit(status.Slashing)), "halved once, not quartered")

	strikes := s.trueStrike()
	_, strikes, gone = took(s.T(), strikes, given(s.T(), s.game, refs.Conditions.TrueStrike().ID, map[string]any{"target": "orc-2", status.NumberTurnEnds: 2}))
	s.Empty(gone)
	dos, strikes, gone := s.hear(strikes, status.Attack, facts{status.FacetTarget: "orc-2"})
	s.Equal(status.ModeAdvantage, rollMode(dos))
	s.Equal([]effects.Gone{{Status: refs.Conditions.TrueStrike().ID, Why: effects.Emptied}}, gone, "the orc's is spent")
	dos, strikes, _ = s.hear(strikes, status.Attack, facts{status.FacetTarget: "goblin-1"})
	s.Equal(status.ModeAdvantage, rollMode(dos), "the goblin's still stood")
	s.Empty(strikes)

	mocked := s.hold(refs.Conditions.ViciousMockery().ID, map[string]any{"giver": "bard-1"})
	_, mocked, gone = took(s.T(), mocked, given(s.T(), s.game, refs.Conditions.ViciousMockery().ID, map[string]any{"giver": "bard-2"}))
	s.Empty(gone)
	dos, mocked, gone = s.hear(mocked, status.Attack, nil)
	s.Equal([]status.Do{status.Mode{Toward: status.ModeDisadvantage}}, dos, "one disadvantage, not two")
	s.Len(gone, 1, "the first given is spent")
	dos, mocked, _ = s.hear(mocked, status.Attack, nil)
	s.Equal(status.ModeDisadvantage, rollMode(dos), "the second on the attack after")
	s.Empty(mocked)
}
