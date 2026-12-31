// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// glareShape is a status that keeps its own count: one use, and on an
// attack within 30 feet it offers its holder its reaction and that use to
// give the attack disadvantage. It stands where the rulebook's warding
// flare stood: that one's uses are a pool on a character's sheet
// (rpg-project#1964), which a monster never holds, so a monster holding it
// is not asked (OfferPoolCostSuite).
const glareShape = `{"glare": {"title": "Glare", "again": "replace", "resources": {"uses": {"max": 1, "start": 1}}, "effects": [
  {"on": ["attack_proceeds"], "when": [{"within_30ft": ["yes"]}], "do": [
    {"kind": "offer", "to": "holder", "for": "glare", "costs": {"turn": {"reaction": 1}, "glare": {"uses": 1}}}]},
  {"on": ["choice"], "when": [{"for": ["glare"], "choice": ["yes"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]}]}}`

// glareGame is the rulebook with glareShape beside it.
func (s *WalkTestSuite) glareGame() *status.Game {
	shapes := map[string]json.RawMessage{}
	s.Require().NoError(json.Unmarshal([]byte(glareShape), &shapes))
	game, err := shapesGame(shapes, nil)
	s.Require().NoError(err)
	return game
}

// flaringSkeleton is the catalog skeleton, holding its statuses, and
// glare with one use: an offer the skeleton answers when it is attacked.
func flaringSkeleton() *monster.Data {
	skeleton := monsters.NewSkeleton(walkSkeletonID).ToData()
	skeleton.Statuses = append(skeleton.Statuses, status.Data{ID: "glare", Have: map[string]int{"uses": 1}})
	return skeleton
}

// glareUses is what out wrote back of the skeleton's glare uses, or -1
// when it wrote nothing of the skeleton.
func glareUses(out *Output) int {
	for _, m := range out.DirtyMonsters {
		if m.ID != walkSkeletonID {
			continue
		}
		for _, d := range m.Statuses {
			if d.ID == "glare" {
				return d.Have["uses"]
			}
		}
	}
	return -1
}

// swingThroughTheDoor is the dueling fighter's warhammer swing at the
// flaring skeleton through [NewAction], the door the host calls, with
// chooser.
func (s *WalkTestSuite) swingThroughTheDoor(chooser StatusChooser) (*Output, error) {
	fighter := s.duelingFighter()
	fighterData, err := fighter.ToData()
	s.Require().NoError(err)
	stripped, err := character.Load(s.ctx, fighterData)
	s.Require().NoError(err)
	swing, err := character.AssembleAttack(stripped, &character.AssembleAttackInput{Slot: character.SlotMainHand})
	s.Require().NoError(err)
	machine, err := NewAction(&ActionInput{
		Definition: swing, AttackerID: walkFighterID, TargetIDs: []string{walkSkeletonID},
		Roller: s.roller, Chooser: chooser,
	})
	s.Require().NoError(err)
	return Resolve(s.ctx, &Input{
		World: s.walkScene(previewSeen{}).ToData(), Game: s.game,
		Participants: []Participant{{Character: fighterData}, {Monster: flaringSkeleton()}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: s.roller, Actors: Actors,
		},
	})
}

// TestTheActionDoorCarriesItsChooser: the host's door, [NewAction], hands
// its chooser to the strike, so a monster's offer is answered in the call.
//   - A chooser that takes: no pause, the glare's disadvantage keeps the
//     lower d20, and its use is spent.
//   - A chooser that declines: no pause, the first d20 stands, nothing is
//     spent.
//   - No chooser: the skeleton is a creature nobody plays, so it takes its
//     offer itself and is never posed (finding 15): the glare is spent.
func (s *WalkTestSuite) TestTheActionDoorCarriesItsChooser() {
	s.game = s.glareGame()
	s.roller.faces = []int{18, 3, 5}
	out, err := s.swingThroughTheDoor(takeEveryOffer{})
	s.Require().NoError(err)
	s.Nil(out.Posed, "the chooser answered the offer")
	struck, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Equal(3, struck.Roll, "the glare's disadvantage keeps the lower die")
	s.Equal(0, glareUses(out), "the glare is spent")

	s.roller.faces = []int{18, 5}
	out, err = s.swingThroughTheDoor(decliningChooser{})
	s.Require().NoError(err)
	s.Nil(out.Posed, "a declined offer does not pause")
	struck, ok = out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Equal(18, struck.Roll)
	s.NotEqual(0, glareUses(out), "nothing is spent")

	s.roller.faces = []int{18, 3, 5}
	out, err = s.swingThroughTheDoor(nil)
	s.Require().NoError(err)
	s.Nil(out.Posed, "a monster is never posed: it takes its own offer")
	struck, ok = out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Equal(3, struck.Roll, "the glare taken keeps the lower die")
	s.Equal(0, glareUses(out), "the glare is spent")
}
