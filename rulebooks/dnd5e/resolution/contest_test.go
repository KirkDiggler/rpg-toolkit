// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// ContestTestSuite drives the knockdown lane end to end: content declares a
// gate, resolution contests it, and a failed save lands a condition on a sheet
// that comes back dirty.
type ContestTestSuite struct {
	suite.Suite

	ctx context.Context
}

func TestContestSuite(t *testing.T) {
	suite.Run(t, new(ContestTestSuite))
}

func (s *ContestTestSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *ContestTestSuite) world() encounter.EncounterData {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  hexCanvas(),
			Regions: []encounter.RegionInput{rectRegion("room-1", 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: heroID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: wolfID, Kind: encounter.KindMonster, Position: spatial.Position{X: 2, Y: 1}},
		},
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Actors: encounter.Actors{
				Striker:   noAttacksExpected{},
				Mover:     encounter.RefusingMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	return enc.ToData()
}

// hero is a barbarian with STR 16 and proficiency in STR saves: a +5 modifier,
// which the DC 11 gate is a real contest against.
func (s *ContestTestSuite) hero(conds ...json.RawMessage) *character.Data {
	return &character.Data{
		ID:       heroID,
		PlayerID: "player-1",
		Name:     "Grog",
		Level:    1,
		ClassID:  classes.Barbarian,
		RaceID:   races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16, // +3
			abilities.DEX: 14, // +2
			abilities.CON: 14,
			abilities.INT: 10,
			abilities.WIS: 12,
			abilities.CHA: 8,
		},
		HitPoints:        14,
		MaxHitPoints:     14,
		ProficiencyBonus: 2,
		SavingThrows: map[abilities.Ability]shared.ProficiencyLevel{
			abilities.STR: shared.Proficient,
		},
		Conditions: conds,
	}
}

func (s *ContestTestSuite) wolfData() *monster.Data {
	return &monster.Data{
		ID:            wolfID,
		Name:          "Wolf",
		Ref:           refs.Monsters.Wolf(),
		HitPoints:     11,
		MaxHitPoints:  11,
		ArmorClass:    13,
		AbilityScores: shared.AbilityScores{},
	}
}

// contest builds the interaction the wolf's bite would raise on a hit.
func (s *ContestTestSuite) contest(gate *saves.SaveGate, roller *scriptedRoller) Machine {
	return NewContest(&ContestInput{
		Gate:        gate,
		SaverID:     heroID,
		Application: combatActions.ConditionApplication{Ref: *refs.Conditions.Prone()},
		Roller:      roller,
	})
}

func (s *ContestTestSuite) resolve(hero *character.Data, machine Machine) *Output {
	out, err := Resolve(s.ctx, &Input{Game: rulebookGame(),
		World:        s.world(),
		Participants: []Participant{{Character: hero}, {Monster: s.wolfData()}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Roller:        dice.NewRoller(),
			Actors:        Actors,
		},
	})
	s.Require().NoError(err)

	return out
}

func (s *ContestTestSuite) contestOutcome(out *Output) ContestOutcome {
	outcome, ok := out.Outcome.(ContestOutcome)
	s.Require().True(ok, "a contest produces a ContestOutcome")

	return outcome
}

// A gate offering a choice gets the saver's best modifier — provisional until
// an interaction can ask (a Pause). Detectable rather than asserted: DC 8 is
// beaten by the hero's proficient STR (+5, total 8) and not by his DEX (+2,
// total 5), so which one was rolled decides the outcome.
func (s *ContestTestSuite) TestAMultiAbilityGatePicksTheBestModifier() {
	forEach := []struct {
		name  string
		order []abilities.Ability
	}{
		{"strength first", []abilities.Ability{abilities.STR, abilities.DEX}},
		{"dexterity first", []abilities.Ability{abilities.DEX, abilities.STR}},
	}

	for _, tc := range forEach {
		s.Run(tc.name, func() {
			gate := &saves.SaveGate{
				Abilities:  tc.order,
				DC:         saves.DCStatic(8),
				OnSuccess:  saves.Negated,
				Recurrence: saves.RecurrenceNone,
			}

			out := s.resolve(s.hero(), s.contest(gate, &scriptedRoller{single: straightRoll}))

			outcome := s.contestOutcome(out)
			s.Require().Equal(abilities.STR, outcome.Ability, "the better save, whichever order it is listed in")
			s.Require().True(outcome.Succeeded, "8 beats DC 8; the DEX save's 5 would not have")
		})
	}
}

// The DC is the gate's to compute, not this package's. A derived formula proves
// the delegation: nothing here knows that Undead Fortitude is 5 + damage.
func (s *ContestTestSuite) TestTheDCComesFromTheGate() {
	gate := &saves.SaveGate{
		Abilities:  []abilities.Ability{abilities.STR},
		DC:         saves.DCFivePlusDamageTaken(),
		OnSuccess:  saves.Negated,
		Recurrence: saves.RecurrenceNone,
	}

	out, err := Resolve(s.ctx, &Input{Game: rulebookGame(),
		World:        s.world(),
		Participants: []Participant{{Character: s.hero()}, {Monster: s.wolfData()}},
		Machine: NewContest(&ContestInput{
			Gate:        gate,
			SaverID:     heroID,
			Application: combatActions.ConditionApplication{Ref: *refs.Conditions.Prone()},
			DamageTaken: 9,
			Roller:      &scriptedRoller{single: advantageRoll},
		}),
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Roller:        dice.NewRoller(),
			Actors:        Actors,
		},
	})
	s.Require().NoError(err)

	s.Require().Equal(14, s.contestOutcome(out).DC, "5 + 9 damage, computed by the gate")
}

// A recurring gate is refused rather than run once. Treating "save again at the
// end of each of your turns" as a single save would produce a paralysis nobody
// ever shakes off, and it would look like it worked.
func (s *ContestTestSuite) TestARecurringGateIsRefused() {
	gate := saves.NewSaveGate(abilities.STR, 11)
	gate.Recurrence = saves.RecurrenceEndOfTurn

	_, err := Resolve(s.ctx, &Input{Game: rulebookGame(),
		World:        s.world(),
		Participants: []Participant{{Character: s.hero()}, {Monster: s.wolfData()}},
		Machine:      s.contest(gate, &scriptedRoller{single: straightRoll}),
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Roller:        dice.NewRoller(),
			Actors:        Actors,
		},
	})

	s.Require().Error(err)
	s.Require().ErrorIs(err, ErrRecurrenceUnsupported)
	s.Require().Contains(err.Error(), string(saves.RecurrenceEndOfTurn))
}

func (s *ContestTestSuite) TestRefusesAContestItCannotRun() {
	s.Run("no gate", func() {
		_, err := Resolve(s.ctx, &Input{Game: rulebookGame(),
			World:        s.world(),
			Participants: []Participant{{Character: s.hero()}},
			Machine: NewContest(&ContestInput{
				SaverID:     heroID,
				Application: combatActions.ConditionApplication{Ref: *refs.Conditions.Prone()},
			}),
			Capabilities: encounter.Capabilities{
				Initiative:    orderAsGiven{},
				Driver:        passDriver{},
				Participation: everyoneParticipates{},
				Sight:         everyoneSeesTheWholeMap{},
				Equipment:     noHandsAreObserved{},
				Conditions:    noHandsAreObserved{},
				Sheets:        noSheetsAsked{},
				Roller:        dice.NewRoller(),
				Actors:        Actors,
			},
		})
		s.Require().ErrorIs(err, ErrNilInput)
	})

	s.Run("an invalid gate", func() {
		_, err := Resolve(s.ctx, &Input{Game: rulebookGame(),
			World:        s.world(),
			Participants: []Participant{{Character: s.hero()}},
			Machine: NewContest(&ContestInput{
				Gate:        &saves.SaveGate{DC: saves.DCStatic(11)}, // no ability to roll
				SaverID:     heroID,
				Application: combatActions.ConditionApplication{Ref: *refs.Conditions.Prone()},
			}),
			Capabilities: encounter.Capabilities{
				Initiative:    orderAsGiven{},
				Driver:        passDriver{},
				Participation: everyoneParticipates{},
				Sight:         everyoneSeesTheWholeMap{},
				Equipment:     noHandsAreObserved{},
				Conditions:    noHandsAreObserved{},
				Sheets:        noSheetsAsked{},
				Roller:        dice.NewRoller(),
				Actors:        Actors,
			},
		})
		s.Require().ErrorIs(err, ErrBadGate)
	})

	s.Run("unknown save ability", func() {
		gate := saves.NewSaveGate(abilities.Ability("bogus"), 11)
		_, err := Resolve(s.ctx, &Input{Game: rulebookGame(),
			World:        s.world(),
			Participants: []Participant{{Character: s.hero()}},
			Machine: NewContest(&ContestInput{
				Gate:        gate,
				SaverID:     heroID,
				Application: combatActions.ConditionApplication{Ref: *refs.Conditions.Prone()},
			}),
			Capabilities: encounter.Capabilities{
				Initiative:    orderAsGiven{},
				Driver:        passDriver{},
				Participation: everyoneParticipates{},
				Sight:         everyoneSeesTheWholeMap{},
				Equipment:     noHandsAreObserved{},
				Conditions:    noHandsAreObserved{},
				Sheets:        noSheetsAsked{},
				Roller:        dice.NewRoller(),
				Actors:        Actors,
			},
		})
		s.Require().ErrorIs(err, ErrBadGate)
	})

}

// The imposition step says what it does, so a reader of the step log sees
// "impose the prone condition" rather than a fold that folds nothing.

// A removal names the condition by what the player reads, and refuses a ref the
// registry does not know rather than printing it.
func TestARemovalNamesTheConditionAndRefusesAnUnknownOne(t *testing.T) {
	known := dnd5eEvents.ConditionAddress{
		MemberID: heroID, ConditionRef: refs.Conditions.Blessed().String(), SourceID: bardID,
	}
	effect, err := removalEffect(nil, known, "expired")
	require.NoError(t, err)
	require.Equal(t, "Blessed ended (expired)", effect.Description)

	unknown := dnd5eEvents.ConditionAddress{MemberID: heroID, ConditionRef: "dnd5e:conditions:nonsense", SourceID: bardID}
	_, err = removalEffect(nil, unknown, "expired")
	require.ErrorIs(t, err, conditions.ErrUnknownCondition)

	_, err = removalEffect(nil, dnd5eEvents.ConditionAddress{MemberID: heroID, ConditionRef: "not a ref"}, "expired")
	require.Error(t, err)
}
