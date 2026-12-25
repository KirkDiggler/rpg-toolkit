// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// RestSuite covers slice 4's rest done-when: a short rest inside a run spends
// the asked hit dice and tells a beat; asked in a fight it refuses; the hour
// is one clock jump for the party; a broken concentration's area closes.
type RestSuite struct {
	suite.Suite

	sessions   *fakeSessions
	encounters *fakeEncounters
	characters *fakeCharacters
	stream     *fakeStream
	mgr        *session.Manager
	// marks is each member's last story seq when the scene was handed over.
	marks map[string]uint64
	// statusesLive hosts the next launch with statuses live
	// ([session.Config.StatusesLive]) and its sheets on statuses; each test
	// starts with it off.
	statusesLive bool
}

// SetupTest starts each test with statuses not live.
func (s *RestSuite) SetupTest() { s.statusesLive = false }

func TestRestSuite(t *testing.T) { suite.Run(t, new(RestSuite)) }

// woundedFighter has three hit dice to spend and room to heal.
func woundedFighter(id string) *character.Data {
	data := withHitDice(armedFighter(id), 3)
	data.HitPoints = 10
	return data
}

func (s *RestSuite) start(sc scene, alice, bob *character.Data, areas ...encounter.SightAreaData) {
	s.launch(sc, nil, alice, bob, areas...)
}

// startInFight launches the duel with alice's turn already running.
func (s *RestSuite) startInFight(alice, bob *character.Data) {
	s.launch(freeRoamDuelWorld(), duelClock, alice, bob)
}

// launch launches sc, then lays the suite's sheets and sight areas on the
// stored run. Launch long-rests every party member, so a wounded or
// concentrating sheet is written back afterwards, as a rejoin's sheet was;
// the areas stand on the world as the old authored world carried them.
func (s *RestSuite) launch(sc scene, clock []string, alice, bob *character.Data, areas ...encounter.SightAreaData) {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.characters = newFakeCharacters(armedFighter(alice.ID), armedFighter(bob.ID))
	s.stream = &fakeStream{}
	mgr, err := session.NewManager(&session.Config{StatusesLive: s.statusesLive, Record: session.DiscardRecord{}, Acts: session.Told(s.stream), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters,
		Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	launchScene(s.T(), mgr, sc)
	if clock != nil {
		authorTurnClock(s.T(), s.encounters, testSession, clock, 0)
	}
	s.characters.byID[alice.ID] = alice
	s.characters.byID[bob.ID] = bob
	if s.statusesLive {
		holdNoConditions(s.characters, s.sessions, testSession)
	}
	s.encounters.byID[testSession].SightAreas = append(s.encounters.byID[testSession].SightAreas, areas...)
	s.stream.published = nil
	s.marks = map[string]uint64{}
	for _, id := range []string{alice.ID, bob.ID} {
		s.marks[id] = lastSeq(storyBeats(s.T(), mgr, testSession, id))
	}
}

func (s *RestSuite) stored(id string) *character.Data {
	data, err := s.characters.GetCharacter(context.Background(), id)
	s.Require().NoError(err)
	return data
}

func (s *RestSuite) clock() int { return s.encounters.byID[testSession].Clock.HighWater }

// restRemoval is one condition removal a beat carries, in the
// activation-result shape.
type restRemoval struct {
	Kind   string `json:"kind"`
	Target string `json:"target"`
	Ref    string `json:"ref"`
	Reason string `json:"reason"`
}

// restedBeat is a rested beat's payload, the fields these tests read.
type restedBeat struct {
	Member             string   `json:"member"`
	Kind               string   `json:"kind"`
	HitDiceSpent       int      `json:"hit_dice_spent"`
	ResourcesRefilled  []string `json:"resources_refilled"`
	ConcentrationEnded []struct {
		Caster  string           `json:"caster"`
		Spell   session.SpellRef `json:"spell"`
		Reason  string           `json:"reason"`
		Removed []restRemoval    `json:"removed"`
	} `json:"concentration_ended"`
	Ended []restRemoval `json:"ended"`
}

// toldSince is what recipient's story gained since the scene was handed over.
func (s *RestSuite) toldSince(recipient string) []witnessed {
	return storyBeatsAfter(s.T(), s.mgr, testSession, recipient, s.marks[recipient])
}

// restedTo is every rest beat recipient was told since the scene was handed
// over.
func (s *RestSuite) restedTo(recipient string) []restedBeat {
	var out []restedBeat
	for _, beat := range beatsNamed(s.toldSince(recipient), encounter.BeatRested) {
		var body restedBeat
		beat.decode(s.T(), &body)
		out = append(out, body)
	}
	return out
}

func (s *RestSuite) TestAShortRestSpendsTheAskedHitDiceAndTellsABeat() {
	s.start(freeRoamDuelWorld(), woundedFighter("alice"), armedFighter("bob"))
	before := s.clock()

	out, err := s.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "alice", HitDice: 2}},
	})
	s.Require().NoError(err)

	alice := s.stored("alice")
	s.Equal(1, alice.Resources[resources.HitDice].Current, "exactly two of three dice spent")
	s.Greater(alice.HitPoints, 10)
	s.Require().Len(out.Rested, 1)
	s.Equal(2, out.Rested[0].HitDiceSpent)
	s.Equal(1, out.Rested[0].HitDiceRemaining)
	s.Equal(alice.HitPoints-10, out.Rested[0].HitPointsRestored)
	s.Require().NotNil(out.Rested[0].Calculation, "the dice's roll is carried")
	s.Contains(out.Saved.Written, "character:alice")
	s.Contains(out.Saved.Written, "encounter:sess")
	s.Equal(before+encounter.RoundsPerHour, s.clock(), "the hour is one jump on the world clock")

	toBob := s.restedTo("bob")
	s.Require().Len(toBob, 1, "the witness hears the rest")
	s.Equal("alice", toBob[0].Member)
	s.Equal(string(session.RestShort), toBob[0].Kind)
	s.Equal(2, toBob[0].HitDiceSpent)
	s.Len(s.restedTo("alice"), 1)
}

func (s *RestSuite) TestThePartyRestsTogetherInOneHour() {
	s.start(freeRoamDuelWorld(), woundedFighter("alice"), woundedFighter("bob"))
	before := s.clock()

	out, err := s.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort,
		Resters: []session.Rester{{Member: "alice", HitDice: 1}, {Member: "bob", HitDice: 0}},
	})
	s.Require().NoError(err)

	s.Require().Len(out.Rested, 2)
	s.Equal(before+encounter.RoundsPerHour, s.clock(), "two resters, one hour")
	s.Equal(3, s.stored("bob").Resources[resources.HitDice].Current, "bob spent none")
	s.Equal(10, s.stored("bob").HitPoints)
	s.Len(s.restedTo("alice"), 2, "one beat per rester")
}

func (s *RestSuite) TestARestInAFightRefusesAndWritesNothing() {
	s.startInFight(woundedFighter("alice"), armedFighter("bob"))
	charSaves, worldSaves := s.characters.saves, s.encounters.saves

	_, err := s.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "alice", HitDice: 1}},
	})
	s.Require().ErrorIs(err, session.ErrInBubble)

	s.Equal(charSaves, s.characters.saves)
	s.Equal(worldSaves, s.encounters.saves)
	s.Equal(3, s.stored("alice").Resources[resources.HitDice].Current)
	s.Empty(s.stream.published)
}

func (s *RestSuite) TestRequestsARunDoesNotTakeAreRefused() {
	s.start(freeRoamDuelWorld(), woundedFighter("alice"), armedFighter("bob"))
	for name, in := range map[string]*session.RestInput{
		"long":     {Session: "sess", Kind: session.RestLong, Resters: []session.Rester{{Member: "alice"}}},
		"nobody":   {Session: "sess", Kind: session.RestShort},
		"twice":    {Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "alice"}, {Member: "alice"}}},
		"too many": {Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "alice", HitDice: 4}}},
	} {
		s.Run(name, func() {
			charSaves := s.characters.saves
			_, err := s.mgr.Rest(context.Background(), in)
			s.Require().ErrorIs(err, session.ErrBadRest)
			s.Equal(charSaves, s.characters.saves)
		})
	}
}

func (s *RestSuite) TestAStrangerCannotRest() {
	s.start(freeRoamDuelWorld(), woundedFighter("alice"), armedFighter("bob"))
	_, err := s.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "carol"}},
	})
	s.Require().ErrorIs(err, session.ErrNoMember)
}

// TestARestEndsConcentrationAndClosesItsArea is the rest's area law: a
// concentration an hour outlasts ends on the rest, and the sight area the
// caster opened is closed through the encounter's own verb after the rest is
// told.
func (s *RestSuite) TestARestEndsConcentrationAndClosesItsArea() {
	bob := withHitDice(armedFighter("bob"), 1)
	holding := fixtureHold(s.T(), holdFixtureInput{Member: "bob", Source: refs.Spells.FogCloud().String(), Name: "Fog Cloud", Turns: 10})
	blob, err := holding.ToJSON()
	s.Require().NoError(err)
	bob.Conditions = []json.RawMessage{blob}

	fog := []encounter.SightAreaData{{
		ID: "fog-bob", SourceID: "bob", Name: "Fog Cloud",
		Center: encounter.PositionData{X: 5, Y: 5}, RadiusFeet: 10,
	}}
	s.start(freeRoamDuelWorld(), armedFighter("alice"), bob, fog...)
	areas, err := s.mgr.Areas(context.Background(), &session.ViewInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err)
	s.Require().Len(areas, 1, "the fog stands before the rest")

	_, err = s.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "bob"}},
	})
	s.Require().NoError(err)

	areas, err = s.mgr.Areas(context.Background(), &session.ViewInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err)
	s.Empty(areas, "the caster's area closed with the concentration")
	for _, raw := range s.stored("bob").Conditions {
		s.NotContains(string(raw), "concentrat", "the concentration ended")
	}
}

// TestTheRestBeatTellsWhatItRefilledAndWhatItEnded is the rest beat's whole
// account (rpg-project#542): the resources the rest refilled by full ref, the
// concentration it ended with its reason, and the condition it took off the
// rester — all on the rester's own beat, carried as the rulebook answered.
func (s *RestSuite) TestTheRestBeatTellsWhatItRefilledAndWhatItEnded() {
	bob := withHitDice(secondWindFighter(s.T(), "bob", 10, 28), 1)
	// Spent: the uses are the shared pool (rulebook v0.227.0), not a feature key.
	bob.Resources[resources.SecondWind] = character.RecoverableResourceData{
		Current: 0, Maximum: 1, ResetType: coreResources.ResetShortRest,
	}
	holding := fixtureHold(s.T(), holdFixtureInput{Member: "bob", Source: refs.Spells.FogCloud().String(), Name: "Fog Cloud", Turns: 10})
	held, err := holding.ToJSON()
	s.Require().NoError(err)
	dodging, err := newDodging("bob").ToJSON()
	s.Require().NoError(err)
	bob.Conditions = []json.RawMessage{held, dodging}
	s.start(freeRoamDuelWorld(), armedFighter("alice"), bob)

	out, err := s.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "bob"}},
	})
	s.Require().NoError(err)

	toAlice := s.restedTo("alice")
	s.Require().Len(toAlice, 1)
	beat := toAlice[0]
	s.Contains(beat.ResourcesRefilled, refs.Features.SecondWind().String(), "Second Wind refilled")
	s.Equal(beat.ResourcesRefilled, out.Rested[0].ResourcesRefilled)
	s.Require().Len(beat.ConcentrationEnded, 1)
	s.Equal(refs.Spells.FogCloud().String(), beat.ConcentrationEnded[0].Spell.Ref)
	s.Equal("rest", beat.ConcentrationEnded[0].Reason)
	endedRefs := make([]string, 0, len(beat.Ended))
	for _, removed := range beat.Ended {
		endedRefs = append(endedRefs, removed.Ref)
		s.Equal("bob", removed.Target)
	}
	s.Contains(endedRefs, refs.Conditions.Dodging().String(), "the rest took dodging off bob")
}

// TestARefusedSecondResterLeavesTheFirstUnwritten: every rester resolves
// before any is saved, so a later rester the rulebook refuses (nine dice
// asked, three held) leaves the first untouched, with no beat told and no
// hour passed.
func (s *RestSuite) TestARefusedSecondResterLeavesTheFirstUnwritten() {
	s.start(freeRoamDuelWorld(), woundedFighter("alice"), woundedFighter("bob"))
	before, charSaves, worldSaves := s.clock(), s.characters.saves, s.encounters.saves

	_, err := s.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort,
		Resters: []session.Rester{{Member: "alice", HitDice: 2}, {Member: "bob", HitDice: 9}},
	})
	s.Require().ErrorIs(err, session.ErrBadRest)

	s.Equal(charSaves, s.characters.saves, "alice's rest was not written")
	s.Equal(10, s.stored("alice").HitPoints)
	s.Equal(3, s.stored("alice").Resources[resources.HitDice].Current)
	s.Equal(worldSaves, s.encounters.saves)
	s.Equal(before, s.clock(), "no hour passed")
	s.Empty(s.stream.published, "no beat")
}

// blessing stands bob concentrating on Bless with its effect on alice.
func (s *RestSuite) blessing(bob, alice *character.Data) {
	holding := fixtureHold(s.T(), holdFixtureInput{Member: "bob", Source: refs.Spells.Bless().String(), Name: "Bless", Turns: 10, Children: []dnd5eEvents.ConditionAddress{{MemberID: "alice", ConditionRef: refs.Conditions.Blessed().String(), SourceID: "bob"}}})
	held, err := holding.ToJSON()
	s.Require().NoError(err)
	bob.Conditions = []json.RawMessage{held}
	bless := fixtureNamed(s.T(), namedFixtureInput{Ref: refs.Conditions.Blessed(), Member: "alice", Source: "bob", Origin: refs.Spells.Bless()})
	blessed, err := bless.ToJSON()
	s.Require().NoError(err)
	alice.Conditions = append(alice.Conditions, blessed)
}

// TestARestEndsAHoldOnAnotherMemberAndSavesTheirSheet is the Others path: bob
// rests, his Bless ends, and the effect it held on alice comes off alice's
// own sheet — saved, and told on bob's rest beat.
func (s *RestSuite) TestARestEndsAHoldOnAnotherMemberAndSavesTheirSheet() {
	alice, bob := armedFighter("alice"), withHitDice(armedFighter("bob"), 1)
	s.blessing(bob, alice)
	s.start(freeRoamDuelWorld(), alice, bob)
	s.Require().True(s.holds("alice", refs.Conditions.Blessed().String()), "alice starts blessed")

	out, err := s.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "bob"}},
	})
	s.Require().NoError(err)

	s.False(s.holds("alice", refs.Conditions.Blessed().String()), "the Bless came off alice's sheet")
	s.Contains(out.Saved.Written, "character:alice")
	beat := s.restedTo("alice")
	s.Require().Len(beat, 1)
	s.Require().Len(beat[0].ConcentrationEnded, 1)
	var removed []string
	for _, r := range beat[0].ConcentrationEnded[0].Removed {
		removed = append(removed, r.Target+":"+r.Ref)
	}
	s.Contains(removed, "alice:"+refs.Conditions.Blessed().String(), "the removal is told on bob's rest beat")
}

// holds reports whether a member's stored sheet carries a condition ref.
func (s *RestSuite) holds(member, ref string) bool {
	for _, raw := range s.stored(member).Conditions {
		var peek struct {
			Ref *core.Ref `json:"ref"`
		}
		if json.Unmarshal(raw, &peek) == nil && peek.Ref != nil && peek.Ref.String() == ref {
			return true
		}
	}
	return false
}

// TestAnAreaClosesAfterTheRestIsTold: the rest beat comes before the
// membership change the closed area tells — cause before consequence.
//
// TOLD ON THE RESTER'S OWN STREAM. Both fighters stand inside bob's Fog
// Cloud, and a sight area screens a deed as it screens a sighting (lead
// ruling on rpg-toolkit#2078: a deed's audience is the one sight answer), so
// alice, in the fog, does not witness bob's rest. The rester always witnesses
// his own act, so the order is asserted where both beats arrive.
func (s *RestSuite) TestAnAreaClosesAfterTheRestIsTold() {
	bob := withHitDice(armedFighter("bob"), 1)
	holding := fixtureHold(s.T(), holdFixtureInput{Member: "bob", Source: refs.Spells.FogCloud().String(), Name: "Fog Cloud", Turns: 10})
	held, err := holding.ToJSON()
	s.Require().NoError(err)
	bob.Conditions = []json.RawMessage{held}
	fog := []encounter.SightAreaData{{
		ID: "fog-bob", SourceID: "bob", Name: "Fog Cloud",
		Center: encounter.PositionData{X: 1, Y: 1}, RadiusFeet: 10,
		Ref: refs.Spells.FogCloud().String(), Told: "In the fog",
	}}
	s.start(freeRoamDuelWorld(), armedFighter("alice"), bob, fog...)

	_, err = s.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "bob"}},
	})
	s.Require().NoError(err)

	// removedFrom is who an activation-result beat took a condition off.
	removedFrom := func(beat witnessed) string {
		var body struct {
			Result *restRemoval `json:"result"`
		}
		beat.decode(s.T(), &body)
		if body.Result == nil || body.Result.Kind != string(encounter.ResultConditionRemoved) {
			return ""
		}
		return body.Result.Target
	}
	var rested, left uint64
	for _, beat := range s.toldSince("bob") {
		if beat.Beat == encounter.BeatRested {
			rested = beat.Seq
		}
		if beat.Beat == encounter.BeatActivationResult && removedFrom(beat) == "bob" {
			left = beat.Seq
		}
	}
	aliceSawTheRest, aliceLeft := false, false
	for _, beat := range s.toldSince("alice") {
		aliceSawTheRest = aliceSawTheRest || beat.Beat == encounter.BeatRested
		aliceLeft = aliceLeft || (beat.Beat == encounter.BeatActivationResult && removedFrom(beat) == "alice")
	}
	s.Require().NotZero(rested, "bob is told his own rest")
	s.Require().NotZero(left, "bob is told he left the area his rest closed")
	s.Less(rested, left, "the rest is told before the area it closed")
	s.True(aliceLeft, "alice is told she left the closed area")
	s.False(aliceSawTheRest, "the fog screened bob's rest from alice")
}
