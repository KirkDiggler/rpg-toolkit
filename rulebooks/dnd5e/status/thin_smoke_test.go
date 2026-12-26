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

func (s *ThinSmokeSuite) TestASightNoticeOfWhatIsInItIsAtDisadvantage() {
	veils := s.veils()
	s.True(veils.NoticeAtDisadvantage(&status.NoticeInput{Observer: "plain", In: []string{"smoke"}, Feet: 30, BySight: true}))
	s.False(veils.NoticeAtDisadvantage(&status.NoticeInput{Observer: "plain", Feet: 30, BySight: true}),
		"something outside it is noticed as ever")
	s.False(veils.NoticeAtDisadvantage(&status.NoticeInput{Observer: "plain", In: []string{"fog"}, Feet: 30, BySight: true}),
		"a heavy place is not dimmed: whether it is seen at all is Through's")
	s.False(veils.NoticeAtDisadvantage(&status.NoticeInput{Observer: "plain", In: []string{"smoke"}, Feet: 30}),
		"a check that does not rely on sight is not dimmed")
	s.False(veils.NoticeAtDisadvantage(nil))
}

func (s *ThinSmokeSuite) TestOnlyPerceivingWithoutSightCountersIt() {
	veils := s.veils()
	for _, observer := range []string{"dwarf", "seer"} {
		s.True(veils.NoticeAtDisadvantage(&status.NoticeInput{Observer: observer, In: []string{"smoke"}, Feet: 30, BySight: true}),
			"%s: smoke is not darkness", observer)
	}
	feet, dimmed := veils.Dims("bat", "smoke")
	s.True(dimmed)
	s.Equal(60, feet)
	s.False(veils.NoticeAtDisadvantage(&status.NoticeInput{Observer: "bat", In: []string{"smoke"}, Feet: 30, BySight: true}),
		"within blindsight it is perceived without sight")
	s.True(veils.NoticeAtDisadvantage(&status.NoticeInput{Observer: "bat", In: []string{"smoke"}, Feet: 90, BySight: true}),
		"beyond it, sight is all there is")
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
