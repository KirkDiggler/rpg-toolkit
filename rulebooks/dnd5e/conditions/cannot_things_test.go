// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
)

// What a status takes away beyond moving (rpg-project#1692): acting, noticing
// and speaking, and the sheet's answer for each, naming the status.

var cannotThings = []string{"move", "act", "notice", "speak"}

// cannotThingsFixture has, for each thing, a status that takes away only it
// ("Only act") and one that takes away the other three ("Not act"), a second
// status taking away act ("Also act"), each ending at a rest.
func cannotThingsFixture() string {
	parts, defs := []string{}, []string{}
	add := func(id, name string, what []string) {
		quoted := make([]string, 0, len(what))
		for _, w := range what {
			quoted = append(quoted, `"`+w+`"`)
		}
		parts = append(parts, fmt.Sprintf(`"%s":{"kind":"cannot","params":{"what":[%s]}}`, id, strings.Join(quoted, ",")))
		defs = append(defs, fmt.Sprintf(`"%s":{"name":"%s","coordinator":"recipient","maintenance":[{"key":"rest","part":"rest"}],"benefits":[{"key":"hold","set":"%s"}]}`, id, name, id))
	}
	sets := []string{}
	for _, thing := range cannotThings {
		var others []string
		for _, o := range cannotThings {
			if o != thing {
				others = append(others, o)
			}
		}
		add("only-"+thing, "Only "+thing, []string{thing})
		add("not-"+thing, "Not "+thing, others)
		sets = append(sets, fmt.Sprintf(`"only-%s":["only-%s"],"not-%s":["not-%s"]`, thing, thing, thing, thing))
	}
	add("also-act", "Also act", []string{"act"})
	sets = append(sets, `"also-act":["also-act"]`)
	return `{"parts":{"rest":{"kind":"end_on","params":{"beat":"rest","reason":"rested"}},` + strings.Join(parts, ",") +
		`},"benefit_sets":{` + strings.Join(sets, ",") + `},"definitions":{` + strings.Join(defs, ",") + `}}`
}

type cannotThingsSuite struct{ suite.Suite }

func TestCannotThingsSuite(t *testing.T) { suite.Run(t, new(cannotThingsSuite)) }

func (s *cannotThingsSuite) setup() (*definitionWorld, *conditions.CompiledDefinitions) {
	w, err := newDefinitionWorld()
	s.Require().NoError(err)
	s.T().Cleanup(func() { s.NoError(w.close()) })
	defs, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: json.RawMessage(cannotThingsFixture())})
	s.Require().NoError(err)
	return w, defs.Definitions
}

func (s *cannotThingsSuite) give(w *definitionWorld, defs *conditions.CompiledDefinitions, id, target string) {
	prepared, _, err := w.prepare(defs, id, target, target, id+"-"+target)
	s.Require().NoError(err)
	s.Require().NoError(w.apply(prepared))
}

// answer is what the sheet says of one thing for one member: whether it is
// taken away, and by which held statuses.
func (s *cannotThingsSuite) answer(w *definitionWorld, who, thing string) (bool, []string) {
	h := w.holder(who)
	switch thing {
	case "move":
		out, err := h.CannotMove()
		s.Require().NoError(err)
		return out.CannotMove, out.Sources
	case "act":
		out, err := h.CannotAct()
		s.Require().NoError(err)
		return out.CannotAct, out.Sources
	case "notice":
		out, err := h.CannotNotice()
		s.Require().NoError(err)
		return out.CannotNotice, out.Sources
	default:
		out, err := h.CannotSpeak()
		s.Require().NoError(err)
		return out.CannotSpeak, out.Sources
	}
}

// For each thing, one member holds the status that takes away only it and
// another holds the status that takes away the other three: every reader
// answers cannot for one and can for the other, so every "can" is read from
// the same reader that said "cannot", and the answer names the status.
func (s *cannotThingsSuite) TestEachThingIsAnsweredForItsOwnHolderAndNamesTheStatus() {
	for _, thing := range cannotThings {
		s.Run(thing, func() {
			w, defs := s.setup()
			s.give(w, defs, "only-"+thing, "B")
			s.give(w, defs, "not-"+thing, "C")
			for _, asked := range cannotThings {
				heldBy, other := "B", "C"
				name, otherName := "Only "+thing, "Not "+thing
				if asked != thing {
					heldBy, other = "C", "B"
					name, otherName = otherName, name
				}
				cannot, sources := s.answer(w, heldBy, asked)
				s.True(cannot, "%s asked of %s", asked, heldBy)
				s.Equal([]string{name}, sources, "%s asked of %s", asked, heldBy)
				can, none := s.answer(w, other, asked)
				s.False(can, "%s asked of %s, who holds %s", asked, other, otherName)
				s.Equal([]string(nil), none, "%s asked of %s", asked, other)
			}
		})
	}
}

// Two statuses taking away the same thing are both named, and ending one
// leaves the other.
func (s *cannotThingsSuite) TestTwoStatusesTakingAwayTheSameThingAreBothNamed() {
	w, defs := s.setup()
	s.give(w, defs, "only-act", "B")
	s.give(w, defs, "also-act", "B")
	cannot, sources := s.answer(w, "B", "act")
	s.True(cannot)
	s.ElementsMatch([]string{"Only act", "Also act"}, sources)

	s.Require().NoError(w.rest("B"))
	can, none := s.answer(w, "B", "act")
	s.False(can, "a rest ends both")
	s.Equal([]string(nil), none)
}

// The general answer reads each new word.
func (s *cannotThingsSuite) TestTakenAwayReadsTheNewWords() {
	w, defs := s.setup()
	s.give(w, defs, "not-move", "B")
	var taken []dndfx.Taken
	for _, held := range w.holder("B").GetConditions() {
		out, err := conditions.TakenAway(&conditions.TakenAwayInput{Condition: held})
		s.Require().NoError(err)
		taken = append(taken, out.Taken...)
	}
	s.Equal([]dndfx.Taken{dndfx.TakenAct, dndfx.TakenNotice, dndfx.TakenSpeak}, taken)
}
