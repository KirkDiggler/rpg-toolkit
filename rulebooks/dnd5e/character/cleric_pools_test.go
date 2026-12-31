// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ClericPoolsSuite holds the cleric's reaction uses as pools the domain's
// row brings the sheet (rpg-project#1964): a Light cleric's warding_flare,
// a Tempest cleric's wrath_of_the_storm, each sized by the Wisdom modifier
// (at least 1) and filled by a long rest. Every cleric here is built
// through the draft, nothing seeded.
type ClericPoolsSuite struct {
	suite.Suite
	ctx context.Context
}

func TestClericPoolsSuite(t *testing.T) { suite.Run(t, new(ClericPoolsSuite)) }

func (s *ClericPoolsSuite) SetupTest() { s.ctx = context.Background() }

// cleric finalizes a level 1 human cleric of the domain sub with wisdom
// before the human's +1.
func (s *ClericPoolsSuite) cleric(sub classes.Subclass, wisdom int) *Character {
	ds := &DraftStatusesSuite{}
	ds.SetT(s.T())
	char, err := ds.cleric(sub, wisdom).ToCharacter(s.ctx, "cleric-"+string(sub), events.NewEventBus())
	s.Require().NoError(err)
	return char
}

// key is the pool a reaction domain brings.
var clericPoolOf = map[classes.Subclass]coreResources.ResourceKey{
	classes.LightDomain:   resources.WardingFlare,
	classes.TempestDomain: resources.WrathOfTheStorm,
}

// A freshly finalized Light cleric holds warding_flare at max(1, Wisdom
// modifier), full, filled whole by a long rest and by no short rest; a
// Tempest cleric the same for wrath_of_the_storm; neither holds the
// other's.
func (s *ClericPoolsSuite) TestAReactionDomainClericHoldsItsPoolFull() {
	// Human adds one to every score: 15 → 16 (+3), 7 → 8 (-1, at least one).
	for sub, key := range clericPoolOf {
		for wisdom, uses := range map[int]int{15: 3, 7: 1} {
			char := s.cleric(sub, wisdom)
			s.Equal(pools.Resource{
				Max: uses, Have: uses,
				Refills: []pools.Refill{{On: string(status.LongRest), Fill: pools.Amount{All: true}}},
			}, heldPool(char, key), "%s, wisdom %d", sub, wisdom)
			for other, otherKey := range clericPoolOf {
				if other != sub {
					_, _, holds := char.ResourceStatus(otherKey)
					s.False(holds, "a %s cleric holds no %s", sub, otherKey)
				}
			}
		}
	}
}

// A cleric of another domain holds neither pool.
func (s *ClericPoolsSuite) TestAClericOfAnotherDomainHoldsNeither() {
	for _, sub := range []classes.Subclass{classes.LifeDomain, classes.WarDomain} {
		char := s.cleric(sub, 15)
		for _, key := range clericPoolOf {
			_, _, holds := char.ResourceStatus(key)
			s.False(holds, "a %s cleric holds no %s", sub, key)
		}
	}
}

// The held status carries no count: it is given with nothing but what it
// came from, and holds no resources.
func (s *ClericPoolsSuite) TestTheHeldStatusCarriesNoCount() {
	for sub, key := range clericPoolOf {
		char := s.cleric(sub, 15)
		held, ok := status.Find(char.Statuses(), string(key))
		s.Require().True(ok, "a %s cleric holds %s", sub, key)
		s.Equal(map[string]any{status.FromHole: "ref:dnd5e:features:" + string(key)}, held.With, string(key))
		s.Empty(held.Have, "%s holds no resources", key)
	}
}

// Spent to 0, a short rest leaves the pool at 0 and a long rest fills it.
func (s *ClericPoolsSuite) TestAShortRestLeavesItSpentAndALongRestFillsIt() {
	for sub, key := range clericPoolOf {
		char := s.cleric(sub, 15)
		s.Require().NoError(char.UseResource(key, 3))
		s.Equal(0, heldPool(char, key).Have, string(key))

		_, err := char.ShortRest(s.ctx, &ShortRestInput{})
		s.Require().NoError(err)
		s.Equal(0, heldPool(char, key).Have, "%s: a short rest leaves it spent", key)

		s.Require().NoError(restErr(char.LongRest(s.ctx)))
		s.Equal(3, heldPool(char, key).Have, "%s: a long rest fills it", key)
	}
}

// A save and a load keep the spent count; a loaded cleric whose Wisdom
// modifier is higher than at creation reads the new size, keeping what was
// spent.
func (s *ClericPoolsSuite) TestASaveAndALoadKeepTheSpentCountAndReadTheSize() {
	for sub, key := range clericPoolOf {
		char := s.cleric(sub, 15)
		s.Require().NoError(char.UseResource(key, 1))

		stored := s.roundTrip(char)
		loaded, err := LoadFromData(s.ctx, stored, events.NewEventBus())
		s.Require().NoError(err)
		s.Equal(2, heldPool(loaded, key).Have, "%s: the spent use is kept", key)
		s.Equal(3, heldPool(loaded, key).Max, string(key))

		wiser := s.roundTrip(char)
		wiser.AbilityScores[abilities.WIS] = 18
		loaded, err = LoadFromData(s.ctx, wiser, events.NewEventBus())
		s.Require().NoError(err)
		s.Equal(4, heldPool(loaded, key).Max, "%s: Wisdom 18 (+4) sizes it on the load", key)
		s.Equal(2, heldPool(loaded, key).Have, "%s: what was left is kept", key)
	}
}

// A save that does not hold the pool (every save written before the domain
// row brought it) loads with the pool at its size, full: the load adds a
// row's pool the save lacks. A lower Wisdom on that save sizes it lower.
func (s *ClericPoolsSuite) TestASaveWithoutThePoolLoadsItFull() {
	for sub, key := range clericPoolOf {
		char := s.cleric(sub, 15)
		for wisdom, uses := range map[int]int{16: 3, 8: 1} {
			stored := s.roundTrip(char)
			delete(stored.Resources, key)
			stored.AbilityScores[abilities.WIS] = wisdom
			loaded, err := LoadFromData(s.ctx, stored, events.NewEventBus())
			s.Require().NoError(err, string(key))
			s.Equal(pools.Resource{
				Max: uses, Have: uses,
				Refills: []pools.Refill{{On: string(status.LongRest), Fill: pools.Amount{All: true}}},
			}, heldPool(loaded, key), "%s, wisdom %d: added at its size, full", key, wisdom)
		}
	}
}

// Every pool a rulebook status's offer names on its payer ([status.PoolCost])
// is one some class's or subclass's rows bring at some level, so a key
// spelled wrong cannot ship as an offer nobody can pay and nobody is asked.
// status cannot import classes; this package reads both.
func (s *ClericPoolsSuite) TestEveryPoolAnOfferCostsIsOneARowBrings() {
	brought := make(map[string]bool)
	for class, data := range classes.ClassData {
		subs := append([]classes.Subclass{""}, data.Subclasses...)
		for _, sub := range subs {
			for level := 1; level <= 20; level++ {
				for _, pool := range classes.GetPoolsForClassAndSubclass(class, sub, level) {
					brought[string(pool.Key)] = true
				}
			}
		}
	}
	named := 0
	for _, st := range status.Rulebook() {
		for _, e := range st.Effects {
			for _, offer := range status.Of[status.Offer](e.Do) {
				_, payer, _ := status.SplitCost(offer.Costs)
				for key := range payer {
					named++
					s.True(brought[key], "%s offers %q for the payer's %q, which no class or subclass row brings", st.Name, offer.For, key)
				}
			}
		}
	}
	s.NotZero(named, "the rulebook's offers name pools on the payer, so the walk reads some")
	s.False(brought["warding_flair"], "a misspelled key is brought by no row")
}

// A level-up meets the pool full.
func (s *ClericPoolsSuite) TestALevelUpMeetsItFull() {
	for sub, key := range clericPoolOf {
		char := s.cleric(sub, 15)
		s.Require().NoError(char.UseResource(key, 2))
		char.experience = ExperienceThresholdForLevel(2)
		_, err := char.Advance(s.ctx, &AdvanceInput{
			ClassID: classes.Cleric,
			Choices: []choices.ChoiceData{{
				Category: shared.ChoiceSpells, Source: shared.SourceClass,
				ChoiceID: choices.SpellChoiceID(classes.Cleric, 2), SpellSelection: []spells.Spell{spells.GuidingBolt},
			}},
			HitPointMethod: HitPointMethodAverage,
		})
		s.Require().NoError(err, string(key))
		s.Equal(3, heldPool(char, key).Have, "%s: met full at level 2", key)
		s.Equal(3, heldPool(char, key).Max, string(key))
	}
}

// The status view of both clerics names the pool once, with its count and
// its display name, and no feature-private duplicate row; spent, it shows
// what is left, also after a load.
func (s *ClericPoolsSuite) TestTheStatusViewNamesThePoolOnce() {
	names := map[coreResources.ResourceKey]string{
		resources.WardingFlare: "Warding Flare", resources.WrathOfTheStorm: "Wrath of the Storm",
	}
	for sub, key := range clericPoolOf {
		char := s.cleric(sub, 15)
		s.Require().NoError(char.UseResource(key, 1))
		loaded, err := LoadFromData(s.ctx, s.roundTrip(char), events.NewEventBus())
		s.Require().NoError(err)
		for _, sheet := range []*Character{char, loaded} {
			out, err := sheet.StatusView(&StatusViewInput{})
			s.Require().NoError(err, string(key))
			var rows []ResourceView
			for _, row := range out.View.Resources {
				if row.Key == key {
					rows = append(rows, row)
				}
			}
			s.Equal([]ResourceView{{Key: key, Name: names[key], Current: 2, Maximum: 3}}, rows, "%s is named once", key)
		}
	}
}

// roundTrip is char saved, through JSON, as a host stores it.
func (s *ClericPoolsSuite) roundTrip(char *Character) *Data {
	encoded, err := json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var stored Data
	s.Require().NoError(json.Unmarshal(encoded, &stored))
	return &stored
}
