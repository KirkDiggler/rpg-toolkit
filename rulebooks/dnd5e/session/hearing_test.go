// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// hearing_test.go is hearing through the session (rpg-project#569 R4–R5,
// castle plan Task B3): the sheet seam supplies every member's passive
// Perception on every pull, the composition decides who a sound reaches, and
// the per-recipient story carries the `heard` beat to its one listener.
//
// THE SCENE. Two rooms joined by one open door. In the hall, alice swings at
// a thug — a clang, DC 5 where it is made. Through the door, one hop and so
// DC 10, stand bob (passive 14) and carol (passive 9), and two castle guards
// authored as templates: a keen one trained in Perception (passive 10,
// exactly the DC) and a dull one with no Perception skill (passive 9, 10 +
// WIS 8's -1). Both guards carry the same standing order: when a clang was
// heard, walk toward it.

import (
	"context"
	"encoding/json"
	"regexp"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

type HearingSuite struct {
	suite.Suite

	stream     *fakeStream
	encounters *fakeEncounters
	mgr        *session.Manager
}

func TestHearingSuite(t *testing.T) { suite.Run(t, new(HearingSuite)) }

// The two factions are NEUTRAL to the party, the composition's own hearing
// hall's reason: a creature in no faction is opposed to the party, and a
// fight that formed on first sight would put every listener on the turn
// clock before anybody made a sound. The swing turns the thugs hostile and
// leaves the castle at peace, on the world clock, with time to walk.
const (
	hearingCastle encounter.FactionID = "castle"
	hearingThugs  encounter.FactionID = "thugs"
)

// listener is a fighter whose sheet answers the given passive Perception:
// WIS 14 trained in Perception is 10 + 2 + 2 = 14; WIS 8 untrained is 9.
func listener(id string, wis int, trained bool) *character.Data {
	sheet := armedFighter(id)
	sheet.AbilityScores[abilities.WIS] = wis
	if trained {
		sheet.Skills = map[skills.Skill]shared.ProficiencyLevel{skills.Perception: shared.Proficient}
	}
	return sheet
}

// guardOrders is both guards' standing order: a clang heard in the last few
// rounds sends them toward where it rang. One row, so the `time` key is the
// author's wholly and a guard who heard nothing has no row to pick.
func guardOrders() encounter.Table {
	return encounter.Table{encounter.AnswerTime: {{
		Weight: 1,
		When:   []encounter.When{{Heard: &encounter.HeardWhen{Kind: behavior.Name{Literal: encounter.SoundClang}, Within: 6}}},
		Toward: &encounter.Selector{Word: encounter.SelectorSound},
	}}}
}

// SetupTest opens the scene at each their own (rpg-project#935): this
// suite pins who hears, by their own ears.
func (s *HearingSuite) SetupTest() { s.open(encounter.SharingOwn) }

// open launches the scene afresh, the party's sharing dial at sharing.
func (s *HearingSuite) open(sharing encounter.Sharing) {
	s.stream = &fakeStream{}
	s.encounters = newFakeEncounters()
	characters := newFakeCharacters(
		armedFighter("alice"),
		listener("bob", 14, true),
		listener("carol", 8, false),
	)
	sessions := newFakeSessions()
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(s.stream),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Driver(),
		Sessions: sessions, Encounters: s.encounters,
		Characters: characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr

	keen := monsterAt("keen", "dnd5e:monsters:keen-guard", 9, 3)
	dull := monsterAt("dull", "dnd5e:monsters:dull-guard", 11, 1)
	thug := monsterAt("thug", refs.Monsters.Goblin().String(), 2, 1)
	keen.Faction, dull.Faction, thug.Faction = string(hearingCastle), string(hearingCastle), string(hearingThugs)
	keen.Behaviors, dull.Behaviors = ordinaryBehavior(guardOrders()), ordinaryBehavior(guardOrders())

	sc := scene{
		Field: encounter.FieldInput{
			Canvas:  pointyCanvas(),
			Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 6, 5), rectRegion("barracks", 6, 0, 6, 5)},
			Walls:   hexSeamWallsFrom(6, 0, 5, 1),
			Doors: []encounter.DoorInput{{
				ID: "door", Edges: []encounter.DoorEdge{{From: hexCell(5, 1), To: hexCell(6, 1)}}, State: encounter.DoorIsOpen(),
			}},
			Factions: []encounter.FactionInput{{ID: hearingCastle}, {ID: hearingThugs}},
			Sharing:  sharing,
			Dispositions: []encounter.DispositionInput{
				{Between: [2]encounter.FactionID{hearingCastle, encounter.FactionParty}, Stance: encounter.StanceNeutral},
				{Between: [2]encounter.FactionID{hearingThugs, encounter.FactionParty}, Stance: encounter.StanceNeutral},
			},
		},
		Party:    []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 8, 0), seatAt("carol", 6, 4)},
		Monsters: []dungeonspec.MonsterPlacement{keen, dull, thug},
		Endings:  []encounter.EndingInput{{Key: "out", Trigger: encounter.TriggerExternal{}}},
	}
	in := sceneInput(sc)
	in.Dungeon.Templates = map[string]dungeonspec.TemplateSpec{
		// Passive 10: 10, WIS 6's -2, trained Perception's +2.
		"keen-guard": {
			Base: "dnd5e:monsters:human", Abilities: map[string]int{"wis": 6},
			Skills: []string{"perception"}, Weapons: []string{"dnd5e:weapons:spear"},
		},
		// Passive 9: no Perception skill, so 10 + WIS 8's -1 — the
		// stat block's own answer, read by the session and never computed.
		"dull-guard": {
			Base: "dnd5e:monsters:human", Abilities: map[string]int{"wis": 8},
			Weapons: []string{"dnd5e:weapons:spear"},
		},
	}
	_, err = s.mgr.Launch(context.Background(), in)
	s.Require().NoError(err)
	// alice and the thug on one authored turn clock, alice active, for
	// launchOnClock's reason: the scene is about the swing's noise, not how a
	// fight forms. Everyone else stays on the world clock.
	authorTurnClock(s.T(), s.encounters, "sess", []string{"alice", "thug"}, 0)
	s.stream.published = nil
}

// swing is alice's attack on the thug: struck or missed, it is a clang.
func (s *HearingSuite) swing() {
	_, err := s.mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: "thug",
		DeclarationID: currentAttackID(s.T(), s.mgr, "sess", "alice"),
	})
	s.Require().NoError(err)
}

// positionOf is where a member stands now, off the stored world.
func (s *HearingSuite) positionOf(member string) spatial.Position {
	s.T().Helper()
	return persistedMonsterPosition(s.T(), s.encounters, member)
}

// heard is a heard beat's payload.
type heard struct {
	Listener string           `json:"listener"`
	Kind     string           `json:"kind"`
	Position spatial.Position `json:"position"`
	Hops     int              `json:"hops"`
}

// heardBy is every heard beat in one member's story.
func (s *HearingSuite) heardBy(member string) []heard {
	s.T().Helper()
	var out []heard
	for _, beat := range beatsNamed(storyBeats(s.T(), s.mgr, "sess", member), encounter.BeatHeard) {
		var h heard
		beat.decode(s.T(), &h)
		out = append(out, h)
	}
	return out
}

// answered is the part of an answered beat a time pick is read by.
type answered struct {
	Creature string `json:"creature"`
	Key      string `json:"key"`
	Word     string `json:"word"`
	Entry    int    `json:"entry"`
}

// aRound makes one round of the world pass: carol paces the barracks' bottom
// row, end to end, until the world clock has had a round — six cells at a
// Human's thirty feet — which is the world's only way to move (somebody
// acts). She makes no sound.
func (s *HearingSuite) aRound() {
	s.T().Helper()
	before := s.encounters.byID[testSession].Clock.HighWater
	for s.encounters.byID[testSession].Clock.HighWater == before {
		at := s.positionOf("carol")
		west, east := hexCell(6, 4), hexCell(10, 4)
		step, end := 1.0, east.X
		if at.X == east.X {
			step, end = -1, west.X
		}
		var path []spatial.Position
		for at.X != end {
			at = spatial.Position{X: at.X + step, Y: at.Y}
			path = append(path, at)
		}
		out, err := s.mgr.Move(context.Background(), &session.MoveInput{Session: "sess", Member: "carol", Path: path})
		s.Require().NoError(err)
		s.Require().Len(out.Steps, len(path), "the whole pace happened")
	}
}

// timePick is the answered beat a creature's last `time` pick wrote, as
// alice's story carries it.
func (s *HearingSuite) timePick(creature string) answered {
	s.T().Helper()
	var last *answered
	for _, beat := range beatsNamed(storyBeats(s.T(), s.mgr, "sess", "alice"), encounter.BeatAnswered) {
		var body answered
		beat.decode(s.T(), &body)
		if body.Creature == creature && body.Key == "behavior/6:policy/time" {
			last = &body
		}
	}
	s.Require().NotNil(last, "%s had time and picked", creature)
	return *last
}

// THE HEADLINE (castle plan B3; the composition's own first case, now through
// the session): the keen guard's passive 10 reaches DC 5 + 5 for the hop,
// so its next `time` pick is the `heard` row and it walks toward the clang
// through the open door. The dull guard's 9 does not, so it has no row to
// pick and stands where it stood. Both numbers came off the stat blocks the
// session holds — the composition was told nothing else.
func (s *HearingSuite) TestAClangCarriesOneOpenDoorToTheKeenEarOnly() {
	keenFrom, dullFrom := s.positionOf("keen"), s.positionOf("dull")
	clang := s.positionOf("alice")

	s.swing()
	s.aRound()

	s.Equal("toward", s.timePick("keen").Word, "the keen guard picked its heard row")
	s.Less(hexSteps(s.positionOf("keen"), clang), hexSteps(keenFrom, clang),
		"and walked toward where the clang rang")

	s.Equal("hold", s.timePick("dull").Word, "the dull guard heard nothing, so no row was eligible")
	s.Equal(-1, s.timePick("dull").Entry)
	s.Equal(dullFrom, s.positionOf("dull"), "and it did not move")
}

// The keen guard keeps walking on the next round too — the sound is held,
// not a one-round nudge — until it stands at the clang.
func (s *HearingSuite) TestTheKeenGuardWalksAllTheWayToTheClang() {
	clang := s.positionOf("alice")

	s.swing()
	s.aRound()
	s.aRound()

	s.LessOrEqual(hexSteps(s.positionOf("keen"), clang), 1, "it walked to where the clang rang")
}

// THE BEAT REACHES ITS LISTENER ONLY. bob (passive 14) stands through the
// door: one hop, DC 10, heard — and his story carries the beat naming the kind,
// the cell it rang on and no maker. carol (passive 9) did not hear it and
// never sees it; alice made it and never sees bob's beat either. Live
// delivery says the same: the act stream handed one hearing perception, to bob.
func (s *HearingSuite) TestOnlyTheListenerWhoHeardIsTold() {
	clang := s.positionOf("alice")

	s.swing()

	s.Equal([]heard{{Listener: "bob", Kind: encounter.SoundClang, Position: clang, Hops: 1}},
		s.heardBy("bob"))
	s.Empty(s.heardBy("carol"), "passive 9 does not reach DC 10 through the door")
	s.Empty(s.heardBy("alice"), "the maker hears nothing, and another listener's beat is not hers")

	var recipients []string
	for _, act := range s.stream.published {
		if body, ok := act.Body.(session.Perception); ok && body.Sense == session.SenseHearing {
			recipients = append(recipients, act.Recipient)
		}
	}
	s.Equal([]string{"bob"}, recipients, "delivered live to the listener alone")

	// HOW HE PERCEIVED IT, at each their own too (rpg-project#935): every
	// perception act carries its one sense, Via empty — the one change the
	// dial's PR makes at `own`.
	for _, act := range s.stream.published {
		if body, ok := act.Body.(session.Perception); ok && body.Sense == session.SenseHearing {
			s.Equal(&session.Perceived{Senses: []session.Sense{session.SenseHearing}}, act.Perceived)
		}
	}
}

// TestAFriendsClangIsSharedViaTheListener is the same swing at shared view
// (rpg-project#935): bob alone heard it, and alice, who made it, and carol,
// who could not hear it through the door, are each sent bob's clang marked
// via bob. Who HEARD is unchanged — the record tells bob alone.
func (s *HearingSuite) TestAFriendsClangIsSharedViaTheListener() {
	s.open(encounter.SharingView)
	clang := s.positionOf("alice")
	s.swing()

	s.Equal([]heard{{Listener: "bob", Kind: encounter.SoundClang, Position: clang, Hops: 1}}, s.heardBy("bob"))
	s.Empty(s.heardBy("carol"), "the record still tells bob alone")
	s.Empty(s.heardBy("alice"))

	got := map[string]*session.Perceived{}
	for _, act := range s.stream.published {
		if body, ok := act.Body.(session.Perception); ok && body.Sense == session.SenseHearing {
			s.Require().NotContains(got, act.Recipient, "one clang each")
			s.Equal(clang, body.Heard.Cell)
			got[act.Recipient] = act.Perceived
		}
	}
	bob := session.Party{Kind: session.PartyMember, ID: "bob"}
	s.Equal(map[string]*session.Perceived{
		"bob":   {Senses: []session.Sense{session.SenseHearing}},
		"alice": {Senses: []session.Sense{session.SenseHearing}, Via: []session.Party{bob}},
		"carol": {Senses: []session.Sense{session.SenseHearing}, Via: []session.Party{bob}},
	}, got)
}

// TestSharingChangesNothingTheRulesDecided is the hard wall (rpg-project#935):
// the same swing at each their own and at shared view writes the same
// record, entry for entry and audience for audience, and leaves every player
// the same bar to act from. The merge lives only in the act read path — no
// offer, check, verb or rule reads what it builds.
func (s *HearingSuite) TestSharingChangesNothingTheRulesDecided() {
	type run struct {
		record []string
		bars   map[string]*session.AffordOutput
	}
	play := func(sharing encounter.Sharing) run {
		s.open(sharing)
		s.swing()
		enc, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
		s.Require().NoError(err)
		read, err := enc.ReadRecord(&encounter.ReadRecordInput{})
		s.Require().NoError(err)
		ulid := regexp.MustCompile(`[0-9A-HJKMNP-TV-Z]{26}`)
		// THE TWO RUNS ARE OF TWO CONTENTS: the sharing setting is authored,
		// so scene_content's content_hash differs by design (rpg-project#1001);
		// everything the rules decided must not.
		contentHash := regexp.MustCompile(`"content_hash":"[0-9a-f]{64}"`)
		out := run{bars: map[string]*session.AffordOutput{}}
		for _, e := range read.Entries {
			raw, err := json.Marshal(struct {
				Audience any
				Tags     map[string]string
				Payload  json.RawMessage
			}{e.Audience, e.Tags, e.Payload})
			s.Require().NoError(err)
			out.record = append(out.record, contentHash.ReplaceAllString(ulid.ReplaceAllString(string(raw), "<id>"), `"content_hash":"<content>"`))
		}
		for _, m := range []string{"alice", "bob", "carol"} {
			bar, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: m})
			s.Require().NoError(err)
			out.bars[m] = bar
		}
		return out
	}
	own, view := play(encounter.SharingOwn), play(encounter.SharingView)
	s.Require().NotEmpty(own.record)
	s.Equal(own.record, view.record, "the same record, audience for audience")
	s.Equal(own.bars, view.bars, "every bar is the rules', not the dial's")
}
