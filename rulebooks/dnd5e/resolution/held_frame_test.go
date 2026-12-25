// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"errors"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// held_frame_test.go holds target-held effects through resolution's frames
// (rpg-project#520, R16–R18): what each member holds and who sees whom, in the
// information frame from the actor's sightings alone and in the strike's
// execution frames from authoritative state — and the row a candidate shows
// agreeing with what the swing does.

const heldCaster = "cleric"

// failingSight is a Sight capability that cannot answer: the run then knows
// no line of sight, so every Sees fact the strike builds is unknown.
type failingSight struct{}

func (failingSight) Sight([]encounter.MemberID) (map[encounter.MemberID]int, error) {
	return nil, errors.New("sight is unavailable")
}

func (s *FrameTestSuite) TestInformationFrameHeldFromSightingsOnly() {
	out, err := informationFrame(&informationFrameInput{
		Observed: &encounter.ObservedContextOutput{
			Observer: holdOutRogue,
			Members: []encounter.ObservedContextMember{
				{ID: holdOutScout, Conditions: &encounter.ConditionSet{Conditions: []encounter.SeenCondition{
					{ConditionKey: encounter.ConditionKey{ConditionRef: refs.Conditions.FaerieFire().String(), SourceID: heldCaster}},
				}}},
				{ID: holdOutChief},
				{ID: holdOutAlly, Conditions: &encounter.ConditionSet{}},
			},
		},
		Attack:           dagger().Attack,
		Target:           holdOutScout,
		ActorHeld:        []contributions.HeldCondition{{Ref: refs.Conditions.Prone().String()}},
		ActorClassLevels: contributions.KnownClassLevels(),
	})
	s.Require().NoError(err)
	frame := out.Frame

	scout, known := frame.HeldBy(holdOutScout)
	s.True(known, "a sighting that observed conditions lists its member")
	s.Equal([]contributions.HeldCondition{{Ref: refs.Conditions.FaerieFire().String(), SourceID: heldCaster}}, scout)

	_, known = frame.HeldBy(holdOutChief)
	s.False(known, "a sighting that observed no conditions is unknown, not empty")

	ally, known := frame.HeldBy(holdOutAlly)
	s.True(known, "seen holding nothing is known")
	s.Empty(ally)

	_, known = frame.HeldBy(holdOutLetter)
	s.False(known, "an unsighted member is unknown")

	actor, known := frame.HeldBy(holdOutRogue)
	s.True(known, "the actor's own holdings are known from its own sheet")
	s.Equal([]contributions.HeldCondition{{Ref: refs.Conditions.Prone().String()}}, actor)
}

func (s *FrameTestSuite) TestInformationFrameSeesOnlyObserverToSighted() {
	out, err := informationFrame(&informationFrameInput{
		Observed: &encounter.ObservedContextOutput{
			Observer: holdOutRogue,
			Members:  []encounter.ObservedContextMember{{ID: holdOutScout}, {ID: holdOutChief}},
			Pairs: []encounter.ObservedContextPair{
				{From: holdOutChief, To: holdOutRogue, DistanceCells: 3, Stance: encounter.StanceHostile},
				{From: holdOutChief, To: holdOutScout, DistanceCells: 2, Stance: encounter.StanceAllied},
				{From: holdOutRogue, To: holdOutChief, DistanceCells: 3, Stance: encounter.StanceHostile},
				{From: holdOutRogue, To: holdOutScout, DistanceCells: 1, Stance: encounter.StanceHostile},
				{From: holdOutScout, To: holdOutChief, DistanceCells: 2, Stance: encounter.StanceAllied},
				{From: holdOutScout, To: holdOutRogue, DistanceCells: 1, Stance: encounter.StanceHostile},
			},
		},
		Attack:           dagger().Attack,
		Target:           holdOutScout,
		ActorClassLevels: contributions.KnownClassLevels(),
	})
	s.Require().NoError(err)
	frame := out.Frame

	s.Equal(contributions.Known(true), frame.Pair(holdOutRogue, holdOutScout).Sees, "the observer sees what it sighted")
	s.Equal(contributions.Known(true), frame.Pair(holdOutRogue, holdOutChief).Sees)
	s.Equal(contributions.Unknown[bool](), frame.Pair(holdOutScout, holdOutRogue).Sees,
		"whether the scout sees the observer is not the observer's to know")
	s.Equal(contributions.Unknown[bool](), frame.Pair(holdOutScout, holdOutChief).Sees)
	s.Equal(contributions.Unknown[bool](), frame.Pair(holdOutChief, holdOutRogue).Sees)
}
