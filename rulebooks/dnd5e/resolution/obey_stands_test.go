// Copyright (C) 2027 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// stood obeys c for the hero under source, asserting the turn's answer is
// a stand told why: no error up the verb, nothing imposed, the interaction
// resolved (so the caller saves it as any verb's) with no sheet changed,
// and the refusal told under source. It returns the refusal.
func (s *ObeyTestSuite) stood(c status.Compelled, source core.Ref) ObeyRefusal {
	fixtures := s.fixtures()
	out, err := Obey(s.ctx, &ObeyInput{
		Interaction: s.interaction(fixtures,
			Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)}),
		Member: heroID, Compulsion: c, Source: source,
	})
	s.Require().NoError(err, "a compulsion that cannot be carried out never fails the verb")
	s.Require().NotNil(out.Refused, "the turn's answer is a stand, told why")
	s.Empty(out.Effects, "a stand imposes nothing")
	s.Require().NotNil(out.Resolved)
	s.Empty(out.Resolved.DirtyCharacters, "a stand changes no sheet")
	s.Empty(out.Resolved.DirtyMonsters, "a stand changes no sheet")
	s.Equal(source, out.Refused.Cause, "told under the held status that compels it")
	s.NotEmpty(out.Refused.Diagnostic, "the host is told what is wrong with the status")
	s.Equal(standsTold, out.Refused.Told, "the table is told in the world's words")
	s.NotContains(out.Refused.Told, "$")
	return *out.Refused
}

// Door: Obey, handed what a sheet could hold that the giving let by: a hole
// never filled, and an act the rulebook names that this package has no arm
// for (an arm removed here, as a rulebook act added before its arm would
// be). The turn's answer is that the creature stands, told why under its
// compulsion; the verb does not fail. Catches: a refused compulsion
// returned as an error, which fails the verb that reached the turn, and
// every retry, so the turn never ends and the status never drains.
func (s *ObeyTestSuite) TestACompulsionThatCannotBeCarriedOutStandsToldWhy() {
	s.Run("a direction never filled", func() {
		stood := s.stood(status.Compelled{By: bardID, Direction: "$direction", Pace: status.PaceWalk, Cornered: status.CorneredStand},
			*status.RefOf("turned"))
		s.Equal(`its compulsion is not filled: its direction is still the hole "$direction": a giving fills a hole, and this one was never filled`, stood.Diagnostic)
	})
	s.Run("an act with no arm", func() {
		arm := compelArms[status.CompelGrovel]
		delete(compelArms, status.CompelGrovel)
		defer func() { compelArms[status.CompelGrovel] = arm }()
		stood := s.stood(status.Compelled{Word: status.CompelGrovel, By: bardID}, commandedRef())
		s.Equal(`its compulsion's act "grovel" has no arm here: nothing carries it out`, stood.Diagnostic)
	})
}

// Door: Obey, over the arms it holds. Every arm this package holds is an
// act the rulebook names, and every act it names has one
// (TestEveryActTheRulebookNamesHasAnArm is the other half). Catches: an arm
// for a word the rulebook never admits, dead and drifting.
func (s *ObeyTestSuite) TestEveryArmIsAnActTheRulebookNames() {
	for word := range compelArms {
		s.Contains(status.CompelActs(), word)
	}
}

// standingDriver is what session does with a compelled monster's turn
// (session's compelledDriver, carried here so the fight is driven end to
// end in this module): it obeys the held compulsion and carries the answer
// into an intent. A stand ([ObeyOutput.Refused]) is a [encounter.Pass]
// naming its Cause and the table's sentence (Told); the host's Diagnostic
// is kept for the host; an error is returned up the verb, as session
// returns one today.
type standingDriver struct {
	obey     func() (*ObeyOutput, error)
	calls    int
	hostRead []string
}

func (d *standingDriver) Act(encounter.MonsterView) (encounter.Decision, error) {
	d.calls++
	out, err := d.obey()
	if err != nil {
		return encounter.Decision{}, err
	}
	if out.Refused != nil {
		d.hostRead = append(d.hostRead, out.Refused.Diagnostic)
		return encounter.Decision{Intent: encounter.Pass{Cause: out.Refused.Cause, Why: out.Refused.Told}}, nil
	}
	return encounter.Decision{Intent: encounter.Pass{}}, nil
}

// recordingAnnouncer keeps every boundary it is handed.
type recordingAnnouncer struct{ seen []encounter.Boundary }

func (r *recordingAnnouncer) Announce(_ context.Context, _ *encounter.Encounter, b []encounter.Boundary) error {
	r.seen = append(r.seen, b...)
	return nil
}

// Door: a fight, driven. The wolf holds a compulsion with a hole never
// filled, counting one round; the hero ends her turn, the wolf's turn is
// driven. The wolf stands, the story tells it stayed under its compulsion
// in the world's words (no hole, no field), the host reads the diagnostic,
// the turn comes back to the hero, and the compulsion's own count lapses
// at the round's wrap. Catches: the wedge (a refused compulsion that
// fails the verb, so the fight never reaches the next turn and the status
// never drains).
func (s *ObeyTestSuite) TestAFightWithACreatureWhoseCompulsionCannotBeCarriedOutGoesOn() {
	fixtures := s.fixtures()
	cause := *status.RefOf("turned")
	driver := &standingDriver{obey: func() (*ObeyOutput, error) {
		return Obey(s.ctx, &ObeyInput{
			Interaction: s.interaction(fixtures,
				Participant{Monster: fixtures.wolfData()}, Participant{Character: fixtures.bard(1)}),
			Member:     wolfID,
			Compulsion: status.Compelled{By: bardID, Direction: "$direction", Pace: status.PaceDash, Cornered: status.CorneredDodge},
			Source:     cause,
		})
	}}
	announcer := &recordingAnnouncer{}
	enc := s.fight(driver, announcer)
	s.Require().NoError(enc.ArmStatusLapse(&encounter.ArmStatusLapseInput{
		Member: wolfID, Status: cause.ID, Application: "turned-1", Rounds: 1,
	}))

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: heroID})
	s.Require().NoError(err, "the verb that reached the wolf's turn does not fail")
	s.Equal(1, driver.calls, "the wolf's turn was driven once")

	var stayed []string
	entries, err := enc.Story(&encounter.StoryInput{Audience: heroID})
	s.Require().NoError(err)
	for _, e := range entries {
		if e.Tags["tag"] == encounter.BeatStayed {
			stayed = append(stayed, string(e.Payload))
		}
	}
	s.Require().NotEmpty(stayed, "the hero, who sees the wolf, is told it stayed")
	s.Contains(stayed[0], `"member":"`+wolfID+`"`)
	s.Contains(stayed[0], `"cause":"`+cause.String()+`"`)
	s.Contains(stayed[0], `"why":"`+standsTold+`"`, "the table is told in the world's words")
	s.NotContains(stayed[0], "$", "no hole, field name or author's instruction reaches the table")
	s.NotContains(stayed[0], "direction")
	s.Require().Len(driver.hostRead, 1)
	s.Contains(driver.hostRead[0], `its direction is still the hole "$direction"`, "the host reads the diagnostic")

	lapsed := false
	for _, b := range announcer.seen {
		lapsed = lapsed || (b.Kind == encounter.StatusLapsed && b.Subject == wolfID && b.Application == "turned-1")
	}
	s.True(lapsed, "the compulsion's own count lapsed: the fight went on to the next round")
}

// fight is the hero and the wolf in contact, a fight formed at first light,
// the hero's turn first; the wolf's turns are driver's.
func (s *ObeyTestSuite) fight(driver encounter.Driver, announcer encounter.Announcer) *encounter.Encounter {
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
			Driver:        driver,
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			HeldStatuses:  noHandsAreObserved{},
			Sheets:        standStillSheets{},
			Actors: encounter.Actors{
				Striker:   noAttacksExpected{},
				Mover:     encounter.RefusingMover{},
				Announcer: announcer,
			},
		},
	})
	s.Require().NoError(err)
	return enc
}
