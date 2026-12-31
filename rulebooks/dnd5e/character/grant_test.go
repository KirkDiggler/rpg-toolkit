// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// GrantTestSuite holds what a held status's grant does to its holder's turn,
// and the bonus melee attack it banks. Its doors are this package's: the grant
// door ([Character.GrantFromStatus]; a monster's refusal is the monster package's) read back through the sheet's ledger
// (CapacityLeft), the turn seed (StartTurn, RefreshForTurn), the gate
// (combat.CanPay and combat.Pay on the sheet), the price
// ([CostOfBonusMeleeAttack]) and the assembly ([AssembleBonusMeleeAttack]).
// When a grant is heard and carried to the sheet is resolution's courier
// (rpg-project#2013); no test here acts it out.
type GrantTestSuite struct {
	suite.Suite

	ctx context.Context
	bus events.EventBus
}

func TestGrantSuite(t *testing.T) {
	suite.Run(t, new(GrantTestSuite))
}

func (s *GrantTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

var oneBonusMeleeAttack = status.Grant{Capacity: map[capacity.Type]int{capacity.BonusMeleeAttack: 1}}

// barbarian is a level-3 barbarian holding what equipped names, outside a
// fight.
func (s *GrantTestSuite) barbarian(equipped map[InventorySlot]string) *Character {
	inventory := make([]InventoryItemData, 0, len(equipped))
	slots := EquipmentSlots{}
	for slot, id := range equipped {
		kind := shared.EquipmentTypeWeapon
		if id == string(armor.Shield) {
			kind = shared.EquipmentTypeArmor
		}
		inventory = append(inventory, InventoryItemData{Type: kind, ID: id, Quantity: 1})
		slots[slot] = id
	}
	char, err := LoadFromData(s.ctx, &Data{
		Levels:   syntheticLevels(classes.Barbarian, 3),
		ID:       "berserker",
		PlayerID: "player-1",
		Name:     "Hild",
		Level:    3, ProficiencyBonus: 2,
		ClassID: classes.Barbarian,
		RaceID:  races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16, abilities.DEX: 14, abilities.CON: 14,
			abilities.INT: 8, abilities.WIS: 12, abilities.CHA: 10,
		},
		HitPoints: 30, MaxHitPoints: 30,
		WeaponProficiencies: []proficiencies.Weapon{proficiencies.WeaponSimple, proficiencies.WeaponMartial},
		Inventory:           inventory,
		EquipmentSlots:      slots,
	}, s.bus)
	s.Require().NoError(err)
	return char
}

// onTurn is the barbarian on turn n of a fight, with a greataxe.
func (s *GrantTestSuite) onTurn(n int) *Character {
	char := s.barbarian(map[InventorySlot]string{SlotMainHand: string(weapons.Greataxe)})
	_, err := char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: n, Speed: 30})
	s.Require().NoError(err)
	markSaved(char)
	return char
}

// Door: GrantFromStatus, read back through CapacityLeft.
func (s *GrantTestSuite) TestAGrantBanksTheCapacityOnTheHoldersTurn() {
	char := s.onTurn(1)
	s.Require().Equal(0, char.CapacityLeft(combat.CapacityBonusMeleeAttack))

	s.Require().NoError(char.GrantFromStatus(oneBonusMeleeAttack))
	s.Equal(1, char.CapacityLeft(combat.CapacityBonusMeleeAttack))
	s.True(char.IsDirty(), "a grant is a change to save")
}

// Door: GrantFromStatus twice. Grants add, as banking does: two statuses that
// each grant one leave two.
func (s *GrantTestSuite) TestTwoGrantsAdd() {
	char := s.onTurn(1)
	s.Require().NoError(char.GrantFromStatus(oneBonusMeleeAttack))
	s.Require().NoError(char.GrantFromStatus(oneBonusMeleeAttack))
	s.Equal(2, char.CapacityLeft(combat.CapacityBonusMeleeAttack))
}

// Door: RefreshForTurn with the same turn number, which every paid action in
// that turn asks first. The grant survives it.
func (s *GrantTestSuite) TestAGrantSurvivesARefreshInTheSameTurn() {
	char := s.onTurn(1)
	s.Require().NoError(char.GrantFromStatus(oneBonusMeleeAttack))
	_, err := char.RefreshForTurn(s.ctx, &RefreshForTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	s.Equal(1, char.CapacityLeft(combat.CapacityBonusMeleeAttack))
}

// Door: StartTurn of the next turn. The seed empties a grant left unspent, so
// it never carries into the next turn.
func (s *GrantTestSuite) TestTheNextTurnsSeedEmptiesAGrant() {
	char := s.onTurn(1)
	s.Require().NoError(char.GrantFromStatus(oneBonusMeleeAttack))
	_, err := char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 2, Speed: 30})
	s.Require().NoError(err)
	s.Equal(0, char.CapacityLeft(combat.CapacityBonusMeleeAttack))
}

// Door: GrantFromStatus on a sheet with no turn (outside a fight). Banking it
// would write nowhere and say nothing, so it is refused in words.
func (s *GrantTestSuite) TestAGrantToAHolderWithNoTurnIsRefusedInWords() {
	char := s.barbarian(nil)
	markSaved(char)
	err := char.GrantFromStatus(oneBonusMeleeAttack)
	s.EqualError(err, "Hild has no turn to hold 1 bonus melee attack: a status grants capacity only on its holder's turn in a fight")
	s.False(char.IsDirty())
}

// Door: GrantFromStatus with no holder.
func (s *GrantTestSuite) TestAGrantToNoHolderIsRefused() {
	var none *Character
	s.EqualError(none.GrantFromStatus(oneBonusMeleeAttack), "no holder to grant 1 bonus melee attack to")
}

// Door: GrantFromStatus with a grant written in Go, past Decode's check. A
// grant that is not built (movement), what is no capacity and a grant of
// nothing are refused here too, and nothing is banked.
func (s *GrantTestSuite) TestAGrantNotBuiltIsRefusedAtTheSheet() {
	for _, bad := range []struct {
		grant status.Grant
		err   string
	}{
		{status.Grant{Capacity: map[capacity.Type]int{capacity.Movement: 30}},
			`"movement" is not built as a grant: no status grants the turn's own capacity (movement, the object interaction, a death save) yet, as a status giving movement each turn, like Haste's doubled speed, would`},
		{status.Grant{Capacity: map[capacity.Type]int{"superiority_die": 1}}, `"superiority_die" is no capacity`},
		{status.Grant{Capacity: map[capacity.Type]int{capacity.Attack: 0}},
			`grants 0 of "attack": a grant is a whole number above zero`},
		{status.Grant{}, "grants nothing: name a capacity and how many"},
	} {
		char := s.onTurn(1)
		s.EqualError(char.GrantFromStatus(bad.grant), bad.err)
		s.False(char.IsDirty(), bad.err)
	}
}

// Door: CostOfBonusMeleeAttack.
func (s *GrantTestSuite) TestTheBonusMeleeAttackCostsABonusActionAndOneBanked() {
	profile, err := CostOfBonusMeleeAttack(s.onTurn(1))
	s.Require().NoError(err)
	s.Equal(map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}, profile.Slots)
	s.Equal(map[combat.CapacityType]int{combat.CapacityBonusMeleeAttack: 1}, profile.Capacity)
	s.Empty(profile.Grants)
	s.Require().NoError(profile.Validate())
}

// Door: CostOfBonusMeleeAttack. A ranged weapon in the main hand, or something
// that is no weapon, cannot make a melee weapon attack.
func (s *GrantTestSuite) TestTheBonusMeleeAttackIsRefusedWithoutAMeleeWeaponInTheMainHand() {
	for _, held := range []string{string(weapons.Longbow), string(armor.Shield)} {
		_, err := CostOfBonusMeleeAttack(s.barbarian(map[InventorySlot]string{SlotMainHand: held}))
		s.EqualError(err, "a bonus melee attack needs a melee weapon in the main hand", held)
	}
}

// Door: CostOfBonusMeleeAttack. An empty main hand is an unarmed strike,
// which is a melee weapon attack in 2014.
func (s *GrantTestSuite) TestAnEmptyMainHandMakesItAnUnarmedStrike() {
	_, err := CostOfBonusMeleeAttack(s.barbarian(nil))
	s.Require().NoError(err)
}

// Door: the gate on the sheet. With nothing granted the price cannot be paid;
// after a grant it is paid from the bonus action and the bank, and then
// cannot be paid again.
func (s *GrantTestSuite) TestTheBonusMeleeAttackIsPaidFromWhatAGrantBanked() {
	char := s.onTurn(1)
	profile, err := CostOfBonusMeleeAttack(char)
	s.Require().NoError(err)
	s.False(combat.CanPay(char, profile), "nothing granted yet")

	s.Require().NoError(char.GrantFromStatus(oneBonusMeleeAttack))
	s.Require().True(combat.CanPay(char, profile))
	s.Require().NoError(combat.Pay(char, profile))
	s.Equal(0, char.SlotsLeft(coreCombat.ActionBonus))
	s.Equal(0, char.CapacityLeft(combat.CapacityBonusMeleeAttack))
	s.False(combat.CanPay(char, profile), "spent")
}

// Door: AssembleBonusMeleeAttack. The main-hand weapon, as an ordinary attack
// with its price; not an off-hand attack.
func (s *GrantTestSuite) TestTheBonusMeleeAttackAssemblesTheMainHandWeapon() {
	char := s.onTurn(1)
	cost, err := CostOfBonusMeleeAttack(char)
	s.Require().NoError(err)
	definition, err := AssembleBonusMeleeAttack(char, &AssembleBonusMeleeAttackInput{Cost: cost})
	s.Require().NoError(err)
	s.Equal(*refs.Weapons.Greataxe(), definition.Ref)
	s.Equal(cost, definition.Cost)
	s.Require().NotNil(definition.Attack)
	s.NotNil(definition.Attack.Delivery.Melee)
	s.False(definition.Attack.IsOffHandAttack)
	s.Require().NoError(definition.Validate())
}

// Door: AssembleBonusMeleeAttack. A ranged main hand is refused, in the
// price's words.
func (s *GrantTestSuite) TestTheBonusMeleeAttackIsNotAssembledFromARangedWeapon() {
	_, err := AssembleBonusMeleeAttack(s.barbarian(map[InventorySlot]string{SlotMainHand: string(weapons.Longbow)}),
		&AssembleBonusMeleeAttackInput{})
	s.EqualError(err, "a bonus melee attack needs a melee weapon in the main hand")
}
