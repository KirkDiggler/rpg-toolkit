// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// thing_notes_reading_test.go is A THING KEEPS NOTES, READ WHERE IT LIES
// (rpg-project#1409, story rpg-project#1408), the second half: a creature's
// routine reads what is written in a prop, within reach, and comes to hold
// each note as read, its writer kept; he wakes when the note is new to him or
// its value changed, as on a note he is told. Every test stands on the
// gate-book site or a variant of it; none opens the castle.

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/intel"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const bookReader = encounter.MemberID("gate-2")

// failedClaim has the visitor make a claim that fails: the reader's routine
// steps into `reading`; the writers' routines wait for a claim that holds.
func (s *bookSite) failedClaim(t *testing.T, guard encounter.MemberID) {
	t.Helper()
	_, err := s.enc.Speak(context.Background(), &encounter.SpeakInput{
		Range: 10, Actor: bookVisitor, Target: guard, OptionID: "claim", Skill: "persuasion",
		Beaten: false, DC: 10, Total: 4, Roller: rollsOne{},
	})
	require.NoError(t, err)
}

// heldNote is a note a creature holds about the visitor, as stored.
type heldNote struct {
	As, By, Option string
	Channel        string
}

func readersNote(enc *encounter.Encounter, holder encounter.MemberID) (note heldNote, held bool) {
	topics := enc.ToData().Perception.Intel.Holdings[core.EntityID("member|"+string(holder))][intel.Subject("member|"+string(bookVisitor))]
	holding, held := topics[intel.Topic(bookTopic)]
	if !held {
		return note, false
	}
	_ = json.Unmarshal(holding.Payload, &note)
	note.Channel = string(holding.Channel)

	return note, true
}

// stateOf is the state the reader's routine is in.
func stateOf(t *testing.T, enc *encounter.Encounter, member encounter.MemberID) string {
	t.Helper()
	for _, m := range enc.ToData().Members {
		if m.ID != member {
			continue
		}
		raw, err := json.Marshal(m)
		require.NoError(t, err)
		var shape struct {
			Behaviors struct {
				Progress struct {
					Instances []struct {
						Blob struct{ State string } `json:"blob"`
					} `json:"instances"`
				} `json:"progress"`
			} `json:"behaviors"`
		}
		require.NoError(t, json.Unmarshal(raw, &shape))
		require.Len(t, shape.Behaviors.Progress.Instances, 1)
		return shape.Behaviors.Progress.Instances[0].Blob.State
	}
	require.FailNow(t, "no such member", string(member))
	return ""
}

// theBookWrittenAndTheReaderSent is the site after a claim held (gate-1
// wrote) and one failed (gate-2 went to the book).
func theBookWrittenAndTheReaderSent(t *testing.T) *bookSite {
	t.Helper()
	site := openTheBookSite(t, loadContent(t, gateBookFixture))
	site.claim(t, bookWriter)
	_, held := readersNote(site.enc, bookReader)
	require.False(t, held, "precondition: he has read nothing yet")
	site.failedClaim(t, bookWriter)

	return site
}

func TestDungeonspec_AGuardWhoNeverHeardTheWordsReadsTheBook(t *testing.T) {
	site := theBookWrittenAndTheReaderSent(t)

	note, held := readersNote(site.enc, bookReader)

	require.True(t, held, "gate-2 stood by the book, and holds what is written in it about the visitor")
	require.Equal(t, "read", note.Channel, "as read, never as told or judged")
	require.Equal(t, "yes", note.As, "with the value it was written with")
	require.Equal(t, string(bookWriter), note.By, "and the one who wrote it")
}

func TestDungeonspec_AReaderWakesAsOnAToldNote(t *testing.T) {
	site := theBookWrittenAndTheReaderSent(t)

	require.Equal(t, "knows", stateOf(t, site.enc, bookReader),
		"reading it was news to him: his `on: topic:admitted` took him from reading to knows, as a told note would")
}

func TestDungeonspec_ReadingTheSameNoteAgainWakesNobody(t *testing.T) {
	site := theBookWrittenAndTheReaderSent(t)
	first, _ := readersNote(site.enc, bookReader)
	require.Equal(t, "knows", stateOf(t, site.enc, bookReader), "precondition: the first read woke him")

	site.failedClaim(t, bookWriter)

	again, _ := readersNote(site.enc, bookReader)
	require.Equal(t, first, again, "he keeps what he first held")
	require.Equal(t, "reading", stateOf(t, site.enc, bookReader),
		"he went back to the book and read the same note: reading it twice is not being told twice, so nothing woke him")
}

func TestDungeonspec_ReadingAnotherValueReplacesHisNoteAndWakesHim(t *testing.T) {
	site := theBookWrittenAndTheReaderSent(t)
	require.Equal(t, "knows", stateOf(t, site.enc, bookReader), "precondition: the first read woke him")
	// The book now says something else: a save, an edit of the book's note, a load.
	raw, err := json.Marshal(site.enc.ToData())
	require.NoError(t, err)
	var data encounter.EncounterData
	require.NoError(t, json.Unmarshal(raw, &data))
	topics := data.Perception.Intel.Holdings[bookKey][intel.Subject("member|"+string(bookVisitor))]
	holding := topics[intel.Topic(bookTopic)]
	holding.Payload = []byte(`{"as":"no","by":"gate-1"}`)
	topics[intel.Topic(bookTopic)] = holding
	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: data, Capabilities: bookCapabilities(&castleStanding{down: map[encounter.MemberID]bool{}}),
	})
	require.NoError(t, err)
	site = &bookSite{enc: loaded}

	site.failedClaim(t, bookWriter)

	changed, _ := readersNote(site.enc, bookReader)
	require.Equal(t, "no", changed.As, "another value replaces his, as it would a note he is told")
	require.Equal(t, "knows", stateOf(t, site.enc, bookReader), "and wakes him: he went to the book and came away knowing")
}

func TestDungeonspec_ReadingLeavesTheBookAsItWas(t *testing.T) {
	site := openTheBookSite(t, loadContent(t, gateBookFixture))
	site.claim(t, bookWriter)
	before := mustJSON(t, site.enc.ToData().Perception.Intel.Holdings[bookKey])
	require.NotEmpty(t, before)

	site.failedClaim(t, bookWriter)

	_, read := readersNote(site.enc, bookReader)
	require.True(t, read, "precondition: he read it")
	require.JSONEq(t, string(before), string(mustJSON(t, site.enc.ToData().Perception.Intel.Holdings[bookKey])),
		"reading took nothing out of the book")
}

func TestDungeonspec_AReaderOutOfReachReadsNothingAndTheRecordSaysWhy(t *testing.T) {
	compiled := loadContent(t, gateBookFixture)
	for i := range compiled.Monsters {
		if compiled.Monsters[i].ID == string(bookReader) {
			compiled.Monsters[i].At = spatial.Position{X: 7, Y: 0}
		}
	}
	site := openTheBookSite(t, compiled)
	site.claim(t, bookWriter)

	site.failedClaim(t, bookWriter)

	_, held := readersNote(site.enc, bookReader)
	require.False(t, held, "gate-2 stands away from the book: he reads nothing")
	var said []map[string]any
	for _, row := range workRecords(t, site.enc) {
		if row["status"] == "not_read" {
			said = append(said, row)
		}
	}
	require.Len(t, said, 1, "one record says the read did not happen")
	require.Equal(t, theBook, said[0]["thing"])
	require.Contains(t, said[0]["reason"], "out of reach")
}

func TestDungeonspec_ACarriedBookIsNotRead(t *testing.T) {
	source := strings.Replace(gateBookSource(t), "    arrangementDeclarations: {}\n",
		"    arrangementDeclarations: {}\n    propBindings:\n      gate-book: { holdable: true }\n", 1)
	site := openTheBookSite(t, loadSource(t, source))
	site.claim(t, bookWriter)
	_, err := site.enc.Hold(&encounter.HoldInput{Member: bookVisitor, Target: theBook, Range: 10})
	require.NoError(t, err)

	site.failedClaim(t, bookWriter)

	_, held := readersNote(site.enc, bookReader)
	require.False(t, held, "the visitor carries the book, and a thing somebody carries is not read by a routine")
}

func TestDungeonspec_AReadsRefusalsAreTheWritesAndNoOthers(t *testing.T) {
	const at = "behaviorDefinitions.gate-reader.outcomes.reading[0].give"
	read := func(fields string) string {
		return strings.Replace(gateBookSource(t), "        - { give: { topic: admitted, from: gate-book, to: itself } }\n",
			"        - give: { topic: admitted, "+fields+" }\n", 1)
	}
	require.Empty(t, refusals(t, read("from: gate-book, to: itself")), "a read of a thing the site has, to itself, compiles")
	cases := []struct{ name, source, path string }{
		{"an unknown thing", read("from: gate-bok, to: itself"), at + ".from"},
		{"a read to another", read("from: gate-book, to: spoken_to"), at + ".to"},
		{"a read with a value", read("from: gate-book, as: yes, to: itself"), at + ".as"},
		{"a read about someone", read("from: gate-book, to: itself, about: the_one_named"), at + ".about"},
		{"a read heard by carriers", read("from: gate-book, to: itself, heard_by: carriers_who_witnessed"), at + ".heard_by"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var paths []string
			for _, e := range refusals(t, tc.source) {
				paths = append(paths, e.Path)
			}
			require.Contains(t, paths, tc.path)
		})
	}
}

// A WORD THE COMPILER ACCEPTS DOES SOMETHING OR IS REFUSED: `from:` and a
// prop `to:` in the three places a give can hang that no other test names.
func TestDungeonspec_AGiveNamingAThingIsRefusedInAFactionRowABundleAndAConversation(t *testing.T) {
	const naming = "give: { topic: admitted, as: yes, %s, about: speaker }"
	forms := map[string]string{"from:": "from: gate-book, to: spoken_to", "a prop to:": "to: gate-book"}
	places := map[string]func(give string) string{
		"a faction's on: row": func(give string) string {
			return strings.Replace(gateBookSource(t), "factions:\n  - id: watch\n",
				"factions:\n  - id: watch\n    on:\n      time:\n        - { say: All quiet., "+give+" }\n", 1)
		},
		"a bundles: row": func(give string) string {
			source := strings.Replace(gateBookSource(t), "room:\n  version: 3",
				"bundles:\n  chat:\n    rows:\n      - { say: Hello., "+give+" }\nroom:\n  version: 3", 1)
			return strings.Replace(source, "    outcomes:\n      admitted:\n",
				"    table:\n      post:\n        - use: chat\n    outcomes:\n      admitted:\n", 1)
		},
		"a conversation line": func(give string) string {
			source := strings.Replace(gateBookSource(t), "room:\n  version: 3",
				"conversations:\n  talk:\n    lines:\n      - { id: hail, say: Halt., success: [{ say: In., "+give+" }] }\nroom:\n  version: 3", 1)
			return strings.Replace(source, "          - { id: claim,", "          - use: talk\n          - { id: claim,", 1)
		},
	}
	for place, source := range places {
		for form, fields := range forms {
			t.Run(place+" naming "+form, func(t *testing.T) {
				require.NotEmpty(t, refusals(t, source(strings.Replace(naming, "%s", fields, 1))),
					"a give naming a thing there is refused, never compiled and dropped")
			})
		}
	}
}

// THE ORDER AN AUTHOR WRITES A STATE'S ENTRIES IN CHANGES NOTHING ABOUT WHO
// WAKES FOR THEM (rpg-project#1409): what a creature reads is news to the
// state that read it; what he notes for himself is not news to the state that
// noted it, whichever entry is written first.
const (
	readEntry = "        - { give: { topic: admitted, from: gate-book, to: itself } }\n"
	waryEntry = "        - { give: { topic: wary, to: itself, about: the_one_named } }\n"
)

// readerWaitingForWary is the gate-book site whose reader also waits, in the
// state that reads, for a topic he gives himself, with the entries given.
func readerWaitingForWary(t *testing.T, entries ...string) string {
	t.Helper()
	source := gateBookSource(t)
	source = strings.Replace(source, "        knows:\n          transitions:",
		"        noticed: {}\n        knows:\n          transitions:", 1)
	source = strings.Replace(source, "              to: knows\n              reason: he came to hold that someone was admitted\n",
		"              to: knows\n              reason: he came to hold that someone was admitted\n"+
			"            - on: \"topic:wary\"\n              to: noticed\n              reason: he noted that he is wary\n", 1)
	require.Contains(t, source, readEntry)
	return strings.Replace(source, readEntry, strings.Join(entries, ""), 1)
}

func TestDungeonspec_WhatHeNotesForHimselfWakesNobodyWhicheverEntryIsFirst(t *testing.T) {
	cases := []struct {
		name    string
		entries []string
	}{
		{"the give to himself only", []string{waryEntry}},
		{"the give to himself, then the read", []string{waryEntry, readEntry}},
		{"the read, then the give to himself", []string{readEntry, waryEntry}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			site := openTheBookSite(t, loadSource(t, readerWaitingForWary(t, tc.entries...)))

			site.failedClaim(t, bookWriter)

			require.Equal(t, "reading", stateOf(t, site.enc, bookReader),
				"the book is empty, and what he noted for himself was not news to the state that noted it")
		})
	}
}

func TestDungeonspec_AReadWakesTheStateThatReadWhicheverEntryIsFirst(t *testing.T) {
	for name, entries := range map[string][]string{
		"the read first": {readEntry, waryEntry}, "the read last": {waryEntry, readEntry},
	} {
		t.Run(name, func(t *testing.T) {
			site := openTheBookSite(t, loadSource(t, readerWaitingForWary(t, entries...)))
			site.claim(t, bookWriter)

			site.failedClaim(t, bookWriter)

			_, read := readersNote(site.enc, bookReader)
			require.True(t, read, "precondition: he read the note")
			require.Equal(t, "knows", stateOf(t, site.enc, bookReader), "what he read is news to the state that read it")
		})
	}
}

func TestDungeonspec_TheTransitionForWhatHeNotedItselfDoesNotFireWithANoteInTheBook(t *testing.T) {
	for name, entries := range map[string][]string{
		"the read first": {readEntry, waryEntry}, "the read last": {waryEntry, readEntry},
	} {
		t.Run(name, func(t *testing.T) {
			site := openTheBookSite(t, loadSource(t, readerWaitingForWary(t, entries...)))
			site.claim(t, bookWriter)

			site.failedClaim(t, bookWriter)

			require.NotEqual(t, "noticed", stateOf(t, site.enc, bookReader), "the give to himself woke nobody, in either order")
		})
	}
}
