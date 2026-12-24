// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// sheet_statuses_test.go is THE SESSION TELLS THE ENCOUNTER WHICH SITE STATUSES
// A MEMBER HOLDS (rpg-project#1561): the sheet seam fills
// [encounter.SheetFacts.Statuses] from the loaded sheet, so a creature's own
// `status` row is on its table while the status is held. Played on the small
// site testdata/a-status-gives-disadvantage-walk.yaml, never the castle. Its
// statuses (cursed, marked, steady) are fixtures; a status is given by a line
// said through the Speak door and ends at a rest taken through the Rest door,
// never by writing a sheet by hand.

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// statusesOf is the site status ids the seam tells the encounter the member holds.
func (s *disScene) statusesOf(member string) []string {
	s.t.Helper()
	facts, err := session.SheetFactsForTest(context.Background(), s.mgr, s.run, member)
	require.NoError(s.t, err)

	return facts.Statuses
}

func (s *disScene) shortRest(member string) {
	s.t.Helper()
	_, err := s.mgr.Rest(context.Background(), &session.RestInput{
		Session: s.run, Kind: session.RestShort, Resters: []session.Rester{{Member: member}},
	})
	require.NoError(s.t, err)
}

func TestACharacterGivenAStatusIsToldToHoldItUntilItEnds(t *testing.T) {
	s := newDisScene(t, session.Pass{})
	require.Empty(t, s.statusesOf("alice"), "before the line she holds none")

	s.say("alice", "curse-me")
	require.Equal(t, []string{"cursed"}, s.statusesOf("alice"), "after the line she holds cursed")

	s.shortRest("alice")
	require.Empty(t, s.statusesOf("alice"), "after the rest ended it she holds none again")
}

func TestTwoStatusesAreBothToldEachOnce(t *testing.T) {
	s := newDisScene(t, session.Pass{})
	s.say("alice", "curse-me")
	s.say("alice", "mark-me")
	require.Equal(t, []string{"cursed", "marked"}, s.statusesOf("alice"), "both, in id order")

	s.say("alice", "curse-me")
	require.Equal(t, []string{"cursed", "marked"}, s.statusesOf("alice"),
		"the same status given again under `again: ignored` is still listed once")
}

func TestOnlyTheMembersOwnStatusesAreTold(t *testing.T) {
	s := newDisScene(t, session.Pass{})
	s.say("alice", "curse-me")
	require.Equal(t, []string{"cursed"}, s.statusesOf("alice"), "alice holds it")
	require.Empty(t, s.statusesOf("bob"), "bob, beside her, holds none")
}

// TestAnOrdinaryConditionIsNotAStatus: a character holds conditions the
// rulebook gives it (a free reaction), none of them a site status.
func TestAnOrdinaryConditionIsNotAStatus(t *testing.T) {
	s := newDisScene(t, session.Pass{})
	s.say("alice", "curse-me")

	stored, err := s.chars.GetCharacter(context.Background(), "alice")
	require.NoError(t, err)
	loaded, err := character.Load(context.Background(), stored)
	require.NoError(t, err)
	require.Greater(t, len(loaded.GetConditions()), 1, "precondition: her sheet holds the status and another condition")

	require.Equal(t, []string{"cursed"}, s.statusesOf("alice"), "only the site status is listed")
}

// statusScene is the site with the sparrer a creature a line may be said to,
// whose status the line `steady-me` gives to the one it is said to. hook may
// change the compiled site before it is launched (a hand-built table row: the
// site dialect has no `status` word yet).
func newSheetStatusScene(t *testing.T, hook func(*dungeonspec.Compiled)) *disScene {
	t.Helper()
	s := &disScene{t: t, acts: &actCapture{}, dice: &queueDice{}, run: "sess"}
	s.chars = newFakeCharacters(talkingFighter("alice"), talkingFighter("bob"))
	var err error
	s.mgr, err = session.NewManager(&session.Config{
		Record: session.DiscardRecord{}, Acts: session.Told(s.acts), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice,
		TurnDriver: session.Driver(), Sessions: newFakeSessions(), Encounters: newFakeEncounters(), Characters: s.chars,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(disadvantageSitePath)
	require.NoError(t, err)
	text := string(raw)
	for _, change := range [][2]string{
		{"      sparrer:\n        faction: sparrers\n", "      sparrer:\n        faction: sparrers\n        options:\n          - use: the-curses\n"},
		{"apply_status: { status: steady, to: speaker }", "apply_status: { status: steady, to: spoken_to }"},
	} {
		require.Contains(t, text, change[0], "the site has the text being changed")
		text = strings.Replace(text, change[0], change[1], 1)
	}
	compiled, err := dungeonspec.Load([]byte(text))
	require.NoError(t, err, "the site loads")
	if hook != nil {
		hook(&compiled)
	}
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: s.run, DungeonKey: "disadvantage-site", Dungeon: &compiled, Party: []string{"alice", "bob"},
	})
	require.NoError(t, err)

	return s
}

// sayTo is the member's line said to the target creature.
func (s *disScene) sayTo(member, target, line string) {
	s.t.Helper()
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: s.run, Member: member, Target: target, OptionID: line,
	})
	require.NoError(s.t, err)
}

func TestAMonsterGivenAStatusIsToldToHoldItAndAnotherIsNot(t *testing.T) {
	s := newSheetStatusScene(t, nil)
	require.Empty(t, s.statusesOf("sparrer"), "before the line it holds none")

	s.sayTo("alice", "sparrer", "steady-me")
	require.Equal(t, []string{"steady"}, s.statusesOf("sparrer"), "after the line the creature holds steady")
	require.Empty(t, s.statusesOf("guard-1"), "the creature beside it holds none")
	require.Empty(t, s.statusesOf("alice"), "and the speaker neither: the line gave it to the one spoken to")
}

func TestTheSameStatusGivenTwiceToAMonsterIsListedOnce(t *testing.T) {
	s := newSheetStatusScene(t, nil)
	s.sayTo("alice", "sparrer", "steady-me")
	s.sayTo("bob", "sparrer", "steady-me")
	require.Equal(t, []string{"steady"}, s.statusesOf("sparrer"))
}

// steadyRow is a hand-built row on the sparrer's table that is on it only
// while it holds `steady`.
func withASteadyRow(c *dungeonspec.Compiled) {
	for i := range c.Monsters {
		if c.Monsters[i].ID != "sparrer" {
			continue
		}
		rows := &c.Monsters[i].Behaviors.Instances[0].Instance.Table
		(*rows)[encounter.AnswerTime] = append((*rows)[encounter.AnswerTime], encounter.Answer{
			Weight: 1, When: []encounter.When{{Status: "steady"}}, Attack: &encounter.Selector{Word: encounter.SelectorEnemy},
		})
	}
}

// candidatesOfTheSparrersPick is the table entries that were on the sparrer's
// table when it picked, from the `answered` beat of its turn.
func (s *disScene) candidatesOfTheSparrersPick() []int {
	s.t.Helper()
	var entries []int
	for _, b := range beatsNamed(storyBeats(s.t, s.mgr, s.run, "alice"), encounter.BeatAnswered) {
		if b.Fields["creature"] != "sparrer" {
			continue
		}
		var answered struct {
			Candidates []struct {
				Entry int `json:"entry"`
			} `json:"candidates"`
		}
		b.decode(s.t, &answered)
		entries = nil
		for _, c := range answered.Candidates {
			entries = append(entries, c.Entry)
		}
	}
	require.NotNil(s.t, entries, "the sparrer picked")

	return entries
}

// TestARowOnTheStatusIsOnTheTableOnlyWhileTheCreatureHoldsIt is the point of
// the slice, end to end: the same sparrer, the same hand-built row, a fight
// played through the doors; with the status given by a line the row is among
// the sparrer's candidates when it picks, and without it is not.
func TestARowOnTheStatusIsOnTheTableOnlyWhileTheCreatureHoldsIt(t *testing.T) {
	held := newSheetStatusScene(t, withASteadyRow)
	held.sayTo("alice", "sparrer", "steady-me")
	held.sparrerAttacks(15)
	require.Equal(t, []int{0, 1}, held.candidatesOfTheSparrersPick(), "holding steady, both rows are on its table")

	plain := newSheetStatusScene(t, withASteadyRow)
	plain.sparrerAttacks(15)
	require.Equal(t, []int{0}, plain.candidatesOfTheSparrersPick(), "holding none, the steady row is off it")
}

func TestStatusesAreToldInIdOrderWhateverOrderTheyWereGiven(t *testing.T) {
	s := newDisScene(t, session.Pass{})
	s.say("alice", "mark-me")
	require.Equal(t, []string{"marked"}, s.statusesOf("alice"))
	s.say("alice", "curse-me")
	require.Equal(t, []string{"cursed", "marked"}, s.statusesOf("alice"), "cursed first though given second")
}
