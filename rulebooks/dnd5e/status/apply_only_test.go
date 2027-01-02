// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ApplyOnlySuite is a condition on who receives a giving (call 27a,
// rpg-project#1949): an [status.Apply]'s Only names, from a closed set,
// what each recipient its part names must be to receive it. The rulebook
// declares it; resolution answers it per recipient.
type ApplyOnlySuite struct{ suite.Suite }

func TestApplyOnlySuite(t *testing.T) { suite.Run(t, new(ApplyOnlySuite)) }

// givingHummed is a shape whose one effect, on a short rest, gives "hummed" as
// apply (the rest of an apply step's JSON fields).
func givingHummed(apply string) json.RawMessage {
	return json.RawMessage(`{"again": "ignore", "effects": [{"on": ["short_rest"], "do": [{"kind": "apply", "status": "hummed", ` + apply + `}]}]}`)
}

// hummed is what givingHummed gives.
var hummed = json.RawMessage(`{"again": "ignore", "effects": [{"on": ["hit_dice"], "do": [{"kind": "bonus", "amount": 1}]}]}`)

// OnlyConditions is the closed set, as a copy: today the one condition,
// giver_ally. A driver guards that it answers each; changing the copy
// changes nothing. Catches: the set handed out as the rulebook's own.
func (s *ApplyOnlySuite) TestOnlyConditionsIsAReadOfTheClosedSet() {
	only := status.OnlyConditions()
	s.Equal([]string{status.OnlyGiverAlly}, only)
	s.Equal("giver_ally", status.OnlyGiverAlly, "the word, as a fact names an ally (roller_ally, target_ally)")
	only[0] = "giver_enemy"
	s.Equal([]string{status.OnlyGiverAlly}, status.OnlyConditions())
}

// Door: Game.Check and Decode. A giving to a part may name only
// giver_ally; it decodes and reads back. Catches: the field dropped, or
// refused where it is sound.
func (s *ApplyOnlySuite) TestAGivingToAPartMayNameOnlyTheGiversAllies() {
	g, err := gameOfShapes(map[string]json.RawMessage{
		"humming": givingHummed(`"to": "hearers", "only": ["giver_ally"]`),
		"aimed":   givingHummed(`"to": "target", "only": ["giver_ally"]`),
		"hummed":  hummed,
	})
	s.Require().NoError(err)
	s.Empty(messages(g.Check()))
	st, err := status.Decode("humming", givingHummed(`"to": "hearers", "only": ["giver_ally"]`))
	s.Require().NoError(err)
	s.Equal(status.Apply{Status: "hummed", To: status.PartHearers, Only: []string{status.OnlyGiverAlly}}, st.Effects[0].Do[0])
}

// Door: Game.Check. What no driver answers is refused in words: a
// condition outside the set, one named twice, an empty list, and a
// condition on a giving to its holder. The holder case is refused, not
// allowed: the courier names the holder as the giver when the giving
// names none, and the giver always receives what it gives, so the
// condition would leave no one out and read as though it did. Catches: a
// word let through that resolution cannot answer.
func (s *ApplyOnlySuite) TestAConditionNoDriverAnswersIsRefusedInWords() {
	g, err := gameOfShapes(map[string]json.RawMessage{
		"a_enemy":  givingHummed(`"to": "hearers", "only": ["giver_enemy"]`),
		"b_twice":  givingHummed(`"to": "hearers", "only": ["giver_ally", "giver_ally"]`),
		"c_empty":  givingHummed(`"to": "hearers", "only": []`),
		"d_holder": givingHummed(`"to": "holder", "only": ["giver_ally"]`),
		"hummed":   hummed,
	})
	s.Require().NoError(err)
	s.Equal([]string{
		`a_enemy: effect 0, do 0 ("apply"): apply's only "giver_enemy" is not a condition this rulebook reads: the conditions are giver_ally`,
		`b_twice: effect 0, do 0 ("apply"): apply's only names "giver_ally" twice`,
		`c_empty: effect 0, do 0 ("apply"): apply's only names no condition: leave it out to give to everyone its part names`,
		`d_holder: effect 0, do 0 ("apply"): apply's only picks among those a part names, and "holder" is the one who gives it, whom only never leaves out: give to a part, or leave only out`,
	}, messages(g.Check()))
}

// Door: the rulebook. Song of Rest gives its song to the hearers on the
// singer's side (2014: "you or any friendly creatures who can hear your
// performance"), and its Detail already says so. Catches: the data wider
// than its own words.
func (s *ApplyOnlySuite) TestSongOfRestGivesOnlyToTheSingersAllies() {
	var song status.Status
	for _, st := range status.Rulebook() {
		if st.Name == "song_of_rest" {
			song = st
		}
	}
	s.Require().Len(song.Effects, 1)
	apply, ok := song.Effects[0].Do[0].(status.Apply)
	s.Require().True(ok)
	s.Equal(status.PartHearers, apply.To)
	s.Equal([]string{status.OnlyGiverAlly}, apply.Only)
	s.Contains(song.Detail, "friendly creatures who hear your performance")
}
