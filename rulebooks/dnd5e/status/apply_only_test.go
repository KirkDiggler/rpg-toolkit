// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ApplyOnlySuite is a condition on who receives a giving (call 27a,
// rpg-project#1949): an [status.Apply]'s Only is an [effects.When] over a
// closed set of recipient facts, what each recipient its part names must
// be to receive it. The rulebook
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

// OnlyFacts is the closed set of recipient facts, as a copy: today the
// one fact, recipient_ally, asking only yes (call 27a: the giver's
// allies). A resolver guards that it
// answers each; changing the copy changes nothing. Catches: the set handed
// out as the rulebook's own.
func (s *ApplyOnlySuite) TestOnlyFactsIsAReadOfTheClosedSet() {
	facts := status.OnlyFacts()
	s.Equal(map[effects.Facet][]effects.Value{status.FacetRecipientAlly: {status.Yes}}, facts)
	s.Equal(effects.Facet("recipient_ally"), status.FacetRecipientAlly, "<who>_ally names the one judged, as roller_ally does")
	facts[status.FacetRecipientAlly][0] = "maybe"
	facts["recipient_type"] = []effects.Value{"undead"}
	s.Equal(map[effects.Facet][]effects.Value{status.FacetRecipientAlly: {status.Yes}}, status.OnlyFacts())
}

// Covers is how Only reads: a recipient whose side is not known has no
// recipient_ally and is left out, as a neutral one answering no is; only
// yes receives. Catches: an unknown side read as an ally.
func (s *ApplyOnlySuite) TestARecipientWithNoAnswerIsLeftOut() {
	only := effects.When{status.FacetRecipientAlly: {status.Yes}}
	s.True(only.Covers(effects.Facts{status.FacetRecipientAlly: status.Yes}), "an ally receives")
	s.False(only.Covers(effects.Facts{status.FacetRecipientAlly: status.No}), "neutral or hostile: left out")
	s.False(only.Covers(effects.Facts{}), "side not known: left out")
}

// Door: Game.Check and Decode. A giving to a part may name only
// recipient_ally, to the hearers or to a plural part such as targets, or
// to one named target; it decodes and reads back. Catches: the field
// dropped, or refused where it is sound.
func (s *ApplyOnlySuite) TestAGivingToAPartMayNameOnlyTheGiversAllies() {
	g, err := gameOfShapes(map[string]json.RawMessage{
		"humming": givingHummed(`"to": "hearers", "only": {"recipient_ally": ["yes"]}`),
		"blessed": givingHummed(`"to": "targets", "only": {"recipient_ally": ["yes"]}`),
		"aimed":   givingHummed(`"to": "target", "only": {"recipient_ally": ["yes"]}`),
		"hummed":  hummed,
	})
	s.Require().NoError(err)
	s.Empty(messages(g.Check()))
	for to, text := range map[string]json.RawMessage{
		status.PartHearers: givingHummed(`"to": "hearers", "only": {"recipient_ally": ["yes"]}`),
		"targets":          givingHummed(`"to": "targets", "only": {"recipient_ally": ["yes"]}`),
	} {
		st, err := status.Decode("humming", text)
		s.Require().NoError(err)
		s.Equal(status.Apply{Status: "hummed", To: to, Only: effects.When{status.FacetRecipientAlly: {status.Yes}}}, st.Effects[0].Do[0], to)
	}
}

// Door: Game.Check. What no resolver answers is refused in words: a fact
// outside the set, a value outside the fact's (no, which nothing uses
// yet, among them), a value twice, a fact asking no value, an empty Only,
// and a condition on a giving to its holder. The holder case
// is refused, not allowed: the courier names the holder as the giver when
// the giving names none, and the giver always receives what it gives, so
// the condition would leave no one out and read as though it did.
// Catches: a fact or value let through that resolution cannot answer.
func (s *ApplyOnlySuite) TestAConditionNoResolverAnswersIsRefusedInWords() {
	g, err := gameOfShapes(map[string]json.RawMessage{
		"a_giver":  givingHummed(`"to": "hearers", "only": {"giver_ally": ["yes"]}`),
		"b_maybe":  givingHummed(`"to": "hearers", "only": {"recipient_ally": ["maybe"]}`),
		"b_no":     givingHummed(`"to": "hearers", "only": {"recipient_ally": ["no"]}`),
		"b_twice":  givingHummed(`"to": "hearers", "only": {"recipient_ally": ["yes", "yes"]}`),
		"c_none":   givingHummed(`"to": "hearers", "only": {"recipient_ally": []}`),
		"d_empty":  givingHummed(`"to": "hearers", "only": {}`),
		"e_holder": givingHummed(`"to": "holder", "only": {"recipient_ally": ["yes"]}`),
		"hummed":   hummed,
	})
	s.Require().NoError(err)
	s.Equal([]string{
		`a_giver: effect 0, do 0 ("apply"): apply's only "giver_ally" is not a fact this rulebook reads of a recipient: the facts are recipient_ally`,
		`b_maybe: effect 0, do 0 ("apply"): apply's only "recipient_ally" cannot be "maybe": it takes only yes today`,
		`b_no: effect 0, do 0 ("apply"): apply's only "recipient_ally" cannot be "no": it takes only yes today`,
		`b_twice: effect 0, do 0 ("apply"): apply's only "recipient_ally" names "yes" twice`,
		`c_none: effect 0, do 0 ("apply"): apply's only "recipient_ally" asks no value: name yes`,
		`d_empty: effect 0, do 0 ("apply"): apply's only names no condition: leave it out to give to everyone its part names`,
		`e_holder: effect 0, do 0 ("apply"): apply's only picks among those a part names, and "holder" is the one who gives it, whom only never leaves out: give to a part, or leave only out`,
	}, messages(g.Check()))
}

// Door: the rulebook. Song of Rest gives its song to the hearers on the
// singer's side (2014: "you or any friendly creatures who can hear your
// performance"), its Detail already says so, and its row says who
// receives. Catches: the data wider than its own words; a row that
// ignores the condition.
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
	s.Equal(effects.When{status.FacetRecipientAlly: {status.Yes}}, apply.Only)
	s.Contains(song.Detail, "friendly creatures who hear your performance")
	s.Equal("gives rest_song to hearers on the giver's side", status.SayDo(apply))
}

// Door: Decode. recipient_ally is a fact of a recipient, not of an event:
// an effect's own when refuses it, as it refuses any word it does not
// know. Catches: a recipient fact let into an event's facts, where
// nothing would ever set it.
func (s *ApplyOnlySuite) TestAnEffectsOwnWhenRefusesARecipientFact() {
	_, err := status.Decode("asking", json.RawMessage(
		`{"again": "ignore", "effects": [{"on": ["short_rest"], "when": [{"recipient_ally": ["yes"]}], "do": [{"kind": "apply", "status": "hummed", "to": "hearers"}]}]}`))
	s.EqualError(err, `effect 0: unknown fact "recipient_ally"`)
}
