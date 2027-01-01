// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The castle's three statuses, as the-mad-king.yaml writes them.
const (
	castleFeasted       = `{"name":"Feasted","changes":[{"max_hit_points":2}],"when_given":[{"heal":2}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`
	castleWarmedUp      = `{"name":"Warmed up","changes":[{"initiative":1}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`
	castleHeldRelocated = `{"name":"Held","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"relocated"},{"ends_on":"fight starts"},{"ends_on":"run"}],"again":"refused"}`
	castleHeld          = `{"name":"Held","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"fight starts"},{"ends_on":"run"}],"again":"refused"}`
)

func (s *statusSuite) say(id, doc string) (*status.SayOutput, error) {
	return status.Say(&status.SayInput{AllowUnreleased: true, ID: id, Status: json.RawMessage(doc)})
}

// THE CASTLE'S STATUSES SAY WHAT THEY DO, in the engine's own labels.
func (s *statusSuite) TestSayTheCastlesStatuses() {
	for _, tc := range []struct {
		id, doc, name, sentence string
		parts                   []status.SaidPart
	}{
		{"feasted", castleFeasted, "Feasted",
			"Feasted: raises the holder's hit point maximum by 2. Heals the holder by 2 when given. It ends when the run ends. A second giving is refused while it is held.",
			[]status.SaidPart{
				{Path: "changes[0]", Text: "raises the holder's hit point maximum by 2"},
				{Path: "when_given[0]", Text: "heals the holder by 2 when given"},
				{Path: "maintenance[0]", Text: "ends when the run ends"},
				{Path: "again", Text: "a second giving is refused while it is held"},
			}},
		{"warmed-up", castleWarmedUp, "Warmed up",
			"Warmed up: adds 1 to the holder's initiative. It ends when the run ends. A second giving is refused while it is held.",
			[]status.SaidPart{
				{Path: "changes[0]", Text: "adds 1 to the holder's initiative"},
				{Path: "maintenance[0]", Text: "ends when the run ends"},
				{Path: "again", Text: "a second giving is refused while it is held"},
			}},
		{"held", castleHeld, "Held",
			"Held: cannot move by its own will. It ends when a fight the holder is in starts, or ends when the run ends. A second giving is refused while it is held.",
			[]status.SaidPart{
				{Path: "changes[0]", Text: "cannot move by its own will"},
				{Path: "maintenance[0]", Text: "ends when a fight the holder is in starts"},
				{Path: "maintenance[1]", Text: "ends when the run ends"},
				{Path: "again", Text: "a second giving is refused while it is held"},
			}},
		{"held-relocated", castleHeldRelocated, "Held",
			"Held: cannot move by its own will. It ends when the holder is relocated, or ends when a fight the holder is in starts, or ends when the run ends. A second giving is refused while it is held.",
			[]status.SaidPart{
				{Path: "changes[0]", Text: "cannot move by its own will"},
				{Path: "maintenance[0]", Text: "ends when the holder is relocated"},
				{Path: "maintenance[1]", Text: "ends when a fight the holder is in starts"},
				{Path: "maintenance[2]", Text: "ends when the run ends"},
				{Path: "again", Text: "a second giving is refused while it is held"},
			}},
	} {
		s.Run(tc.id, func() {
			out, err := s.say(tc.id, tc.doc)
			s.Require().NoError(err)
			s.Equal(tc.name, out.Name)
			s.Equal(tc.sentence, out.Sentence)
			s.Equal(tc.parts, out.Parts)
		})
	}
}

// A when AND A LIST OF TWO say through the table too: the change, then each
// when label in word order; a list of values joined with "and".
func (s *statusSuite) TestSayJoinsWhensAndLists() {
	out, err := s.say("t", `{"name":"Charming","changes":[{"advantage":"checks","when":{"ability":"charisma"}},{"damage":-1,"when":{"attack":"melee","ability":"strength"}},{"resistance":["fire","cold"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`)
	s.Require().NoError(err)
	s.Equal("advantage on checks, only when the ability is charisma", out.Parts[0].Text)
	s.Equal("-1 to the damage the holder deals, only when the ability is strength and only for melee attacks", out.Parts[1].Text)
	s.Equal("resistance to fire damage and resistance to cold damage", out.Parts[2].Text)
	s.Equal("ends at the next rest", out.Parts[3].Text)
}

// EVERY PART IS BUILT FROM THE TABLE'S LABELS: for every document the words
// table yields, each part's text is a label filled with the author's value or
// a value's own label, and the sentence holds every part.
func (s *statusSuite) TestSayUsesOnlyTheTablesLabels() {
	words := status.AllWords(&status.WordsInput{}).Words
	allowed := map[string]bool{}
	label := map[string]string{}
	valueLabel := map[string]string{}
	for _, w := range words {
		label[string(w.Place)+" "+w.Word] = w.Label
		for _, v := range w.Values {
			allowed[v.Label] = true
			// A closed word on the status itself fills its label with the value's (obscures).
			allowed[strings.ReplaceAll(w.Label, "{value}", v.Label)] = true
			valueLabel[string(w.Place)+" "+w.Word+"="+v.Word] = v.Label
		}
		for _, n := range []string{"1", "2", "-1", textExamples["words"], "kathys-blessing", "drunken-sway", "flames", "already feasted", "poisoned", "Poisoned", "a status this names", "a status this asks about"} {
			allowed[strings.ReplaceAll(w.Label, "{value}", n)] = true
		}
		// An object word fills one {word} per word it holds.
		allowed[strings.NewReplacer("{status}", "a status this names", "{turns}", "4").Replace(w.Label)] = true
		allowed[strings.NewReplacer("{ability}", "charisma", "{dc}", "10 or half the damage, the higher", "{on}", "its holder takes damage", "{ends_on}", "a failure").Replace(w.Label)] = true
	}
	// occupants is said whole from its words' labels: when, then the
	// damage, then the save, each filled with its values' labels.
	occupants := strings.ReplaceAll(label["occupants on"], "{value}",
		valueLabel["occupants on=entered"]+", or "+valueLabel["occupants on=turn starts"]) +
		", it " + strings.NewReplacer("{dice}", "2d6", "{type}", valueLabel["occupant damage type=fire"]).Replace(label["occupants damage"]) +
		"; " + strings.NewReplacer("{ability}", valueLabel["occupant save ability=dexterity"], "{dc}", "13",
		"{success}", valueLabel["occupant save success=half"]).Replace(label["occupants save"])
	allowed[occupants] = true
	allowed[strings.NewReplacer("{whom}", "the one who gave it", "{moves}", valueLabel["compelled moves=away"], "{pace}", valueLabel["compelled pace=walk"],
		"{cornered}", valueLabel["compelled cornered=stand"]).Replace(label["change compelled"])] = true
	allowed[strings.NewReplacer("{whom}", "the one who gave it", "{moves}", valueLabel["compelled moves=toward"], "{pace}", valueLabel["compelled pace=walk"],
		"{cornered}", valueLabel["compelled cornered=stand"]).Replace(label["change compelled"])] = true
	for name, doc := range documents(words) {
		s.Run(name, func() {
			out, err := s.say("t", doc)
			s.Require().NoError(err, doc)
			s.NotEmpty(out.Parts)
			for _, part := range out.Parts {
				// A part may be several labels: values of a list, whens.
				rest := part.Text
				for _, sep := range []string{", ", " and "} {
					rest = strings.ReplaceAll(rest, sep, "\x00")
				}
				pieces := strings.Split(rest, "\x00")
				if allowed[part.Text] {
					// A whole label, which may itself hold a comma.
					pieces = []string{part.Text}
				}
				if name == "maintenance rule ends_after_given (rounds)" && part.Path == "maintenance[0]" {
					// The alternate label stays private while this word is held back.
					s.Equal("ends 4 rounds after its holder is given a status this names", part.Text)
				} else {
					for _, piece := range pieces {
						s.True(allowed[piece], "%s: %q is not a label from Words", part.Path, piece)
					}
				}
				// The sentence upper-cases the first letter of a sentence.
				s.True(strings.Contains(out.Sentence, part.Text) ||
					strings.Contains(out.Sentence, strings.ToUpper(part.Text[:1])+part.Text[1:]), "%s: %q is in %q", part.Path, part.Text, out.Sentence)
			}
		})
	}
}

// SAY REFUSES WHAT COMPILE REFUSES, with the same error and the same path.
func (s *statusSuite) TestSayRefusesWhatCompileRefuses() {
	for name, tc := range map[string]struct{ doc, path string }{
		"unknown change word": {strings.Replace(castleHeld, `"cannot":["move"]`, `"fly":1`, 1), "changes[0].fly"},
		"number out of range": {strings.Replace(castleWarmedUp, `"initiative":1`, `"initiative":5000`, 1), "changes[0].initiative"},
		"no maintenance":      {strings.Replace(castleHeld, `[{"ends_on":"fight starts"},{"ends_on":"run"}]`, `[]`, 1), "maintenance"},
	} {
		s.Run(name, func() {
			_, want := status.CompileStatus(&status.CompileInput{AllowUnreleased: true, ID: "held", Status: json.RawMessage(tc.doc)})
			s.Require().Error(want)
			out, err := s.say("held", tc.doc)
			s.Nil(out)
			s.Require().Error(err)
			s.Equal(want.Error(), err.Error())
			var refusal *status.Refusal
			s.Require().ErrorAs(err, &refusal)
			s.Equal(tc.path, refusal.Path)
			s.ErrorIs(err, status.ErrBadStatus)
		})
	}
}

// EACH NEW WHEN_GIVEN WORD IS SAID FROM ITS LABEL, with the author's words and
// the place in it: five rows, in the order written. Catches a text dropped from
// a sentence and a row said from the wrong label.
func (s *statusSuite) TestSayTheFadeWords() {
	doc := s.given(guardsList)
	out, err := s.say("guards", doc)
	s.Require().NoError(err)
	want := []string{
		"fades the holder's screen to black when given",
		`shows the holder the words "The guards march you to the cells." when given`,
		"lets 5 rounds of the world pass when given",
		"sets the holder down in the place its giving names when given",
		"fades the holder's screen back in when given",
	}
	var said []status.SaidPart
	for _, p := range out.Parts {
		if strings.HasPrefix(p.Path, "when_given[") {
			said = append(said, p)
		}
	}
	s.Require().Len(said, len(want))
	for i, text := range want {
		s.Equal(status.SaidPart{Path: fmt.Sprintf("when_given[%d]", i), Text: text}, said[i])
	}
	s.Contains(out.Sentence, "Fades the holder's screen to black when given; shows the holder the words")
}

// A STATUS THAT HOLDS NOTHING IS SAID BY ITS WHEN_GIVEN ROWS ONLY, and says it
// holds nothing; a status with changes is said as it was, byte for byte.
func (s *statusSuite) TestSayAStatusThatHoldsNothing() {
	out, err := s.say("marched-to-the-cells", march)
	s.Require().NoError(err)
	s.Equal("Marched to the cells", out.Name)
	s.Equal([]status.SaidPart{
		{Path: "when_given[0]", Text: "fades the holder's screen to black when given"},
		{Path: "when_given[1]", Text: `shows the holder the words "The guards march you to the cells." when given`},
		{Path: "when_given[2]", Text: "lets 5 rounds of the world pass when given"},
		{Path: "when_given[3]", Text: "sets the holder down in the place its giving names when given"},
		{Path: "when_given[4]", Text: "fades the holder's screen back in when given"},
	}, out.Parts)
	s.Equal("Marched to the cells: Fades the holder's screen to black when given; "+
		`shows the holder the words "The guards march you to the cells." when given; `+
		"lets 5 rounds of the world pass when given; sets the holder down in the place its giving names when given; "+
		"fades the holder's screen back in when given. It holds nothing, so this happens every time it is given.", out.Sentence)

	feasted, err := s.say("feasted", castleFeasted)
	s.Require().NoError(err)
	s.Equal("Feasted: raises the holder's hit point maximum by 2. Heals the holder by 2 when given. It ends when the run ends. A second giving is refused while it is held.", feasted.Sentence)
}
