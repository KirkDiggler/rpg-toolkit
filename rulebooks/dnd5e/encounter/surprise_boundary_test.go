// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// SurpriseBoundarySuite pins who a fight's start says was surprised
// (rpg-project#2066): the encounter already decides surprise at formation, and
// [encounter.Boundary.Surprised] is how a subscriber that gives statuses at a
// fight's start learns it without reading the story.
type SurpriseBoundarySuite struct {
	suite.Suite
}

func TestSurpriseBoundarySuite(t *testing.T) {
	suite.Run(t, new(SurpriseBoundarySuite))
}

// boundaryLog keeps every boundary announced, whole.
type boundaryLog struct{ crossed []encounter.Boundary }

func (l *boundaryLog) Announce(_ context.Context, _ *encounter.Encounter, crossed []encounter.Boundary) error {
	l.crossed = append(l.crossed, crossed...)
	return nil
}

// starts is each combat-started boundary's Surprised, by subject. A subject
// told twice fails the test rather than being folded.
func (s *SurpriseBoundarySuite) starts(l *boundaryLog) map[encounter.MemberID]bool {
	out := map[encounter.MemberID]bool{}
	for _, b := range l.crossed {
		if b.Kind != encounter.CombatStarted {
			continue
		}
		_, twice := out[b.Subject]
		s.Require().False(twice, "a start told twice to %q", b.Subject)
		out[b.Subject] = b.Surprised
	}
	return out
}

// noOtherKindIsSurprised catches the flag leaking onto a boundary it does not
// belong to: it says how a member ENTERED a fight, and nothing else does.
func (s *SurpriseBoundarySuite) noOtherKindIsSurprised(l *boundaryLog) {
	for _, b := range l.crossed {
		if b.Kind != encounter.CombatStarted {
			s.False(b.Surprised, "%s for %q carries Surprised", b.Kind, b.Subject)
		}
	}
}

const sbGoblin = core.EntityID("goblin")

// tomb is the far-sighted scene from sight_test.go with a log for an
// announcer, and bob far behind alice at the tomb's mouth when with says so.
func (s *SurpriseBoundarySuite) tomb(sight encounter.Sight, log *boundaryLog, withBob bool) *encounter.Encounter {
	return s.tombOf(tombField(), "", sight, log, withBob)
}

// sbGoblins is the goblin's faction in the scene where it starts neutral.
const sbGoblins = encounter.FactionID("goblins")

// neutralTomb is the tomb with the goblin in a faction neutral to the party,
// so a swing at it turns the pair (the aggression law).
func (s *SurpriseBoundarySuite) neutralTomb(sight encounter.Sight, log *boundaryLog) *encounter.Encounter {
	field := tombField()
	field.Factions = []encounter.FactionInput{{ID: sbGoblins}}
	field.Dispositions = []encounter.DispositionInput{{
		Between: [2]encounter.FactionID{sbGoblins, encounter.FactionParty},
		Stance:  encounter.StanceNeutral,
	}}
	return s.tombOf(field, sbGoblins, sight, log, false)
}

func (s *SurpriseBoundarySuite) tombOf(
	field encounter.FieldInput, goblins encounter.FactionID, sight encounter.Sight, log *boundaryLog, withBob bool,
) *encounter.Encounter {
	members := []encounter.MemberInput{
		{ID: alice, Kind: encounter.KindPlayer, Position: tombSeat(tombEntranceOrigin, 0, tombDoorRow)},
		{ID: sbGoblin, Kind: encounter.KindMonster, Faction: goblins, Position: tombSeat(tombChamberOrigin, 6, tombDoorRow)},
	}
	if withBob {
		members = append(members, encounter.MemberInput{
			ID: bob, Kind: encounter.KindPlayer, Position: tombSeat(tombEntranceOrigin, 0, tombDoorRow+1),
		})
	}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field:   field,
		Members: members,
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         sight,
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: log,
			},
		},
	})
	s.Require().NoError(err)
	return enc
}

func (s *SurpriseBoundarySuite) halfway() spatial.Position {
	return tombAt(tombHallOrigin, 5, tombDoorRow)
}

// Catches a start that does not carry the formation's surprise, one that says
// everybody was, or one that says the spotter was.
func (s *SurpriseBoundarySuite) TestTheStartTellsTheSurprisedMemberItWasSurprised() {
	log := &boundaryLog{}
	enc := s.tomb(&sightList{reach: map[encounter.MemberID]int{sbGoblin: darkvision}, fallback: torchlight}, log, false)

	out, err := enc.Step(&encounter.StepInput{Member: alice, To: s.halfway()})
	s.Require().NoError(err)
	s.Require().NotNil(out.Formed)
	s.Require().Equal([]encounter.MemberID{alice}, out.Formed.Surprised, "precondition: the formation says alice")

	s.Equal(map[encounter.MemberID]bool{alice: true, sbGoblin: false}, s.starts(log),
		"each start says what the formation said about its subject")
	s.noOtherKindIsSurprised(log)
}

// Catches a flag set from the fight rather than from the formation's verdict:
// with matching eyes the same walk starts the same fight and nobody is.
func (s *SurpriseBoundarySuite) TestAFightNobodyWasSurprisedByTellsNobodyTheyWere() {
	log := &boundaryLog{}
	enc := s.tomb(&sightList{fallback: darkvision}, log, false)

	out, err := enc.Step(&encounter.StepInput{Member: alice, To: s.halfway()})
	s.Require().NoError(err)
	s.Require().NotNil(out.Formed)
	s.Require().Empty(out.Formed.Surprised)

	s.Equal(map[encounter.MemberID]bool{alice: false, sbGoblin: false}, s.starts(log))
}

// Catches a joiner told it was surprised: surprise is decided once, when a
// fight forms, and a straggler walks into one already under way.
func (s *SurpriseBoundarySuite) TestOneWhoJoinsAFightUnderWayIsNotSurprised() {
	log := &boundaryLog{}
	enc := s.tomb(&sightList{reach: map[encounter.MemberID]int{sbGoblin: darkvision}, fallback: torchlight}, log, true)

	_, err := enc.Step(&encounter.StepInput{Member: alice, To: s.halfway()})
	s.Require().NoError(err)
	clock, err := enc.ClockOf(&encounter.ClockOfInput{Member: bob})
	s.Require().NoError(err)
	s.Require().Equal(encounter.ClockWorld, clock.Kind, "precondition: bob is not in the fight")

	_, err = enc.Transfer(&encounter.TransferInput{Member: bob, To: encounter.ClockTurn})
	s.Require().NoError(err)

	starts := s.starts(log)
	s.Require().Contains(starts, encounter.MemberID(bob), "bob's start was told")
	s.False(starts[bob], "a joiner is never surprised")
	s.True(starts[alice], "and alice's start still says she was")
}

// THE OPENING SWING, AS FINDINGS (rpg-project#2066, the comment naming the
// gap). Alice has the drop: she sees the goblin and it does not see her, so no
// fight forms. She swings from there. These pin what happens next today; they
// choose nothing.
//
// At a goblin ALREADY hostile, no fight forms at all: the pair has nothing to
// turn, the goblin still sees nobody, and alice still has the drop. She can
// swing again on the world clock, and no start is ever told, so a status given
// at a fight's start never reaches this goblin however often it is struck.
// trigger.go's contactDrop names "attacking from here counting as initiation"
// as the designed behaviour; it is not built.
func (s *SurpriseBoundarySuite) TestASwingFromTheDarkAtAHostileGoblinStartsNoFight() {
	log := &boundaryLog{}
	enc := s.tomb(&sightList{reach: map[encounter.MemberID]int{alice: darkvision}, fallback: torchlight}, log, false)
	s.swingFromTheDark(enc, log)

	for _, m := range []encounter.MemberID{alice, sbGoblin} {
		c, err := enc.ClockOf(&encounter.ClockOfInput{Member: m})
		s.Require().NoError(err)
		s.Equal(encounter.ClockWorld, c.Kind, "%s is in no fight", m)
	}
	s.Empty(s.starts(log), "nobody heard a start")
}

// At a goblin NEUTRAL to the party the swing turns the pair hostile (the
// aggression law), and still no fight forms: the fight a turning starts takes
// those who can see each other, the goblin sees nobody, and alice's sight of
// it is a drop rather than a contact. The struck goblin stays on the world
// clock, hostile and unaware, and hears no start.
func (s *SurpriseBoundarySuite) TestASwingFromTheDarkAtANeutralGoblinTurnsItButStartsNoFight() {
	log := &boundaryLog{}
	enc := s.neutralTomb(&sightList{reach: map[encounter.MemberID]int{alice: darkvision}, fallback: torchlight}, log)
	s.swingFromTheDark(enc, log)

	hostile, known := enc.IsHostile(alice, sbGoblin)
	s.True(known)
	s.True(hostile, "the swing turned the pair")
	for _, m := range []encounter.MemberID{alice, sbGoblin} {
		c, err := enc.ClockOf(&encounter.ClockOfInput{Member: m})
		s.Require().NoError(err)
		s.Equal(encounter.ClockWorld, c.Kind, "%s is in no fight", m)
	}
	s.Empty(s.starts(log), "nobody heard a start")
}

// swingFromTheDark walks alice to where she has the drop and records her
// blow at the goblin.
func (s *SurpriseBoundarySuite) swingFromTheDark(enc *encounter.Encounter, log *boundaryLog) {
	out, err := enc.Step(&encounter.StepInput{Member: alice, To: s.halfway()})
	s.Require().NoError(err)
	s.Require().Nil(out.Formed, "precondition: she has the drop, so nothing formed")
	s.Require().Empty(s.starts(log), "precondition: nobody has heard a start")

	_, err = recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeStruck, Actor: alice, Targets: []encounter.MemberID{sbGoblin},
		Values: map[encounter.OutcomeValue]int{encounter.ValueAmount: 3},
	})
	s.Require().NoError(err)
}
