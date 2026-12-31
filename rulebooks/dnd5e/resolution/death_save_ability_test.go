// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// abilitySite is seenSite with two more statuses (rpg-project#1994):
//
//	quick_if_no_ability  advantage on its holder's save when the save
//	                     names no ability ([status.NoAbility])
//	dex_shake            asks its holder a Dexterity save at each turn
//	                     end, its giver the save's source
//
// The rulebook's own dodging and danger_sense are held by id.
var abilitySite = strings.Replace(seenSite, `"marker": {"again": "stack"},`, `"marker": {"again": "stack"},
  "quick_if_no_ability": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"ability": ["none"]}], "do": [{"kind": "mode", "toward": "advantage"}]}]},
  "dex_shake": {"again": "replace", "effects": [
    {"name": "shake", "on": ["turn_end"], "do": [{"kind": "save", "to": "holder", "ability": "dex", "dc": 10, "for": "shake"}]}]},`, 1)

var (
	dodgingHeld     = status.Data{ID: "dodging"}
	dangerSenseHeld = status.Data{ID: "danger_sense"}
)

// TestADyingCreatureHoldingDodgingMakesADeathSave: dodging advantages
// Dexterity saves ({ability: dex}). A death save names no ability
// ([status.NoAbility]), so dodging does not apply to it, and the death
// save resolves: the 3 stands. Before the death save named it, the
// missing ability made dodging depend and the courier refused the death
// save ("dodging cannot answer \"save\": ability is missing").
func (s *SaveSeenTestSuite) TestADyingCreatureHoldingDodgingMakesADeathSave() {
	s.game = s.gameOf(abilitySite)
	out, err := s.deathSaveHolding(dodgingHeld)
	s.Require().NoError(err)
	s.Equal(character.DeathSaveOutcomeFailure, out.Result.Outcome, "no advantage: the 3 stands")
}

// TestADyingCreatureHoldingRagingMakesADeathSave: raging gives advantage
// on Strength checks and saves ({ability: str}), so it reads a save's
// ability as dodging does. A death save names no ability, so raging does
// not apply, and the death save resolves: the 3 stands. Before the death
// save named it, the courier refused the death save ("raging cannot answer
// \"save\": ability is missing"). Raging ends when its holder drops to 0,
// so a dying creature rarely holds it; the resolution call is what this
// holds.
func (s *SaveSeenTestSuite) TestADyingCreatureHoldingRagingMakesADeathSave() {
	s.game = s.gameOf(abilitySite)
	out, err := s.deathSaveHolding(status.Data{ID: "raging", With: map[string]any{"damage_bonus": 2}})
	s.Require().NoError(err)
	s.Equal(character.DeathSaveOutcomeFailure, out.Result.Outcome, "no advantage: the 3 stands")
}

// TestADyingCreatureHoldingDangerSenseMakesADeathSave is a content guard,
// not proof of the NoAbility fix: the rulebook's real Danger Sense
// ({ability: dex, seen: yes}) never applies to a death save. It passes
// without the NoAbility fact, since seen no already refuses it; it fails
// if Danger Sense's When or a death save's facts drift so that the two
// meet.
func (s *SaveSeenTestSuite) TestADyingCreatureHoldingDangerSenseMakesADeathSave() {
	s.game = s.gameOf(abilitySite)
	out, err := s.deathSaveHolding(dangerSenseHeld)
	s.Require().NoError(err)
	s.Equal(character.DeathSaveOutcomeFailure, out.Result.Outcome, "no advantage: the 3 stands")
}

// TestAStatusNamingNoAbilityFiresOnADeathSaveAndNotOnADexteritySave: a
// When naming no ability is met by a death save (advantage keeps the 17)
// and refused by a Dexterity save (the contest's 3 stands).
func (s *SaveSeenTestSuite) TestAStatusNamingNoAbilityFiresOnADeathSaveAndNotOnADexteritySave() {
	s.game = s.gameOf(abilitySite)
	quick := status.Data{ID: "quick_if_no_ability"}
	out, err := s.deathSaveHolding(quick)
	s.Require().NoError(err)
	s.Equal(character.DeathSaveOutcomeSuccess, out.Result.Outcome, "no ability: advantage keeps the 17")

	s.Equal(3, s.contestHolding(quick), "a Dexterity save names Dexterity: no advantage")
}

// barbarianTwo is what a level 2 barbarian holds, as the rulebook makes it
// ([character.StatusesAtLevel]): Danger Sense among it.
func (s *SaveSeenTestSuite) barbarianTwo() []status.Data {
	out, err := character.StatusesAtLevel(&character.StatusesAtLevelInput{
		Class: classes.Barbarian, Level: 2, Scores: s.member(heroID).Character.AbilityScores,
	})
	s.Require().NoError(err)
	_, ok := status.Find(out.Statuses, "danger_sense")
	s.Require().True(ok, "a level 2 barbarian holds danger_sense")
	return out.Statuses
}

// sacredFlameOn is the cleric's Sacred Flame (a Dexterity save) at the hero
// holding held, the dice a 3, a 7 and a 1; it hands back the save's roll:
// 7 is advantage (two d20s, then the d8), 3 is one d20 (then the d8 takes
// the 7).
func (s *SaveSeenTestSuite) sacredFlameOn(held []status.Data) int {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.SacredFlame, SpellSaveDC: castStatusDC})
	s.Require().NotNil(d)
	roller := &facesRoller{faces: []int{3, 7, 1}}
	machine, err := NewAction(&ActionInput{
		Definition: *d, AttackerID: courierClericID, TargetIDs: []string{heroID}, Roller: roller,
		StaleTargetPolicy: StaleTargetRefuse,
	})
	s.Require().NoError(err)
	out := s.resolveSeen(machine, roller,
		s.member(heroID, held...), s.member(allyID), caster(s.member(courierClericID, status.Data{ID: "marker"})))
	cast, ok := out.Outcome.(CastOutcome)
	s.Require().True(ok, "a cast outcome, not %T", out.Outcome)
	s.Require().Len(cast.Targets, 1)
	s.Require().NotNil(cast.Targets[0].Save, "Sacred Flame asks a save")
	return cast.Targets[0].Save.Save.Result.Roll
}

// TestALevelTwoBarbarianHasAdvantageOnASeenCastersDexteritySpell: the
// barbarian sees the cleric casting Sacred Flame, so Danger Sense gives
// her Dexterity save advantage; behind a wall she does not see the
// cleric, and it gives none.
func (s *SaveSeenTestSuite) TestALevelTwoBarbarianHasAdvantageOnASeenCastersDexteritySpell() {
	s.game = s.gameOf(abilitySite)
	s.Equal(7, s.sacredFlameOn(s.barbarianTwo()), "seen: advantage keeps the 7")

	s.wall = &encounter.BoundaryData{
		From: encounter.PositionData{X: 1, Y: 1}, To: encounter.PositionData{X: 2, Y: 1},
		BlocksMovement: true, BlocksLineOfSight: true,
	}
	s.Equal(3, s.sacredFlameOn(s.barbarianTwo()), "unseen: the 3 stands")
}

// TestALevelTwoBarbariansHostRaisedSaveHasNoAdvantage: a host-raised
// Dexterity save names the saver as its source, says seen no, and
// resolves with no advantage.
func (s *SaveSeenTestSuite) TestALevelTwoBarbariansHostRaisedSaveHasNoAdvantage() {
	s.game = s.gameOf(abilitySite)
	roller := &facesRoller{faces: []int{3, 17}}
	machine := NewSave(&SaveInput{
		SaverID: heroID, Ability: abilities.DEX, DC: 10,
		D20Source: dnd5eEvents.RollSource{Ref: refs.Spells.ViciousMockery(), Name: "Test Save", SourceID: courierClericID},
		Roller:    roller, Chooser: takeEveryOffer{},
	})
	out := s.resolveSeen(machine, roller, s.member(heroID, s.barbarianTwo()...), s.member(allyID), caster(s.member(courierClericID)))
	outcome, ok := out.Outcome.(SaveOutcome)
	s.Require().True(ok)
	s.Equal(3, outcome.Result.Roll, "seen no: the 3 stands")
}

// TestALevelTwoBarbariansSaveFromAnOffMapSourceIsRefused: a status given
// by a creature that is in no room asks the barbarian a Dexterity save at
// her turn end. Nothing can say whether she sees its giver, so seen is
// left out, Danger Sense depends, and the courier refuses the save
// (law 9): the declared rough edge in docs/status.md.
func (s *SaveSeenTestSuite) TestALevelTwoBarbariansSaveFromAnOffMapSourceIsRefused() {
	s.game = s.gameOf(abilitySite)
	shake := status.Data{ID: "dex_shake", With: map[string]any{status.GiverHole: "far-1"}}
	roller := &facesRoller{faces: []int{3, 17}}
	machine, err := NewBoundary(&BoundaryInput{
		Crossed: []encounter.Boundary{{Kind: encounter.TurnEnded, Subject: heroID, Round: 1}}, Roller: roller,
	})
	s.Require().NoError(err)
	_, err = Resolve(s.ctx, &Input{
		World: s.world(), Machine: machine, Game: s.game,
		Participants: []Participant{s.member(heroID, append(s.barbarianTwo(), shake)...), s.member(allyID), caster(s.member(courierClericID))},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: s.sight, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: roller, Actors: Actors,
		},
	})
	s.Require().ErrorIs(err, ErrStatusCannotAnswer)
	s.ErrorContains(err, `danger_sense cannot answer "save": seen is missing`)
}

// TestALevelTwoBarbarianInAnAuthoredPitHasNoAdvantage: an authored
// place's Dexterity save says seen no (a place is no creature), so Danger
// Sense gives no advantage: one d20, a 3, fails, and the pit's 2d6 (3 and
// 4) lands whole. A second d20 would leave the damage dice short.
func (s *PlacesTestSuite) TestALevelTwoBarbarianInAnAuthoredPitHasNoAdvantage() {
	held, err := character.StatusesAtLevel(&character.StatusesAtLevelInput{
		Class: classes.Barbarian, Level: 2, Scores: s.member(heroID).Character.AbilityScores,
	})
	s.Require().NoError(err)
	s.game = s.authoredGame(seenSite)
	places, area := s.pit()
	before := s.member(heroID).Character.HitPoints
	roller := &facesRoller{faces: []int{3, 3, 4}}
	out, err := s.run(s.turnStart(roller), roller, s.placesWorld(floorCentre, area), places,
		s.party(held.Statuses, nil, nil)...)
	s.Require().NoError(err)
	s.Equal(before-7, s.hp(out, before), "one d20: the 3 fails and the whole 2d6 lands")
	s.Empty(roller.faces)
}
