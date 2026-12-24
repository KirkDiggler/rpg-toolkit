// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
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

func (s *statusScene) advanceToReviewTurn(member string) {
	s.t.Helper()
	for range len(saveReaders) + 1 {
		turn, err := s.mgr.Turn(context.Background(), &session.TurnInput{Session: s.run, Member: member})
		require.NoError(s.t, err)
		if turn.Active == member {
			return
		}
		s.endTurn(turn.Active)
	}
	s.t.Fatalf("turn did not reach %s", member)
}

// castAtAlice plays Sacred Flame on a holder, scripting its failed Dexterity
// save, then the holder's Constitution answer. Carol is behind the corner wall.
func castAtAlice(t *testing.T, sharing encounter.Sharing, line, held string, con int) (*statusScene, map[string]string) {
	t.Helper()
	cleric := castingCleric()
	cleric.ID, cleric.PlayerID = "bob", "player-bob"
	s := newTurnsEndSceneSharing(t, session.Pass{}, sharing, fighter("alice", 40), cleric, fighter("carol", 40))
	s.hideBehindTheCornerWall("carol")
	s.say("alice", "guard-1", line)
	require.Equal(t, 1, s.holds("alice", held))
	s.swing("alice", "sparrer")
	s.advanceToReviewTurn("bob")
	marks := s.saveActMarks()

	var id string
	for _, d := range s.offered("bob") {
		if d.Spell != nil && d.Spell.Ref == refs.Spells.SacredFlame().String() {
			require.True(t, d.Available, "Sacred Flame is offered")
			id = d.ID
			break
		}
	}
	require.NotEmpty(t, id)
	s.d20.next(1, con)
	_, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: s.run, Member: "bob", Target: "alice", DeclarationID: id,
	})
	require.NoError(t, err)
	return s, marks
}

func TestRuleOneSacredFlameDoesNotAbsorbDazed(t *testing.T) {
	s, marks := castAtAlice(t, encounter.SharingOwn, "daze-me", dazedName, 1)
	want := []string{
		`cast "bob" Sacred Flame; save alice dex dice=[1] total=3 dc=13 beaten=false Sacred Flame`,
		// Save reason waits on the root's saved/save_failed words (ruling C); on statuses today it reads "rule".
		"activate", "save alice con dice=[1] total=3 dc=10 beaten=false Dazed", "removed alice Dazed save_failed",
	}
	require.Equal(t, map[string][]string{"alice": want, "bob": want, "carol": want[:2]}, s.saveLinesByReader(marks, false),
		"on own view Alice and Bob get both accounts; beyond the wall Carol gets only the cast and damage")
}

func TestRuleOneSacredFlameDoesNotAbsorbSong(t *testing.T) {
	s, marks := castAtAlice(t, "", "song-me", songName, 20)
	want := []string{
		`cast "bob" Sacred Flame; save alice dex dice=[1] total=3 dc=13 beaten=false Sacred Flame`,
		"activate", "save alice con dice=[20] total=22 dc=10 beaten=true Song",
	}
	require.Equal(t, map[string][]string{"alice": want, "bob": want, "carol": want}, s.saveLinesByReader(marks, false),
		"every reader gets the concentration save as a row, not a cast damage result")
}

// answerWrathHit returns the aftermath of Bob's attack and Alice's chosen
// reaction in the fight. The optional line gives the attacker Dazed before it.
func answerWrathHit(t *testing.T, daze bool) (*statusScene, map[string]string) {
	t.Helper()
	alice := fighter("alice", 40)
	raw, err := json.Marshal(features.WrathOfTheStormData{
		Ref: refs.Features.WrathOfTheStorm(), ID: "alice-wrath", Name: "Wrath of the Storm", CharacterID: alice.ID,
	})
	require.NoError(t, err)
	alice.Features = append(alice.Features, raw)
	alice.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{
		resources.WrathOfTheStorm: {Current: 1, Maximum: 1, ResetType: coreResources.ResetLongRest},
	}
	alice.Statuses = append(alice.Statuses, domainReaction(t, classes.TempestDomain, 10)...)
	s := newTurnsEndScene(t, session.Pass{}, alice, fighter("bob", 40), fighter("carol", 40))
	if daze {
		s.say("bob", "guard-1", "daze-me")
		require.Equal(t, 1, s.holds("bob", dazedName))
	}
	s.swing("alice", "sparrer")
	s.advanceToReviewTurn("bob")
	marks := s.saveActMarks()
	s.d20.next(20, 1, 1)
	s.swing("bob", "alice")
	row := currentDeclaration(t, s.mgr, s.run, "alice", session.VerbReact)
	require.NotNil(t, row.Reaction)
	require.Equal(t, refs.Features.WrathOfTheStorm().String(), row.Reaction.Ref)
	_, err = s.mgr.React(context.Background(), &session.ReactInput{
		Session: s.run, Member: "alice", DeclarationID: row.ID, Answer: session.Take("thunder"),
	})
	require.NoError(t, err)
	return s, marks
}

func TestRuleOneWrathDoesNotAbsorbDazed(t *testing.T) {
	s, marks := answerWrathHit(t, true)
	want := []string{
		"hit bob->alice", "activate; save bob dex dice=[1] total=3 dc=11 beaten=false Wrath of the Storm",
		// Save reason waits on the root's saved/save_failed words (ruling C); on statuses today it reads "rule".
		"save bob con dice=[1] total=3 dc=10 beaten=false Dazed", "removed bob Dazed save_failed",
	}
	require.Equal(t, map[string][]string{"alice": want, "bob": want, "carol": want}, s.saveLinesByReader(marks, false))
}

func TestRuleTwoRetaliationKeepsActivationHeader(t *testing.T) {
	s, marks := answerWrathHit(t, false)
	for _, reader := range saveReaders {
		var headers []session.ActivateAct
		for _, row := range s.readSaveActs(reader, marks[reader]) {
			if body, ok := row.Body.(session.ActivateAct); ok {
				headers = append(headers, session.ActivateAct{By: body.By, Ability: body.Ability, Target: body.Target})
			}
		}
		require.Equal(t, []session.ActivateAct{{
			By:      session.Party{Kind: session.PartyMember, ID: "alice"},
			Ability: session.AbilityRef{Ref: refs.Features.WrathOfTheStorm().String(), Name: "Wrath of the Storm"},
			Target:  session.Party{Kind: session.PartyMember, ID: "bob"},
		}}, headers, "%s reads the retaliation's header, not a continuation of the strike", reader)
	}
}
