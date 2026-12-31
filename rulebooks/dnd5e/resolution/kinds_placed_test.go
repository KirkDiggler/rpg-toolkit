// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// oneOfEachKind is a do of every kind the rulebook lists, by its name in
// data; a show twice, once as each role it plays. It is the test's own
// sample, never a list resolution files dos by: [isStep] asks the rulebook
// ([status.RoleOf]). TestEveryKindTheRulebookListsIsPlaced fails when the
// rulebook lists a kind with no sample here, so a new kind is placed by a
// test before it reaches a status.
var oneOfEachKind = map[string][]status.Do{
	"mode":          {status.Mode{}},
	"bonus":         {status.Bonus{}},
	"resistance":    {status.Resistance{}},
	"immunity":      {status.Immunity{}},
	"vulnerability": {status.Vulnerability{}},
	"auto_fail":     {status.AutoFail{}},
	"become":        {status.Become{}},
	"reroll":        {status.Reroll{}},
	"apply":         {status.Apply{}},
	"end":           {status.End{}},
	"save":          {status.AskSave{}},
	"roll":          {status.AskRoll{}},
	"offer":         {status.Offer{}},
	"strike":        {status.MakeAttack{}},
	"damage":        {status.DealDamage{}},
	"cancel":        {status.Stop{}},
	"move":          {status.Move{}},
	"show":          {status.Show{Words: "seen"}, status.Show{Does: "dnd5e:activities:sway"}},
	"cannot":        {status.Cannot{}},
	"base":          {status.Base{}},
	"use":           {status.Use{}},
	"crit_range":    {status.CritRange{}},
	"leave_at":      {status.LeaveAt{}},
	"heal":          {status.Heal{}},
	"pass":          {status.Pass{}},
	"relocate":      {status.Relocate{}},
	"compelled":     {status.Compelled{}},
	"count":         {status.Count{}},
	"obscures":      {status.Obscures{}},
	"sees_through":  {status.SeesThrough{}},
	"grant":         {status.Grant{}},
}

// TestEveryKindTheRulebookListsIsPlaced walks [status.Kinds]: every kind
// has a sample, the courier files each sample as the rulebook's role for
// it says ([isStep]), and every step reaches a carrier in [courier.step]
// rather than falling out as "no step". Catches: a kind added to the
// rulebook that is a step nothing carries; a hand list in resolution that
// disagrees with the rulebook's role. It does not show that a door reads
// an answer kind: an answer needs only its sample here, and one heard where
// no door joins it (a turn's start, say) does nothing, silently. Which
// answers each door joins is not declared anywhere a test can walk
// (rpg-project#2039).
func (s *FailClosedStepTestSuite) TestEveryKindTheRulebookListsIsPlaced() {
	s.courier.roller, s.courier.bus = dice.NewRoller(), events.NewEventBus()
	listed := map[string]bool{}
	for _, k := range status.Kinds() {
		listed[k.Name] = true
		samples, ok := oneOfEachKind[k.Name]
		if !s.Truef(ok, "the rulebook lists %q and this test has no do of it", k.Name) {
			continue
		}
		for _, d := range samples {
			role, err := status.RoleOf(d)
			s.Require().NoError(err)
			s.Require().Contains(k.Roles, role, "%s plays a role its kind lists", status.SayDo(d))
			step, err := isStep(d)
			s.Require().NoError(err)
			s.Equal(role == status.RoleStep, step, "%s is filed as the rulebook says (%s)", status.SayDo(d), role)
			if !step {
				continue
			}
			_, err = s.courier.step(s.ctx, sourced{Holder: armorID, Status: "immunity", Do: d}, courierEvent{Holder: armorID})
			if err != nil {
				s.NotContains(err.Error(), "which is no step", "%s reaches a carrier", status.SayDo(d))
			}
		}
	}
	for name := range oneOfEachKind {
		s.True(listed[name], "the sample %q is a kind the rulebook lists", name)
	}
}

// TestADoOfNoKindIsRefusedNotFiled: a do the rulebook gives no kind (nil)
// is refused [ErrBadStep], neither carried nor read. Catches: a filer that
// treats what it cannot name as an answer and drops it.
func (s *FailClosedStepTestSuite) TestADoOfNoKindIsRefusedNotFiled() {
	_, err := isStep(nil)
	s.Require().ErrorIs(err, ErrBadStep)
}

// TestACancelIsAnAnswerHeardOnly pins cancel (a Stop) as the rulebook has
// it: an answer, read only where an event is heard, so the courier never
// carries it as a step; the door that hears it stops what is happening
// (every Stop on main still stops; the suites that give one hold that).
// Catches: a courier that carries a Stop as a step, where it stops
// nothing.
func (s *FailClosedStepTestSuite) TestACancelIsAnAnswerHeardOnly() {
	step, err := isStep(status.Stop{})
	s.Require().NoError(err)
	s.False(step, "a cancel is an answer")
	i := slices.IndexFunc(status.Kinds(), func(k status.Kind) bool { return k.Name == "cancel" })
	s.Require().GreaterOrEqual(i, 0)
	s.True(status.Kinds()[i].HeardOnly, "a cancel is heard only")
}

// TestAShowOfWhatOnlyIsRefusedAndTellsNothing: a show with only What
// ("flames", words for whoever draws the scene) is a step to the rulebook,
// and nothing in resolution draws a scene: the step is refused
// [ErrStepNotHere], naming it, and no act is told. Catches: a What told as
// an act of empty words; a What passed over silently, which an author
// could never see was dropped.
func (s *FailClosedStepTestSuite) TestAShowOfWhatOnlyIsRefusedAndTellsNothing() {
	steps := s.courier.steps
	_, err := s.courier.step(s.ctx, sourced{Holder: armorID, Status: "immunity", Do: status.Show{What: "flames"}},
		courierEvent{Holder: armorID})

	s.Require().ErrorIs(err, ErrStepNotHere)
	s.Contains(err.Error(), "flames")
	s.Empty(s.courier.acts, "no act is told")
	s.Equal(steps, s.courier.steps, "nothing is spent on a step refused")
}

// TestAShowOfNothingIsRefused: a show with no field at all is a step to
// the rulebook with nothing to show; it is refused [ErrBadStep] and no act
// is told. Catches: an empty show told as empty words.
func (s *FailClosedStepTestSuite) TestAShowOfNothingIsRefused() {
	_, err := s.courier.step(s.ctx, sourced{Holder: armorID, Status: "immunity", Do: status.Show{}},
		courierEvent{Holder: armorID})

	s.Require().ErrorIs(err, ErrBadStep)
	s.True(strings.Contains(err.Error(), "nothing"), err.Error())
	s.Empty(s.courier.acts, "no act is told")
}
