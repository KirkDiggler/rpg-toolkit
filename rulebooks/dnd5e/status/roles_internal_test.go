// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"
)

// RolesSuite covers the rulebook's own answer to "who handles this do": the
// courier carries a step, and whoever asked or heard the event reads an
// answer.
type RolesSuite struct {
	suite.Suite
}

func TestRolesSuite(t *testing.T) { suite.Run(t, new(RolesSuite)) }

// rolesByKind is the classification as the rulebook states it. A kind added
// to the rulebook without its row here fails
// TestEveryKindHasTheRoleTheRulebookStates, and the kind's own entry in
// kinds cannot be written without a role at all.
var rolesByKind = map[string][]Role{
	"mode": {RoleAnswer}, "bonus": {RoleAnswer}, "resistance": {RoleAnswer}, "immunity": {RoleAnswer},
	"vulnerability": {RoleAnswer}, "auto_fail": {RoleAnswer}, "reroll": {RoleAnswer},
	"apply": {RoleStep}, "end": {RoleStep}, "save": {RoleStep}, "roll": {RoleStep}, "offer": {RoleStep},
	"strike": {RoleStep}, "damage": {RoleStep}, "cancel": {RoleAnswer}, "move": {RoleStep},
	"show": {RoleStep, RoleAnswer}, "cannot": {RoleAnswer}, "base": {RoleAnswer}, "use": {RoleAnswer},
	"crit_range": {RoleAnswer}, "leave_at": {RoleAnswer}, "heal": {RoleStep}, "pass": {RoleStep},
	"relocate": {RoleStep}, "compelled": {RoleAnswer}, "count": {RoleStep}, "obscures": {RoleAnswer},
	"sees_through": {RoleAnswer}, "grant": {RoleStep}, "scale": {RoleAnswer},
}

// Door: Kinds. Every kind the rulebook has is listed with the roles it
// plays, and each is the role this table states.
func (s *RolesSuite) TestEveryKindHasTheRoleTheRulebookStates() {
	listed := map[string][]Role{}
	for _, k := range Kinds() {
		s.NotEmpty(k.Roles, k.Name)
		listed[k.Name] = k.Roles
	}
	s.Equal(rolesByKind, listed)
	s.Len(Kinds(), len(kinds), "every kind is listed once")
}

// Door: RoleOf. One of each kind has a role, and it is one its kind plays.
func (s *RolesSuite) TestEveryDoHasARoleItsKindPlays() {
	for _, d := range everyDo {
		role, err := RoleOf(d)
		s.Require().NoError(err, "%T", d)
		name, _ := nameOf(d)
		s.Contains(rolesByKind[name], role, name)
	}
}

// Door: RoleOf. A grant is a step: the courier carries it to the holder's
// sheet. Filed as an answer, it was read by no door and dropped.
func (s *RolesSuite) TestAGrantIsAStep() {
	role, err := RoleOf(Grant{})
	s.Require().NoError(err)
	s.Equal(RoleStep, role)
}

// Door: RoleOf. A cancel is an answer: whoever heard the event reads it and
// stops what is happening (an attack, a giving, a move). The courier has
// nothing to carry.
func (s *RolesSuite) TestACancelIsReadByWhoeverHeardTheEvent() {
	role, err := RoleOf(Stop{})
	s.Require().NoError(err)
	s.Equal(RoleAnswer, role)
}

// Door: RoleOf. A show is an answer when it is how the holder is seen (does
// or drawn, on appearance), and a step otherwise (what, a screen act,
// words), even with nothing set.
func (s *RolesSuite) TestAShowIsAStepOrAnAnswerByWhatItHas() {
	for show, want := range map[Show]Role{
		{Does: "dnd5e:activities:drunken-sway"}: RoleAnswer,
		{Drawn: "dnd5e:visuals:flames"}:         RoleAnswer,
		{What: "flames"}:                        RoleStep,
		{Screen: ScreenFadeOut}:                 RoleStep,
		{Screen: ScreenWords, Words: "Later."}:  RoleStep,
		{}:                                      RoleStep,
	} {
		role, err := RoleOf(show)
		s.Require().NoError(err)
		s.Equal(want, role, "%+v", show)
	}
}

// Door: Kinds. A cancel is the one kind read only where an event is heard:
// an answer like any other to whoever reads it, never placed on a question.
func (s *RolesSuite) TestOnlyACancelIsReadOnlyWhereAnEventIsHeard() {
	var heard []string
	for _, k := range Kinds() {
		if k.HeardOnly {
			heard = append(heard, k.Name)
		}
	}
	s.Equal([]string{"cancel"}, heard)
}

// Door: Decode. A show is how its holder is seen (does, drawn) or a step
// (what, screen, words), never both: RoleOf would call one with both an
// answer, and a reader that asks for steps would call it a step.
func (s *RolesSuite) TestAShowIsALookOrAStepNeverBoth() {
	for _, show := range []string{
		`"does": "dnd5e:activities:sleeping", "what": "flames"`,
		`"drawn": "dnd5e:visuals:flames", "screen": "fade_out"`,
		`"does": "dnd5e:activities:sleeping", "screen": "words", "words": "Later."`,
		`"drawn": "dnd5e:visuals:flames", "words": "Later."`,
	} {
		_, err := Decode("both", []byte(`{"again": "replace", "effects": [{"on": ["appearance"], "do": [{"kind": "show", `+show+`}]}]}`))
		s.EqualError(err, `effect 0, do 0 ("show"): a show is how its holder is seen (does, drawn) or a step (what, screen, words), never both`, show)
	}
	for _, show := range []string{
		`"does": "dnd5e:activities:sleeping", "drawn": "dnd5e:visuals:flames"`,
		`"screen": "words", "words": "Later."`,
	} {
		on := "appearance"
		if !bytes.Contains([]byte(show), []byte("does")) {
			on = "ends"
		}
		_, err := Decode("one", []byte(`{"again": "replace", "effects": [{"on": ["`+on+`"], "do": [{"kind": "show", `+show+`}]}]}`))
		s.NoError(err, show)
	}
}

// Door: RoleOf. Nothing is no kind, and is refused: a reader fails closed
// rather than file it as either.
func (s *RolesSuite) TestNothingIsNoKindAndIsRefused() {
	_, err := RoleOf(nil)
	s.EqualError(err, "status: <nil> is not a kind, so it is neither a step nor an answer")
}

// Door: Game.Check's placement, through answersQuestions. The kinds that
// may answer a question are the answers less cancel, which is read only
// where an event is heard: exactly the set the check placed by before the
// roles were the rulebook's, so no status checks differently. The one
// change since is become's deletion (rpg-project#2045): it had no reader
// and no writer.
func (s *RolesSuite) TestTheKindsThatAnswerAQuestionAreUnchanged() {
	before := []string{"mode", "bonus", "resistance", "immunity", "vulnerability", "auto_fail",
		"reroll", "cannot", "base", "use", "crit_range", "leave_at", "compelled", "obscures", "sees_through", "scale"}
	var now []string
	for _, k := range kinds {
		if answersQuestions(k.name) {
			now = append(now, k.name)
		}
	}
	s.ElementsMatch(before, now)
}

// Door: Game.ReadsLink. A status reads its link when its text names the
// hole "$link", anywhere: in a when, an ending's step, or a giving's with.
// One that names none does not, whatever a giving may carry.
func (s *RolesSuite) TestAStatusReadsItsLinkWhenItsTextNamesIt() {
	g, err := NewGame(&GameInput{})
	s.Require().NoError(err)
	g, err = g.WithShapes(map[string]json.RawMessage{
		"tethered": json.RawMessage(`{"again": "replace", "endings": [
			{"on": ["link_ended"], "when": [{"link": ["$link"]}], "why": "expired"}]}`),
		"keeps": json.RawMessage(`{"again": "replace", "effects": [
			{"on": ["taken"], "do": [{"kind": "apply", "status": "tethered", "to": "holder", "link": "$link", "with": {"link": "$link"}}]}]}`),
		"loose": json.RawMessage(`{"again": "replace", "effects": [
			{"on": ["attack"], "do": [{"kind": "mode", "toward": "advantage"}]}]}`),
		"giverly": json.RawMessage(`{"again": "replace", "effects": [
			{"on": ["attack"], "when": [{"giver": ["$giver"]}], "do": [{"kind": "mode", "toward": "advantage"}]}]}`),
	})
	s.Require().NoError(err)
	for id, want := range map[string]bool{"tethered": true, "keeps": true, "loose": false, "giverly": false} {
		reads, err := g.ReadsLink(id)
		s.Require().NoError(err, id)
		s.Equal(want, reads, id)
	}
}

// Door: Game.ReadsLink over the rulebook. Every rulebook status answers,
// and the answer is its text's holes: it agrees with a giving that leaves
// the link out, which is refused exactly when the text names it.
func (s *RolesSuite) TestEveryRulebookStatusAnswersFromItsHoles() {
	g := rulebookGame()
	reading := 0
	for name, t := range g.written {
		reads, err := g.ReadsLink(name)
		s.Require().NoError(err, name)
		if reads {
			reading++
		}
		s.Equal(bytes.Contains(t.text, []byte(`"$link"`)), reads, "%s: the text names the hole \"$link\"", name)
	}
	s.NotZero(reading, "some rulebook status reads its link")
}

// Door: Game.ReadsLink. A status whose text cannot be read is refused, not
// answered false: a game holds such text (Check names it), and a reader that
// took false would give it with no link.
func (s *RolesSuite) TestReadsLinkOfTextThatCannotBeReadIsRefused() {
	g, err := NewGame(&GameInput{})
	s.Require().NoError(err)
	g, err = g.WithShapes(map[string]json.RawMessage{"broken": json.RawMessage(`{"again": `)})
	s.Require().NoError(err, "a game holds text it cannot read; Check names it")
	_, err = g.ReadsLink("broken")
	s.Require().Error(err)
	s.Contains(err.Error(), "broken: decode status")
}

// Door: Game.ReadsLink. A status the game does not have is refused as a
// giving of it is.
func (s *RolesSuite) TestReadsLinkOfAStatusTheGameLacksIsRefused() {
	_, err := rulebookGame().ReadsLink("no-such-status")
	s.Require().Error(err)
	s.ErrorIs(err, ErrNotInGame)
}
