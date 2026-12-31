// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CostUsesTestSuite pins the uses a pause states ([Cost.Uses]) for a
// status that keeps its own count: stated from the offer's held-status
// part, and paid by the taking ([courier.payPool]), exactly once. No
// rulebook status's offer spends from its own count (the cleric's
// reactions spend a pool on the sheet, OfferPoolCostSuite), so the status
// here is a shape: retort, two uses, offered on a hurt by an attack roll
// for its holder's reaction and one use.
type CostUsesTestSuite struct {
	suite.Suite
	game *status.Game
}

// TestCostUsesSuite runs [CostUsesTestSuite].
func TestCostUsesSuite(t *testing.T) {
	suite.Run(t, new(CostUsesTestSuite))
}

// countedRetort is retort: it keeps two uses, and a yes shows "retorted".
const countedRetort = `{"retort": {"title": "Retort", "again": "replace", "resources": {"uses": {"max": 2, "start": 2}}, "effects": [
  {"on": ["hurt"], "when": [{"by": ["attack_roll"]}], "do": [
    {"kind": "offer", "to": "holder", "for": "retort", "costs": {"turn": {"reaction": 1}, "retort": {"uses": 1}}}]},
  {"on": ["choice"], "when": [{"for": ["retort"], "choice": ["yes"]}], "do": [{"kind": "show", "words": "retorted"}]}]}}`

func (s *CostUsesTestSuite) SetupTest() {
	shapes := map[string]json.RawMessage{}
	s.Require().NoError(json.Unmarshal([]byte(countedRetort), &shapes))
	game, err := shapesGame(shapes, nil)
	s.Require().NoError(err)
	s.game = game
}

// retorter is the hero holding retort with uses left, and one reaction.
func (s *CostUsesTestSuite) retorter(uses int) *character.Data {
	hero := actionHero()
	hero.Statuses = []status.Data{{ID: "retort", Have: map[string]int{"uses": uses}}}
	hero.ActionEconomy = &character.ActionEconomyData{ReactionsRemaining: 1}
	return hero
}

// clawAt is the wolf's claw at hero, which hits.
func (s *CostUsesTestSuite) clawAt(hero *character.Data, machine Machine) *Output {
	if machine == nil {
		machine = NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(),
			Roller: &actionRoller{singles: []int{15}, damage: [][]int{{3}}}})
	}
	out, err := wolfStrikesHeroIn(s.T(), s.game, hero, machine)
	s.Require().NoError(err)
	return out
}

// retortUses is what out wrote back of the hero's retort uses, or -1.
func retortUses(out *Output) int {
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID != heroID {
			continue
		}
		if held, ok := status.Find(sheet.Statuses, "retort"); ok {
			return held.Have["uses"]
		}
	}
	return -1
}

// TestAStatusWithUsesLeftStatesOneUse: with two uses left the pause states
// one reaction and one use of retort, and charges neither yet.
func (s *CostUsesTestSuite) TestAStatusWithUsesLeftStatesOneUse() {
	out := s.clawAt(s.retorter(2), nil)
	s.Require().NotNil(out.Posed)
	s.Equal(withUses(reactionCost(heroID), heroID, []StatusUse{{Holder: heroID, Status: "retort", Resource: "uses", N: 1}}),
		out.Posed.Cost, "one reaction, and one use of retort stated beside it")
	s.Equal(2, retortUses(out), "nothing is spent at the pause")
}

// TestATakenOfferPaysOneUseOnce: taking it spends the reaction at the
// door and one use by the taking, once.
func (s *CostUsesTestSuite) TestATakenOfferPaysOneUseOnce() {
	out := s.clawAt(s.retorter(2), nil)
	s.Require().NotNil(out.Posed)
	m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Take(""), Roller: dice.NewRoller()})
	s.Require().NoError(err)
	resumed := s.clawAt(s.retorter(2), m)
	s.Equal(1, retortUses(resumed), "one use, of two")
	for _, sheet := range resumed.DirtyCharacters {
		if sheet.ID == heroID {
			s.Equal(0, sheet.ActionEconomy.ReactionsRemaining, "the reaction")
		}
	}
}

// TestAStatusWithNoUsesLeftIsNotOffered: with no use left the yes cannot
// be paid, so nothing is posed and the claw finishes.
func (s *CostUsesTestSuite) TestAStatusWithNoUsesLeftIsNotOffered() {
	out := s.clawAt(s.retorter(0), nil)
	s.Nil(out.Posed, "a short pool is not offered")
	struck, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.True(struck.Hit)
}
