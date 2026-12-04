// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

// answernow_test.go is the door a game table asks a creature's answer table
// through (rpg-project#1560): the same pick as an answer to a spoken line, with
// the caller's die, telling nobody.

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// asked is the goblin's room with a table on the goblin itself, so the door
// has rows to roll. alice is the player; nothing here is hostile.
func (s *AnswerTestSuite) asked(table encounter.Table, options ...encounter.Option) *encounter.Encounter {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:   openAir(),
			Regions:  []encounter.RegionInput{rectRegion("front", 0, 0, 12, 6)},
			Factions: []encounter.FactionInput{{ID: campFaction, Mind: core.EntityID(goblin)}},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 3, Y: 1},
				Faction: campFaction, Behaviors: ordinaryBehavior(withTime(table)), Options: options},
		},
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			Conditions:    encounter.UnobservedEquipment{},
			Sheets:        sheetFacts{goblin: {SpeedFeet: 30}, alice: {}},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	return enc
}

// ways is a table of two ways, weighted 3 and 1.
func ways() encounter.Table {
	return encounter.Table{encounter.AnswerTable: {
		{Weight: 3, Play: "best-two"},
		{Weight: 1, Play: "careful"},
	}}
}

func (s *AnswerTestSuite) askNow(enc *encounter.Encounter, face int, of *int) (*encounter.AnswerNowOutput, error) {
	return enc.AnswerNow(&encounter.AnswerNowInput{
		Creature: goblin, Key: encounter.AnswerTable, Die: rollsFace{face: face, of: of},
	})
}

func (s *AnswerTestSuite) TestAnswerNowPicksFromTheCreaturesTableWithTheCallersDie() {
	enc := s.asked(ways())
	var of int

	out, err := s.askNow(enc, 1, &of)
	s.Require().NoError(err)
	s.Equal("play", out.Word)
	s.Equal("best-two", out.Value)
	s.Equal(400, of, "the die the caller handed through was rolled, over the loaded weights 300 and 100")

	// and the die decides: the last face is the second row.
	second, err := s.askNow(enc, 400, nil)
	s.Require().NoError(err)
	s.Equal("careful", second.Value)
}

func (s *AnswerTestSuite) TestAnswerNowWeightsGiveChance() {
	enc := s.asked(ways())
	for face, want := range map[int]string{1: "best-two", 150: "best-two", 300: "best-two", 301: "careful", 400: "careful"} {
		out, err := s.askNow(enc, face, nil)
		s.Require().NoError(err, "face %d", face)
		s.Equal(want, out.Value, "face %d", face)
	}
}

func (s *AnswerTestSuite) TestAnswerNowReadsAGroupAsASpokenAnswerDoes() {
	enc := s.asked(encounter.Table{encounter.AnswerTable: {
		{Weight: 1, Rows: []encounter.Answer{{Weight: 1, Play: "reckless"}}},
		{Weight: 1, Play: "careful"},
	}})
	out, err := s.askNow(enc, 1, nil)
	s.Require().NoError(err)
	s.Equal("reckless", out.Value, "the pick went into the group")
}

// An ordinary spoken answer appends a told beat; asking a table's key tells
// nobody, and the one thing it writes is a record-only beat. Positive first.
func (s *AnswerTestSuite) TestAnswerNowTellsNobody() {
	spoken := s.front(nil, threat([]encounter.Answer{{Weight: 1, Say: "Fine."}}, nil))
	_, err := spoken.Speak(s.ctx, &encounter.SpeakInput{
		Range: speakReach, OptionID: "threat", Skill: "intimidation", Actor: alice, Target: goblin,
		Beaten: true, DC: 9, Total: 14, Roller: rollsLowest{},
	})
	s.Require().NoError(err)
	s.NotEmpty(s.answeredBeats(spoken, alice), "an ordinary answer is told to those who saw it")

	enc := s.asked(ways())
	storyOf := func(who core.EntityID) string {
		raw, err := json.Marshal(s.allBeats(enc, who))
		s.Require().NoError(err)
		return string(raw)
	}
	aliceBefore, goblinBefore := storyOf(alice), storyOf(goblin)

	_, err = s.askNow(enc, 1, nil)
	s.Require().NoError(err)

	// the record holds it, with no one it was told to.
	read, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	s.Require().NoError(err)
	var recorded []map[string]any
	for _, entry := range read.Entries {
		var beat map[string]any
		s.Require().NoError(json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == encounter.BeatAnswered && beat["key"] == "table" {
			s.Empty(entry.Audience, "told to no one")
			recorded = append(recorded, beat)
		}
	}
	s.Require().Len(recorded, 1)
	s.Equal(string(goblin), recorded[0]["creature"])
	s.Equal("play", recorded[0]["word"])
	s.Equal("best-two", recorded[0]["play"])

	// and no member's story changed by a byte.
	s.Equal(aliceBefore, storyOf(alice), "alice's story")
	s.Equal(goblinBefore, storyOf(goblin), "the goblin's own story")
}

// Each way there is no answer says its own cause, and every one is ErrNoAnswer.
func (s *AnswerTestSuite) TestAnswerNowWithNoEligibleRowIsSilent() {
	// a creature bound to no behavior.
	input := s.setupForAsking(nil)
	input.Members[1].Behaviors = nil
	free, err := encounter.NewEncounter(input)
	s.Require().NoError(err)
	before := s.recordSize(free)
	out, err := s.askNow(free, 1, nil)
	s.Require().ErrorIs(err, encounter.ErrNoAnswer)
	s.Require().ErrorIs(err, behavior.ErrSilent)
	s.Contains(err.Error(), `creature "goblin" is bound to no behavior`)
	s.Nil(out)

	// bound, with no `table` rows: no answer, never a default.
	bare := s.asked(encounter.Table{encounter.AnswerTime: {{Weight: 1, Hold: true}}})
	_, err = s.askNow(bare, 1, nil)
	s.Require().ErrorIs(err, encounter.ErrNoAnswer)
	s.Contains(err.Error(), `is bound to 1 behavior(s), and none has a "table" row`)

	// rows, none eligible: the only row waits on an enemy in reach.
	never := s.asked(encounter.Table{encounter.AnswerTable: {
		{Weight: 1, Play: "careful", When: []encounter.When{{Enemy: encounter.EnemyReach}}},
	}})
	sizeBefore := s.recordSize(never)
	_, err = s.askNow(never, 1, nil)
	s.Require().ErrorIs(err, encounter.ErrNoAnswer)
	s.Contains(err.Error(), `has 1 "table" row(s), and none is eligible now`)
	s.Equal(sizeBefore, s.recordSize(never), "silence writes no beat")
	s.Equal(before, s.recordSize(free))

	// the reasons are three different sentences.
	reasons := map[string]bool{}
	for _, e := range []*encounter.Encounter{free, bare, never} {
		_, err := s.askNow(e, 1, nil)
		reasons[err.Error()] = true
	}
	s.Len(reasons, 3)
}

// An unknown creature and a missing die are refused as such, each in its own words.
func (s *AnswerTestSuite) TestAnswerNowRefusesWhatItCannotAskAbout() {
	_, err := enc(s).AnswerNow(&encounter.AnswerNowInput{Creature: "nobody", Key: encounter.AnswerTable, Die: rollsFace{face: 1}})
	s.Require().ErrorIs(err, encounter.ErrNotMember)
	s.Contains(err.Error(), `"nobody" is not a member of this encounter`)
	s.NotErrorIs(err, encounter.ErrNoAnswer, "an unknown creature is not a silent one")
	_, err = enc(s).AnswerNow(&encounter.AnswerNowInput{Creature: goblin, Key: encounter.AnswerTable})
	s.Require().ErrorIs(err, encounter.ErrNilInput)
	s.Contains(err.Error(), "a die is required")
	_, err = enc(s).AnswerNow(nil)
	s.Require().ErrorIs(err, encounter.ErrNilInput)
}

// The door answers the table key and no other: asking `time` would pick a hold
// nothing acts on and write a beat saying so.
func (s *AnswerTestSuite) TestAnswerNowAnswersOnlyTheTableKey() {
	e := s.asked(ways())
	_, err := s.askNow(e, 1, nil)
	s.Require().NoError(err, "a table ask is answered")
	after := s.recordBytes(e)

	for _, key := range []encounter.AnswerKey{encounter.AnswerTime, encounter.AnswerSuccess, "anything"} {
		out, err := e.AnswerNow(&encounter.AnswerNowInput{Creature: goblin, Key: key, Die: rollsFace{face: 1}})
		s.Require().ErrorIs(err, encounter.ErrBadAnswer, string(key))
		s.Contains(err.Error(), `this door answers the "table" key, and "`+string(key)+`" was asked`)
		s.Nil(out)
	}
	s.Equal(after, s.recordBytes(e), "the record is byte-identical to before the refused asks")
}

// With two behaviors bound, each carrying a `table` row, the first bound is the
// first row of the pick.
func (s *AnswerTestSuite) TestAnswerNowReadsBoundBehaviorsInBoundOrder() {
	pick := func(first, second string) string {
		e := s.askedWith(first, second)
		out, err := s.askNow(e, 1, nil)
		s.Require().NoError(err)
		return out.Value
	}
	s.Equal("best-two", pick("best-two", "careful"), "the first bound wins on the first face")
	s.Equal("careful", pick("careful", "best-two"), "and when the order is reversed, the other does")
}

// recordSize is how many entries the record holds, and recordBytes the record.
func (s *AnswerTestSuite) recordSize(enc *encounter.Encounter) int {
	read, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	s.Require().NoError(err)
	return len(read.Entries)
}

func (s *AnswerTestSuite) recordBytes(enc *encounter.Encounter) string {
	read, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	s.Require().NoError(err)
	var out string
	for _, e := range read.Entries {
		out += string(e.Payload) + "\n"
	}
	return out
}

// askedWith is the goblin's room with TWO behaviors bound, each with one
// `table` row naming a way, the first-named first.
func (s *AnswerTestSuite) askedWith(first, second string) *encounter.Encounter {
	input := s.setupForAsking(nil)
	one := ordinaryBehavior(withTime(encounter.Table{encounter.AnswerTable: {{Weight: 1, Play: first}}}))
	two := ordinaryBehavior(withTime(encounter.Table{encounter.AnswerTable: {{Weight: 1, Play: second}}}))
	two.Instances[0].Instance.ID = "second"
	one.Instances = append(one.Instances, two.Instances...)
	input.Members[1].Behaviors = one
	enc, err := encounter.NewEncounter(input)
	s.Require().NoError(err)

	return enc
}

func enc(s *AnswerTestSuite) *encounter.Encounter { return s.asked(ways()) }

func (s *AnswerTestSuite) TestTheTableKeyTakesOnlyPlayInTheEncounter() {
	for name, row := range map[string]encounter.Answer{
		"a hold":     {Weight: 1, Hold: true},
		"a line":     {Weight: 1, Say: "hello"},
		"a fact":     {Weight: 1, Fact: "f"},
		"an ability": {Weight: 1, Activate: "second wind"},
	} {
		_, err := encounter.NewEncounter(s.setupForAsking(encounter.Table{encounter.AnswerTable: {row}}))
		s.Require().ErrorIs(err, encounter.ErrBadAnswer, name)
	}
	_, err := encounter.NewEncounter(s.setupForAsking(encounter.Table{encounter.AnswerTable: {{Weight: 1, Play: "careful"}}}))
	s.Require().NoError(err, "play is what the table key takes")

	// and play under time is refused.
	_, err = encounter.NewEncounter(s.setupForAsking(encounter.Table{encounter.AnswerTime: {{Weight: 1, Play: "careful"}}}))
	s.Require().ErrorIs(err, encounter.ErrBadAnswer)
	s.Contains(err.Error(), "play")
}

// setupForAsking is the room asked() builds, as the input, so a bad table can be
// refused at Setup.
func (s *AnswerTestSuite) setupForAsking(table encounter.Table) *encounter.SetupInput {
	return &encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:   openAir(),
			Regions:  []encounter.RegionInput{rectRegion("front", 0, 0, 12, 6)},
			Factions: []encounter.FactionInput{{ID: campFaction, Mind: core.EntityID(goblin)}},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 3, Y: 1}, Faction: campFaction, Behaviors: ordinaryBehavior(withTime(table))},
		},
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight: everyoneSeesTheWholeMap{}, Equipment: encounter.UnobservedEquipment{},
			Conditions: encounter.UnobservedEquipment{}, Sheets: sheetFacts{goblin: {SpeedFeet: 30}, alice: {}},
			Participation: everyoneStanding{}, Initiative: orderAsGiven{}, Driver: passDriver{},
			Actors: encounter.Actors{Striker: passStriker{}, Mover: quietMover{}, Announcer: quietAnnouncer{}},
		},
	}
}

// withTime gives a table the `time` rows the fixture's policy picks, so a
// table that only asks about a game still seats.
func withTime(table encounter.Table) encounter.Table {
	out := encounter.Table{encounter.AnswerTime: {{Weight: 1, Hold: true}}}
	for key, rows := range table {
		out[key] = rows
	}

	return out
}

// The way a row plays is saved with the creature and answered the same after a
// reload.
func (s *AnswerTestSuite) TestAPlayRowSurvivesAReload() {
	enc := s.reload(s.asked(ways()))
	out, err := s.askNow(enc, 301, nil)
	s.Require().NoError(err)
	s.Equal("careful", out.Value)
	first, err := s.askNow(enc, 1, nil)
	s.Require().NoError(err)
	s.Equal("best-two", first.Value)
}
