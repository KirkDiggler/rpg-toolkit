// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// ONE ROAD PER ENDING (rpg-project#1742, rpg-project#1670). What a told
// concentration break removes is never also told through the landing's endings:
// a status that is both kept up by concentration and ends by name reaches each
// member once as the break's concentration-ended beat and once as its removal.

// newConcentratingWardedScene is the landing-ended site with Warded, a status
// kept up by concentration that Blade Ward's casting ends by name, and the
// line that gives it to the speaker.
func newConcentratingWardedScene(t *testing.T, sheets ...*character.Data) *statusScene {
	t.Helper()
	s := &statusScene{
		usedUpScene: &usedUpScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), run: "sess"},
		acts:        &actCapture{}, d20: &queueDice{},
	}
	s.chars = newFakeCharacters(sheets...)
	var err error
	s.mgr, err = session.NewManager(&session.Config{
		StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(s.acts), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.d20,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(landingEndedSitePath)
	require.NoError(t, err)
	text := string(raw)
	for _, change := range [][2]string{
		{"statuses:\n", "statuses:\n  warded:\n    name: Warded\n    maintenance: [ { concentration: constitution }, { ends_when_given: blade_ward } ]\n    again: refused\n"},
		{"    lines:\n", "    lines:\n      - id: warded-me\n        say: Make me warded\n        success:\n          - say: Done.\n            apply_status: { status: warded, to: speaker }\n"},
	} {
		require.Contains(t, text, change[0])
		text = strings.Replace(text, change[0], change[1], 1)
	}
	s.compiled, err = dungeonspec.Load([]byte(text))
	require.NoError(t, err, "the site loads")
	party := make([]string, 0, len(sheets))
	for _, sheet := range sheets {
		party = append(party, sheet.ID)
	}
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: s.run, DungeonKey: "warded-site", Dungeon: &s.compiled, Party: party,
	})
	require.NoError(t, err)
	lookAgainOnStatuses(t, s.mgr, s.chars, s.sess, s.run)
	require.True(t, heldOf(t, s.mgr, s.run, party[0]).Statuses, "precondition: %s is read from their statuses", party[0])
	return s
}

// A cast whose applied effect ends a concentrating status: Blade Ward on a
// Warded that concentration keeps up. Alice and bob (who sees her) are each
// handed the cast, the break's concentration end and the removal of Warded once,
// in that order. Carol, behind the wall, is handed the cast's own result and the
// break (a concentration is told to every member) and the removal once.
func TestACastThatEndsAConcentratingStatusIsToldTheEndingOnce(t *testing.T) {
	s := newConcentratingWardedScene(t, castingBard("alice", spells.BladeWard), fighter("bob", 40), fighter("carol", 40))
	s.hideBehindTheCornerWall("carol")
	s.say("alice", "guard-1", "warded-me")
	require.Equal(t, 1, s.holds("alice", "Warded"), "alice holds Warded")
	marks := s.marks()

	require.NoError(t, s.castBladeWard("alice"), "the cast succeeds")

	require.Zero(t, s.holds("alice", "Warded"), "the cast ended Warded")
	told := []string{
		"concentration_ended alice Warded given_blade_ward",
		"removed alice Warded given_blade_ward",
	}
	got := s.toldAll(marks)
	for _, member := range []string{"alice", "bob", "carol"} {
		require.Equal(t, told, got[member], member)
	}
}

// A driven Disengage that ends a creature's concentrating status: the
// skirmisher holds Elusive (concentration, ends when disengaging is given) and
// takes its Disengage. Alice, who sees it, is handed the break and the removal
// once each.
func TestADrivenDisengageThatEndsAConcentratingStatusIsToldTheEndingOnce(t *testing.T) {
	s := newRunWalkScene(t, withTheLines(runWalkSite(t),
		"  elusive:\n    name: Elusive\n    maintenance: [ { concentration: constitution }, { ends_when_given: disengaging } ]\n    again: refused\n",
		"      - id: elusive-guard\n        say: Be elusive\n        success:\n          - say: Done.\n            apply_status: { status: elusive, to: spoken_to }\n"))
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "skirmisher", OptionID: "elusive-guard",
	})
	require.NoError(t, err, "alice speaks to the skirmisher")
	require.Positive(t, s.linkedHeld("skirmisher"), "the skirmisher holds the status before its turn")
	mark := lastSeq(storyBeats(t, s.mgr, "sess", "alice"))

	s.play(1)

	require.Zero(t, s.linkedHeld("skirmisher"), "its sheet has lost the status (the reader that showed it held)")
	require.Equal(t, drivenDisengageEndings(t, s.mgr, "sess", "skirmisher"),
		removalsInStory(t, s, "alice", mark), "alice is handed the removal once")
	ended := 0
	for _, b := range beatsNamed(storyBeatsAfter(t, s.mgr, "sess", "alice", mark), "concentration_ended") {
		ended++
		require.Equal(t, "skirmisher", b.Fields["caster"])
	}
	require.Equal(t, 1, ended, "and the break's concentration end once")
}

// A commanded player whose Ward ends when Prone is given: bob casts Command
// (Grovel) on alice, who fails the save, and her compelled turn applies Prone,
// which ends Bowed (concentration, ends when prone is given). The compelled
// turn's landing has no record step of its own and is handed the break: it is
// told, once, to every member, as the break and then the removal of Bowed.
func TestAGrovelThatEndsAConcentratingStatusOnACommandedPlayerIsToldOnce(t *testing.T) {
	s := newTurnsEndScene(t, session.Driver(), fighter("alice", 40), castingBardWithSpells("bob", spells.Command), fighter("carol", 40))
	s.hideBehindTheCornerWall("carol")
	s.swing("alice", "sparrer")
	s.say("alice", "guard-1", "bow-me")
	require.Equal(t, 1, s.holds("alice", "Bowed"), "alice holds Bowed")
	s.d20.next(1, 1, 1)
	s.endTurn("alice")
	marks := s.marks()
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: s.run, Member: "bob"})
	require.NoError(t, err)
	var id string
	for _, d := range out.Declarations {
		if d.Verb == session.VerbCast && d.Spell != nil && strings.HasSuffix(d.Spell.Ref, "command") && d.Available {
			id = d.ID
		}
	}
	require.NotEmpty(t, id, "bob is offered Command")
	_, err = s.mgr.Cast(context.Background(), &session.CastInput{
		Session: s.run, Member: "bob", DeclarationID: id, Targets: []string{"alice"}, Option: spells.CommandWordGrovel,
	})
	require.NoError(t, err, "the cast succeeds")
	s.passTurnsAround("alice")

	require.Zero(t, s.holds("alice", "Bowed"), "Prone ended Bowed")
	bowed := func(member string) []string {
		var lines []string
		for _, line := range s.toldAbout(member, marks[member]) {
			if strings.Contains(line, "Bowed") {
				lines = append(lines, line)
			}
		}
		return lines
	}
	told := []string{"concentration_ended alice Bowed given_prone", "removed alice Bowed given_prone"}
	require.Equal(t, told, bowed("alice"), "alice")
	require.Equal(t, told, bowed("bob"), "bob")
	require.Equal(t, told, bowed("carol"), "carol")
}
