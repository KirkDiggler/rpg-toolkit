// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"encoding/json"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
)

// A held record says what its parts say (rpg-project#1672): Does, Ends and
// Left, in the parts' own order, beside a Display that is exactly what it was.

func (s *linkedDataSuite) describe(config LinkedConditionConfig) *DescribeConditionOutput {
	out, err := DescribeCondition(&DescribeConditionInput{Condition: s.create("holder", config)})
	s.Require().NoError(err)
	return out
}

func (s *linkedDataSuite) TestAHeldStatusWithChangesSaysWhatItDoesAndItsDisplayIsUnchanged() {
	out := s.describe(linkedRecipientConfig())
	s.Equal([]string{"adds 1d4 to the holder's attack rolls and saving throws"}, out.Does)
	s.Equal("Contributes its configured effects under one linked application.", out.Display.Detail)
	s.Equal("Blessed", out.Display.Name)
	s.Empty(out.Ends, "a changing part ends nothing")
	s.Empty(out.Left)
}

func (s *linkedDataSuite) TestAMarkSaysWhatEndsItAndDoesNothing() {
	changing := s.describe(linkedRecipientConfig())
	s.Require().NotEmpty(changing.Does, "positive first: the same reader says something for a status with changes")

	mark := linkedRecipientConfig()
	mark.Bindings.Parts = []dndfx.PartDeclaration{}
	s.Empty(s.describe(mark).Does)

	ending := linkedOwnerConfig()
	ending.Bindings.Parts = []dndfx.PartDeclaration{
		{Key: "fight", Kind: dndfx.KindEndOn, Params: json.RawMessage(`{"beat":"combat_end","reason":"fight_ended"}`), OnTerminal: generic.EndApplication}}
	out := s.describe(ending)
	s.Equal([]string{"when the fight ends"}, out.Ends)
	s.Empty(out.Does)
}

func (s *linkedDataSuite) TestAStatusThatCountsItsOwnTurnsSaysItsEndAndWhatIsLeft() {
	counted := linkedOwnerConfig()
	counted.Bindings.Parts = []dndfx.PartDeclaration{
		{Key: "duration", Kind: dndfx.KindDuration, Params: json.RawMessage(`{"turn_ends":3}`), OnTerminal: generic.EndApplication}}
	out := s.describe(counted)
	s.Equal([]string{"after 3 of its holder's turns"}, out.Ends)
	s.Equal([]string{"3 of its holder's turns left"}, out.Left)
	s.Equal("Contributes its configured effects under one linked application. 3 maintainer turn ends remaining.", out.Display.Detail)
}

// Two counts stand as their parts say them, in the order they are joined, with
// no part key before either: each sentence says which count it is.
func (s *linkedDataSuite) TestTwoCountsStandAsTheirPartsSayThem() {
	two := linkedOwnerConfig()
	two.Bindings.Parts = []dndfx.PartDeclaration{
		{Key: "short", Kind: dndfx.KindDuration, Params: json.RawMessage(`{"turn_ends":1}`), OnTerminal: generic.EndApplication},
		{Key: "long", Kind: dndfx.KindDuration, Params: json.RawMessage(`{"turn_ends":4}`), OnTerminal: generic.EndApplication}}
	out := s.describe(two)
	s.Equal([]string{"1 of its holder's turns left", "4 of its holder's turns left"}, out.Left)
}

func (s *linkedDataSuite) TestAHeldConcentrationSaysWhenItEnds() {
	out := s.describe(linkedOwnerConfig())
	s.Equal([]string{"when the one keeping it up takes damage and fails a Constitution saving throw, or drops to zero hit points", "after 10 of its holder's turns, not counting the first"}, out.Ends)
	s.Equal([]string{"10 of its holder's turns left"}, out.Left)
	s.Equal("Concentrating on Bless", out.Display.Name)
}
