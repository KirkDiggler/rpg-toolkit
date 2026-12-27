// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ThinSmokeSuite is a lightly obscured place (rpg-project#1932, ruled
// 2026-12-25: thin smoke follows the rulebook). It takes no sight away; a
// Wisdom (Perception) check that relies on sight, of something in it, is
// made at disadvantage. Only perceiving without sight (blindsight) counters
// it: darkvision and truesight are about darkness, not smoke.
type ThinSmokeSuite struct {
	suite.Suite
	game *status.Game
}

func TestThinSmokeSuite(t *testing.T) { suite.Run(t, new(ThinSmokeSuite)) }

const thinSmoke = `{"name":"Thin smoke","obscures":"light","maintenance":[{"ends_on":"run"}]}`

func (s *ThinSmokeSuite) SetupTest() {
	g, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{"thin-smoke": json.RawMessage(thinSmoke)})
	s.Require().NoError(err)
	s.game = g
}

// held is one holder's statuses of the game, a sense given with 60 feet.
func (s *ThinSmokeSuite) held(ids ...string) status.Held {
	var out status.Held
	for _, id := range ids {
		var with map[string]any
		if id == status.DarkvisionID || id == status.BlindsightID || id == status.TruesightID {
			with = map[string]any{status.NumberFeet: 60}
		}
		out = append(out, given(s.T(), s.game, id, with))
	}
	return out
}

func (s *ThinSmokeSuite) veils() status.Veils {
	veils, err := status.ReadVeils(
		map[string]status.Held{
			"plain": nil, "dwarf": s.held(status.DarkvisionID),
			"seer": s.held(status.TruesightID), "bat": s.held(status.BlindsightID),
		},
		map[string]status.Held{"smoke": s.held("thin-smoke"), "fog": s.held(status.FogCloudID)},
	)
	s.Require().NoError(err)
	return veils
}

func (s *ThinSmokeSuite) TestTheWordCompilesAndIsAPlacesStatus() {
	_, err := status.CompileStatus(&status.CompileInput{ID: "thin-smoke", Status: json.RawMessage(thinSmoke)})
	s.Require().NoError(err, "released to sites")
	forPlaces, err := s.game.ForPlaces("thin-smoke")
	s.Require().NoError(err)
	s.True(forPlaces)
}

func (s *ThinSmokeSuite) TestThinSmokeTakesNoSightAway() {
	veils := s.veils()
	s.Equal(map[string][]status.Veil{"fog": {status.VeilHeavy}}, veils.Veiled, "only the fog is a veil")
	_, veiled := veils.Through("plain", "smoke")
	s.False(veiled, "thin smoke blocks no one's sight")
	s.Equal(map[string]bool{"smoke": true}, veils.Dimmed)
}

// active is a rolled sight notice by observer of something at feet in in.
func active(observer string, feet int, in ...string) *status.NoticeInput {
	return &status.NoticeInput{Observer: observer, In: in, Feet: feet, BySight: true}
}

var (
	rolledAtDisadvantage = status.NoticeRead{Disadvantage: true}
	passiveLessFive      = status.NoticeRead{PassiveShift: status.PassiveDisadvantage}
	untouched            = status.NoticeRead{}
)

func (s *ThinSmokeSuite) TestASightNoticeOfWhatIsInItIsAtDisadvantage() {
	veils := s.veils()
	s.Equal(rolledAtDisadvantage, veils.Notice(active("plain", 30, "smoke")))
	s.Equal(untouched, veils.Notice(active("plain", 30)), "something outside it is noticed as ever")
	s.Equal(untouched, veils.Notice(active("plain", 30, "fog")),
		"a heavy place is not dimmed: whether it is seen at all is Through's")
	notBySight := active("plain", 30, "smoke")
	notBySight.BySight = false
	s.Equal(untouched, veils.Notice(notBySight), "a check that does not rely on sight is not dimmed")
	s.Equal(untouched, veils.Notice(nil))
}

// The passive form: a watcher's passive Perception, the DC a sneak's
// Stealth must beat, is five less for a sneak in thin smoke, and nothing
// else changes it.
func (s *ThinSmokeSuite) TestAPassiveSightNoticeIsFiveLess() {
	s.Equal(-5, status.PassiveDisadvantage, "the rulebook's number for disadvantage on a passive check")
	veils := s.veils()
	passive := func(in *status.NoticeInput) *status.NoticeInput { in.Passive = true; return in }

	s.Equal(passiveLessFive, veils.Notice(passive(active("plain", 30, "smoke"))))
	s.Equal(untouched, veils.Notice(passive(active("plain", 30))), "a sneak outside the smoke")
	notBySight := passive(active("plain", 30, "smoke"))
	notBySight.BySight = false
	s.Equal(untouched, veils.Notice(notBySight), "a passive notice not by sight")
	s.Equal(untouched, veils.Notice(passive(active("bat", 30, "smoke"))), "within blindsight")
	s.Equal(passiveLessFive, veils.Notice(passive(active("bat", 90, "smoke"))), "beyond blindsight")
	s.Equal(passiveLessFive, veils.Notice(passive(active("dwarf", 30, "smoke"))), "darkvision does not counter smoke")
}

func (s *ThinSmokeSuite) TestOnlyPerceivingWithoutSightCountersIt() {
	veils := s.veils()
	for _, observer := range []string{"dwarf", "seer"} {
		s.Equal(rolledAtDisadvantage, veils.Notice(active(observer, 30, "smoke")), "%s: smoke is not darkness", observer)
	}
	feet, dimmed := veils.Dims("bat", "smoke")
	s.True(dimmed)
	s.Equal(60, feet)
	s.Equal(untouched, veils.Notice(active("bat", 30, "smoke")), "within blindsight it is perceived without sight")
	s.Equal(rolledAtDisadvantage, veils.Notice(active("bat", 90, "smoke")), "beyond it, sight is all there is")
}

// Perceiving without sight reaches as far as its feet, the reach itself
// included; an observer with none perceives nothing without sight, even at
// zero feet.
func (s *ThinSmokeSuite) TestTheReachIsInclusiveAndNoReachDimsAtZeroFeet() {
	veils := s.veils()
	s.Equal(untouched, veils.Notice(active("bat", 60, "smoke")), "at its blindsight's reach it is perceived without sight")
	s.Equal(rolledAtDisadvantage, veils.Notice(active("bat", 65, "smoke")), "five feet beyond it, sight is all there is")
	s.Equal(rolledAtDisadvantage, veils.Notice(active("plain", 0, "smoke")), "no blindsight: dimmed at zero feet")
	s.Equal(untouched, veils.Notice(active("bat", 0, "smoke")), "blindsight: perceived at zero feet")
}

func (s *ThinSmokeSuite) TestHeavyIsUnchanged() {
	veils := s.veils()
	feet, veiled := veils.Through("bat", "fog")
	s.True(veiled)
	s.Equal(60, feet)
	for _, observer := range []string{"plain", "dwarf", "seer"} {
		feet, veiled := veils.Through(observer, "fog")
		s.True(veiled, observer)
		s.Zero(feet, observer)
	}
	_, dimmed := veils.Dims("plain", "fog")
	s.False(dimmed)
}
