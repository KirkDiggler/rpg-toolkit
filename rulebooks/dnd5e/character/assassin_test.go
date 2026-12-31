// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"encoding/json"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// --- rpg-project#2065: a rogue takes level 3 as an Assassin ---

// assassinOrigin is the origin an Assassin's statuses are saved with: the
// subclass's ref, not the rogue's.
const assassinOrigin = "ref:dnd5e:subclasses:assassin"

// assassinStatuses are the Assassin's level-3 features that are statuses:
// Assassinate. Bonus Proficiencies is the row's two tool proficiencies.
func assassinStatuses() []string {
	return []string{refs.Statuses.Assassinate().ID}
}

// assassinKits are the tool proficiencies the Assassin's row grants at 3.
func assassinKits() []proficiencies.Tool {
	return []proficiencies.Tool{proficiencies.ToolDisguiseKit, proficiencies.ToolPoisoner}
}

// rogueReadyForThree is a rogue at level 2 with the experience for level 3:
// standing at the level whose next one asks for a Roguish Archetype.
func (s *AdvanceTestSuite) rogueReadyForThree() *Character {
	char, err := newRogueDraft(s.T()).ToCharacter(s.ctx, "rogue-to-three", s.bus)
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(3)
	_, err = char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Rogue, HitPointMethod: HitPointMethodAverage})
	s.Require().NoError(err)
	s.Require().Equal(2, char.GetLevel())
	return char
}

// assassin is rogueReadyForThree advanced to 3 as an Assassin.
func (s *AdvanceTestSuite) assassin() (*Character, *AdvanceOutput) {
	char := s.rogueReadyForThree()
	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Rogue,
		HitPointMethod: HitPointMethodAverage,
		Choices:        []choices.ChoiceData{subclassChoice("rogue-archetype", classes.Assassin)},
	})
	s.Require().NoError(err)
	return char, out
}

// Door: NextLevelRequirements. A rogue at 2 is asked for a Roguish
// Archetype, and only the Assassin, the one archetype with a row, is
// offered; the Thief and the Arcane Trickster are held back. Before level 3
// the sheet says nothing about it, and at 2 it no longer says the choice is
// not available.
func (s *AdvanceTestSuite) TestARogueAtTwoIsOfferedTheAssassin() {
	char := s.rogueReadyForThree()
	reqs := char.NextLevelRequirements()

	s.Require().NotNil(reqs.Subclass, "rogue 3 asks for a Roguish Archetype")
	s.Equal("Roguish Archetype", reqs.Subclass.Label)
	s.Equal(choices.ChoiceID("rogue-archetype"), reqs.Subclass.ID)
	s.Equal([]classes.Subclass{classes.Assassin}, reqs.Subclass.Options)
	s.Equal([]classes.Subclass{classes.Thief, classes.ArcaneTrickster}, reqs.Subclass.HeldBack)
	s.Empty(reqs.Subclass.NotAvailable)
	s.Empty(char.SubclassNotAvailable())
}

// Door: Advance. Level 3 as an Assassin records the archetype and gives
// both features from the subclass: Assassinate as a status, and Bonus
// Proficiencies as the disguise kit and the poisoner's kit on the sheet
// (rpg-project#2068), next to the thieves' tools rogue 1 gave.
func (s *AdvanceTestSuite) TestARogueTakesLevelThreeAsAnAssassin() {
	char, out := s.assassin()

	s.Equal(3, char.GetLevel())
	s.Equal(classes.Assassin, char.Subclass())
	s.Equal(classes.Assassin, mustToData(s.T(), char).SubclassID)
	s.Empty(char.SubclassNotAvailable())
	for _, id := range assassinStatuses() {
		held, ok := status.Find(char.Statuses(), id)
		s.Require().True(ok, "an Assassin holds %s", id)
		s.Equal(assassinOrigin, held.With[status.FromHole], "%s: the Assassin, not the rogue, is what it came from", id)
		s.Contains(out.Gained.Statuses, id)
	}
	tools := mustToData(s.T(), char).ToolProficiencies
	for _, kit := range assassinKits() {
		s.Contains(tools, kit, "an Assassin's sheet holds %s", kit)
	}
	s.Contains(tools, proficiencies.ToolThieves)
}

// Door: Advance. A kit the character already holds is held once, and the
// level is not refused: a Charlatan's background gives the disguise kit, so
// a Charlatan Assassin gains only the poisoner's kit. 2014 lets them choose
// another tool instead; nothing offers that yet (rpg-project#2077).
func (s *AdvanceTestSuite) TestACharlatanAssassinHoldsTheDisguiseKitOnce() {
	draft := newRogueDraft(s.T())
	s.Require().NoError(draft.SetBackground(&SetBackgroundInput{
		BackgroundID: backgrounds.Charlatan,
		Choices: BackgroundChoices{Equipment: []EquipmentChoiceSelection{
			{ChoiceID: choices.CharlatanToolsOfTheCon, OptionID: choices.CharlatanConSignetRing},
		}},
	}))
	char, err := draft.ToCharacter(s.ctx, "charlatan-rogue", s.bus)
	s.Require().NoError(err)
	s.Require().Contains(mustToData(s.T(), char).ToolProficiencies, proficiencies.ToolDisguiseKit,
		"the Charlatan gives the disguise kit at creation")
	char.experience = ExperienceThresholdForLevel(3)
	_, err = char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Rogue, HitPointMethod: HitPointMethodAverage})
	s.Require().NoError(err)

	_, err = char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Rogue,
		HitPointMethod: HitPointMethodAverage,
		Choices:        []choices.ChoiceData{subclassChoice("rogue-archetype", classes.Assassin)},
	})

	s.Require().NoError(err, "a granted kit already held does not refuse the level")
	tools := mustToData(s.T(), char).ToolProficiencies
	held := 0
	for _, tool := range tools {
		if tool == proficiencies.ToolDisguiseKit {
			held++
		}
	}
	s.Equal(1, held, "the disguise kit is held once: %v", tools)
	s.Contains(tools, proficiencies.ToolPoisoner)
}

// Door: Advance. The archetype is required at 3.
func (s *AdvanceTestSuite) TestARogueIsRefusedLevelThreeWithoutAnArchetype() {
	char := s.rogueReadyForThree()

	out, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Rogue, HitPointMethod: HitPointMethodAverage})

	s.Require().Error(err)
	s.Nil(out)
	s.ErrorContains(err, "Roguish Archetype required")
	s.Equal(2, char.GetLevel(), "the character is still level 2")
	s.Empty(char.Subclass())
}

// Door: Advance. An archetype with no row is refused in its words, and
// nothing is given.
func (s *AdvanceTestSuite) TestARogueIsRefusedAnArchetypeThatBringsNothing() {
	for _, sub := range []classes.Subclass{classes.Thief, classes.ArcaneTrickster} {
		char := s.rogueReadyForThree()

		out, err := char.Advance(s.ctx, &AdvanceInput{
			ClassID:        classes.Rogue,
			HitPointMethod: HitPointMethodAverage,
			Choices:        []choices.ChoiceData{subclassChoice("rogue-archetype", sub)},
		})

		s.Require().Error(err, sub)
		s.Nil(out)
		s.ErrorContains(err, classes.SubClassName(sub)+" is not available yet")
		s.Equal(2, char.GetLevel(), "the character is still level 2")
		s.Empty(char.Subclass())
		for _, id := range assassinStatuses() {
			_, held := status.Find(char.Statuses(), id)
			s.False(held, "%s: %s", sub, id)
		}
	}
}

// Doors: save and load, then the sheet's status rows. The archetype and its
// features survive the record: the reloaded sheet holds both kits, and
// shows Assassinate with its words and what it does (rpg-project#2066):
// advantage on a first strike, any hit on a surprised creature a critical.
func (s *AdvanceTestSuite) TestAnAssassinSurvivesSaveAndLoad() {
	char, _ := s.assassin()

	raw, err := json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var data Data
	s.Require().NoError(json.Unmarshal(raw, &data))
	loaded, err := LoadFromData(s.ctx, &data, events.NewEventBus())
	s.Require().NoError(err)

	s.Equal(classes.Assassin, loaded.Subclass())
	reloaded := mustToData(s.T(), loaded).ToolProficiencies
	for _, kit := range assassinKits() {
		s.Contains(reloaded, kit, "the reloaded sheet holds %s", kit)
	}
	held, err := status.RulebookGame().LoadHeld(loaded.Statuses())
	s.Require().NoError(err)
	rows := map[string]status.StatusRow{}
	for _, r := range status.View(held) {
		rows[r.Ref.ID] = r
	}
	for id, title := range map[string]string{
		refs.Statuses.Assassinate().ID: "Assassinate",
	} {
		row, ok := rows[id]
		s.Require().True(ok, "the reloaded sheet shows %s", title)
		s.Equal(title, row.Title)
		s.False(strings.HasPrefix(row.Detail, status.NotInPlayWords),
			"the sheet does not say %s is not in play: %q", title, row.Detail)
		s.Equal([]string{"first_strike: advantage", "assassinate: any hit is a critical"}, row.Does, title)
		s.Empty(row.Inert, title)
	}
}

// A class that offers an archetype says nothing on the sheet about one not
// being available: the fighter's, and now the rogue's.
func (s *AdvanceTestSuite) TestAClassThatOffersAnArchetypeSaysNothingIsMissing() {
	champion, err := newFighterDraft(s.T()).ToCharacter(s.ctx, "fighter-sheet", s.bus)
	s.Require().NoError(err)
	s.Empty(champion.SubclassNotAvailable())
	s.Empty(choices.SubclassNotAvailable(classes.Rogue))
}
