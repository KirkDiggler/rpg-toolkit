// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// thing_notes_test.go is A THING KEEPS NOTES, WRITTEN WHERE IT LIES
// (rpg-project#1409, story rpg-project#1408): a creature's routine writes a
// note in a prop of the site, in the store creatures keep their own notes in,
// under the thing's own key, and the note says who wrote it. Every test
// stands on the gate-book site (one room, a gate, three guards, a book) or on
// a variant of it; none opens the castle.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/intel"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	gateBookFixture = "testdata/gate-book-site.yaml"
	theBook         = "gate-book"
	bookTopic       = "admitted"
	bookVisitor     = encounter.MemberID("visitor")
	bookWriter      = encounter.MemberID("gate-1")
	bookFarWriter   = encounter.MemberID("gate-3")
)

// bookKey is the book's own key in the store: how the engine qualifies a
// prop's identity ([encounter] sightProp), and the key the load check names.
const bookKey = core.EntityID("prop|" + theBook)

// bookSite is one run of the site: the visitor at the party start and the
// three guards where the file posts them.
type bookSite struct {
	enc  *encounter.Encounter
	down map[encounter.MemberID]bool
}

func gateBookSource(t *testing.T) string {
	t.Helper()
	return string(readFixture(t, gateBookFixture))
}

// openTheBookSite seats the visitor and the cast of compiled, with down
// naming who the host reports down.
func openTheBookSite(t *testing.T, compiled dungeonspec.Compiled, down ...encounter.MemberID) *bookSite {
	t.Helper()
	standing := &castleStanding{down: map[encounter.MemberID]bool{}}
	for _, id := range down {
		standing.down[id] = true
	}
	members := []encounter.MemberInput{{ID: bookVisitor, Kind: encounter.KindPlayer, Position: compiled.PartyStart[0].At}}
	for _, m := range compiled.Monsters {
		members = append(members, encounter.MemberInput{
			ID: encounter.MemberID(m.MemberID), Kind: encounter.KindMonster, Position: m.At, Faction: encounter.FactionID(m.Faction),
			Behaviors: m.Behaviors, Options: m.Options, Outcomes: m.Outcomes, RoleOutcomes: m.RoleOutcomes,
		})
	}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field:        compiled.Field,
		Members:      members,
		Endings:      []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Retention:    encounter.RetentionUnbounded,
		Capabilities: bookCapabilities(standing),
	})
	require.NoError(t, err)

	return &bookSite{enc: enc, down: standing.down}
}

// bookCapabilities is what the host supplies on this site, for a run and for
// a load alike.
func bookCapabilities(standing *castleStanding) encounter.Capabilities {
	return encounter.Capabilities{
		Sheets:        hearingSheets{},
		Sight:         everyoneSeesTheWholeMap{},
		Equipment:     encounter.UnobservedEquipment{},
		Conditions:    encounter.UnobservedEquipment{},
		Participation: standing,
		Initiative:    orderAsGiven{},
		Driver:        encounter.BehaviorDriver{},
		Roller:        rollsOne{},
		CheckResolver: nothingIsEverFound{},
		Witness:       nobodyPerceivesAnything{},
		Actors: encounter.Actors{
			Striker:   noAttacksExpected{},
			Mover:     quietMover{},
			Announcer: quietAnnouncer{},
		},
	}
}

// claim has the visitor make the claim to guard, and it holds: the guard's
// machine steps into `admitted`.
func (s *bookSite) claim(t *testing.T, guard encounter.MemberID) {
	t.Helper()
	_, err := s.enc.Speak(context.Background(), &encounter.SpeakInput{
		Range: 10, Actor: bookVisitor, Target: guard, OptionID: "claim", Skill: "persuasion",
		Beaten: true, DC: 10, Total: 15, Roller: rollsOne{},
	})
	require.NoError(t, err)
}

// bookNote is what the book holds on the topic about subject, as stored: its
// decoded payload, and whether it holds one.
func bookNote(enc *encounter.Encounter, subject encounter.MemberID) (note struct{ As, By string }, held bool) {
	topics := enc.ToData().Perception.Intel.Holdings[bookKey][intel.Subject("member|"+string(subject))]
	holding, held := topics[intel.Topic(bookTopic)]
	if !held {
		return note, false
	}
	_ = json.Unmarshal(holding.Payload, &note)

	return note, true
}

// workRecords is every behaviour-work record the run kept, decoded.
func workRecords(t *testing.T, enc *encounter.Encounter) []map[string]any {
	t.Helper()
	out, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	require.NoError(t, err)
	var rows []map[string]any
	for _, entry := range out.Entries {
		var row map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &row))
		if row["beat"] == encounter.BeatBehaviorWork {
			rows = append(rows, row)
		}
	}

	return rows
}

func TestDungeonspec_AGuardWithinReachWritesInTheBook(t *testing.T) {
	site := openTheBookSite(t, loadContent(t, gateBookFixture))
	_, held := bookNote(site.enc, bookVisitor)
	require.False(t, held, "precondition: the book holds nothing yet")

	site.claim(t, bookWriter)

	note, held := bookNote(site.enc, bookVisitor)
	require.True(t, held, "the claim held, he entered admitted, and wrote that the visitor was admitted in the book beside him")
	require.Equal(t, "yes", note.As, "the note carries its value")
	require.Equal(t, string(bookWriter), note.By, "and says who wrote it")
}

func TestDungeonspec_AGuardOutOfReachWritesNothingAndTheRecordSaysWhy(t *testing.T) {
	// Every guard hears the claim, so both are stood away from the book: gate-1
	// at the far end of the hall beside gate-3.
	compiled := loadContent(t, gateBookFixture)
	for i := range compiled.Monsters {
		if compiled.Monsters[i].ID == string(bookWriter) {
			compiled.Monsters[i].At = spatial.Position{X: 7, Y: 0}
		}
	}
	site := openTheBookSite(t, compiled)

	site.claim(t, bookWriter)

	_, held := bookNote(site.enc, bookVisitor)
	require.False(t, held, "both guards stand away from the book: nothing is written in it")
	require.Contains(t, string(mustJSON(t, site.enc.ToData().Perception.Intel.Holdings[core.EntityID("member|"+string(bookFarWriter))])), bookTopic,
		"his own note, the other consequence of the same state, still lands")
	rows := workRecords(t, site.enc)
	require.Len(t, rows, 2, "one record each says the write did not happen")
	for _, row := range rows {
		require.Equal(t, "not_written", row["status"])
		require.Equal(t, theBook, row["thing"])
		require.Contains(t, row["reason"], "out of reach")
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)

	return raw
}

func TestDungeonspec_ACarriedBookIsNotWrittenIn(t *testing.T) {
	source := strings.Replace(gateBookSource(t), "    arrangementDeclarations: {}\n",
		"    arrangementDeclarations: {}\n    propBindings:\n      gate-book: { holdable: true }\n", 1)
	site := openTheBookSite(t, loadSource(t, source))
	_, err := site.enc.Hold(&encounter.HoldInput{Member: bookVisitor, Target: theBook, Range: 10})
	require.NoError(t, err)

	site.claim(t, bookWriter)

	_, held := bookNote(site.enc, bookVisitor)
	require.False(t, held, "the visitor carries the book, and a thing somebody carries is not written in by a routine")
	rows := workRecords(t, site.enc)
	require.NotEmpty(t, rows, "the record says the write did not happen")
	for _, row := range rows {
		require.Contains(t, row["reason"], "carried")
	}
}

func TestDungeonspec_APropNoGiveNamesStillNotesNothing(t *testing.T) {
	source := strings.Replace(gateBookSource(t), "      gate-book: { blocksMovement: false",
		"      gate-lamp: { blocksMovement: false, blocksLineOfSight: false, footprint: { width: 1, depth: 1, offsetX: 0, offsetZ: 0 } }\n      gate-book: { blocksMovement: false", 1)
	source = strings.Replace(source, "    groups: []\n", "    groups: []\n", 1)
	source = strings.Replace(source, "      - { id: gate-book,",
		"      - { id: gate-lamp, kind: prop, assetRef: 'dnd5e:props:books', transform: { x: 1.732, y: 0, z: 0, rotationY: 0 } }\n      - { id: gate-book,", 1)
	site := openTheBookSite(t, loadSource(t, source))

	site.claim(t, bookWriter)

	var observers []string
	for observer := range site.enc.ToData().Perception.Intel.Holdings {
		if strings.HasPrefix(string(observer), "prop|") {
			observers = append(observers, string(observer))
		}
	}
	require.Equal(t, []string{string(bookKey)}, observers, "the book, which a give names, keeps notes; the lamp, which none does, keeps none")
}

func TestDungeonspec_ALineSaidToTheBookStillCannotAskWhatItNoted(t *testing.T) {
	source := strings.Replace(gateBookSource(t), "    arrangementDeclarations: {}\n",
		"    arrangementDeclarations: {}\n    propBindings:\n      gate-book:\n        options:\n"+
			"          - { id: ask, say: \"Who has been admitted?\", requires: { noted: { topic: admitted, about: anyone } } }\n", 1)
	var messages []string
	for _, refused := range refusals(t, source) {
		messages = append(messages, refused.Message)
	}

	require.Contains(t, messages, "a prop notes nothing about anybody, so a line said to one cannot ask what it has noted",
		"the book keeps notes a creature's state writes in it, and a line said to it still cannot read them")
}

func TestDungeonspec_AStateGiveNamesAThingOnlyWhereItIsOne(t *testing.T) {
	const at = "behaviorDefinitions.gate-writer.outcomes.admitted"
	give := func(fields string) string {
		return strings.Replace(gateBookSource(t),
			"        - { give: { topic: admitted, as: yes, to: gate-book, about: the_one_named } }\n",
			"        - give: { topic: admitted, "+fields+" }\n", 1)
	}
	cases := []struct{ name, source, path, sentence string }{
		{"an unknown prop id", give("as: yes, to: gate-bok, about: the_one_named"), at + "[0].give.to",
			"`gate-bok` is not a prop of this site: a state's note is given `to: itself`, the creature whose machine stepped, or `to: <a prop's id>`, a prop of this site it writes in"},
		{"a prop id that is also a who-word",
			strings.Replace(give("as: yes, to: speaker, about: the_one_named"), "gate-book: { blocksMovement", "speaker: { blocksMovement", 1),
			at + "[0].give.to", "`speaker` is both a prop of this site and a who-word"},
		{"a read to somebody else", give("from: gate-book, to: spoken_to"), at + "[0].give.to",
			"a read is given `to: itself`: what a thing is read for, the creature whose machine stepped keeps"},
		{"a read with as", give("from: gate-book, as: yes, to: itself"), at + "[0].give.as",
			"a read takes the thing's notes as they were written: omit as"},
		{"a read with about", give("from: gate-book, to: itself, about: the_one_named"), at + "[0].give.about",
			"a read takes the thing's notes about everyone it has them about: omit about"},
		{"a write heard by carriers", give("as: yes, to: gate-book, about: the_one_named, heard_by: carriers_who_witnessed"),
			at + "[0].give.heard_by", "a note written in a thing is said to nobody, so nobody hears it: omit heard_by"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireRefusedAt(t, refusals(t, tc.source), tc.path, tc.sentence)
		})
	}
	t.Run("a line's row naming a thing", func(t *testing.T) {
		source := strings.Replace(gateBookSource(t),
			`{ id: claim, say: "We're expected.", check: [{ ability: persuasion, dc: 10 }] }`,
			`{ id: claim, say: "We're expected.", check: [{ ability: persuasion, dc: 10 }], success: [{ say: In., give: { topic: admitted, to: gate-book, about: speaker } }] }`, 1)
		errs := refusals(t, source)
		requireRefusedAt(t, errs, "room.room.monsterBindings.gate-1.options[0].success[0].give.to", "a topic is given")
	})
}

func TestDungeonspec_ATheBooksNotesSurviveASaveAndReload(t *testing.T) {
	site := openTheBookSite(t, loadContent(t, gateBookFixture))
	site.claim(t, bookWriter)
	before, held := bookNote(site.enc, bookVisitor)
	require.True(t, held)
	raw, err := json.Marshal(site.enc.ToData())
	require.NoError(t, err)
	var data encounter.EncounterData
	require.NoError(t, json.Unmarshal(raw, &data))

	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: data, Capabilities: bookCapabilities(&castleStanding{down: map[encounter.MemberID]bool{}}),
	})

	require.NoError(t, err, "the load check admits the book as an observer")
	after, held := bookNote(loaded, bookVisitor)
	require.True(t, held, "the book still holds the note")
	require.Equal(t, before, after, "with its value and its writer")
}

func TestDungeonspec_ALoadRefusesAnObserverThatIsNeitherAMemberNorAThingWithNotes(t *testing.T) {
	site := openTheBookSite(t, loadContent(t, gateBookFixture))
	site.claim(t, bookWriter)
	caps := bookCapabilities(&castleStanding{down: map[encounter.MemberID]bool{}})
	load := func(observer core.EntityID, topic intel.Topic) error {
		raw, err := json.Marshal(site.enc.ToData())
		require.NoError(t, err)
		var data encounter.EncounterData
		require.NoError(t, json.Unmarshal(raw, &data))
		data.Perception.Intel.Holdings[observer] = map[intel.Subject]map[intel.Topic]intel.HoldingData{
			"member|" + intel.Subject(bookVisitor): {topic: {Channel: "judgement", Payload: []byte(`{"as":"yes"}`)}},
		}
		_, err = encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: data, Capabilities: caps})
		return err
	}

	require.ErrorIs(t, load("prop|"+theBook, ""), encounter.ErrInvalidData, "a thing holding a sighting is refused")
	require.ErrorIs(t, load("prop|gate-nowhere", "admitted"), encounter.ErrInvalidData, "a thing the field does not have is refused")
	require.ErrorIs(t, load("nobody", "admitted"), encounter.ErrInvalidData, "an observer that is no member and no prop is refused")
	require.NoError(t, load("prop|"+theBook, "admitted"), "the book, holding a named topic, is admitted")
}

// A WORD THE COMPILER ACCEPTS DOES SOMETHING OR IS REFUSED WITH A SENTENCE: a
// give is read in a creature's line row, a prop's line row, a table row and a
// state, and `from:` and a prop `to:` are refused in every place but a state.
func TestDungeonspec_AGiveNamingAThingIsRefusedWhereAThingCannotBeNamed(t *testing.T) {
	const claim = `{ id: claim, say: "We're expected.", check: [{ ability: persuasion, dc: 10 }] }`
	const row = "give: { topic: admitted, as: yes, %s, about: speaker }"
	creatureRow := func(fields string) string {
		return strings.Replace(gateBookSource(t), claim,
			strings.TrimSuffix(claim, " }")+", success: [{ say: In., "+fmt.Sprintf(row, fields)+" }] }", 1)
	}
	propRow := func(fields string) string {
		return strings.Replace(gateBookSource(t), "    arrangementDeclarations: {}\n",
			"    arrangementDeclarations: {}\n    propBindings:\n      gate-book:\n        options:\n"+
				"          - { id: look, do: You look., success: [{ say: Seen., "+fmt.Sprintf(row, fields)+" }] }\n", 1)
	}
	tableRow := func(fields string) string {
		return strings.Replace(gateBookSource(t), "    outcomes:\n      admitted:\n",
			"    table:\n      post:\n        - { say: All quiet., "+fmt.Sprintf(row, fields)+" }\n    outcomes:\n      admitted:\n", 1)
	}
	const rowAt = "room.room.monsterBindings.gate-1.options[0].success[0].give"
	cases := []struct{ name, source, path, sentence string }{
		{"a creature's row reading a thing", creatureRow("from: gate-book, to: spoken_to"), rowAt + ".from",
			"a line's row gives a note to the creature the line was said to and cannot read a thing: omit from"},
		{"a creature's row writing in a thing", creatureRow("to: gate-book"), rowAt + ".to", "a topic is given `to: spoken_to`"},
		{"a prop's row reading a thing", propRow("from: gate-book, to: spoken_to"),
			"room.room.propBindings.gate-book.options[0].success[0].give", "a prop notes nothing about anybody, so a line said to one cannot give it a topic"},
		{"a prop's row writing in a thing", propRow("to: gate-book"),
			"room.room.propBindings.gate-book.options[0].success[0].give", "a prop notes nothing about anybody, so a line said to one cannot give it a topic"},
		{"a table row reading a thing", tableRow("from: gate-book, to: spoken_to"),
			"behaviorDefinitions.gate-writer.table.post[0].give", "give is only on a line's success or failure row: a table row grants nothing"},
		{"a table row writing in a thing", tableRow("to: gate-book"),
			"behaviorDefinitions.gate-writer.table.post[0].give", "give is only on a line's success or failure row: a table row grants nothing"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := refusals(t, tc.source)
			require.NotEmpty(t, errs, "an authored give naming a thing never compiles and is dropped")
			var paths []string
			for _, e := range errs {
				paths = append(paths, e.Path)
			}
			require.Contains(t, paths, tc.path)
			requireRefusedAt(t, errs, tc.path, tc.sentence)
		})
	}
}
