// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// courierClericID is the third participant of the courier's scenes.
const courierClericID = "cleric-c"

// courierSite is the game the courier is tested with.
//
//	dodging           disadvantage on attacks against a holder it can see
//	helped            one use, spent by the next attack
//	sanctuary_immune  refuses sanctuary as it is given
//	heroism           one turn, spent at the end of the holder's turn
//	concentrating     says when one of its link is left, ends when none is
//	bound             held under a link, does nothing
//	ender             when doused, ends link L on everyone
//	asker, bystander  both hear a save's result for "x"; only asker asked
//	starter           when doused, gives echo, or flash
//	echo              gives itself again when given
//	flash             fleeting: fades the screen out as it is given
//	tempter           offers what its empty purse cannot pay for
const courierSite = `{
  "dodging": {"again": "replace", "effects": [
    {"on": ["attacked"], "when": [{"seen": ["yes"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]}]},
  "helped": {"again": "replace", "resources": {"uses": {"max": 1, "start": 1}}, "ends_when_empty": ["uses"],
    "effects": [{"on": ["attack"], "drain": {"uses": 1}, "do": [{"kind": "mode", "toward": "advantage"}]}]},
  "sanctuary": {"again": "replace"},
  "sanctuary_immune": {"again": "replace", "effects": [
    {"on": ["given"], "when": [{"status": ["sanctuary"]}], "do": [{"kind": "cancel"}]}]},
  "heroism": {"again": "stack", "resources": {"turns": {"max": 1, "start": 1}}, "ends_when_empty": ["turns"],
    "effects": [{"on": ["turn_end"], "drain": {"turns": 1}}]},
  "concentrating": {"again": "replace", "ends": [{"on": ["link_ended"], "when": [{"left": ["0"]}]}], "effects": [
    {"on": ["link_ended"], "when": [{"left": ["1"]}], "do": [{"kind": "show", "words": "one left"}]}]},
  "bound": {"again": "stack"},
  "ender": {"again": "replace", "effects": [{"on": ["doused"], "do": [{"kind": "end", "link": "L", "to": "everyone"}]}]},
  "asker": {"again": "replace", "effects": [
    {"on": ["doused"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 1, "for": "x"}]},
    {"on": ["save_result"], "when": [{"for": ["x"]}], "do": [{"kind": "show", "words": "asker heard"}]}]},
  "bystander": {"again": "replace", "effects": [
    {"on": ["save_result"], "when": [{"for": ["x"]}], "do": [{"kind": "show", "words": "bystander heard"}]}]},
  "starter": {"again": "replace", "effects": [{"on": ["doused"], "do": [{"kind": "apply", "status": "$what", "to": "holder"}]}]},
  "echo": {"again": "stack", "effects": [{"on": ["taken"], "do": [{"kind": "apply", "status": "echo", "to": "holder"}]}]},
  "flash": {"fleeting": true, "effects": [{"on": ["taken"], "do": [{"kind": "show", "screen": "fade_out"}]}]},
  "tempter": {"again": "replace", "resources": {"coins": {"max": 1, "start": 0}}, "effects": [
    {"on": ["doused"], "do": [{"kind": "offer", "to": "holder", "for": "bribe", "costs": {"tempter": {"coins": 1}}}]},
    {"on": ["choice"], "when": [{"for": ["bribe"]}], "do": [{"kind": "show", "words": "asked"}]}]}
}`

// courierProbe is a statuses door that raises one event through the
// courier and keeps what it came to.
type courierProbe struct {
	at      courierEvent
	chooser StatusChooser
	courier *courier
	heard   hearing
}

func (p *courierProbe) doorShape() doorShape { return shapeStatuses }

func (p *courierProbe) Start(ctx context.Context, cast *Participants) (Step, error) {
	p.courier = cast.courier
	cast.courier.chooser = p.chooser
	h, err := cast.courier.hear(ctx, p.at)
	if err != nil {
		return nil, err
	}
	p.heard = h
	return Done{Outcome: captureOutcome{}}, nil
}

// doused is the event the probe raises at holder by default.
func doused(holder string) courierEvent {
	return courierEvent{Holder: holder, Event: generic.Event{Subject: status.Doused}}
}

type CourierTestSuite struct {
	suite.Suite

	ctx    context.Context
	scenes *ResolveTestSuite
	game   *status.Game
}

func TestCourierSuite(t *testing.T) {
	suite.Run(t, new(CourierTestSuite))
}

func (s *CourierTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.scenes = &ResolveTestSuite{}
	s.scenes.SetT(s.T())
	s.scenes.SetupTest()
	s.game = s.gameOf(courierSite)
}

// gameOf is the game of a site written as JSON.
func (s *CourierTestSuite) gameOf(site string) *status.Game {
	var written map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(site), &written))
	game, err := status.NewGame(&status.GameInput{Site: written})
	s.Require().NoError(err)
	return game
}

// member is the test barbarian as id, holding saved.
func (s *CourierTestSuite) member(id string, saved ...status.Data) Participant {
	data := s.scenes.barbarian()
	data.ID = id
	data.Statuses = saved
	return Participant{Character: data}
}

// world is a room holding the hero, the ally and the cleric.
func (s *CourierTestSuite) world() encounter.EncounterData {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  hexCanvas(),
			Regions: []encounter.RegionInput{rectRegion("room-1", 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: heroID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: allyID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 2}},
			{ID: courierClericID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 1}},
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

func (s *CourierTestSuite) resolve(machine Machine, cast ...Participant) (*Output, error) {
	return s.resolveWith(machine, dice.NewRoller(), cast...)
}

func (s *CourierTestSuite) resolveWith(machine Machine, roller dice.Roller, cast ...Participant) (*Output, error) {
	return Resolve(s.ctx, &Input{
		World:        s.world(),
		Participants: cast,
		Machine:      machine,
		Game:         s.game,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Roller:        roller,
			Actors:        Actors,
		},
	})
}

// statusesOf is what out wrote back for id, or nil when it wrote nothing.
func statusesOf(out *Output, id string) []status.Data {
	for _, ch := range out.DirtyCharacters {
		if ch.ID == id {
			return ch.Statuses
		}
	}
	return nil
}

// words is every words act out carries, in order.
func words(out *Output) []string {
	var said []string
	for _, act := range out.Acts {
		if act.Done.Kind == status.WhenGivenWords {
			said = append(said, act.Done.Text)
		}
	}
	return said
}

// endedReasons is each ended result's member, status ref and reason.
func endedReasons(out *Output) [][3]string {
	var got [][3]string
	for _, e := range out.Ended {
		got = append(got, [3]string{string(e.Address.MemberID), e.Address.ConditionRef, e.Reason})
	}
	return got
}

func (s *CourierTestSuite) TestAMissingFactRefusesTheFiringAndNamesTheStatus() {
	helped := status.Data{ID: "helped", Have: map[string]int{"uses": 1}}
	probe := &courierProbe{at: courierEvent{Holder: heroID, Event: generic.Event{Subject: status.Attacked}}}
	out, err := s.resolve(probe, s.member(heroID, status.Data{ID: "dodging"}, helped))
	s.Require().ErrorIs(err, ErrStatusCannotAnswer)
	s.ErrorContains(err, "dodging")
	s.ErrorContains(err, "seen is missing")
	s.Nil(out)
	s.Equal([]string{"dodging", "helped"}, heldNames(probe.courier.heldBy(heroID)), "nothing was heard")
}

func (s *CourierTestSuite) TestAskChangesNothing() {
	helped := status.Data{ID: "helped", Have: map[string]int{"uses": 1}}
	var asked []sourced
	probe := &askProbe{at: courierEvent{Holder: heroID, Event: generic.Event{Subject: status.Attack}}, got: &asked}
	out, err := s.resolve(probe, s.member(heroID, helped))
	s.Require().NoError(err)
	s.Require().Len(asked, 1)
	s.Equal(sourced{Holder: heroID, Status: "helped", Do: status.Mode{Toward: status.ModeAdvantage}}, asked[0])
	s.Empty(out.DirtyCharacters, "asking spent nothing")
	s.Equal(1, probe.courier.heldBy(heroID)[0].Resources["uses"].Have)

	heard := &courierProbe{at: courierEvent{Holder: heroID, Event: generic.Event{Subject: status.Attack}}}
	out, err = s.resolve(heard, s.member(heroID, helped))
	s.Require().NoError(err)
	s.Equal([]sourced{{Holder: heroID, Status: "helped", Do: status.Mode{Toward: status.ModeAdvantage}}}, heard.heard.Answers)
	s.Empty(statusesOf(out, heroID), "the use is spent and helped is gone")
	s.Equal([][3]string{{heroID, status.RefOf("helped").String(), "emptied"}}, endedReasons(out))
}

func (s *CourierTestSuite) TestGivenCanStopAGiving() {
	giver := status.Data{ID: "starter", With: map[string]any{"what": "sanctuary"}}
	probe := &courierProbe{at: doused(heroID)}
	out, err := s.resolve(probe, s.member(heroID, giver, status.Data{ID: "sanctuary_immune"}))
	s.Require().NoError(err)
	s.Equal([]string{"starter", "sanctuary_immune"}, heldNames(probe.courier.heldBy(heroID)), "sanctuary did not land")
	s.Equal([]givenRecord{{Holder: heroID, Status: "sanctuary", Giver: heroID, Stopped: true}}, probe.courier.given)
	s.Empty(out.DirtyCharacters)
}

func (s *CourierTestSuite) TestLinkEndedSaysHowManyRemain() {
	heroism := status.Data{ID: "heroism", Link: "L", Have: map[string]int{"turns": 1}}
	concentrating := status.Data{ID: "concentrating", Link: "L"}
	cast := []Participant{s.member(heroID, heroism), s.member(allyID, heroism), s.member(courierClericID, concentrating)}
	turnEnd := func(who string) *courierProbe {
		return &courierProbe{at: courierEvent{Holder: who, Event: generic.Event{Subject: status.TurnEnd}}}
	}

	out, err := s.resolve(turnEnd(heroID), cast...)
	s.Require().NoError(err)
	s.Equal([]string{"one left"}, words(out), "the caster hears one heroism is left")
	s.Nil(statusesOf(out, courierClericID), "the caster still concentrates, unchanged")
	s.Equal([][3]string{{heroID, status.RefOf("heroism").String(), "emptied"}}, endedReasons(out))

	cast[0] = s.member(heroID)
	out, err = s.resolve(turnEnd(allyID), cast...)
	s.Require().NoError(err)
	s.Empty(words(out))
	s.Equal([][3]string{
		{allyID, status.RefOf("heroism").String(), "emptied"},
		{courierClericID, status.RefOf("concentrating").String(), "rule"},
	}, endedReasons(out), "the last one leaves and the caster stops concentrating")
}

func (s *CourierTestSuite) TestEndEveryone() {
	bound := status.Data{ID: "bound", Link: "L"}
	out, err := s.resolve(&courierProbe{at: doused(heroID)},
		s.member(heroID, status.Data{ID: "ender"}, bound), s.member(allyID, bound), s.member(courierClericID, bound))
	s.Require().NoError(err)
	ref := status.RefOf("bound").String()
	s.Equal([][3]string{{allyID, ref, "ended"}, {courierClericID, ref, "ended"}, {heroID, ref, "ended"}}, endedReasons(out))
	s.Equal([]status.Data{{ID: "ender"}}, statusesOf(out, heroID))
	s.Equal("L", out.Ended[0].Address.SourceID, "the link is the ended address's source")
}

func (s *CourierTestSuite) TestAResultFiresAtTheStatusThatAsked() {
	out, err := s.resolve(&courierProbe{at: doused(heroID)},
		s.member(heroID, status.Data{ID: "bystander"}, status.Data{ID: "asker"}))
	s.Require().NoError(err)
	s.Equal([]string{"asker heard"}, words(out), "only the asker hears its save's result")
}

func (s *CourierTestSuite) TestTheStepLimit() {
	_, err := s.resolve(&courierProbe{at: doused(heroID)},
		s.member(heroID, status.Data{ID: "starter", With: map[string]any{"what": "echo"}}))
	s.Require().ErrorIs(err, ErrStepLimit)
	s.ErrorContains(err, "echo")
	s.ErrorContains(err, "step 101")
}

func (s *CourierTestSuite) TestAFleetingStatusActsAndIsGone() {
	out, err := s.resolve(&courierProbe{at: doused(heroID)},
		s.member(heroID, status.Data{ID: "starter", With: map[string]any{"what": "flash"}}))
	s.Require().NoError(err)
	s.Require().Len(out.Acts, 1)
	s.Equal(status.WhenGivenFadeOut, out.Acts[0].Done.Kind)
	s.True(out.Acts[0].Done.ForCaller)
	s.Equal("flash", out.Acts[0].Status)
	s.Empty(out.DirtyCharacters, "flash was never held")
	s.Equal([][3]string{{heroID, status.RefOf("flash").String(), "done"}}, endedReasons(out))
}

func (s *CourierTestSuite) TestAnUnpayableOfferAsksNobody() {
	probe := &courierProbe{at: doused(heroID)}
	out, err := s.resolve(probe, s.member(heroID, status.Data{ID: "tempter", Have: map[string]int{"coins": 0}}))
	s.Require().NoError(err, "nobody is asked, so the call does not pause")
	s.Nil(out.Posed)
	s.Empty(words(out), "no choice fired")
}

// askProbe is a statuses door that asks one event and keeps the answers.
type askProbe struct {
	at      courierEvent
	got     *[]sourced
	courier *courier
}

func (p *askProbe) doorShape() doorShape { return shapeStatuses }

func (p *askProbe) Start(_ context.Context, cast *Participants) (Step, error) {
	p.courier = cast.courier
	asked, err := cast.courier.ask(p.at)
	if err != nil {
		return nil, err
	}
	*p.got = asked
	return Done{Outcome: captureOutcome{}}, nil
}

// heldNames is the names of what held holds, in order.
func heldNames(held status.Held) []string {
	var names []string
	for _, st := range held {
		names = append(names, st.Name)
	}
	return names
}
