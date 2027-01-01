// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
)

// NumbersSuite pins task M2: the character's own numbers, by the names a
// held status reads them by. The levels live here, on the sheet, and never
// in a held status's With (TestNoHeldStatusCarriesALevel).
type NumbersSuite struct {
	suite.Suite
	ctx context.Context
}

func TestNumbersSuite(t *testing.T) { suite.Run(t, new(NumbersSuite)) }

func (s *NumbersSuite) SetupTest() { s.ctx = context.Background() }

func (s *NumbersSuite) finalize(draft *Draft) *Character {
	char, err := draft.ToCharacter(s.ctx, "numbered", events.NewEventBus())
	s.Require().NoError(err)
	return char
}

// A level-three rogue saved and loaded, its third level written to the
// record as a later Advance writes it.
func (s *NumbersSuite) TestALevelThreeRogueNumbersSayRogueLevelThree() {
	char := s.finalize(newRogueDraft(s.T()))
	data := mustToData(s.T(), char)
	data.Levels = syntheticLevels(classes.Rogue, 3)
	data.Level = 3
	loaded, err := Load(s.ctx, data)
	s.Require().NoError(err)

	numbers := loaded.Numbers()

	s.Equal(3, numbers["rogue_level"])
	s.Equal(3, numbers["level"])
	s.Equal(2, numbers["proficiency"])
	for name := range numbers {
		if strings.HasSuffix(name, "_level") {
			s.Equal("rogue_level", name, "a single-class sheet has one class level")
		}
	}
}

// The rogue draft scores DEX 16, CON 14, WIS 14 and STR 8, and the human
// race adds one to each.
func (s *NumbersSuite) TestTheModifiersAreTheSheetsScores() {
	numbers := s.finalize(newRogueDraft(s.T())).Numbers()

	s.Equal(map[string]int{
		"rogue_level": 1, "level": 1, "proficiency": 2, "half_proficiency": 1,
		"str_mod": -1, "dex_mod": 3, "con_mod": 2, "int_mod": 1, "wis_mod": 2, "cha_mod": 0,
	}, numbers)
}

// Half the proficiency bonus is rounded down: 1 at proficiency 2 and at
// proficiency 3 (level 5), 2 at proficiency 4 (level 9).
func (s *NumbersSuite) TestHalfProficiencyIsRoundedDown() {
	for level, want := range map[int][2]int{1: {2, 1}, 5: {3, 1}, 9: {4, 2}} {
		data := mustToData(s.T(), s.finalize(newRogueDraft(s.T())))
		data.Levels = syntheticLevels(classes.Rogue, level)
		data.Level = level
		loaded, err := Load(s.ctx, data)
		s.Require().NoError(err)
		numbers := loaded.Numbers()
		s.Equal(want[0], numbers["proficiency"], "level %d", level)
		s.Equal(want[1], numbers["half_proficiency"], "level %d", level)
	}
}

func (s *NumbersSuite) TestEachClassNamesItsOwnLevel() {
	for want, draft := range map[string]*Draft{
		"barbarian_level": newBarbarianDraft(s.T()), "monk_level": newMonkDraft(s.T()),
		"fighter_level": newFighterDraft(s.T()), "rogue_level": newRogueDraft(s.T()),
	} {
		numbers := s.finalize(draft).Numbers()
		s.Equal(1, numbers[want], want)
	}
}

// What a held status reads of its holder's level comes from the sheet when
// it fires, so a level-up reaches it; nothing given with a status carries a
// level.
func (s *NumbersSuite) TestNoHeldStatusCarriesALevel() {
	for _, draft := range []*Draft{
		newBarbarianDraft(s.T()), newMonkDraft(s.T()), newRogueDraft(s.T()), newFighterDraft(s.T()),
	} {
		for _, held := range s.finalize(draft).Statuses() {
			for name := range held.With {
				s.NotContains(name, "level", "%s is given with %q", held.ID, name)
			}
		}
	}
}

func (s *NumbersSuite) TestEachCallIsANewMap() {
	char := s.finalize(newRogueDraft(s.T()))
	char.Numbers()["rogue_level"] = 20

	s.Equal(1, char.Numbers()["rogue_level"])
}
