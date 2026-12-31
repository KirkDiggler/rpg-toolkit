// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// giving_cause_test.go is what gave a status and how deep it now runs,
// through the session's doors (rpg-project#2057; encounter v0.349.4): every
// status-given result the session records carries the rules' cause
// (resolution's From and FromLink, as the record's Origin) and a deepening
// (Deepened), and the session's reader hands both to a host on its
// ActivationResult. An activation's results, a cast's and a giving a held
// status's step made (tellGivings) each copy them.

// toldResults is every ActivationResult the act stream handed member, in order.
func toldResults(scene *activationEventScene, member string) []session.ActivationResult {
	var out []session.ActivationResult
	for _, act := range scene.stream.acts {
		if body, ok := act.Body.(session.ActivateAct); ok && act.Recipient == member {
			out = append(out, body.Results...)
		}
	}
	return out
}

// toldNamed is the last ActivationResult named name handed member.
func toldNamed(t *testing.T, scene *activationEventScene, member, name string) session.ActivationResult {
	t.Helper()
	var found *session.ActivationResult
	for _, r := range toldResults(scene, member) {
		if r.Name == name {
			found = &r
		}
	}
	require.NotNil(t, found, "%s was told %s", member, name)
	return *found
}

// TestAnActivationsGivingSaysWhatGaveIt: Frenzy's raging and frenzied are
// told with what gave them, the feature, on the record and to the host.
func TestAnActivationsGivingSaysWhatGaveIt(t *testing.T) {
	scene := berserkerScene(t)
	frenzy(t, scene)

	frenzied := toldNamed(t, scene, "alice", "Frenzied")
	require.Equal(t, &session.ResultOrigin{Kind: string(status.OriginRef), ID: refs.Features.Frenzy().String()}, frenzied.Origin)
	require.Nil(t, frenzied.Deepened, "a giving that put a copy on did not deepen one")
	for _, beat := range beatsNamed(scene.since(t, "alice"), encounter.BeatActivationResult) {
		if r := resultOf(t, beat); r.Name == "Frenzied" {
			require.NotNil(t, r.Origin, "the record carries it")
			require.Equal(t, refs.Features.Frenzy().String(), r.Origin.ID)
		}
	}
}

// TestTheExhaustionAnEndingGivesSaysItsCause: her rage ends, frenzied with
// it, and the exhaustion frenzied's ending gives (told by tellGivings) says
// what gave it: frenzied, under its held copy's link, so a reader pairs the
// giving with the ending that made it.
func TestTheExhaustionAnEndingGivesSaysItsCause(t *testing.T) {
	scene := berserkerScene(t)
	frenzy(t, scene)
	link := toldNamed(t, scene, "alice", "Frenzied").Link
	roundBackToAlice(t, scene)
	roundBackToAlice(t, scene)

	exhaustion := toldNamed(t, scene, "alice", "Exhaustion")
	require.NotNil(t, exhaustion.Origin)
	require.Equal(t, refs.Statuses.Frenzied().String(), exhaustion.Origin.ID)
	require.Equal(t, link, exhaustion.Origin.Link, "the link of the copy whose ending gave it")
	require.Nil(t, exhaustion.Deepened)
}

// TestAnExhaustionGivenOnTopSaysHowDeep: a frenzied sheet holding one level
// comes to a run; the first rest ends the frenzy, whose ending deepens her
// exhaustion from 1 to 2 (the rest then recovers one), and that giving is
// told with its deepening.
func TestAnExhaustionGivenOnTopSaysHowDeep(t *testing.T) {
	held := exhaustedSheet(t)
	first := berserkerScene(t)
	frenzy(t, first)
	sheet := withExhaustion(t, cloneSheet(t, storedSheet(t, first.characters, "alice")), held, 1)

	scene := newActivationEventScene(t, sheet, armedFighter("bob"))
	var deepened []activationResult
	for _, beat := range beatsNamed(storyBeats(t, scene.mgr, "sess", "alice"), encounter.BeatActivationResult) {
		if r := resultOf(t, beat); r.Kind == encounter.ResultStatusGiven && r.Name == "Exhaustion" {
			deepened = append(deepened, r)
		}
	}
	require.Len(t, deepened, 1)
	require.NotNil(t, deepened[0].Deepened, "the giving deepened the copy she held")
	require.Equal(t, status.ExhaustionLevel, deepened[0].Deepened.Resource)
	require.Equal(t, 1, deepened[0].Deepened.Before)
	require.Equal(t, 2, deepened[0].Deepened.After)
}

// TestACastsGivingSaysWhatGaveIt: Bless's blessed is told with the spell
// that gave it.
func (s *CastSuite) TestACastsGivingSaysWhatGaveIt() {
	s.sceneWithAllies(blessCleric(), nil, 4)
	s.configureBless(session.StaleTargetRefuse)
	row := s.castRow(spells.Bless)
	_, err := s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Targets: []string{"cleric"}})
	s.Require().NoError(err)
	given := 0
	for _, event := range s.beats(encounter.BeatActivationResult) {
		body := resultOf(s.T(), event)
		if body.Kind != encounter.ResultStatusGiven || body.Name != "Blessed" {
			continue
		}
		given++
		s.Require().NotNil(body.Origin, "a cast's giving says what gave it")
		s.Equal(refs.Spells.Bless().String(), body.Origin.ID)
	}
	s.Positive(given)
}
