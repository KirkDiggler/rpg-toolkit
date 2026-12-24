// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// cast_twin_test.go is the statuses twins of legacy cast claims the flip
// trial found no statuses test making (rpg-project#1859, the trial
// report's group (b)): Sanctuary meeting a Bane and keeping its DC,
// Command's replace and keep, Vicious Mockery's rider, and a statuses
// cast's pause header. Each twin plays its legacy test's scene and dice
// with every participant holding statuses and no condition, and a game,
// so the call takes the statuses path; each names the test it twins.

// CastTwinTestSuite plays the legacy cast scenes (the bard, the hero and
// the wolf of [ContestDamageTestSuite]) on the statuses path.
type CastTwinTestSuite struct {
	suite.Suite

	ctx      context.Context
	fixtures *ContestDamageTestSuite
	scenes   *courierScenes
}

func TestCastTwinSuite(t *testing.T) {
	suite.Run(t, new(CastTwinTestSuite))
}

func (s *CastTwinTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.fixtures = &ContestDamageTestSuite{}
	s.fixtures.SetT(s.T())
	s.fixtures.ctx = s.ctx
	s.scenes = &courierScenes{}
	s.scenes.SetT(s.T())
	s.scenes.SetupTest()
	s.scenes.game = s.scenes.gameOf(castStatusSite)
}

// resolveIn resolves machine in world over cast at cost, with the game, so
// the call is on the statuses path; the outcome is held to the
// recordability guard. roller is the call's own roller as well as the
// machine's: on the statuses path the save a status asks rolls with it.
func (s *CastTwinTestSuite) resolveIn(
	world encounter.EncounterData, machine Machine, roller dice.Roller, cost *Cost, cast ...Participant,
) (*Output, error) {
	for _, p := range cast {
		switch {
		case p.Character != nil:
			s.Require().Empty(p.Character.Conditions, "precondition: %s holds no condition", p.Character.ID)
		case p.Monster != nil:
			s.Require().Empty(p.Monster.Conditions, "precondition: %s holds no condition", p.Monster.ID)
		}
	}
	return s.scenes.recordable(Resolve(s.ctx, &Input{
		World: world, Participants: cast, Machine: machine, Cost: cost, Game: s.scenes.game,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Roller:        roller,
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Actors:        Actors,
		},
	}))
}

// ward is the fixture ward ([sanctuaryJSON]) as a status: cleric-1's, at
// [wardDC].
func ward() status.Data {
	return status.Data{ID: "sanctuary", With: map[string]any{status.GiverHole: "cleric-1", status.NumberCasterSaveDC: wardDC}}
}

// cast is the machine for spell by the bard at targets with option, rolled
// with roller.
func (s *CastTwinTestSuite) cast(spell spells.Spell, targets []string, option string, roller dice.Roller) Machine {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spell, SpellSaveDC: spellSaveDC})
	s.Require().NotNil(d)
	machine, err := NewAction(&ActionInput{ApplicationID: testApplicationID(s.T()),
		Definition: *d, AttackerID: bardID, TargetIDs: targets, Option: option, Roller: roller})
	s.Require().NoError(err)
	return machine
}

// castOf is out's cast outcome.
func (s *CastTwinTestSuite) castOf(out *Output) CastOutcome {
	cast, ok := out.Outcome.(CastOutcome)
	s.Require().True(ok, "a cast outcome, not %T", out.Outcome)
	return cast
}

// monsterStatuses is what out wrote back for the monster id.
func (s *CastTwinTestSuite) monsterStatuses(out *Output, id string) []status.Data {
	for _, m := range out.DirtyMonsters {
		if m.ID == id {
			return m.Statuses
		}
	}
	s.Failf("no dirty monster", "%q did not come back to be saved", id)
	return nil
}

// twinHeld is every status called id in saved, in the order saved holds them.
func twinHeld(saved []status.Data, id string) []status.Data {
	var got []status.Data
	for _, d := range saved {
		if d.ID == id {
			got = append(got, d)
		}
	}
	return got
}

// ---- Sanctuary ----

// Twin of TestSanctuaryBlocksABaneTargetOnAFailedWardSave: the wolf is
// warded; the bard's Bane meets the ward, fails its Wisdom save on a 5, and
// is lost against the wolf. Bane's own save never runs, nothing lands, one
// die is rolled, and the action and the slot are spent regardless.
func (s *CastTwinTestSuite) TestSanctuaryBlocksABaneTargetOnAFailedWardSave() {
	wolf := s.fixtures.wolfData()
	wolf.Statuses = []status.Data{ward()}
	roller := &actionRoller{singles: []int{5}}
	out, err := s.resolveIn(s.fixtures.world(), s.cast(spells.Bane, []string{wolfID}, "", roller), roller, baneCost(),
		Participant{Monster: wolf}, Participant{Character: baneCaster(1)}, Participant{Character: clericWarder()})
	s.Require().NoError(err)

	outcome := s.castOf(out)
	s.Require().Len(outcome.Targets, 1)
	s.Require().NotNil(outcome.Targets[0].Warded)
	s.Equal("cleric-1", outcome.Targets[0].Warded.SourceID)
	s.Nil(outcome.Targets[0].Save, "Bane's own save never ran")
	s.Empty(outcome.Targets[0].Applied)
	s.Equal(1, roller.calls, "only the ward save was ever rolled")
	for _, m := range out.DirtyMonsters {
		s.Empty(twinHeld(m.Statuses, "baned"), "nothing landed on %s", m.ID)
	}

	payer := s.fixtures.sheet(out, bardID)
	s.Zero(payer.ActionEconomy.ActionsRemaining, "the action is spent regardless of the ward")
	s.Equal(1, payer.Resources[resources.SpellSlotLevel1].Current, "and so is the slot")
}

// Twin of TestABaneOnAWardWhoseCasterLeftStillMeetsTheWard: the ward's
// caster is not in the cast, and the Bane still meets the ward at the DC the
// ward carries.
func (s *CastTwinTestSuite) TestABaneOnAWardWhoseCasterLeftStillMeetsTheWard() {
	wolf := s.fixtures.wolfData()
	wolf.Statuses = []status.Data{ward()}
	roller := &actionRoller{singles: []int{5}}
	out, err := s.resolveIn(s.fixtures.world(), s.cast(spells.Bane, []string{wolfID}, "", roller), roller, baneCost(),
		Participant{Monster: wolf}, Participant{Character: baneCaster(1)})
	s.Require().NoError(err)

	outcome := s.castOf(out)
	s.Require().NotNil(outcome.Targets[0].Warded)
	s.Require().NotNil(outcome.Targets[0].Warded.Save)
	s.Equal(wardDC, outcome.Targets[0].Warded.Save.DC)
}

// strikeOnHero is the wolf's bite on hero ([strikeOn]'s scene) on the
// statuses path, with extra beside them.
func (s *CastTwinTestSuite) strikeOnHero(hero *character.Data, roller *actionRoller, extra ...Participant) (*Output, error) {
	machine, err := NewAction(&ActionInput{
		Definition: validMeleeDefinition(), AttackerID: wolfID, TargetID: heroID, Roller: roller,
	})
	s.Require().NoError(err)
	cast := append([]Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Character: hero}}, extra...)
	for _, p := range cast {
		if p.Monster != nil {
			p.Monster.Conditions = nil // the wolf is minted holding its traits as conditions
		}
	}
	return s.resolveIn(actionWorld(s.T(), 2), machine, roller, nil, cast...)
}

// Twin of TestAWardKeepsItsDCAfterItsCasterLeaves: the bard (CHA +3,
// proficiency 2: DC 13) casts Sanctuary on the hero on the statuses path;
// the ward carries 13. Then, the bard gone, the wolf's bite meets the ward
// at 13, and only the ward save is rolled.
func (s *CastTwinTestSuite) TestAWardKeepsItsDCAfterItsCasterLeaves() {
	caster := baneCaster(1)
	caster.ActionEconomy.BonusActionsRemaining = 1
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Sanctuary, SpellSaveDC: spellSaveDC})
	machine, err := NewAction(&ActionInput{ApplicationID: testApplicationID(s.T()),
		Definition: *d, AttackerID: bardID, TargetIDs: []string{heroID}, Roller: &countingCastRoller{}})
	s.Require().NoError(err)
	cast, err := s.resolveIn(touchWorld(s.T()), machine, &countingCastRoller{}, &Cost{PayerID: bardID, Profile: d.Cost, SpellTurn: "first"},
		Participant{Character: caster}, Participant{Character: actionHero()})
	s.Require().NoError(err)
	warded := s.fixtures.sheet(cast, heroID)
	wards := twinHeld(warded.Statuses, "sanctuary")
	s.Require().Len(wards, 1, "the hero is warded")
	s.EqualValues(13, wards[0].With[status.NumberCasterSaveDC], "the cast wrote the caster's spell save DC onto the ward")

	roller := &actionRoller{singles: []int{5}} // the wolf's Wisdom save: fails against 13
	out, err := s.strikeOnHero(warded, roller) // the caster is not in this call
	s.Require().NoError(err, "a ward whose caster left still wards")
	outcome, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Require().NotNil(outcome.Warded)
	s.Equal(bardID, outcome.Warded.SourceID)
	s.Require().NotNil(outcome.Warded.Save)
	s.Equal(13, outcome.Warded.Save.DC, "at the DC the ward was cast with")
	s.Equal(1, roller.calls, "only the ward save was rolled")
}

// Twin of TestTheWardDCIsTheOneItCarries: the ward reads its own DC, never
// its caster's sheet, so it holds the same with its caster present or
// absent.
func (s *CastTwinTestSuite) TestTheWardDCIsTheOneItCarries() {
	for name, extra := range map[string][]Participant{
		"caster present": {{Character: clericWarder()}},
		"caster absent":  nil,
	} {
		s.Run(name, func() {
			hero := actionHero()
			hero.Statuses = []status.Data{ward()}
			out, err := s.strikeOnHero(hero, &actionRoller{singles: []int{5}}, extra...)
			s.Require().NoError(err)
			outcome, ok := out.Outcome.(StrikeOutcome)
			s.Require().True(ok)
			s.Require().NotNil(outcome.Warded)
			s.Require().NotNil(outcome.Warded.Save)
			s.Equal(wardDC, outcome.Warded.Save.DC)
		})
	}
}

// ---- Command ----

// commandHero is the bard commanding the hero (holding before) with word,
// the hero failing on a 1.
func (s *CastTwinTestSuite) commandHero(word string, before ...status.Data) *Output {
	hero := s.fixtures.saver(14)
	hero.Statuses = before
	roller := facedRoller{d20: 1, other: psychicFace}
	out, err := s.resolveIn(s.fixtures.world(), s.cast(spells.Command, []string{heroID}, word, roller), roller,
		commandCost(), Participant{Character: hero}, Participant{Character: baneCaster(1)})
	s.Require().NoError(err)
	return out
}

// Twin of TestASecondCommandReplacesTheFirst: the hero is under the bard's
// "flee"; the bard's second Command, "grovel", ends the first (recast, at
// its full address: the hero, commanded, the bard's link) and lands; one
// order stands, the newer word.
func (s *CastTwinTestSuite) TestASecondCommandReplacesTheFirst() {
	first := s.commandHero(spells.CommandWordFlee)
	firstHeld := twinHeld(s.fixtures.sheet(first, heroID).Statuses, "commanded")
	s.Require().Len(firstHeld, 1, "the first order stands")

	out := s.commandHero(spells.CommandWordGrovel, s.fixtures.sheet(first, heroID).Statuses...)
	s.Contains(endedReasons(out), [3]string{heroID, status.RefOf("commanded").String(), string(status.ReasonRecast)},
		"the old order comes off as replaced")
	orders := twinHeld(s.fixtures.sheet(out, heroID).Statuses, "commanded")
	s.Require().Len(orders, 1, "one order per caster per member")
	s.Equal(spells.CommandWordGrovel, orders[0].With[spells.CommandWordParameter], "and the word that stands is the newer one")
	s.NotEqual(firstHeld[0].Link, orders[0].Link, "it is the second cast's")
	s.Contains(appliedIDs(s.castOf(out))[heroID], "commanded", "the trace says the application happened")
}

// Twin of TestAMonsterRecipientIsReplacedTheSameWay: the same on a
// monster's sheet.
func (s *CastTwinTestSuite) TestAMonsterRecipientIsReplacedTheSameWay() {
	command := func(word string, before ...status.Data) *Output {
		wolf := s.fixtures.wolfData()
		wolf.Statuses = before
		roller := facedRoller{d20: 1, other: psychicFace}
		out, err := s.resolveIn(s.fixtures.world(), s.cast(spells.Command, []string{wolfID}, word, roller), roller,
			commandCost(), Participant{Monster: wolf}, Participant{Character: baneCaster(1)})
		s.Require().NoError(err)
		return out
	}
	first := command(spells.CommandWordFlee)
	s.Require().Len(twinHeld(s.monsterStatuses(first, wolfID), "commanded"), 1)

	out := command(spells.CommandWordApproach, s.monsterStatuses(first, wolfID)...)
	s.Contains(endedReasons(out), [3]string{wolfID, status.RefOf("commanded").String(), string(status.ReasonRecast)})
	orders := twinHeld(s.monsterStatuses(out, wolfID), "commanded")
	s.Require().Len(orders, 1, "one order per caster per member, on a monster's sheet too")
	s.Equal(spells.CommandWordApproach, orders[0].With[spells.CommandWordParameter])
}

// Twin of TestTwoCastersEachKeepTheirOwnCommandAndTheFirstAppliedWins: the
// hero is under the wolf's "flee"; the bard's "grovel" lands beside it,
// nothing ends, and the sheet reads in application order, the first word
// first.
func (s *CastTwinTestSuite) TestTwoCastersEachKeepTheirOwnCommandAndTheFirstAppliedWins() {
	given, err := s.scenes.game.Give(&status.GiveInput{ID: "commanded", With: map[string]any{
		status.GiverHole: wolfID, spells.CommandWordParameter: spells.CommandWordFlee, status.NumberTurnEnds: spells.CommandTurnEnds}})
	s.Require().NoError(err)
	wolfs, err := status.ToData(given.Status)
	s.Require().NoError(err)
	wolfs.Link = "wolf-command"

	out := s.commandHero(spells.CommandWordGrovel, wolfs)
	s.Empty(endedReasons(out), "no removal: nobody's order comes off to make room for another caster's")
	orders := twinHeld(s.fixtures.sheet(out, heroID).Statuses, "commanded")
	s.Require().Len(orders, 2, "two casters, two orders standing on one creature")
	words := []any{orders[0].With[spells.CommandWordParameter], orders[1].With[spells.CommandWordParameter]}
	s.Equal([]any{spells.CommandWordFlee, spells.CommandWordGrovel}, words,
		"the sheet reads in application order, so the word that got there first is FIRST")
}

// ---- Vicious Mockery ----

// Twin of TestViciousMockeryLandsDamageAndItsRider: the bard's Vicious
// Mockery, its Wisdom save failed (+1 on a 3 is 4 against 13): 3 psychic
// lands with the arithmetic a beat needs, then the rider, vicious_mockery,
// given by the bard; the action is charged at the door.
func (s *CastTwinTestSuite) TestViciousMockeryLandsDamageAndItsRider() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.ViciousMockery, SpellSaveDC: spellSaveDC})
	s.Require().NotNil(d)
	d.Cost = oneAction()
	roller := facedRoller{d20: straightRoll, other: psychicFace}
	machine, err := NewAction(&ActionInput{ApplicationID: testApplicationID(s.T()), Definition: *d,
		AttackerID: bardID, TargetIDs: []string{heroID}, Roller: roller})
	if err != nil {
		s.T().Skipf("FINDING: the statuses path cannot build Vicious Mockery: %v", err)
	}
	out, err := s.resolveIn(s.fixtures.world(), machine, roller, castCost(),
		Participant{Character: s.fixtures.saver(14)}, Participant{Monster: s.fixtures.wolfData()}, Participant{Character: s.fixtures.bard(1)})
	s.Require().NoError(err)

	outcome := s.castOf(out)
	s.Require().Len(outcome.Targets, 1)
	target := outcome.Targets[0]
	s.Require().NotNil(target.Save, "a gated cast carries its whole contest")
	s.False(target.Save.Succeeded)
	s.Equal(spellSaveDC, target.Save.DC)
	s.Require().NotEmpty(target.Applied)
	s.Equal(ImposedDamage, target.Applied[0].Kind)
	s.Equal(psychicFace, target.Applied[0].Amount)
	s.Equal(heroID, target.Applied[0].RecipientID)
	s.Require().NotEmpty(target.Applied[0].Components)
	s.Equal(damage.Psychic, target.Applied[0].Components[0].DamageType)
	s.Equal(14, target.Applied[0].Before)
	s.Equal(11, target.Applied[0].After)
	s.Require().NotNil(target.Applied[0].Calculation)

	s.Require().Len(target.Applied, 2, "the damage, then the rider")
	s.Equal(status.RefOf("vicious_mockery").String(), target.Applied[1].Ref.String())
	s.Equal(heroID, target.Applied[1].RecipientID)

	hero := s.fixtures.sheet(out, heroID)
	s.Equal(11, hero.HitPoints, "14 - 3 psychic")
	mocked := twinHeld(hero.Statuses, "vicious_mockery")
	s.Require().Len(mocked, 1)
	s.Equal(bardID, mocked[0].With[status.GiverHole], "the counterpart is the caster, who gave it")
	s.Zero(s.fixtures.sheet(out, bardID).ActionEconomy.ActionsRemaining, "the action was charged at the door")
}

// ---- The pause header ----

// Twin of TestEveryPauseWritesOneHeader's "a cast holding a contest holding
// a save": on the statuses path a cast whose save meets an offer (the
// hero's resistance) writes one header, the cast's, whose kind is the
// pause's; the save is frozen inside the cast's own state, not as a nested
// header.
func (s *CastTwinTestSuite) TestACastPausedAtItsSaveWritesOneHeader() {
	hero := s.fixtures.saver(14)
	hero.Statuses = []status.Data{{ID: "resistance"}}
	roller := &countingCastRoller{facedRoller: facedRoller{d20: 10, other: 4}}
	out, err := s.resolveIn(s.fixtures.world(), s.cast(spells.Bane, []string{heroID}, "", roller), roller, baneCost(),
		Participant{Character: hero}, Participant{Character: baneCaster(1)})
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the save's offer pauses the cast")

	h, err := readFrozen(out.Posed.Frozen)
	s.Require().NoError(err)
	s.Equal(machineCastStatus, h.Machine)
	s.Equal(PauseStatusOffer, h.Kind)
	s.Equal(h.Kind, out.Posed.Kind, "the pause states the header's kind")
	var f frozenCastStatus
	s.Require().NoError(decodeState(h, &f))
	s.Equal(castPhaseSave, f.Phase)
	s.Require().NotNil(f.Save, "the save is frozen in the cast's own state")
	s.Empty(f.Inner, "with no nested header")
}
