// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// check_notice_test.go: a check that is a notice by sight
// ([CheckInput.Notice]) asks the rulebook what the places do to it
// (rpg-project#1932: thin smoke follows the rulebook). Thin smoke and thick
// smoke are an author's places, compiled here from the root's words; keen
// is a sense that depends on a fact, so it cannot be read with none.

// The authored places' statuses and the places an author put them in.
const (
	thinSmokeID  = "thin-smoke"
	thickSmokeID = "thick-smoke"
	keenID       = "keen"
	hazeID       = "haze"
	murkID       = "murk"
)

// CheckNoticeTestSuite drives the check door's notice: the hero notices,
// rolling, or the ally's passive Perception notices the hero sneaking.
type CheckNoticeTestSuite struct {
	suite.Suite

	// h is the courier suite's scenes and helpers over the smoke game.
	h *CourierTestSuite
}

func TestCheckNoticeSuite(t *testing.T) {
	suite.Run(t, new(CheckNoticeTestSuite))
}

func (s *CheckNoticeTestSuite) SetupTest() {
	s.h = statusSuite(s.T())
	shapes := map[string]json.RawMessage{}
	for id, words := range map[string]string{
		thinSmokeID:  `{"name":"Thin smoke","obscures":"light","maintenance":[{"ends_on":"doused"}]}`,
		thickSmokeID: `{"name":"Thick smoke","obscures":"heavy","maintenance":[{"ends_on":"doused"}]}`,
	} {
		out, err := status.CompileStatus(&status.CompileInput{ID: id, Status: json.RawMessage(words), AllowUnreleased: true})
		s.Require().NoError(err)
		maps.Copy(shapes, out.Statuses)
	}
	shapes[keenID] = json.RawMessage(`{"again":"replace","effects":[{"on":["sight"],"when":[{"ability":["dex"]}],
	  "do":[{"kind":"sees_through","veil":"any","feet":5}]}]}`)
	game, err := shapesGame(shapes, nil)
	s.Require().NoError(err)
	// keen is the one status the check refuses (rpg-project#2072): a sight
	// is asked with no facts, so its own read cannot answer it. It stays in
	// the game to pin that a read that meets such a status, held from
	// before the check refused it, is refused naming it.
	var problems []string
	for _, p := range game.Check() {
		problems = append(problems, p.Error())
	}
	s.Require().Equal([]string{
		`keen: effect 0 narrows "sight" by "ability", which it is never asked with; it is asked with no facts`,
	}, problems)
	s.h.game = game
}

// smokePlace is place holding the authored id under no link, as the courier
// gives a place its status.
func smokePlace(place, id string) Place {
	return Place{ID: place, Statuses: []status.Data{{ID: id, With: map[string]any{
		status.FromHole: status.OriginOfPlace(place).String(), status.GiverHole: place,
	}}}}
}

// smoke is the two places standing: the haze (thin smoke) and the murk
// (thick smoke).
func smoke() []Place {
	return []Place{smokePlace(hazeID, thinSmokeID), smokePlace(murkID, thickSmokeID)}
}

// blindsight is the rulebook's blindsight, 60 feet of it.
var blindsight = status.Data{ID: status.BlindsightID, With: map[string]any{status.NumberFeet: 60}}

// notice is the hero's check through approaches as notice, the d20s faces,
// the hero holding held, the ally beside her.
func (s *CheckNoticeTestSuite) notice(notice *CheckNotice, faces []int, held []status.Data,
	approaches ...encounter.CheckApproach,
) (*CheckOutput, error) {
	out, err := MakeCheck(s.h.ctx, &CheckInput{
		Character:  s.h.member(heroID, held...).Character,
		Others:     []Participant{s.h.member(allyID)},
		Approaches: approaches,
		Roller:     &d20Script{d20s: faces, other: 1},
		Game:       s.h.game,
		Places:     smoke(),
		Notice:     notice,
	})
	if err == nil {
		s.Empty(unrecordable(out), "encounter would refuse to record the check's roll")
	}
	return out, err
}

// looks is the hero's own rolled notice of something feet off in in,
// through approach, on the faces 15 then 4, holding held.
func (s *CheckNoticeTestSuite) looks(approach encounter.CheckApproach, feet int, held []status.Data, in ...string) *CheckOutput {
	out, err := s.notice(&CheckNotice{Observer: heroID, In: in, Feet: feet}, []int{15, 4}, held, approach)
	s.Require().NoError(err)
	s.Require().NotNil(out.Result)
	return out
}

// TestARolledNoticeInThinSmokeIsAtDisadvantage: the hero looks for what
// stands in the haze; she rolls two d20s and keeps the lower, the thin
// smoke named among the disadvantage, and the output says the haze did it.
// Catches: the place's answer dropped, or the reason left off the roll.
func (s *CheckNoticeTestSuite) TestARolledNoticeInThinSmokeIsAtDisadvantage() {
	out := s.looks(route(skills.Perception, 10), 30, nil, hazeID)

	s.Equal(4, out.Result.Roll, "the lower of 15 and 4")
	keep := keepOf(s.T(), out.Calculation)
	s.Require().NotNil(keep)
	s.Equal(dnd5eEvents.KeepDisadvantage, keep.Rule)
	s.Require().Len(keep.Imposed, 1)
	s.Equal("Thin smoke", keep.Imposed[0].Name)
	s.Equal(hazeID, keep.Imposed[0].SourceID)
	s.Require().NotNil(keep.Imposed[0].Ref)
	s.Equal(status.RefOf(thinSmokeID).String(), keep.Imposed[0].Ref.String())
	s.Require().NotNil(out.Dimmed)
	s.True(out.Dimmed.Disadvantage)
	s.Zero(out.Dimmed.PassiveShift)
	s.Equal(10, out.Applied.DC, "a rolled notice keeps its DC")
}

// TestANoticeTheSmokeDoesNotDimRollsStraight: each is one die, kept as
// rolled, and nothing named as dimming it. Catches: dimming outside the
// place, through blindsight, on a skill that is not by sight, through the
// heavy smoke the rulebook leaves to sight, or with no notice at all.
func (s *CheckNoticeTestSuite) TestANoticeTheSmokeDoesNotDimRollsStraight() {
	for name, look := range map[string]func() *CheckOutput{
		"outside every place": func() *CheckOutput { return s.looks(route(skills.Perception, 10), 30, nil) },
		"blindsight within its feet": func() *CheckOutput {
			return s.looks(route(skills.Perception, 10), 30, []status.Data{blindsight}, hazeID)
		},
		"investigation": func() *CheckOutput { return s.looks(route(skills.Investigation, 10), 30, nil, hazeID) },
		"heavy smoke":   func() *CheckOutput { return s.looks(route(skills.Perception, 10), 30, nil, murkID) },
		"no notice": func() *CheckOutput {
			out, err := s.notice(nil, []int{15, 4}, nil, route(skills.Perception, 10))
			s.Require().NoError(err)
			return out
		},
	} {
		s.Run(name, func() {
			out := look()
			s.Equal(15, out.Result.Roll, "one die, as rolled")
			s.Nil(keepOf(s.T(), out.Calculation), "no die kept of two")
			s.Nil(out.Dimmed)
		})
	}
}

// TestANoticeAtZeroFeetWithoutReachIsDimmed: what stands in the haze
// beside the hero, zero feet off, is still dimmed: she perceives nothing
// without sight, so zero is a distance, never "no distance given";
// blindsight at zero feet is not dimmed. Catches: zero feet read as
// within a reach the observer does not have.
func (s *CheckNoticeTestSuite) TestANoticeAtZeroFeetWithoutReachIsDimmed() {
	out := s.looks(route(skills.Perception, 10), 0, nil, hazeID)
	s.Equal(4, out.Result.Roll, "the lower of 15 and 4")
	s.Require().NotNil(out.Dimmed)
	s.True(out.Dimmed.Disadvantage)

	through := s.looks(route(skills.Perception, 10), 0, []status.Data{blindsight}, hazeID)
	s.Equal(15, through.Result.Roll, "blindsight perceives it without sight")
	s.Nil(through.Dimmed)
}

// TestBlindsightBeyondItsFeetIsDimmed: what stands in the haze 90 feet off
// is past the hero's 60 feet of blindsight, so she relies on sight there.
// Catches: blindsight's feet ignored.
func (s *CheckNoticeTestSuite) TestBlindsightBeyondItsFeetIsDimmed() {
	out := s.looks(route(skills.Perception, 10), 90, []status.Data{blindsight}, hazeID)
	s.Equal(4, out.Result.Roll)
	s.Require().NotNil(out.Dimmed)
	s.True(out.Dimmed.Disadvantage)
}

// sneaks is the hero's Stealth against the ally's passive Perception of 15,
// what she stands in in, rolled on a 12.
func (s *CheckNoticeTestSuite) sneaks(in ...string) *CheckOutput {
	out, err := s.notice(&CheckNotice{Observer: allyID, Passive: true, In: in, Feet: 30}, []int{12}, nil,
		route(skills.Stealth, 15))
	s.Require().NoError(err)
	s.Require().NotNil(out.Result)
	return out
}

// TestAPassiveNoticeInThinSmokeIsFiveLower: the ally's passive Perception
// of 15 watches the hero sneak through the haze; the DC faced is the
// rulebook's shift lower, reported as applied, and the haze named.
// Catches: the shift dropped, or written here as a number of our own.
func (s *CheckNoticeTestSuite) TestAPassiveNoticeInThinSmokeIsFiveLower() {
	out := s.sneaks(hazeID)

	s.Equal(15+status.PassiveDisadvantage, out.Applied.DC)
	s.Equal(15+status.PassiveDisadvantage, out.Result.DC)
	s.Equal(12, out.Result.Roll, "the sneak's own die is not dimmed")
	s.Nil(keepOf(s.T(), out.Calculation))
	s.Require().NotNil(out.Dimmed)
	s.Equal(status.PassiveDisadvantage, out.Dimmed.PassiveShift)
	s.False(out.Dimmed.Disadvantage)
	s.Equal("Thin smoke", out.Dimmed.Source.Name)
	s.Equal(hazeID, out.Dimmed.Source.SourceID)
	s.Equal(status.OriginOfPlace(hazeID), out.Dimmed.Source.Origin, "the haze's origin as its giving recorded it")

	plain := s.sneaks()
	s.Equal(15, plain.Applied.DC, "outside the haze the passive DC stands")
	s.Nil(plain.Dimmed)
}

// TestANoticeThatCannotBeAskedIsRefused: each refusal names what is
// missing, before any die is rolled. Catches: a notice asked of an
// observer or a place the courier does not hold, a passive DC that could
// be any of several, or a sense read past a fact it depends on.
func (s *CheckNoticeTestSuite) TestANoticeThatCannotBeAskedIsRefused() {
	for name, tc := range map[string]struct {
		notice     *CheckNotice
		held       []status.Data
		approaches []encounter.CheckApproach
		want       error
		says       string
	}{
		"an observer not handed in": {
			&CheckNotice{Observer: "stranger", In: []string{hazeID}, Feet: 30}, nil,
			[]encounter.CheckApproach{route(skills.Perception, 10)}, ErrBadParticipant, `"stranger"`,
		},
		"a place not handed in": {
			&CheckNotice{Observer: heroID, In: []string{"elsewhere"}, Feet: 30}, nil,
			[]encounter.CheckApproach{route(skills.Perception, 10)}, ErrBadParticipant, `"elsewhere"`,
		},
		"a passive notice over two approaches": {
			&CheckNotice{Observer: allyID, Passive: true, In: []string{hazeID}, Feet: 30}, nil,
			[]encounter.CheckApproach{route(skills.Stealth, 15), route(skills.SleightOfHand, 15)}, ErrBadCheck, "lists 2",
		},
		"a sense that cannot be read with no facts": {
			&CheckNotice{Observer: heroID, In: []string{hazeID}, Feet: 30}, []status.Data{{ID: keenID}},
			[]encounter.CheckApproach{route(skills.Perception, 10)}, ErrBadCheck, `"keen"`,
		},
	} {
		s.Run(name, func() {
			_, err := s.notice(tc.notice, nil, tc.held, tc.approaches...)
			s.Require().ErrorIs(err, tc.want)
			s.Contains(err.Error(), tc.says)
		})
	}
}

// TestADimmedNoticeKeepsItsDisadvantageThroughAPause: the hero, guided,
// looks into the haze; the check pauses at the Guidance offer, and the
// resumed check still names the haze and keeps the lower die. Catches: what
// dimmed the notice lost from the frozen check.
func (s *CheckNoticeTestSuite) TestADimmedNoticeKeepsItsDisadvantageThroughAPause() {
	guided := status.Data{ID: "guided"}
	posed, err := s.notice(&CheckNotice{Observer: heroID, In: []string{hazeID}, Feet: 30}, []int{15, 4},
		[]status.Data{guided}, route(skills.Perception, 10))
	s.Require().NoError(err)
	s.Require().NotNil(posed.Posed, "the check pauses at the Guidance offer")

	out, err := ResumeCheck(s.h.ctx, &CheckResumeInput{
		Pause: *posed.Posed, Answer: Decline(), Roller: &d20Script{other: 1}, Game: s.h.game,
		Character: s.h.member(heroID, guided).Character, Others: []Participant{s.h.member(allyID)}, Places: smoke(),
	})
	s.Require().NoError(err)
	s.Require().NotNil(out.Result)
	s.Equal(4, out.Result.Roll, "the frozen lower die")
	s.Require().NotNil(out.Dimmed, "the haze is still named after the pause")
	s.True(out.Dimmed.Disadvantage)
	s.Equal(hazeID, out.Dimmed.Source.SourceID)
}
