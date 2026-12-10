// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"encoding/json"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
)

// A status says how its holder is seen (rpg-project#1718): a while-held part that
// changes no roll and only answers a question, saying ONE of what the body does
// or what is drawn on it.

// seenAs is the kind's name on the wire; a test pins it here.
const seenAs generic.KindName = "seen_as"

// seenPart is a seen_as part, as a payload on a receiver's record.
func seenPart(params string) dndfx.PartDeclaration {
	return dndfx.PartDeclaration{Key: "seen", Kind: seenAs, Params: json.RawMessage(params), OnTerminal: generic.EndPart}
}

// 1. EACH KIND PARSES AND BINDS.
func (s *partsSuite) TestASeenAsPartSaysWhatTheBodyDoesOrWhatIsDrawn() {
	for name, params := range map[string]string{
		"what the body does": `{"does":"dnd5e:activities:drunken-sway"}`,
		"what is drawn":      `{"drawn":"dnd5e:visuals:flames"}`,
	} {
		s.Run(name, func() {
			s.Require().NoError(dndfx.ValidatePart(&dndfx.ValidatePartInput{Declaration: seenPart(params)}))
			held, err := dndfx.BindPart(partInput("hold", dndfx.KindConcentration, ``))
			s.Require().NoError(err)
			s.Require().Equal(dndfx.PartCapabilities{Concentration: true, Group: "concentration"}, held.Capabilities, "a part that claims something says so")
			bound, err := dndfx.BindPart(&dndfx.BindPartInput{Declaration: seenPart(params), Ref: partInput("seen", seenAs, params).Ref,
				HolderID: "maintainer", ApplicationID: "application-1", DisplayName: "Tipsy", Origin: partInput("seen", seenAs, params).Origin,
				Owner: partOwner(), Address: partOwner()})
			s.Require().NoError(err)
			s.Equal(dndfx.PartCapabilities{}, bound.Capabilities)
		})
	}
}

// 1b. THE REFUSALS, each by its sentence.
func (s *partsSuite) TestASeenAsPartIsRefusedByItsSentences() {
	s.Require().NoError(dndfx.ValidatePart(&dndfx.ValidatePartInput{Declaration: seenPart(`{"does":"dnd5e:activities:drunken-sway"}`)}), "a valid one validates")
	for name, tc := range map[string]struct{ params, says string }{
		"neither":                        {`{}`, `seen_as requires what the body does or what is drawn on it`},
		"both":                           {`{"does":"dnd5e:activities:drunken-sway","drawn":"dnd5e:visuals:flames"}`, `seen_as says one thing, what the body does or what is drawn on it, not both`},
		"an activity of the wrong shape": {`{"does":"drunken-sway"}`, `seen_as does "drunken-sway" is not a ref of the form module:type:id`},
		"a visual of the wrong shape":    {`{"drawn":"dnd5e:flames"}`, `seen_as drawn "dnd5e:flames" is not a ref of the form module:type:id`},
		"a visual given as an activity":  {`{"does":"dnd5e:visuals:flames"}`, `seen_as does "dnd5e:visuals:flames" is not an activity: its type is visuals, and an activity's type is activities`},
		"an activity given as a visual":  {`{"drawn":"dnd5e:activities:drunken-sway"}`, `seen_as drawn "dnd5e:activities:drunken-sway" is not a visual: its type is activities, and a visual's type is visuals`},
		"an unknown member":              {`{"does":"dnd5e:activities:drunken-sway","dc":3}`, ``},
	} {
		s.Run(name, func() {
			err := dndfx.ValidatePart(&dndfx.ValidatePartInput{Declaration: seenPart(tc.params)})
			s.Require().Error(err)
			if tc.says == "" {
				s.ErrorContains(err, `seen_as requires params saying what the body does or what is drawn:`)
				s.ErrorContains(err, `unknown object member name "dc"`)
				return
			}
			s.Equal(tc.says, err.Error())
		})
	}
}
