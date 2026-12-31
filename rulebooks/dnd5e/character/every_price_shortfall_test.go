// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// EveryPriceShortfallSuite holds the gate to one answer for every price
// the rulebook builds (rpg-project#2082): a ledger short of each entry in
// turn is short of exactly that entry, Pay refuses with the same words and
// a code by kind, moves nothing, and CanPay says no.
type EveryPriceShortfallSuite struct {
	suite.Suite
	ctx context.Context
}

func TestEveryPriceShortfallSuite(t *testing.T) { suite.Run(t, new(EveryPriceShortfallSuite)) }

func (s *EveryPriceShortfallSuite) SetupTest() { s.ctx = context.Background() }

// definer is a feature or combat ability that describes its own price.
type definer interface {
	Definition(owner core.Entity) (*actions.Definition, error)
}

// optioner is a feature that offers several priced options.
type optioner interface {
	Options(owner core.Entity) ([]features.Option, error)
}

// prices is every price the rulebook builds that a test can reach without
// a registry: each class at 1 and 3, its CostOf* prices, each feature's
// and combat ability's definition and options; and every spell's cast.
func (s *EveryPriceShortfallSuite) prices() map[string]*combat.SpendProfile {
	out := map[string]*combat.SpendProfile{}
	add := func(name string, p *combat.SpendProfile) {
		if p != nil {
			out[name] = p
		}
	}
	costs := map[string]func(*Character) (*combat.SpendProfile, error){
		"attack": CostOfAttack, "strike": CostOfStrike, "off-hand attack": CostOfOffHandAttack,
		"intimidate": CostOfIntimidate, "persuade": CostOfPersuade, "swing": CostOfSwing,
		"death save": CostOfDeathSave, "martial arts bonus attack": CostOfMartialArtsBonusAttack,
		"flurry strike": CostOfFlurryStrike, "bonus melee attack": CostOfBonusMeleeAttack,
	}
	for class := range classes.ClassData {
		for _, char := range s.sheetsOf(class) {
			at := fmt.Sprintf("%s %d", class, char.GetLevel())
			for name, cost := range costs {
				if p, err := cost(char); err == nil {
					add(at+" "+name, p)
				}
			}
			for _, f := range char.GetFeatures() {
				s.addDefined(add, at+" "+f.Name(), f, char)
			}
			for _, ability := range char.GetCombatAbilities() {
				s.addDefined(add, at+" "+ability.Name(), ability, char)
			}
		}
	}
	for id := range spells.SpellData {
		definition := spells.CastDefinition(spells.CastDefinitionInput{
			Spell: id, SpellSaveDC: 13, SpellAttackBonus: 5, SpellcastingAbility: abilities.WIS,
		})
		if definition != nil {
			add("cast "+string(id), definition.Cost)
		}
	}
	return out
}

// addDefined adds what thing describes: its definition's price, and each
// of its options' prices.
func (s *EveryPriceShortfallSuite) addDefined(add func(string, *combat.SpendProfile), name string, thing any, owner core.Entity) {
	if d, ok := thing.(definer); ok {
		if definition, err := d.Definition(owner); err == nil && definition != nil {
			add(name, definition.Cost)
		}
	}
	if o, ok := thing.(optioner); ok {
		if options, err := o.Options(owner); err == nil {
			for _, option := range options {
				if option.Definition != nil {
					add(name+": "+option.Key, option.Definition.Cost)
				}
			}
		}
	}
}

// sheetsOf is class made new at level 1, and taken to 3 by first answers.
func (s *EveryPriceShortfallSuite) sheetsOf(class classes.Class) []*Character {
	draft := levelOneDraftOf(s.T(), class)
	char, err := draft.ToCharacter(s.ctx, string(class)+"-prices", events.NewEventBus())
	s.Require().NoError(err, class)
	sheets := []*Character{char}

	data, err := char.ToData()
	s.Require().NoError(err)
	three, err := LoadFromData(s.ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	three.experience = ExperienceThresholdForLevel(3)
	for three.GetLevel() < 3 {
		answers, ok := firstAnswers(three, three.NextLevelRequirements())
		if !ok {
			return sheets
		}
		if _, err := three.Advance(s.ctx, &AdvanceInput{ClassID: class, HitPointMethod: HitPointMethodAverage, Choices: answers}); err != nil {
			return sheets
		}
	}
	return append(sheets, three)
}

// entry is one thing a price asks: its kind, which, and how much.
type entry struct {
	kind  combat.ShortKind
	which string
	owed  int
}

// entriesOf are what p asks, each one a ledger can be short of.
func entriesOf(p *combat.SpendProfile) []entry {
	var out []entry
	for slot, n := range p.Slots {
		out = append(out, entry{combat.ShortSlot, string(slot), n})
	}
	for key, n := range p.Capacity {
		out = append(out, entry{combat.ShortCapacity, string(key), n})
	}
	for key, n := range p.Pools {
		out = append(out, entry{combat.ShortPool, string(key), n})
	}
	for key, n := range p.Requires {
		out = append(out, entry{combat.ShortRequirement, string(key), n})
	}
	return out
}

func (s *EveryPriceShortfallSuite) TestEveryPriceIsShortOfEachEntryInTurnAndPayRefusesTheSame() {
	prices := s.prices()
	names := make([]string, 0, len(prices))
	for name := range prices {
		names = append(names, name)
	}
	sort.Strings(names)

	asked := 0
	kinds := map[combat.ShortKind]bool{}
	for _, name := range names {
		p := prices[name]
		for _, e := range entriesOf(p) {
			if e.owed <= 0 {
				continue
			}
			// A capacity the same price banks is paid from that grant first
			// (rpg-project#2060), so the ledger holds only what is short
			// beyond it; a price that banks all it spends of a key (the
			// first swing's attack) cannot be short of it, and is not asked.
			held := e.owed - 1
			if e.kind == combat.ShortCapacity {
				held -= p.Grants[combat.CapacityType(e.which)]
			}
			if held < 0 {
				continue
			}
			l := plentyFor(p)
			l.set(e, held)

			short, isShort, err := combat.Shortfall(l, p)
			s.Require().NoError(err, name)
			s.Require().True(isShort, "%s short of %s %s", name, e.kind, e.which)
			s.Equal(e.kind, short.Kind, "%s short of %s", name, e.which)
			s.Equal(e.which, short.Which, name)
			s.Equal(e.owed, short.Owed, name)
			s.Equal(e.owed-1, short.Left, name)
			s.NotEmpty(short.Words, name)
			s.Equal(e.kind == combat.ShortPool, short.SaidAsKey, "%s: only a pool is said by its key", name)

			s.False(combat.CanPay(l, p), name)
			payErr := combat.Pay(l, p)
			s.Require().Error(payErr, name)
			s.Equal(short.Words, payErr.Error(), "%s: Pay refuses in the ask's words", name)
			var rerr *rpgerr.Error
			s.Require().True(errors.As(payErr, &rerr), name)
			s.Equal(codeOf(short.Kind), rerr.Code, name)
			s.Zero(l.writes, "%s: a refusal moves nothing", name)
			asked++
			kinds[e.kind] = true
		}
		l := plentyFor(p)
		_, isShort, err := combat.Shortfall(l, p)
		s.Require().NoError(err, name)
		s.False(isShort, "%s is payable from plenty", name)
	}
	s.Greater(len(prices), 60, "the rulebook's prices were reached")
	s.Greater(asked, 100, "each entry of each price was asked")
	// No price the rulebook builds requires anything through the gate yet:
	// Flurry of Blows reads the Attack action's record in its own press
	// (features/flurry_of_blows.go canPress). A requirement's shortfall is
	// held by combat's ShortfallSuite, and the first price that names one
	// is swept here with the rest.
	s.True(kinds[combat.ShortSlot] && kinds[combat.ShortCapacity] && kinds[combat.ShortPool],
		"every kind a price asks was short somewhere: %v", kinds)
}

// codeOf is the refusal code a kind carries.
func codeOf(kind combat.ShortKind) rpgerr.Code {
	switch kind {
	case combat.ShortRequirement:
		return rpgerr.CodePrerequisiteNotMet
	case combat.ShortTurn:
		return rpgerr.CodeInvalidState
	default:
		return rpgerr.CodeResourceExhausted
	}
}

// countLedger is a ledger of plain counts that records writes.
type countLedger struct {
	slots    map[coreCombat.ActionType]int
	capacity map[combat.CapacityType]int
	pools    map[coreResources.ResourceKey]int
	writes   int
}

// plentyFor is a ledger in combat holding more than p asks of everything.
func plentyFor(p *combat.SpendProfile) *countLedger {
	l := &countLedger{slots: map[coreCombat.ActionType]int{}, capacity: map[combat.CapacityType]int{}, pools: map[coreResources.ResourceKey]int{}}
	for _, e := range entriesOf(p) {
		l.set(e, e.owed+5)
	}
	return l
}

func (l *countLedger) set(e entry, n int) {
	switch e.kind {
	case combat.ShortSlot:
		l.slots[coreCombat.ActionType(e.which)] = n
	case combat.ShortCapacity, combat.ShortRequirement:
		l.capacity[combat.CapacityType(e.which)] = n
	case combat.ShortPool:
		l.pools[coreResources.ResourceKey(e.which)] = n
	case combat.ShortTurn:
	}
}

func (l *countLedger) InCombat() bool                             { return true }
func (l *countLedger) SlotsLeft(slot coreCombat.ActionType) int   { return l.slots[slot] }
func (l *countLedger) CapacityLeft(key combat.CapacityType) int   { return l.capacity[key] }
func (l *countLedger) PoolLeft(key coreResources.ResourceKey) int { return l.pools[key] }
func (l *countLedger) SpendSlots(coreCombat.ActionType, int)      { l.writes++ }
func (l *countLedger) SpendCapacity(combat.CapacityType, int)     { l.writes++ }
func (l *countLedger) SpendPool(coreResources.ResourceKey, int)   { l.writes++ }
func (l *countLedger) BankCapacity(combat.CapacityType, int)      { l.writes++ }
func (l *countLedger) GrantSlots(coreCombat.ActionType, int)      { l.writes++ }
