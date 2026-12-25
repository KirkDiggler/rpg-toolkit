// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

func (s *CastActionTestSuite) blessAttempt(world encounter.EncounterData, caster, target *character.Data, targets []string, policy StaleTargetPolicy, roll *countingCastRoller) (*Output, error) {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bless})
	machine, err := NewAction(&ActionInput{ApplicationID: testApplicationID(s.T()), Definition: *d, AttackerID: bardID, TargetIDs: targets, StaleTargetPolicy: policy, Roller: roll})
	if err != nil {
		return nil, err
	}
	return Resolve(s.ctx, &Input{Game: rulebookGame(),
		World:        world,
		Participants: []Participant{{Character: caster}, {Character: target}, {Monster: s.fixtures().wolfData()}},
		Machine:      machine,
		Cost:         &Cost{PayerID: bardID, Profile: d.Cost, SpellTurn: "scene/round-1/bard"},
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
}

// sightMemberKey prefixes the key the encounter files a member's sight
// testimony under in persisted intel — the member kind as perception.Qualify
// joins it, the literal session's fixtures use too.
const sightMemberKey = "member|"

func (s *CastActionTestSuite) rememberedHero(world *encounter.EncounterData, state encounter.LocationState, pos spatial.Position) {
	// Sight testimony is filed on the default topic, "".
	topics := world.Perception.Intel.Holdings[sightMemberKey+bardID][sightMemberKey+heroID]
	holding := topics[""]
	holding.CurrentVia = nil
	var err error
	holding.Payload, err = encounter.EncodeSightTestimony(encounter.SightTestimony{State: state, Position: pos})
	s.Require().NoError(err)
	topics[""] = holding
}

func (s *CastActionTestSuite) TestBlessRefusesUnknownBlockedOutOfRangeAndBadPolicy() {
	for _, reason := range []string{"unknown", "wall", "range", "no policy", "bad policy", "duplicate"} {
		s.Run(reason, func() {
			f := s.fixtures()
			world := f.world()
			policy := StaleTargetAttempt
			targets := []string{heroID}
			switch reason {
			case "unknown":
				s.rememberedHero(&world, encounter.LocationUnknown, spatial.Position{})
			case "range":
				s.rememberedHero(&world, encounter.LocationKnown, spatial.Position{X: 9, Y: 9})
			case "wall":
				withWall(s.T(), &world, encounter.BoundaryData{From: encounter.PositionData{X: 2, Y: 1}, To: encounter.PositionData{X: 3, Y: 1}, BlocksMovement: true, BlocksLineOfSight: true})
			case "no policy":
				policy = ""
			case "bad policy":
				policy = "guess"
			case "duplicate":
				targets = []string{heroID, heroID}
			}
			caster := baneCaster(1)
			roll := &countingCastRoller{}
			out, err := s.blessAttempt(world, caster, f.saver(14), targets, policy, roll)
			s.Error(err)
			s.Nil(out)
			s.Zero(roll.calls)
			s.Equal(2, caster.Resources[resources.SpellSlotLevel1].Current)
			s.Equal(1, caster.ActionEconomy.ActionsRemaining)
		})
	}
}

func (s *CastActionTestSuite) TestBlessTargetProjectionHonorsPolicyWithoutRevealingMovedLocation() {
	f := s.fixtures()
	world := f.world()
	s.rememberedHero(&world, encounter.LocationKnown, spatial.Position{X: 1, Y: 2})
	run, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: world,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Actors: encounter.Actors{
				Striker:   encounter.RefusingStriker{},
				Mover:     encounter.RefusingMover{},
				Announcer: encounter.RefusingAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	input := &KnownCreatureTargetsInput{Game: rulebookGame(), Encounter: run, CasterID: bardID, RangeFeet: 30,
		Candidates: []string{bardID, heroID, wolfID}, Participants: []Participant{{Character: baneCaster(1)}, {Character: f.saver(0)}, {Monster: f.wolfData()}}}
	for _, policy := range []StaleTargetPolicy{StaleTargetRefuse, StaleTargetAttempt} {
		input.StaleTargetPolicy = policy
		answers, err := KnownCreatureTargets(s.ctx, input)
		s.Require().NoError(err)
		s.Equal(map[string]bool{bardID: true, heroID: policy == StaleTargetAttempt, wolfID: true}, answers)
	}
}

// kinds is the kind of each delivered effect, for membership assertions.
func kinds(effects []ImposedEffect) []ImposedEffectKind {
	out := make([]ImposedEffectKind, 0, len(effects))
	for _, effect := range effects {
		out = append(out, effect.Kind)
	}

	return out
}
