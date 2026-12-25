// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
)

// class_levels_frame_test.go holds slice 3 of rpg-project#538: every frame
// resolution builds carries the actor's class levels from the actor's own
// sheet, and nothing below the sheet holds a copy for a rule to read.

// rogueAtThree is the hold-out camp's rogue with a three-level record. The
// Sneak Attack blob it carries holds no level at all — the dice come from the
// record, through the frame.
func (s *FrameTestSuite) rogueAtThree() *character.Data {
	data := s.holdOut().rogue()
	data.Level = 3
	data.Levels = syntheticLevels(classes.Rogue, 3, 9, 6)
	data.MaxHitPoints = 21
	data.HitPoints = 21
	return data
}

// resolveCampWith runs one strike on the hold-out camp with the given rogue
// sheet in place of the camp's own.
func (s *FrameTestSuite) resolveCampWith(
	bus events.EventBus, rogue *character.Data, strike *StrikeInput,
) (*Output, error) {
	camp := s.holdOut()
	return resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World: camp.camp().ToData(),
		Participants: []Participant{
			{Character: rogue}, {Character: camp.ally()},
			{Monster: camp.raider(holdOutScout)}, {Monster: camp.raider(holdOutChief)},
		},
		Machine: NewStrike(strike),
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Driver:        passDriver{},
			Roller:        strike.Roller,
			Actors:        Actors,
		},
	}, newSurface(bus))
}

// The information frame is built from what a member knows, and a member always
// knows its own sheet: unknown actor class levels are refused, never framed.
func (s *FrameTestSuite) TestInformationFrameRefusesUnknownActorClassLevels() {
	_, err := informationFrame(&informationFrameInput{
		Observed: &encounter.ObservedContextOutput{Observer: encounter.MemberID(holdOutRogue)},
		Attack:   dagger().Attack,
	})
	s.Require().ErrorIs(err, contributions.ErrRuleCannotAnswer)
}

// A contest's damage frame names the instigator, and carries the instigator's
// class levels from its sheet in the cast. An instigator with no sheet here
// has nothing attached to this bus, and its levels are framed UNKNOWN — the
// honest answer — never as an empty known list nobody read.
func (s *FrameTestSuite) TestContestDamageFrameCarriesTheInstigatorsSheet() {
	rogue, err := character.Load(s.ctx, s.rogueAtThree())
	s.Require().NoError(err)
	wolf, err := monster.LoadFromData(s.ctx, s.holdOut().raider(holdOutScout), events.NewEventBus())
	s.Require().NoError(err)
	cast := &Participants{
		characters: map[string]*character.Character{holdOutRogue: rogue},
		monsters:   map[string]*monster.Monster{holdOutScout: wolf},
	}

	framed := contestDamageFrame(cast, holdOutRogue, holdOutScout)
	s.Require().NoError(framed.Validate())
	levels, known := framed.ActorClassLevels.Of(classes.Rogue)
	s.True(known)
	s.Equal(3, levels)

	byMonster, known := contestDamageFrame(cast, holdOutScout, holdOutRogue).ActorClassLevels.Get()
	s.True(known, "a monster instigator is known to hold no class levels")
	s.Empty(byMonster)

	_, known = contestDamageFrame(cast, "nobody-here", holdOutRogue).ActorClassLevels.Get()
	s.False(known, "an instigator with no sheet in the cast is unknown")
}
