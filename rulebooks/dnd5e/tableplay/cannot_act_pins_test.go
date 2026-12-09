// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// CannotActPinsSuite pins two things the cannot-act slice got right and left
// unpinned: a guard who has folded is not told again that hand, and
// `CannotAct` is honoured at the moments that read it (the deal, `dealt`, `turn`, and `rolled`, which lands at the nudge) and nowhere else.
type CannotActPinsSuite struct{ suite.Suite }

func TestCannotActPinsSuite(t *testing.T) { suite.Run(t, new(CannotActPinsSuite)) }

// count is how many times guard-a was told a moment.
func count(log []string, moment tableplay.Moment) int {
	n := 0
	for _, entry := range log {
		if entry == "guard-a:"+string(moment) {
			n++
		}
	}

	return n
}

func (s *CannotActPinsSuite) deal(t tableplay.Teller, rolls ...rollCall) (*tableplay.DealOutput, error) {
	return playedDeal(ctx(), &tableplay.DealInput{
		Data: newTable(s.T(), messHall(), "ana"), Member: "ana", Host: tableplay.HostOf(newChecker(s.T()), doorFor(newTable(s.T(), messHall(), "ana"), map[string]int{"ana": 1000}), nil), Roller: newRoller(s.T(), rolls...), Teller: t,
	})
}

func (s *CannotActPinsSuite) TestAFoldedGuardIsNotToldAgainThatHand() {
	guardB := rollCall{5, 6, []int{3, 3, 3, 3, 3}, nil}

	// positive first: an able guard is told `dealt` once and `turn` before each roll.
	able := &cannotTeller{}
	_, err := s.deal(able, rollCall{5, 6, []int{3, 3, 3, 3, 3}, nil}, guardB)
	s.Require().NoError(err)
	s.Equal(1, count(able.log, tableplay.MomentDealt), "told he is dealt in once, before his first roll")
	s.Equal(1, count(able.log, tableplay.MomentTurn), "and the turn is his once, for his one roll")

	// folded at `dealt`: no `turn`, no second `dealt`.
	atDealt := &cannotTeller{at: map[tableplay.Moment]bool{tableplay.MomentDealt: true}}
	_, err = s.deal(atDealt, guardB)
	s.Require().NoError(err)
	s.Equal(1, count(atDealt.log, tableplay.MomentDealt), "told once, and that was the end of it")
	s.Zero(count(atDealt.log, tableplay.MomentTurn), "a seat that folded is not told the turn is his")

	// folded at `turn`: told `dealt` once, `turn` once, nothing after.
	atTurn := &cannotTeller{at: map[tableplay.Moment]bool{tableplay.MomentTurn: true}}
	_, err = s.deal(atTurn, guardB)
	s.Require().NoError(err)
	s.Equal(1, count(atTurn.log, tableplay.MomentDealt), "not told `dealt` again after the fold")
	s.Equal(1, count(atTurn.log, tableplay.MomentTurn))
	s.Zero(count(atTurn.log, tableplay.MomentRolled), "and nothing was rolled for him, so nothing is shown him")
}

// bothAt says guard-a cannot act at ONE moment and also gives an answer there,
// so a moment that wrongly reads CannotAct is seen to drop the answer or fold.
type bothAt struct {
	moment tableplay.Moment
	answer string
}

func (b bothAt) Tell(_ context.Context, in *tableplay.Telling) (*tableplay.Told, error) {
	if in.Member == "guard-a" && in.Moment == b.moment {
		return &tableplay.Told{CannotAct: true, Answer: json.RawMessage(b.answer)}, nil
	}

	return &tableplay.Told{}, nil
}

func (s *CannotActPinsSuite) TestCannotActIsReadAtTheDealTheDealtTheTurnAndTheNudge() {
	// positive first: at each of the three moments it is read, guard-a folds or sits out.
	for _, moment := range []tableplay.Moment{tableplay.MomentDealing, tableplay.MomentDealt, tableplay.MomentTurn} {
		out, err := s.deal(bothAt{moment: moment}, rollCall{5, 6, []int{3, 3, 3, 3, 3}, nil})
		s.Require().NoError(err, string(moment))
		sat := stepOf(out.Steps, tableplay.StepNotDealt) != nil || stepOf(out.Steps, tableplay.StepFolded) != nil
		s.True(sat, "%s is read", moment)
	}

	// at the NUDGE it is read now (rewritten on purpose: a guard's go waits under
	// his cup, and one who cannot act when his wait ends folds, his answer not
	// carried out and his cup cleared unseen).
	out, err := s.deal(bothAt{moment: tableplay.MomentRolled, answer: `{"keep":{"faces":[3]}}`},
		rollCall{5, 6, []int{3, 3, 5, 1, 6}, nil}, rollCall{5, 6, []int{3, 3, 3, 3, 3}, nil})
	s.Require().NoError(err)
	folded := stepOf(out.Steps, tableplay.StepFolded)
	s.Require().NotNil(folded, "a guard who cannot act when his wait ends is folded")
	s.Equal("guard-a", folded.Seat)
	for _, st := range stepsOf(out.Steps, tableplay.StepKept) {
		s.NotEqual("guard-a", st.Seat, "and he keeps nothing")
	}
	for _, st := range stepsOf(out.Steps, tableplay.StepShown) {
		s.NotEqual("guard-a", st.Seat, "and his cup is never shown")
	}

	// at `caught` and `sat` it is ignored too.
	data, c := (&TableSenderSuite{}).scene2(s.T())
	turned, err := tableplay.Turn(ctx(), &tableplay.TurnInput{Host: tableplay.HostOf(c, openDoor(), nil), Data: data, Member: "ana", Index: 0, Face: 3, Teller: bothAt{moment: tableplay.MomentCaught}})
	s.Require().NoError(err)
	s.Nil(stepOf(turned.Steps, tableplay.StepFolded))
	sat, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: turned.Data, Member: "cy", Teller: bothAt{moment: tableplay.MomentSat}})
	s.Require().NoError(err)
	s.Nil(stepOf(sat.Steps, tableplay.StepFolded))
	s.Len(sat.Steps, 1)
}
