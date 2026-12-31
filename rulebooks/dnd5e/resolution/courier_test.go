// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"maps"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// courierClericID is the third participant of the courier's scenes.
const courierClericID = "cleric-c"

// courierSite is the site the courier is tested with, beside the rulebook
// ([status.Rulebook]: helped, sanctuary, sanctuary_immune come from there).
//
//	watchful          disadvantage on attacks against a holder it can see
//	heroism           one turn, spent at the end of the holder's turn
//	focus             says when one of its link is left, ends when none is
//	bound             held under a link, does nothing
//	ender             when doused, ends link L on everyone
//	asker, bystander  both hear a save's result for "x"; only asker asked
//	starter           when doused, gives echo, or flash
//	echo              gives itself again when given
//	flash             fleeting: fades the screen out as it is given
//	ward_caster       gives sanctuary to the targets
//	timed             sized by "turn_ends", which a giving must supply
//	asked             offers "go" to its holder, and says when it is taken
//	tempter           offers what its empty purse cannot pay for
const courierSite = `{
  "watchful": {"again": "replace", "effects": [
    {"on": ["attacked"], "when": [{"seen": ["yes"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]}]},
  "heroism": {"again": "stack", "resources": {"turns": {"max": 1, "start": 1}}, "ends_when_empty": ["turns"],
    "effects": [{"on": ["turn_end"], "drain": {"turns": 1}}]},
  "focus": {"again": "replace", "ends": [{"on": ["link_ended"], "when": [{"left": ["0"]}]}], "effects": [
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
  "ward_caster": {"again": "replace", "effects": [{"on": ["doused"], "do": [{"kind": "apply", "status": "sanctuary", "to": "targets", "with": {"caster_save_dc": 13}}]}]},
  "timed": {"again": "replace", "resources": {"turns": {"max": 0, "start": 0, "from": "turn_ends"}}, "ends_when_empty": ["turns"]},
  "asked": {"again": "replace", "effects": [
    {"on": ["doused"], "do": [{"kind": "offer", "to": "holder", "for": "go"}]},
    {"on": ["choice"], "when": [{"for": ["go"], "choice": ["yes"]}], "do": [{"kind": "show", "words": "taken"}]}]},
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

// courierScenes are the courier's fixtures, apart from its tests, so a suite
// that builds on them does not run the courier's tests again.
type courierScenes struct {
	suite.Suite

	ctx    context.Context
	scenes *ResolveTestSuite
	game   *status.Game
	// notHandedIn is what a scene's Resolve names as not handed in
	// ([Input.NotHandedIn]); nil names none.
	notHandedIn []HolderNotHandedIn
	// cost is the payment a scene's Resolve carries; nil lets
	// [paidHonestly] pay the description's price as its actor.
	cost *Cost
}

// CourierTestSuite is the courier's own tests over its scenes.
type CourierTestSuite struct {
	courierScenes
}

func TestCourierSuite(t *testing.T) {
	suite.Run(t, new(CourierTestSuite))
}

func (s *courierScenes) SetupTest() {
	s.ctx = context.Background()
	s.scenes = &ResolveTestSuite{}
	s.scenes.SetT(s.T())
	s.scenes.SetupTest()
	s.game = s.gameOf(courierSite)
}

// gameOf is the game of the rulebook and a site written as JSON.
func (s *courierScenes) gameOf(site string) *status.Game {
	var written map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(site), &written))
	game, err := shapesGame(written, nil)
	s.Require().NoError(err)
	return game
}

// scene is the test barbarian's sheet.
func (s *courierScenes) scene() *character.Data { return s.scenes.barbarian() }

// member is the test barbarian as id, holding saved, each an id the
// scene's game has unless a test means it not to ([unknownHeld]).
func (s *courierScenes) member(id string, saved ...status.Data) Participant {
	data := s.scenes.barbarian()
	data.ID = id
	data.Statuses = saved
	p := Participant{Character: data}
	s.Empty(unknownHeld(s.game, []Participant{p}, nil), "a scene holds an id the game does not have")
	return p
}

// world is a room holding the hero, the ally and the cleric.
func (s *courierScenes) world() encounter.EncounterData {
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
			HeldStatuses:  noHandsAreObserved{},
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

func (s *courierScenes) resolve(machine Machine, cast ...Participant) (*Output, error) {
	return s.resolveWith(machine, dice.NewRoller(), cast...)
}

func (s *courierScenes) resolveWith(machine Machine, roller dice.Roller, cast ...Participant) (*Output, error) {
	s.Empty(unknownHeld(s.game, cast, nil), "a scene holds an id the game does not have")
	return s.addressed(cast)(resolvePaid(s.ctx, &Input{
		World:        s.world(),
		Participants: cast,
		Machine:      machine,
		Game:         s.game,
		Cost:         s.cost,
		NotHandedIn:  s.notHandedIn,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			HeldStatuses:  noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Roller:        roller,
			Actors:        Actors,
		},
	}))
}

// addressed is [courierScenes.recordable] that also holds out to the
// guard that every member-addressed ending or removal names one of cast
// ([strangersAddressed]).
func (s *courierScenes) addressed(cast []Participant) func(*Output, error) (*Output, error) {
	return func(out *Output, err error) (*Output, error) {
		if err == nil {
			s.Empty(strangersAddressed(out, cast), "an ending addressed to someone who is no participant")
		}
		return s.recordable(out, err)
	}
}

// recordable hands out and err back, holding out to the guard that
// encounter could record every roll it carries ([unrecordable]).
func (s *courierScenes) recordable(out *Output, err error) (*Output, error) {
	if err == nil {
		s.Empty(unrecordable(out), "encounter would refuse to record what the call handed back")
	}
	return out, err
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
// breakRemoved is every removal out's concentration breaks tell, as
// member, ref and reason.
func breakRemoved(out *Output) [][3]string {
	var got [][3]string
	for _, b := range out.ConcentrationBreaks {
		for _, e := range b.Removed {
			got = append(got, [3]string{string(e.Address.MemberID), e.Address.StatusRef, e.Reason})
		}
	}
	return got
}

// endedHas says whether out's Ended tells member's status ref, for any
// reason.
func endedHas(out *Output, member, ref string) bool {
	for _, e := range out.Ended {
		if string(e.Address.MemberID) == member && e.Address.StatusRef == ref {
			return true
		}
	}
	return false
}

func endedReasons(out *Output) [][3]string {
	var got [][3]string
	for _, e := range out.Ended {
		got = append(got, [3]string{string(e.Address.MemberID), e.Address.StatusRef, e.Reason})
	}
	return got
}

func (s *CourierTestSuite) TestAMissingFactRefusesTheFiringAndNamesTheStatus() {
	probe := &courierProbe{at: courierEvent{Holder: heroID, Event: generic.Event{Subject: status.Attacked}}}
	out, err := s.resolve(probe, s.member(heroID, status.Data{ID: "dodging"}, status.Data{ID: "watchful"}))
	s.Require().ErrorIs(err, ErrStatusCannotAnswer)
	s.ErrorContains(err, "watchful")
	s.ErrorContains(err, "seen is missing")
	s.Nil(out)
	s.Equal([]string{"dodging", "watchful"}, heldNames(probe.courier.heldBy(heroID)), "nothing was heard")
}

func (s *CourierTestSuite) TestAskChangesNothing() {
	helped := status.Data{ID: "helped", With: map[string]any{status.GiverHole: allyID}}
	var asked []sourced
	probe := &askProbe{at: courierEvent{Holder: heroID, Event: generic.Event{Subject: status.Attack}}, got: &asked}
	out, err := s.resolve(probe, s.member(heroID, helped))
	s.Require().NoError(err)
	s.Require().Len(asked, 1)
	s.Equal(sourced{Holder: heroID, Status: "helped", Do: status.Mode{Toward: status.ModeAdvantage}, From: status.OriginOfRef(status.RefOf("helped")), Title: "Helped"}, asked[0])
	s.Empty(out.DirtyCharacters, "asking spent nothing")
	s.Equal([]string{"helped"}, heldNames(probe.courier.heldBy(heroID)))

	heard := &courierProbe{at: courierEvent{Holder: heroID, Event: generic.Event{Subject: status.Attack}}}
	out, err = s.resolve(heard, s.member(heroID, helped))
	s.Require().NoError(err)
	s.Equal([]sourced{{Holder: heroID, Status: "helped", Do: status.Mode{Toward: status.ModeAdvantage}, From: status.OriginOfRef(status.RefOf("helped")), Title: "Helped"}}, heard.heard.Answers)
	s.Empty(statusesOf(out, heroID), "the attack spends helped")
	s.Equal([][3]string{{heroID, status.RefOf("helped").String(), string(status.ReasonConsumed)}}, endedReasons(out))
}

func (s *CourierTestSuite) TestGivenCanStopAGiving() {
	giver := status.Data{ID: "starter", With: map[string]any{"what": "sanctuary"}}
	probe := &courierProbe{at: doused(heroID)}
	out, err := s.resolve(probe, s.member(heroID, giver, status.Data{ID: "sanctuary_immune"}))
	s.Require().NoError(err)
	s.Equal([]string{"starter", "sanctuary_immune"}, heldNames(probe.courier.heldBy(heroID)), "sanctuary did not land")
	s.Equal([]givenRecord{{Holder: heroID, Status: "sanctuary", Giver: heroID, Stopped: true}}, probe.courier.given)
	s.Equal([]string{"starter", "sanctuary_immune"}, savedNames(statusesOf(out, heroID)), "nothing landed")
}

// savedNames is the ids of saved, in order.
func savedNames(saved []status.Data) []string {
	var names []string
	for _, d := range saved {
		names = append(names, d.ID)
	}
	return names
}

func (s *CourierTestSuite) TestARecastByTheSameGiverEndsTheEarlierCopy() {
	mine := status.Data{ID: "sanctuary", With: map[string]any{status.GiverHole: courierClericID, status.NumberCasterSaveDC: 13}}
	theirs := status.Data{ID: "sanctuary", With: map[string]any{status.GiverHole: allyID, status.NumberCasterSaveDC: 13}}
	probe := &courierProbe{at: courierEvent{Holder: courierClericID, Event: generic.Event{Subject: status.Doused},
		Parts: map[string][]string{"targets": {heroID}}}}
	out, err := s.resolve(probe, s.member(heroID, mine, theirs), s.member(courierClericID, status.Data{ID: "ward_caster"}), s.member(allyID))
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, status.RefOf("sanctuary").String(), string(status.ReasonRecast)}}, endedReasons(out),
		"Given told the hero who gives it, and the cleric's earlier ward ended")
	held := probe.courier.heldBy(heroID)
	s.Require().Len(held, 2, "the ally's ward stands beside the new one")
	s.Equal(allyID, held[0].Given[status.GiverHole])
	s.Equal(courierClericID, held[1].Given[status.GiverHole])
}

// TestASecondWardOnAnImmuneCreatureChangesNothing: Given is ASKED before it
// is heard ([status.Given]). The cleric's second sanctuary on a hero holding
// sanctuary_immune is stopped by the ask, so Given is never heard and the
// recast ending of the cleric's first ward does not fire: every
// participant's saved statuses are byte-equal to what they came in with.
// (A recast that lands still ends the first ward:
// TestARecastByTheSameGiverEndsTheEarlierCopy.)
func (s *CourierTestSuite) TestASecondWardOnAnImmuneCreatureChangesNothing() {
	mine := status.Data{ID: "sanctuary", With: map[string]any{status.GiverHole: courierClericID, status.NumberCasterSaveDC: 13}}
	cast := []Participant{
		// sanctuary_immune as the game saves it, its 20 turns filled.
		s.member(heroID, mine, status.Data{ID: "sanctuary_immune", Have: map[string]int{"turns": 20}}),
		s.member(courierClericID, status.Data{ID: "ward_caster"}),
	}
	before := map[string][]byte{}
	for _, p := range cast {
		raw, err := json.Marshal(p.Character.Statuses)
		s.Require().NoError(err)
		before[p.Character.ID] = raw
	}
	probe := &courierProbe{at: courierEvent{Holder: courierClericID, Event: generic.Event{Subject: status.Doused},
		Parts: map[string][]string{"targets": {heroID}}}}
	out, err := s.resolve(probe, cast...)
	s.Require().NoError(err)
	s.Empty(endedReasons(out), "the first ward did not end: nothing new was given")
	s.Equal([]givenRecord{{Holder: heroID, Status: "sanctuary", Giver: courierClericID, Stopped: true}}, probe.courier.given)
	for _, ch := range out.DirtyCharacters {
		raw, err := json.Marshal(ch.Statuses)
		s.Require().NoError(err)
		s.JSONEq(string(before[ch.ID]), string(raw), "%s's saved statuses are unchanged", ch.ID)
	}
}

func (s *CourierTestSuite) TestAGivingMissingANumberIsRefusedNamingIt() {
	_, err := s.resolve(&courierProbe{at: doused(heroID)}, s.member(heroID, status.Data{ID: "starter", With: map[string]any{"what": "timed"}}))
	s.Require().ErrorIs(err, ErrGivingRefused)
	s.ErrorContains(err, "timed")
	s.ErrorContains(err, "turn_ends")
}

func (s *CourierTestSuite) TestTheHoldersSpellSaveDCIsANumber() {
	cleric := s.scene()
	cleric.ClassID = "cleric"
	cleric.ID = courierClericID
	probe := &askProbe{at: doused(courierClericID), got: new([]sourced)}
	_, err := s.resolve(probe, Participant{Character: cleric})
	s.Require().NoError(err)
	numbers := statusHolderNumbers(probe.courier.cast, courierClericID)
	s.Positive(numbers[statusNumberSaveDC], "a cleric's sheet casts, so save_dc is known")
	s.NotContains(statusHolderNumbers(probe.courier.cast, courierClericID+"-absent"), statusNumberSaveDC)
}

// Door: statusHolderNumbers, the numbers resolution fills a holder's steps
// from. They are its sheet's own numbers, the one list status.Holdable and
// status.ReadSheet read (proficiency among them), with save_dc beside them
// for a sheet that casts: a status given because its holder could read it
// is never refused by resolution for a number missing from another list.
func (s *CourierTestSuite) TestTheHoldersNumbersAreItsSheetsNumbers() {
	cleric := s.scene()
	cleric.ClassID = "cleric"
	cleric.ID = courierClericID
	probe := &askProbe{at: doused(courierClericID), got: new([]sourced)}
	_, err := s.resolve(probe, Participant{Character: cleric})
	s.Require().NoError(err)
	facts, creature := sheetFactsOf(probe.courier.cast, courierClericID)
	s.Require().True(creature)
	s.Require().Contains(facts.Numbers, "proficiency")
	numbers := statusHolderNumbers(probe.courier.cast, courierClericID)
	s.Require().Contains(numbers, statusNumberSaveDC)
	sheet := maps.Clone(numbers)
	delete(sheet, statusNumberSaveDC)
	s.Equal(facts.Numbers, sheet)
}

func (s *CourierTestSuite) TestTheDefaultChooserTakesAPayableOffer() {
	out, err := s.resolve(&courierProbe{at: doused(heroID), chooser: takeEveryOffer{}}, s.member(heroID, status.Data{ID: "asked"}))
	s.Require().NoError(err)
	s.Nil(out.Posed)
	s.Equal([]string{"taken"}, words(out))
}

func (s *CourierTestSuite) TestLinkEndedSaysHowManyRemain() {
	heroism := status.Data{ID: "heroism", Link: "L", Have: map[string]int{"turns": 1}}
	focus := status.Data{ID: "focus", Link: "L"}
	cast := []Participant{s.member(heroID, heroism), s.member(allyID, heroism), s.member(courierClericID, focus)}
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
		{courierClericID, status.RefOf("focus").String(), "rule"},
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
	s.Equal("L", out.Ended[0].Address.Link, "the link is the ended address's source")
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
	s.Empty(endedReasons(out), "a status never held is no removal")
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

// shapesGame is the rulebook's game with shapes beside it, written in the
// rules' own shape ([status.Game.WithShapes]: a test's statuses no
// author's words say), and world as the world's list when it is not nil.
func shapesGame(shapes, world map[string]json.RawMessage) (*status.Game, error) {
	game, err := status.RulebookGame().WithWorld(world)
	if err != nil {
		return nil, err
	}
	return game.WithShapes(shapes)
}

// misfitBlessed is the rulebook's blessed saved with a pool it does not
// declare: a rulebook status that no longer fits what it was saved with,
// which still fails its holder's load by name. An id nobody has loads
// inert instead ([status.Game.Load]), so a test proving the load ran
// holds this.
var misfitBlessed = status.Data{ID: "blessed", Have: map[string]int{"stale": 1}}
