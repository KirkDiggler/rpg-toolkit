// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monsters

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CatalogStatusesSuite pins task C2: a catalog monster is made holding its
// traits as statuses, each given from the rulebook's statuses. During the
// statuses wave it also carries the old trait blobs; the test that it carries
// none is the flip's.
type CatalogStatusesSuite struct{ suite.Suite }

func TestCatalogStatusesSuite(t *testing.T) { suite.Run(t, new(CatalogStatusesSuite)) }

func (s *CatalogStatusesSuite) statuses(m *monster.Monster) []status.Data {
	return m.ToData().Statuses
}

// darkvisionFrom is the darkvision 60 ft. a stat block lists, as the
// monster the block from makes holds it.
func darkvisionFrom(from string) status.Data {
	return status.Data{ID: status.DarkvisionID, With: map[string]any{status.NumberFeet: 60, status.FromHole: "ref:" + from}}
}

func (s *CatalogStatusesSuite) TestASkeletonHoldsItsVulnerabilityAndImmunity() {
	for from, m := range map[string]*monster.Monster{
		"dnd5e:monsters:skeleton": NewSkeleton("s-1"), "dnd5e:monsters:skeleton-captain": NewSkeletonCaptain("c-1"),
	} {
		want := []status.Data{
			{ID: "vulnerability", With: map[string]any{"type": "bludgeoning", status.FromHole: "ref:" + from}},
			{ID: "immunity", With: map[string]any{"type": "poison", status.FromHole: "ref:" + from}},
		}
		if from == "dnd5e:monsters:skeleton" {
			want = append(want, darkvisionFrom(from))
		}
		s.Equal(want, s.statuses(m), from)
	}
}

func (s *CatalogStatusesSuite) TestAZombieHoldsItsPoisonImmunity() {
	s.Equal([]status.Data{
		{ID: "immunity", With: map[string]any{"type": "poison", status.FromHole: "ref:dnd5e:monsters:zombie"}},
		darkvisionFrom("dnd5e:monsters:zombie"),
	}, s.statuses(NewZombie("z-1")))
}

func (s *CatalogStatusesSuite) TestAnAnimatedArmorHoldsTwoImmunities() {
	s.Equal([]status.Data{
		{ID: "immunity", With: map[string]any{"type": "poison", status.FromHole: "ref:dnd5e:monsters:animated-armor"}},
		{ID: "immunity", With: map[string]any{"type": "psychic", status.FromHole: "ref:dnd5e:monsters:animated-armor"}},
		{ID: status.BlindsightOnlyID, With: map[string]any{status.NumberFeet: 60, status.FromHole: "ref:dnd5e:monsters:animated-armor"}},
	}, s.statuses(NewAnimatedArmor("a-1")), "one id held twice, with different fillings")
}

func (s *CatalogStatusesSuite) TestAGoblinHoldsNimbleEscape() {
	for from, m := range map[string]*monster.Monster{
		"dnd5e:monsters:goblin": NewGoblin("g-1"), "dnd5e:monsters:goblin-boss": NewGoblinBoss("b-1"),
	} {
		s.Equal([]status.Data{{ID: "nimble_escape", With: map[string]any{status.FromHole: "ref:" + from}}, darkvisionFrom(from)}, s.statuses(m), from)
	}
}

// Every catalog monster's statuses are ones the rulebook gives with what they
// were given; a monster with no trait holds none. Every id is the
// rulebook's (Unknown): a held id the game does not have loads inert, so
// a typo here would otherwise go quiet.
func (s *CatalogStatusesSuite) TestEveryCatalogStatusGives() {
	game := status.RulebookGame()
	for ref, construct := range byRef {
		held := s.statuses(construct("m-1"))
		s.Nil(game.Unknown(held), "%s holds an id the rulebook does not have", ref)
		for _, d := range held {
			_, err := game.Give(&status.GiveInput{ID: d.ID, With: d.With})
			s.NoError(err, "%s holds %s", ref, d.ID)
		}
	}
	s.Empty(s.statuses(NewWolf("w-1")), "no catalog trait is added that a creature does not have today")
}

// No catalog monster is made holding a trait as a condition: its traits are
// statuses alone, and its saved sheet carries no condition blob.
func (s *CatalogStatusesSuite) TestNoCatalogMonsterHoldsATraitBlob() {
	for ref, construct := range byRef {
		m := construct("m-1")
		s.Empty(m.GetConditions(), "%s holds no condition", ref)
		data := m.ToData()
		s.Require().NotNil(data, ref)
		s.Empty(data.Conditions, "%s saves no condition blob", ref)
	}
}

func (s *CatalogStatusesSuite) TestAWrongGivingPanicsWhereTheMonsterIsMade() {
	s.PanicsWithValue(`monsters: give status "immunity": `+s.refusal("immunity", nil), func() {
		mustGive("immunity", nil)
	})
}

// refusal is the error the rulebook gives for the giving, as mustGive wraps it.
func (s *CatalogStatusesSuite) refusal(id string, with map[string]any) string {
	_, err := status.RulebookGame().Give(&status.GiveInput{ID: id, With: with})
	s.Require().Error(err)
	return err.Error()
}
