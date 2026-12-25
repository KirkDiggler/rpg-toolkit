// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func singleStatusRequest(in *Input, compiled *status.CompileOutput, id, receiver string, list bool) *GiveStatusInput {
	if list {
		return partyGiveInput(in, compiled, id, receiver)
	}
	req := partyGiveInput(in, compiled, id)
	req.Member = receiver
	return req
}

func (s *GiveStatusTestSuite) singleRepeatForms(run func(list bool, mode status.Again)) {
	for _, form := range []struct {
		name string
		list bool
	}{{"Member", false}, {"Members", true}} {
		s.Run(form.name, func() {
			for _, mode := range []status.Again{status.AgainRefused, status.AgainStartsOver} {
				s.Run(string(mode), func() { run(form.list, mode) })
			}
		})
	}
}

func partyHealingActions(before, after int) []WhenGivenDone {
	return []WhenGivenDone{
		{Kind: status.WhenGivenHeal, Amount: 2, Applied: after - before, HitPointsBefore: before, HitPointsAfter: after},
		{Kind: status.WhenGivenFadeOut, ForCaller: true},
		{Kind: status.WhenGivenWords, Text: "Take heart.", ForCaller: true},
		{Kind: status.WhenGivenFadeIn, ForCaller: true},
	}
}

func (s *GiveStatusTestSuite) singleStatusAnswer(out *GiveStatusOutput, want GiveStatusReceiverOutcome) {
	s.Require().NotNil(out.Resolved)
	s.Equal([]GiveStatusReceiverOutcome{want}, withoutReceiverAddresses(out.Receivers))
	s.Equal(want.AlreadyHeld, out.AlreadyHeld, "the legacy flag still means receipt")
	s.Equal(want.StartedOver, out.StartedOver)
	s.Equal(want.WhenGiven, out.WhenGiven)
}

func (s *GiveStatusTestSuite) singleRepeatWritesNothing(out *GiveStatusOutput) {
	s.Empty(out.Effects)
	s.Empty(out.Resolved.Ended)
	s.Empty(out.Resolved.ConcentrationBreaks)
	s.Empty(out.Resolved.DirtyCharacters)
	s.Empty(out.Resolved.DirtyMonsters)
}
