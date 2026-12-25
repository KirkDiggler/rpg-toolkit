// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

const (
	poisonWords = `{"name":"Poisoned","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_when_given":"antidote"}],"again":"refused"}`
	justADose   = `{"name":"Antidote","when_given":[{"heal":2}]}`
)

func antidoteWords(again status.Again) string {
	return `{"name":"Antidote","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],` +
		`"when_given":[{"heal":2}],"again":"` + string(again) + `"}`
}

func (s *GiveStatusTestSuite) giveAntidote(in *Input, compiled *status.CompileOutput, source core.Ref, member string) *GiveStatusOutput {
	out := s.giveRoundStatus(in, compiled, source, bardID, member, "one-antidote")
	saveParty(in, out.Resolved.DirtyCharacters)
	return out
}

func keptCoffeeWords(again status.Again) string {
	return `{"name":"Coffee","kept_by":"giver","changes":[{"advantage":"saves"}],` +
		`"maintenance":[{"ends_on":"rest"}],"again":"` + string(again) + `"}`
}

func (s *GiveStatusTestSuite) partyWaitingForCoffee() *Input {
	in := s.keptParty()
	drunk, err := status.Compile(&status.CompileInput{
		ID: "drunk", AllowUnreleased: true, Until: &status.Until{Rounds: 8},
		Status: json.RawMessage(`{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},` + halvedByCoffee + `],"again":"refused"}`),
	})
	s.Require().NoError(err)
	for _, member := range []string{heroID, companionID, bardID} {
		out := s.giveToPartyMember(in, drunk, member)
		s.Empty(out.StatusRoundCountChanges)
	}
	return in
}

func partyScales(members ...string) []StatusRoundCountChange {
	counts := make([]StatusRoundCountChange, 0, len(members))
	for _, member := range members {
		count := halvedByCup(member)
		count.ApplicationID = "drunk:" + member
		counts = append(counts, count)
	}
	return counts
}
