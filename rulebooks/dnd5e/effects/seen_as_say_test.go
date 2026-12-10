// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// Everything the seen_as kind hands out is true and pinned by exact text
// (rpg-project#1718).

// 4. THE SENTENCE the part says, in the plain form of its neighbours.
func (s *sayPartSuite) TestSeenAsSaysWhatItSays() {
	s.Equal(SayPartOutput{Does: "its body does drunken-sway"}, s.sayFresh(partOf("p", KindSeenAs, `{"does":"dnd5e:activities:drunken-sway"}`)))
	s.Equal(SayPartOutput{Does: "drawn on it: flames"}, s.sayFresh(partOf("p", KindSeenAs, `{"drawn":"dnd5e:visuals:flames"}`)))
}

// THE DESCRIPTION an assessed effect carries.
func TestSeenAsDescriptionSaysWhatItSays(t *testing.T) {
	for name, tc := range map[string]struct{ params, want string }{
		"the body": {`{"does":"dnd5e:activities:drunken-sway"}`, "Its holder's body does drunken-sway."},
		"drawn":    {`{"drawn":"dnd5e:visuals:green-bubbles"}`, "Drawn on its holder: green-bubbles."},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := seenAsMeaning(json.RawMessage(tc.params))
			require.NoError(t, err)
			require.Equal(t, tc.want, got.description)
		})
	}
}

// AN ID OF FOUR PARTS is said by its last part everywhere it is said: the part,
// its description and the helper the status layer and the bench use.
func (s *sayPartSuite) TestAnIdOfFourPartsIsSaidByItsLastPartEverywhere() {
	const id = "dnd5e:activities:sway:fast"
	s.Equal(SayPartOutput{Does: "its body does fast"}, s.sayFresh(partOf("p", KindSeenAs, `{"does":"`+id+`"}`)))

	got, err := seenAsMeaning(json.RawMessage(`{"does":"` + id + `"}`))
	s.Require().NoError(err)
	s.Equal("Its holder's body does fast.", got.description)
	s.Equal("fast", SeenWords(id))
}
