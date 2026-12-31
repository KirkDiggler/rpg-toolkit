// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"encoding/json"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// --- rpg-project#2056: a monk takes level 3 as a Way of the Open Hand monk ---

// monasticTradition is the level-3 choice naming sub as the monk's
// Monastic Tradition.
func monasticTradition(sub classes.Subclass) choices.ChoiceData {
	return choices.ChoiceData{
		Category:          shared.ChoiceSubclass,
		Source:            shared.SourceClass,
		ChoiceID:          choices.ChoiceID(classes.GetData(classes.Monk).SubclassChoiceID),
		SubclassSelection: &sub,
	}
}

// openHandOrigin is the origin an Open Hand monk's statuses are saved with:
// the subclass's ref, not the monk's.
const openHandOrigin = "ref:dnd5e:subclasses:open-hand"

// monkReadyForThree is the level-2 monk with the experience for level 3:
// standing at the level whose next one asks for a Monastic Tradition.
func (s *AdvanceTestSuite) monkReadyForThree() *Character {
	char, _ := s.monkAtTwo()
	char.experience = ExperienceThresholdForLevel(3)
	return char
}

// openHandMonk is monkReadyForThree advanced to 3 as Way of the Open Hand.
func (s *AdvanceTestSuite) openHandMonk() (*Character, *AdvanceOutput) {
	char := s.monkReadyForThree()
	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Monk,
		HitPointMethod: HitPointMethodAverage,
		Choices:        []choices.ChoiceData{monasticTradition(classes.OpenHand)},
	})
	s.Require().NoError(err)
	return char, out
}

// Door: NextLevelRequirements. A monk at 2 is asked for a Monastic
// Tradition, and only the Open Hand, the one tradition with a row, is
// offered.
func (s *AdvanceTestSuite) TestAMonkAtTwoIsOfferedTheOpenHand() {
	reqs := s.monkReadyForThree().NextLevelRequirements()

	s.Require().NotNil(reqs.Subclass, "monk 3 asks for a Monastic Tradition")
	s.Equal("Monastic Tradition", reqs.Subclass.Label)
	s.Equal(choices.ChoiceID("monk-tradition"), reqs.Subclass.ID)
	s.Equal([]classes.Subclass{classes.OpenHand}, reqs.Subclass.Options)
}

// Door: Advance. Level 3 as Open Hand records the tradition and gives
// open_hand_technique, from the subclass.
func (s *AdvanceTestSuite) TestAMonkTakesLevelThreeAsOpenHand() {
	char, out := s.openHandMonk()

	s.Equal(3, char.GetLevel())
	s.Equal(classes.OpenHand, char.Subclass())
	s.Equal(classes.OpenHand, mustToData(s.T(), char).SubclassID)
	held, ok := status.Find(char.Statuses(), refs.Statuses.OpenHandTechnique().ID)
	s.Require().True(ok, "an Open Hand monk holds open_hand_technique")
	s.Equal(openHandOrigin, held.With[status.FromHole], "the Open Hand, not the monk, is what it came from")
	s.Contains(out.Gained.Statuses, refs.Statuses.OpenHandTechnique().ID)
}

// Doors: Advance, then save and load. Monk 3 gives Deflect Missiles from
// the class's own row, whatever the tradition. It is words only: activating
// it publishes events nothing consumes (toolkit#1992), so its card says it
// is not in play yet.
func (s *AdvanceTestSuite) TestAMonkGainsDeflectMissilesAtThree() {
	char, out := s.openHandMonk()

	s.Contains(out.Gained.Features, *refs.Features.DeflectMissiles())
	raw, err := json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var data Data
	s.Require().NoError(json.Unmarshal(raw, &data))
	loaded, err := LoadFromData(s.ctx, &data, events.NewEventBus())
	s.Require().NoError(err)
	deflect := loaded.GetFeature(refs.Features.DeflectMissiles().ID)
	s.Require().NotNil(deflect, "the reloaded monk holds Deflect Missiles")
	s.True(strings.HasPrefix(deflect.Description(), "Not yet implemented. "),
		"its card says it is not in play yet: %q", deflect.Description())
}

// Door: Advance. The tradition is required at 3.
func (s *AdvanceTestSuite) TestAMonkIsRefusedLevelThreeWithoutATradition() {
	char := s.monkReadyForThree()

	out, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Monk, HitPointMethod: HitPointMethodAverage})

	s.Require().Error(err)
	s.Nil(out)
	s.ErrorContains(err, "Monastic Tradition required")
	s.Equal(2, char.GetLevel(), "the character is still level 2")
	s.Empty(char.Subclass())
}

// Door: Advance. A tradition with no row is not offered.
func (s *AdvanceTestSuite) TestAMonkIsRefusedATraditionThatBringsNothing() {
	char := s.monkReadyForThree()

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Monk,
		HitPointMethod: HitPointMethodAverage,
		Choices:        []choices.ChoiceData{monasticTradition(classes.Shadow)},
	})

	s.Require().Error(err)
	s.Nil(out)
	s.ErrorContains(err, "Way of Shadow is not available yet")
	s.Equal(2, char.GetLevel(), "the character is still level 2")
	s.Empty(char.Subclass())
	_, held := status.Find(char.Statuses(), refs.Statuses.OpenHandTechnique().ID)
	s.False(held)
}

// Doors: save and load, then the sheet's status rows. The tradition and the
// technique survive the record, and the reloaded sheet's rows show Open
// Hand Technique with its words. It plays nothing yet: its row is a mark,
// with no effect and no ending, and is not read as inert.
func (s *AdvanceTestSuite) TestAnOpenHandMonkSurvivesSaveAndLoad() {
	char, _ := s.openHandMonk()

	raw, err := json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var data Data
	s.Require().NoError(json.Unmarshal(raw, &data))
	loaded, err := LoadFromData(s.ctx, &data, events.NewEventBus())
	s.Require().NoError(err)

	s.Equal(classes.OpenHand, loaded.Subclass())
	held, err := status.RulebookGame().LoadHeld(loaded.Statuses())
	s.Require().NoError(err)
	var row *status.StatusRow
	for _, r := range status.RulebookGame().View(held) {
		if r.Ref.ID == refs.Statuses.OpenHandTechnique().ID {
			row = &r
		}
	}
	s.Require().NotNil(row, "the reloaded sheet shows Open Hand Technique")
	s.Equal("Open Hand Technique", row.Title)
	s.Contains(row.Detail, "Flurry of Blows")
	s.True(strings.HasPrefix(row.Detail, "Not yet implemented. "),
		"the sheet says it is not in play yet: %q", row.Detail)
	s.Empty(row.Does, "it plays nothing until a strike can say it came from a flurry")
	s.Empty(row.Inert)
}
