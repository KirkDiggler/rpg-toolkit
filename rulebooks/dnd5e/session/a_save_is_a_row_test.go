// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

var saveReaders = [...]string{"alice", "bob", "carol"}

func (s *statusScene) readSaveActs(member, after string) []session.Act {
	s.t.Helper()
	out, err := s.mgr.Acts(context.Background(), &session.ActsInput{Session: s.run, Member: member, AfterID: after})
	require.NoError(s.t, err)
	return out.Acts
}

func (s *statusScene) saveActMarks() map[string]string {
	s.t.Helper()
	marks := make(map[string]string, len(saveReaders))
	for _, member := range saveReaders {
		acts := s.readSaveActs(member, "")
		require.NotEmpty(s.t, acts, "%s has a baseline of act rows", member)
		marks[member] = acts[len(acts)-1].ID
	}
	return marks
}

func saveLine(saver, ability, source string, roll *session.Roll) string {
	if roll == nil || roll.Against == nil || roll.Beaten == nil {
		return fmt.Sprintf("save %s %s %s without verdict", saver, ability, source)
	}
	return fmt.Sprintf("save %s %s dice=%v total=%d dc=%d beaten=%t %s",
		saver, ability, roll.Dice, roll.Total, *roll.Against, *roll.Beaten, source)
}

// saveActLines selects the rows about the save, its cause and its consequences.
// A baseline and the exact ordered lists pin the audience as well as the order.
func saveActLines(acts []session.Act, boundary bool) []string {
	lines := []string{}
	for _, a := range acts {
		switch body := a.Body.(type) {
		case session.AttackAct:
			lines = append(lines, fmt.Sprintf("%s %s->%s", body.Outcome, body.By.ID, body.To.ID))
		case session.ClockEntry:
			if boundary && body.Mark == session.ClockTurnEnded && body.Turn.Member.ID == "alice" {
				lines = append(lines, "turn_ended alice")
			}
		case session.CastAct:
			line := fmt.Sprintf("cast %q %s", body.By.ID, body.Spell.Name)
			for _, result := range body.Results {
				line += "; " + saveLine(result.Target.ID, result.Ability, body.Spell.Name, result.Save)
			}
			lines = append(lines, line)
		case session.ActivateAct:
			line := "activate"
			for _, save := range body.Saves {
				line += "; " + saveLine(save.Saver.ID, save.Ability, save.Source.Name, &save.Roll)
			}
			lines = append(lines, line)
		case session.SaveResult:
			lines = append(lines, saveLine(body.Saver.ID, body.Ability, body.Source.Name, &body.Roll))
		case session.StateChange:
			if body.Change == session.StateConditionRemoved {
				lines = append(lines, fmt.Sprintf("removed %s %s %s", body.Party.ID, body.Condition.Name, body.Condition.Reason))
			}
			if body.Change == session.StateConcentrationEnded {
				lines = append(lines, fmt.Sprintf("concentration_ended %s %s %s", body.Party.ID,
					body.Concentration.Spell.Name, body.Concentration.Reason))
			}
		}
	}
	return lines
}

func (s *statusScene) saveLinesByReader(marks map[string]string, boundary bool) map[string][]string {
	s.t.Helper()
	lines := make(map[string][]string, len(saveReaders))
	for _, member := range saveReaders {
		lines[member] = saveActLines(s.readSaveActs(member, marks[member]), boundary)
	}
	return lines
}

func TestTurnEndSaveRows(t *testing.T) {
	for _, tc := range []struct {
		name string
		die  int
		held int
		seen []string
	}{
		{"failed save is told without an ending", 1, 1, []string{
			"turn_ended alice", "save alice wis dice=[1] total=2 dc=13 beaten=false Frightened",
		}},
		{"passed save is told before the ending", 20, 0, []string{
			// Save reason waits on the root's saved/save_failed words (ruling C); on statuses today it reads "rule".
			"turn_ended alice", "save alice wis dice=[20] total=21 dc=13 beaten=true Frightened", "removed alice Frightened saved",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := frightenedInAFight(t)
			marks := s.saveActMarks()
			drawn := s.d20.drawn
			s.d20.next(tc.die)

			s.endTurn("alice")

			require.Equal(t, drawn+1, s.d20.drawn, "only one die was rolled")
			require.Equal(t, tc.held, s.holds("alice", frightenedName))
			require.Equal(t, map[string][]string{"alice": tc.seen, "bob": tc.seen, "carol": tc.seen},
				s.saveLinesByReader(marks, true), "shared view also brings Carol Alice's rows behind the wall")
			if tc.die == 1 {
				for _, row := range s.readSaveActs("alice", marks["alice"]) {
					if _, ok := row.Body.(session.SaveResult); ok {
						encoded, err := json.Marshal(row)
						require.NoError(t, err)
						t.Logf("Frightened save row: %s", encoded)
					}
				}
			}
		})
		t.Run(tc.name+" in own view", func(t *testing.T) {
			s := frightenedInAFightSharing(t, encounter.SharingOwn)
			marks := s.saveActMarks()
			s.d20.next(tc.die)

			s.endTurn("alice")

			require.Equal(t, map[string][]string{"alice": tc.seen, "bob": tc.seen, "carol": {"turn_ended alice"}},
				s.saveLinesByReader(marks, true), "own view brings Carol the clock but neither the save nor an ending")
		})
	}
}

func TestDamageSaveRows(t *testing.T) {
	for _, tc := range []struct {
		name string
		die  int
		seen []string
	}{
		{"failed save is between the hit and ending", 1, []string{
			// Save reason waits on the root's saved/save_failed words (ruling C); on statuses today it reads "rule".
			"hit sparrer->alice", "save alice con dice=[1] total=3 dc=10 beaten=false Dazed", "removed alice Dazed save_failed",
		}},
		{"passed save follows the hit without an ending", 20, []string{
			"hit sparrer->alice", "save alice con dice=[20] total=22 dc=10 beaten=true Dazed",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := dazedInAFight(t)
			marks := s.saveActMarks()
			s.d20.next(20, tc.die)

			s.passTurnsAround("alice")

			require.Equal(t, map[string][]string{"alice": tc.seen, "bob": tc.seen, "carol": tc.seen},
				s.saveLinesByReader(marks, false), "shared view also brings Carol Alice's rows behind the wall")
			for _, reader := range saveReaders {
				var strike, save session.Act
				for _, row := range s.readSaveActs(reader, marks[reader]) {
					switch row.Body.(type) {
					case session.AttackAct:
						strike = row
					case session.SaveResult:
						save = row
					}
				}
				require.NotEmpty(t, strike.Act, reader)
				require.Equal(t, strike.Act, save.Act, reader)
				require.Equal(t, "attack", save.Verb, reader)
				require.Equal(t, session.FamilyAct, save.Family, reader)
				require.NotEqual(t, strike.ID, save.ID, "the save has a row of its own")
			}
		})
	}
}

func TestSongSaveRows(t *testing.T) {
	for _, sharing := range []encounter.Sharing{"", encounter.SharingOwn} {
		view := "shared"
		if sharing == encounter.SharingOwn {
			view = "own"
		}
		for _, tc := range []struct {
			name string
			die  int
			seen []string
		}{
			{"passing check has one save row", 20, []string{
				"hit sparrer->alice", "save alice con dice=[20] total=22 dc=10 beaten=true Song",
			}},
			{"failed check precedes both ending rows", 1, []string{
				"hit sparrer->alice", "save alice con dice=[1] total=3 dc=10 beaten=false Song",
				"concentration_ended alice Song damage", "removed alice Song damage",
			}},
		} {
			t.Run(view+"/"+tc.name, func(t *testing.T) {
				s := givenInAFightSharing(t, sharing, 40, "song-me")
				marks := s.saveActMarks()
				s.d20.next(20, tc.die)

				s.passTurnsAround("alice")

				require.Equal(t, map[string][]string{"alice": tc.seen, "bob": tc.seen, "carol": tc.seen},
					s.saveLinesByReader(marks, false), "Carol gets the concentration rows even without shared view")
			})
		}
	}
}

func TestCastSaveStaysInItsRow(t *testing.T) {
	alice := castingCleric()
	alice.ID, alice.PlayerID = "alice", "player-alice"
	s := newTurnsEndScene(t, session.Pass{}, alice, fighter("bob", 40), fighter("carol", 40))
	s.hideBehindTheCornerWall("carol")
	marks := s.saveActMarks()
	s.d20.next(20)
	var castID string
	for _, row := range s.offered("alice") {
		if row.Spell != nil && row.Spell.Ref == refs.Spells.SacredFlame().String() {
			require.True(t, row.Available, "Sacred Flame is available: %+v", row.Why)
			castID = row.ID
			break
		}
	}
	require.NotEmpty(t, castID, "Alice is offered Sacred Flame")

	_, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: s.run, Member: "alice", DeclarationID: castID, Target: "sparrer",
	})
	require.NoError(t, err)

	rows := []string{`cast "alice" Sacred Flame; save sparrer dex dice=[20] total=20 dc=13 beaten=true Sacred Flame`}
	require.Equal(t, map[string][]string{"alice": rows, "bob": rows, "carol": rows}, s.saveLinesByReader(marks, false),
		"the cast has one save inside it and shared view brings the cast to Carol too")
}

func TestAbilitySaveStaysInItsRow(t *testing.T) {
	alice := fighter("alice", 40)
	wrath, err := json.Marshal(features.WrathOfTheStormData{
		Ref: refs.Features.WrathOfTheStorm(), ID: "wrath", Name: "Wrath of the Storm", CharacterID: alice.ID,
	})
	require.NoError(t, err)
	alice.Features = append(alice.Features, wrath)
	alice.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{
		resources.WrathOfTheStorm: {Current: 3, Maximum: 3, ResetType: coreResources.ResetLongRest},
	}
	alice.Statuses = append(alice.Statuses, domainReaction(t, classes.TempestDomain, 16)...)
	s := newTurnsEndScene(t, session.Driver(), alice, fighter("bob", 40), fighter("carol", 40))
	s.hideBehindTheCornerWall("carol")
	s.swing("alice", "sparrer")
	marks := s.saveActMarks()
	s.d20.next(20, 20)
	reactID := wrathAfterSparrersHit(s)

	_, err = s.mgr.React(context.Background(), &session.ReactInput{
		Session: s.run, Member: "alice", DeclarationID: reactID, Answer: session.Take("thunder"),
	})
	require.NoError(t, err)

	rows := []string{"hit sparrer->alice", "activate; save sparrer dex dice=[20] total=20 dc=11 beaten=true Wrath of the Storm"}
	require.Equal(t, map[string][]string{"alice": rows, "bob": rows, "carol": rows}, s.saveLinesByReader(marks, false),
		"the ability has one save inside it and shared view brings the ability to Carol too")
}

func wrathAfterSparrersHit(s *statusScene) string {
	s.t.Helper()
	// Advance through at most this round's three player turns; the sparrer's
	// turn runs inside the advance and pauses on the retaliation window.
	for range 3 {
		turn, err := s.mgr.Turn(context.Background(), &session.TurnInput{Session: s.run, Member: "alice"})
		require.NoError(s.t, err)
		s.endTurn(turn.Active)
		for _, row := range s.offered("alice") {
			if row.Reaction != nil && row.Reaction.Ref == refs.Features.WrathOfTheStorm().String() {
				return row.ID
			}
		}
	}
	s.t.Fatal("the sparrer's scripted hit did not offer Wrath of the Storm")
	return ""
}
