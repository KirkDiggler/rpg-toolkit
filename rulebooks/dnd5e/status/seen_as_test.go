// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"context"
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A status says how its holder is seen (rpg-project#1718): body_does says what
// the body does (one at a time), drawn_on says what is drawn on it (these
// stack). Both are held back.

const (
	// tipsyDoc is Tipsy: its body does drunken-sway, and it ends at a rest.
	tipsyDoc = `{"name":"Tipsy","changes":[{"disadvantage":"saves"},{"body_does":"dnd5e:activities:drunken-sway"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
	// slumpedDoc is Slumped: its body does slumped.
	slumpedDoc = `{"name":"Slumped","changes":[{"body_does":"dnd5e:activities:slumped"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
	// onFireDoc draws flames; poisonedDoc draws green-bubbles; both end at a rest.
	onFireDoc    = `{"name":"On Fire","changes":[{"drawn_on":"dnd5e:visuals:flames"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
	poisonedDoc  = `{"name":"Poisoned by a Spider","changes":[{"drawn_on":"dnd5e:visuals:green-bubbles"},{"drawn_on":"dnd5e:visuals:flames"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
	tipsyLibrary = `{"benefit_sets":{"changes":["change-0","change-1"]},"definitions":{"tipsy":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"}],"name":"Tipsy"}},"parts":{"change-0":{"kind":"disadvantage","params":{"on":"saving_throw"}},"change-1":{"kind":"seen_as","params":{"does":"dnd5e:activities:drunken-sway"}},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}}}}`
)

// 2. THE WORDS COMPILE TO THE PART, by exact library text; drawn_on twice is two parts.
func (s *statusSuite) TestTheSeenWordsCompileToTheSeenAsPart() {
	tipsy, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "tipsy", Status: json.RawMessage(tipsyDoc)})
	s.Require().NoError(err)
	s.Equal(tipsyLibrary, string(tipsy.Library))

	both, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "poisoned", Status: json.RawMessage(poisonedDoc)})
	s.Require().NoError(err)
	s.Contains(string(both.Library), `"change-0":{"kind":"seen_as","params":{"drawn":"dnd5e:visuals:green-bubbles"}},"change-1":{"kind":"seen_as","params":{"drawn":"dnd5e:visuals:flames"}}`)

	plain, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "tipsy",
		Status: json.RawMessage(`{"name":"Tipsy","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`)})
	s.Require().NoError(err)
	s.Equal(`{"benefit_sets":{"changes":["change-0"]},"definitions":{"tipsy":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"}],"name":"Tipsy"}},"parts":{"change-0":{"kind":"disadvantage","params":{"on":"saving_throw"}},"ends-0":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}}}}`, string(plain.Library))
}

// THE REFUSALS, each by its sentence.
func (s *statusSuite) TestTheSeenWordsAreRefusedByTheirSentences() {
	const bad = `status: not a status this engine can run: `
	write := func(changes string) string {
		return `{"name":"Seen","changes":[` + changes + `],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
	}
	_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "seen", Status: json.RawMessage(write(`{"body_does":"dnd5e:activities:drunken-sway"},{"drawn_on":"dnd5e:visuals:flames"}`))})
	s.Require().NoError(err, "both words, written once each, compile")
	cases := map[string]struct {
		doc, says  string
		unreleased bool
	}{
		"body_does held back": {write(`{"body_does":"dnd5e:activities:drunken-sway"}`), bad + `changes[0].body_does: "body_does" is built in the rules and not yet released to sites`, false},
		"drawn_on held back":  {write(`{"drawn_on":"dnd5e:visuals:flames"}`), bad + `changes[0].drawn_on: "drawn_on" is built in the rules and not yet released to sites`, false},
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
			_, err := status.Compile(&status.CompileInput{AllowUnreleased: tc.unreleased, ID: "seen", Status: json.RawMessage(tc.doc)})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
}

// IT SAYS ITSELF.
func (s *statusSuite) TestAStatusSaysHowItsHolderIsSeen() {
	said, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: "tipsy", Status: json.RawMessage(tipsyDoc)})
	s.Require().NoError(err)
	s.Equal("Tipsy: disadvantage on saving throws; its body does drunken-sway. It ends at the next rest. A second giving is ignored.", said.Sentence)

	fire, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: "on-fire", Status: json.RawMessage(onFireDoc)})
	s.Require().NoError(err)
	s.Equal("On Fire: drawn on it: flames. It ends at the next rest. A second giving is ignored.", fire.Sentence)
}

// seenGiven gives each status to B, in order, each under its own application.
func (s *statusSuite) seenGiven(docs ...string) (*world, *conditions.SeenAsOutput) {
	w := s.world()
	for i, doc := range docs {
		compiled, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "seen-" + string(rune('a'+i)), Status: json.RawMessage(doc)})
		s.Require().NoError(err)
		s.giveAs(w, compiled, "app-"+string(rune('a'+i)))
	}
	seen, err := w.sheets[1].SeenAs()
	s.Require().NoError(err)
	return w, seen
}

// 3. THE SHEET ANSWERS: the one given last plays, the earlier waits.
func (s *statusSuite) TestTheBodyPlaysTheOneGivenLastAndTheEarlierOneWaits() {
	_, one := s.seenGiven(tipsyDoc)
	s.Equal([]conditions.SeenDoing{{Activity: "dnd5e:activities:drunken-sway", Source: "Tipsy"}}, one.Body)

	_, two := s.seenGiven(tipsyDoc, slumpedDoc)
	s.Equal([]conditions.SeenDoing{
		{Activity: "dnd5e:activities:slumped", Source: "Slumped"},
		{Activity: "dnd5e:activities:drunken-sway", Source: "Tipsy"},
	}, two.Body)

	_, other := s.seenGiven(slumpedDoc, tipsyDoc)
	s.Equal([]conditions.SeenDoing{
		{Activity: "dnd5e:activities:drunken-sway", Source: "Tipsy"},
		{Activity: "dnd5e:activities:slumped", Source: "Slumped"},
	}, other.Body, "the other order: the one given last plays")
}

// WHEN THE ONE THAT PLAYS ENDS, the earlier plays again.
func (s *statusSuite) TestWhenTheLastGivenEndsTheEarlierPlaysAgain() {
	w, seen := s.seenGiven(tipsyDoc, slumpedDoc)
	s.Require().Len(seen.Body, 2)
	s.Equal("Slumped", seen.Body[0].Source)

	// Slumped's application ends: its coordinator is removed.
	s.endApplication(w, "app-b")

	after, err := w.sheets[1].SeenAs()
	s.Require().NoError(err)
	s.Equal([]conditions.SeenDoing{{Activity: "dnd5e:activities:drunken-sway", Source: "Tipsy"}}, after.Body)
}

// DRAWN: both, in the order given; the same thing once, naming both.
func (s *statusSuite) TestWhatIsDrawnStacksAndEachThingIsDrawnOnce() {
	_, seen := s.seenGiven(onFireDoc, poisonedDoc)
	s.Equal([]conditions.SeenDrawn{
		{Visual: "dnd5e:visuals:flames", Sources: []string{"On Fire", "Poisoned by a Spider"}},
		{Visual: "dnd5e:visuals:green-bubbles", Sources: []string{"Poisoned by a Spider"}},
	}, seen.Drawn)
	s.Equal(0, len(seen.Body), "nothing here says what the body does")
}

// THROUGH A SAVE AND A LOAD: the same answers in the same order.
func (s *statusSuite) TestTheSeenAnswersSurviveASaveAndALoad() {
	w, before := s.seenGiven(tipsyDoc, onFireDoc, slumpedDoc)
	s.Require().Len(before.Body, 2)
	s.Require().Len(before.Drawn, 1)

	data, err := w.sheets[1].ToData()
	s.Require().NoError(err)
	loaded, err := character.Load(s.T().Context(), data)
	s.Require().NoError(err)

	after, err := loaded.SeenAs()
	s.Require().NoError(err)
	s.Equal(before, after)
}

// endApplication ends one application B holds, by removing its coordinator.
func (s *statusSuite) endApplication(w *world, application string) {
	for _, held := range w.sheets[1].GetConditions() {
		linked, ok := held.(*conditions.LinkedCondition)
		if !ok || linked.LinkedApplicationInfo().ID != application || linked.LinkedApplicationInfo().Role != conditions.LinkedCoordinator {
			continue
		}
		address := conditions.ConditionAddressOf(w.sheets[1].GetID(), held)
		s.Require().NoError(dndevents.ConditionRemovedTopic.On(w.bus).Publish(context.Background(), dndevents.ConditionRemovedEvent{
			MemberID: address.MemberID, ConditionRef: address.ConditionRef, SourceID: address.SourceID, Reason: "rested"}))
		return
	}
	s.Require().Fail("the application has no coordinator on B")
}

// AN ID OF FOUR PARTS is said by its last part in a status's sentence too.
func (s *statusSuite) TestAStatusSaysAnIdOfFourPartsByItsLastPart() {
	said, err := status.Say(&status.SayInput{AllowUnreleased: true, ID: "tipsy",
		Status: json.RawMessage(`{"name":"Tipsy","changes":[{"body_does":"dnd5e:activities:sway:fast"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`)})
	s.Require().NoError(err)
	s.Equal("Tipsy: its body does fast. It ends at the next rest. A second giving is ignored.", said.Sentence)
}
