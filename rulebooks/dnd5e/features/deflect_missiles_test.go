package features_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

type DeflectMissilesTestSuite struct {
	suite.Suite
	ctx     context.Context
	bus     events.EventBus
	feature features.Feature
}

func TestDeflectMissilesTestSuite(t *testing.T) {
	suite.Run(t, new(DeflectMissilesTestSuite))
}

func (s *DeflectMissilesTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
	output, err := features.CreateFromRef(&features.CreateFromRefInput{
		Ref:         refs.Features.DeflectMissiles().String(),
		CharacterID: "test-monk",
	})
	s.Require().NoError(err)
	s.feature = output.Feature
}

// An old config carrying a monk level and Dexterity modifier is accepted and
// ignored: nothing is stored.
func (s *DeflectMissilesTestSuite) TestCreateFromRefIgnoresAConfiguredLevel() {
	output, err := features.CreateFromRef(&features.CreateFromRefInput{
		Ref:         refs.Features.DeflectMissiles().String(),
		Config:      json.RawMessage(`{"monk_level": 5, "dex_modifier": 4}`),
		CharacterID: "test-char",
	})
	s.Require().NoError(err)
	s.Equal(refs.Features.DeflectMissiles().ID, output.Feature.GetID())

	raw, err := output.Feature.ToJSON()
	s.Require().NoError(err)
	s.NotContains(string(raw), "monk_level")
	s.NotContains(string(raw), "dex_modifier")
}

func (s *DeflectMissilesTestSuite) TestToJSON() {
	jsonData, err := s.feature.ToJSON()
	s.Require().NoError(err)

	var data map[string]interface{}
	s.Require().NoError(json.Unmarshal(jsonData, &data))
	s.Contains(data, "ref")
	s.Equal("test-monk", data["character_id"])
	s.NotContains(data, "monk_level", "the monk level is the sheet's, never stored")
	s.NotContains(data, "dex_modifier", "the Dexterity modifier is the sheet's, never stored")
}

func (s *DeflectMissilesTestSuite) TestRoundTripIgnoresAnOldSavedCopy() {
	loaded, err := features.LoadJSON(json.RawMessage(
		`{"ref":"dnd5e:features:deflect_missiles","id":"deflect_missiles","name":"Deflect Missiles",` +
			`"character_id":"test-monk","monk_level":3,"dex_modifier":3}`))
	s.Require().NoError(err)
	s.Equal(s.feature.GetID(), loaded.GetID())

	resaved, err := loaded.ToJSON()
	s.Require().NoError(err)
	s.NotContains(string(resaved), "monk_level")
	s.NotContains(string(resaved), "dex_modifier")
}
