// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A status says how its holder is seen (rpg-project#1718): body_does says what
// the body does (one at a time), drawn_on says what is drawn on it (these
// stack). Both are held back.

const (
	// tipsyDoc is Tipsy: its body does drunken-sway, and it ends at a rest.
	tipsyDoc = `{"name":"Tipsy","changes":[{"disadvantage":"saves"},{"body_does":"dnd5e:activities:drunken-sway"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	// onFireDoc draws flames; poisonedDoc draws green-bubbles; both end at a rest.
	onFireDoc    = `{"name":"On Fire","changes":[{"drawn_on":"dnd5e:visuals:flames"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	poisonedDoc  = `{"name":"Poisoned by a Spider","changes":[{"drawn_on":"dnd5e:visuals:green-bubbles"},{"drawn_on":"dnd5e:visuals:flames"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	tipsyLibrary = `{"benefit_sets":{"changes":["change-0","change-1"]},"definitions":{"tipsy":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"}],"name":"Tipsy"}},"parts":{"change-0":{"kind":"disadvantage","params":{"on":"saving_throw"}},"change-1":{"kind":"seen_as","params":{"does":"dnd5e:activities:drunken-sway"}},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}}}}`
)

// THE REFUSALS, each by its sentence.
func (s *statusSuite) TestTheSeenWordsAreRefusedByTheirSentences() {
	const bad = `status: not a status this engine can run: `
	write := func(changes string) string {
		return `{"name":"Seen","changes":[` + changes + `],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	}
	_, err := status.CompileStatus(&status.CompileInput{AllowUnreleased: true, ID: "seen", Status: json.RawMessage(write(`{"body_does":"dnd5e:activities:drunken-sway"},{"drawn_on":"dnd5e:visuals:flames"}`))})
	s.Require().NoError(err, "both words, written once each, compile")
	cases := map[string]struct {
		doc, says  string
		unreleased bool
	}{
		"an activity of the wrong shape": {write(`{"body_does":"drunken-sway"}`),
			bad + `changes[0].body_does: "drunken-sway" is not an activity id: write module:activities:name, such as dnd5e:activities:drunken-sway`, true},
		"a visual given as an activity": {write(`{"body_does":"dnd5e:visuals:flames"}`),
			bad + `changes[0].body_does: "dnd5e:visuals:flames" is not an activity id: write module:activities:name, such as dnd5e:activities:drunken-sway`, true},
		"an activity given as a visual": {write(`{"drawn_on":"dnd5e:activities:drunken-sway"}`),
			bad + `changes[0].drawn_on: "dnd5e:activities:drunken-sway" is not a visual id: write module:visuals:name, such as dnd5e:visuals:flames`, true},
		"body_does twice": {write(`{"body_does":"dnd5e:activities:drunken-sway"},{"body_does":"dnd5e:activities:slumped"}`),
			bad + `changes[1].body_does: body_does is already written at changes[0]; a status says its body does one thing`, true},
		"the same visual twice": {write(`{"drawn_on":"dnd5e:visuals:flames"},{"drawn_on":"dnd5e:visuals:flames"}`),
			bad + `changes[1].drawn_on: "dnd5e:visuals:flames" is already drawn at changes[0]; write each visual once`, true},
		"a when": {write(`{"body_does":"dnd5e:activities:drunken-sway","when":{"ability":"strength"}}`),
			bad + `changes[0].when: body_does takes no when; it is in force while held`, true},
	}
	for name, tc := range cases {
		s.Run(name, func() {
			_, err := status.CompileStatus(&status.CompileInput{AllowUnreleased: tc.unreleased, ID: "seen", Status: json.RawMessage(tc.doc)})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
}

// IT SAYS ITSELF.
func (s *statusSuite) TestAStatusSaysHowItsHolderIsSeen() {
	said, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: "tipsy", Status: json.RawMessage(tipsyDoc)})
	s.Require().NoError(err)
	s.Equal("Tipsy: disadvantage on saving throws; its body does drunken-sway. It ends at the next rest. A second giving is refused while it is held.", said.Sentence)

	fire, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: "on-fire", Status: json.RawMessage(onFireDoc)})
	s.Require().NoError(err)
	s.Equal("On Fire: drawn on it: flames. It ends at the next rest. A second giving is refused while it is held.", fire.Sentence)
}

// AN ID OF FOUR PARTS is said by its last part in a status's sentence too.
func (s *statusSuite) TestAStatusSaysAnIdOfFourPartsByItsLastPart() {
	said, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: "tipsy",
		Status: json.RawMessage(`{"name":"Tipsy","changes":[{"body_does":"dnd5e:activities:sway:fast"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`)})
	s.Require().NoError(err)
	s.Equal("Tipsy: its body does fast. It ends at the next rest. A second giving is refused while it is held.", said.Sentence)
}
