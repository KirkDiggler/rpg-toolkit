// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

const (
	roundDrunk     = "drunk:hero"
	firstCup       = "coffee:first"
	secondCup      = "coffee:second"
	afterCoffee    = `{"ends_after_given":{"status":"coffee","rounds":4}}`
	halvedByCoffee = `{"rounds_halve_when_given":"coffee"}`
	coffeeWords    = `{"name":"Coffee","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],` +
		`"when_given":[{"heal":1}],"again":"refused"}`
)

func coffeeRef() core.Ref { return core.Ref{Module: "site", Type: "statuses", ID: "coffee"} }

func (s *GiveStatusTestSuite) giveRoundStatus(in *Input, compiled *status.CompileOutput, source core.Ref,
	giver, receiver, application string,
) *GiveStatusOutput {
	out, err := s.callRoundGive(in, compiled, source, giver, receiver, application)
	s.Require().NoError(err)
	return out
}

func (s *GiveStatusTestSuite) callRoundGive(in *Input, compiled *status.CompileOutput, source core.Ref,
	giver, receiver, application string,
) (*GiveStatusOutput, error) {
	return GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: in, Member: receiver, SourceID: giver, Source: source, ApplicationID: application,
		Library: compiled.Library, StatusID: compiled.DefinitionID, Name: compiled.Name,
		WhenGiven: compiled.WhenGiven, Again: compiled.Again, HoldsNothing: compiled.HoldsNothing,
	})
}

func (s *GiveStatusTestSuite) holdRoundDrunk(fixtures *ContestDamageTestSuite, maintenance string, rounds int, kept bool) *Input {
	keeping := ""
	if kept {
		keeping = `"kept_by":"giver",`
	}
	words := `{"name":"Drunk",` + keeping + `"changes":[{"disadvantage":"saves"}],"again":"refused",` +
		`"maintenance":[{"ends_on":"rest"},` + maintenance + `]}`
	compile := &status.CompileInput{ID: "drunk", Status: json.RawMessage(words), AllowUnreleased: true}
	if rounds > 0 {
		compile.Until = &status.Until{Rounds: rounds}
	}
	compiled, err := status.Compile(compile)
	s.Require().NoError(err)
	in := s.interaction(fixtures, Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)})
	out := s.giveRoundStatus(in, compiled, core.Ref{Module: "site", Type: "statuses", ID: "drunk"}, bardID, heroID, roundDrunk)
	s.Empty(out.Resolved.StatusRoundCountChanges, "loading or first holding Drunk does not announce a count")
	s.followRoundSheets(fixtures, in, out.Resolved)
	return in
}

func (s *GiveStatusTestSuite) followRoundSheets(fixtures *ContestDamageTestSuite, in *Input, out *Output) {
	for i, participant := range in.Participants {
		in.Participants[i].Character = s.sheetOr(fixtures, out, participant.ID(), participant.Character)
	}
}

func (s *GiveStatusTestSuite) cup(in *Input, compiled *status.CompileOutput, member, application string) *GiveStatusOutput {
	return s.giveRoundStatus(in, compiled, coffeeRef(), bardID, member, application)
}

func beganAfterCoffee(member string) StatusRoundCountChange {
	return StatusRoundCountChange{Member: member, ApplicationID: roundDrunk, CountName: "after-given", Rounds: 4}
}

func halvedByCup(member string) StatusRoundCountChange {
	return StatusRoundCountChange{Member: member, ApplicationID: roundDrunk, Numerator: 1, Denominator: 2, RoundDown: true, Cause: "coffee"}
}
