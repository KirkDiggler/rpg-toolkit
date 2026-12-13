// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"maps"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// A sheet is a ledger. The gate spends from characters and monsters through
// one surface and is not allowed to learn which it has — a monster's economy
// satisfies the same interface from the combat package's own side.
var _ combat.Ledger = (*Character)(nil)

// SheetLedgerTestSuite pins the sheet's side of the gate: that the keyed view
// reaches the state that is actually persisted, that a spend is a change the
// sheet REPORTS (E0/#1087 — a spend that does not dirty is a spend the
// write-back drops), and that a refused payment leaves the sheet exactly as
// clean as it found it.
type SheetLedgerTestSuite struct {
	suite.Suite

	ctx context.Context
	bus events.EventBus
}

func TestSheetLedgerSuite(t *testing.T) {
	suite.Run(t, new(SheetLedgerTestSuite))
}

func (s *SheetLedgerTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

// monk is a level-5 monk with ki: the only sheet in the fixture set that can
// be charged in two currencies at once.
func (s *SheetLedgerTestSuite) monk() *Data {
	return &Data{Levels: syntheticLevels(classes.Monk, 5),
		ID:               "gate-monk",
		PlayerID:         "gate-player",
		Name:             "Payer",
		Level:            5,
		ProficiencyBonus: 3,
		RaceID:           races.Human,
		ClassID:          classes.Monk,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 12,
			abilities.DEX: 16,
			abilities.CON: 14,
			abilities.INT: 10,
			abilities.WIS: 16,
			abilities.CHA: 8,
		},
		HitPoints:    32,
		MaxHitPoints: 32,
		Resources: map[coreResources.ResourceKey]RecoverableResourceData{
			resources.Ki: {Current: 3, Maximum: 5, ResetType: coreResources.ResetShortRest},
		},
	}
}

// loaded returns the monk as it comes off storage and then in a turn, marked
// clean — so whatever the test does next is the only thing that could have
// dirtied it.
func (s *SheetLedgerTestSuite) loaded() *Character {
	char, err := LoadFromData(s.ctx, s.monk(), s.bus)
	s.Require().NoError(err)

	_, err = char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	markSaved(char)

	return char
}

func (s *SheetLedgerTestSuite) TestSlotsLeftRefusesAnUnreadableHeldCondition() {
	char := s.loaded()
	price := &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}}
	s.Require().True(combat.CanPay(char, price), "the same character can pay before the unreadable condition")

	// The admission door rejects nameless conditions; inject one to reach the read-side error.
	char.conditions = append(char.conditions, &anonymousConditionStub{})
	_, err := char.CannotAct()
	s.Require().Error(err)
	s.Zero(char.SlotsLeft(coreCombat.ActionStandard))
	s.Equal(1, char.GetActionEconomy().ActionsRemaining, "refusal does not spend the action")
	s.False(char.IsDirty(), "the failed read does not mark the sheet")
}

// A paid sheet says so. Without this the spend serializes perfectly and is
// then discarded by the write-back, which is the failure #1087 was filed for.
func (s *SheetLedgerTestSuite) TestPayingMarksTheSheetDirty() {
	char := s.loaded()
	s.Require().False(char.IsDirty())

	profile := &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		Pools: map[coreResources.ResourceKey]int{resources.Ki: 1},
	}

	s.Require().NoError(combat.Pay(char, profile))

	s.True(char.IsDirty(), "a spend the sheet does not report is a spend that is lost")
	s.Equal(0, char.GetActionEconomy().BonusActionsRemaining)
	s.Equal(2, char.GetResource(resources.Ki).Current())
}

// TestSpellSlotResourceSpendSurvivesReload catches a generic pool debit being
// lost when the sheet crosses ToData and strict Load.
func (s *SheetLedgerTestSuite) TestSpellSlotResourceSpendSurvivesReload() {
	data := s.monk()
	data.Resources[resources.SpellSlotLevel1] = RecoverableResourceData{
		Current: 2, Maximum: 2, ResetType: coreResources.ResetLongRest,
	}
	char, err := Load(s.ctx, data)
	s.Require().NoError(err)
	s.Require().NoError(char.UseResource(resources.SpellSlotLevel1, 1))

	loaded, err := Load(s.ctx, mustToData(s.T(), char))
	s.Require().NoError(err)
	s.Equal(1, loaded.GetResource(resources.SpellSlotLevel1).Current())
	s.Equal(2, loaded.GetResource(resources.SpellSlotLevel1).Maximum())
}

// Every currency dirties on its own — a profile that only spends a slot, only
// spends capacity, or only banks capacity still has to reach storage.
func (s *SheetLedgerTestSuite) TestEveryKindOfSpendMarksTheSheet() {
	cases := map[string]*combat.SpendProfile{
		"a slot": {
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
		},
		"a pool": {
			Pools: map[coreResources.ResourceKey]int{resources.Ki: 1},
		},
		"movement": {
			Capacity: map[combat.CapacityType]int{combat.CapacityMovement: 10},
		},
		"a grant alone": {
			Grants: map[combat.CapacityType]int{combat.CapacityAttack: 2},
		},
	}

	for name, profile := range cases {
		s.Run(name, func() {
			char := s.loaded()
			s.Require().NoError(combat.Pay(char, profile))
			s.True(char.IsDirty())
		})
	}
}

// Spending capacity marks too, once there is capacity to spend.
func (s *SheetLedgerTestSuite) TestSpendingBankedCapacityMarksTheSheet() {
	char := s.loaded()
	char.BankCapacity(combat.CapacityAttack, 1)
	markSaved(char)

	s.Require().NoError(combat.Pay(char, &combat.SpendProfile{
		Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1},
	}))
	s.True(char.IsDirty())
}

// Asking is free, in both senses: it moves nothing and it dirties nothing. A
// clean sheet that answers a question and then reports itself dirty gets
// written back over storage for no reason.
func (s *SheetLedgerTestSuite) TestCanPayLeavesTheSheetClean() {
	char := s.loaded()

	profile := &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		Pools: map[coreResources.ResourceKey]int{resources.Ki: 1},
	}

	s.True(combat.CanPay(char, profile))
	s.False(char.IsDirty())
	s.Equal(1, char.GetActionEconomy().BonusActionsRemaining)
	s.Equal(3, char.GetResource(resources.Ki).Current())
}

// Atomicity on the real thing: the slot is affordable, the ki is not, and the
// slot must survive. A sheet that is dirty afterwards is a sheet that half-paid.
func (s *SheetLedgerTestSuite) TestARefusedPaymentChangesNothingOnTheSheet() {
	char := s.loaded()

	profile := &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
		Pools: map[coreResources.ResourceKey]int{resources.Ki: 4},
	}

	s.False(combat.CanPay(char, profile))
	s.Require().Error(combat.Pay(char, profile))

	s.Equal(1, char.GetActionEconomy().ActionsRemaining)
	s.Equal(3, char.GetResource(resources.Ki).Current())
	s.False(char.IsDirty(), "nothing changed, so there is nothing to save")
}

// The other order, to pin that the check is complete before any write rather
// than merely lucky about which currency it looks at first.
func (s *SheetLedgerTestSuite) TestARefusedPaymentChangesNothingWhateverIsShort() {
	char := s.loaded()
	char.SpendSlots(coreCombat.ActionStandard, 1)
	markSaved(char)

	profile := &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
		Pools: map[coreResources.ResourceKey]int{resources.Ki: 1},
	}

	s.Require().Error(combat.Pay(char, profile))
	s.Equal(3, char.GetResource(resources.Ki).Current())
	s.False(char.IsDirty())
}

// A sheet that is not in combat has no economy, so it cannot pay a price that
// touches the turn — not even a profile that only grants, which would otherwise
// land nowhere and report success. A price in pools only is the exception, and
// has its own test below.
func (s *SheetLedgerTestSuite) TestASheetOutOfCombatCannotPay() {
	char, err := LoadFromData(s.ctx, s.monk(), s.bus)
	s.Require().NoError(err)
	markSaved(char)
	s.Require().False(char.InCombat())

	profiles := []*combat.SpendProfile{
		{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}},
		{Grants: map[combat.CapacityType]int{combat.CapacityAttack: 2}},
	}

	for _, profile := range profiles {
		s.False(combat.CanPay(char, profile))
		s.Require().Error(combat.Pay(char, profile))
	}

	s.False(char.IsDirty())
	s.Equal(3, char.GetResource(resources.Ki).Current())
}

// Every declared capacity round-trips through the sheet. The census's finding
// was that the bridge between the fielded economy and the persisted keyed one
// carried three of five keys; a key the sheet cannot store is a grant that
// disappears without an error, so the pin is over the whole vocabulary rather
// than over the ones we happen to compile today.
func (s *SheetLedgerTestSuite) TestEveryDeclaredCapacityRoundTripsThroughTheSheet() {
	for _, key := range combat.CapacityTypes() {
		char := s.loaded()

		before := char.CapacityLeft(key)
		char.BankCapacity(key, 3)
		s.Require().Equalf(before+3, char.CapacityLeft(key), "banked %q", key)

		char.SpendCapacity(key, 2)
		s.Require().Equalf(before+1, char.CapacityLeft(key), "spent %q", key)
	}
}

// A capacity the sheet has no name for is stored under its OWN key rather than
// dropped. This is the rule that keeps the bridge total as the vocabulary
// grows, and reading back what you banked is not enough to show it: two keys
// collapsed into one drawer round-trip perfectly right up until both are used.
func (s *SheetLedgerTestSuite) TestAnUndeclaredCapacityIsStoredUnderItsOwnName() {
	char := s.loaded()
	future := combat.CapacityType("arcane_recovery_die")
	otherFuture := combat.CapacityType("superiority_die")

	char.BankCapacity(future, 2)
	s.Equal(2, char.CapacityLeft(future))
	s.True(char.IsDirty())
	s.Equal(2, char.GetActionEconomy().Granted[GrantedActionKey("arcane_recovery_die")],
		"the sheet files it under the capacity's own name")

	char.BankCapacity(otherFuture, 5)
	s.Equal(2, char.CapacityLeft(future), "and two unaliased capacities are two drawers")
	s.Equal(5, char.CapacityLeft(otherFuture))

	char.SpendCapacity(future, 2)
	s.Equal(0, char.CapacityLeft(future))
	s.Equal(5, char.CapacityLeft(otherFuture))
}

// A sheet with no economy reports nothing left, in every currency the economy
// holds. Zero is what refuses a cost; anything else would let a character who
// is not in a fight spend a turn they do not have. The pools are the exception
// and deliberately so — they live on the sheet rather than in the turn, and a
// ki point is there whether or not anyone is swinging.
func (s *SheetLedgerTestSuite) TestASheetOutOfCombatHasNothingLeft() {
	char, err := LoadFromData(s.ctx, s.monk(), s.bus)
	s.Require().NoError(err)
	s.Require().False(char.InCombat())

	s.Equal(0, char.SlotsLeft(coreCombat.ActionStandard))
	s.Equal(0, char.SlotsLeft(coreCombat.ActionBonus))
	s.Equal(0, char.SlotsLeft(coreCombat.ActionReaction))

	for _, key := range combat.CapacityTypes() {
		s.Equalf(0, char.CapacityLeft(key), "capacity %q", key)
	}

	s.Equal(3, char.PoolLeft(resources.Ki), "a pool is the sheet's, not the turn's")
}

// Writing to a sheet that has no economy writes nothing, and marks nothing —
// there is no economy for the write to land in, and a sheet that reports itself
// dirty over a write that did not happen gets saved over storage for no reason.
func (s *SheetLedgerTestSuite) TestASheetOutOfCombatCannotBeWrittenTo() {
	char, err := LoadFromData(s.ctx, s.monk(), s.bus)
	s.Require().NoError(err)
	markSaved(char)

	char.SpendSlots(coreCombat.ActionStandard, 1)
	char.BankCapacity(combat.CapacityAttack, 2)
	char.SpendCapacity(combat.CapacityMovement, 5)

	s.False(char.IsDirty())
	s.Nil(char.GetActionEconomy())
}

// CapacityNone is what an action answers when it consumes no capacity. It is
// not a drawer: nothing can be banked under it, and nothing read out of it.
//
// The second half is not redundant with the first. The economy comes back live
// — that is documented, and the reason spends go through these methods — so a
// caller CAN write a nameless key into it, and reading that back as capacity
// would make "no capacity" into something spendable.
func (s *SheetLedgerTestSuite) TestCapacityNoneIsNotADrawer() {
	char := s.loaded()

	before := maps.Clone(char.GetActionEconomy().Granted)
	char.BankCapacity(combat.CapacityNone, 3)
	s.Equal(before, char.GetActionEconomy().Granted, "banking nothing banks nowhere")
	s.False(char.IsDirty())

	char.GetActionEconomy().Granted[GrantedActionKey("")] = 3
	s.Equal(0, char.CapacityLeft(combat.CapacityNone))
}

// The keyed capacity view reaches the same storage the sheet already had, so a
// gate spend and a feature grant are the same state rather than two.
func (s *SheetLedgerTestSuite) TestTheKeyedViewIsTheStoredEconomy() {
	char := s.loaded()

	char.GrantCapacity(GrantedAttacks, 2)
	s.Equal(2, char.CapacityLeft(combat.CapacityAttack), "the gate reads what a feature banked")

	char.BankCapacity(combat.CapacityAttack, 1)
	s.Equal(3, char.GetActionEconomy().Granted[GrantedAttacks], "and a feature reads what the gate banked")
}

func (s *SheetLedgerTestSuite) TestMartialArtsCapacityUsesTheExistingPersistedKey() {
	char := s.loaded()

	char.BankCapacity(combat.CapacityMartialArtsBonusAttack, 1)

	s.Equal(1, char.GetActionEconomy().Granted[GrantedMartialArtsBonus],
		"the current gate and the previously shipped persisted vocabulary are one state")
	s.NotContains(char.GetActionEconomy().Granted,
		GrantedActionKey(combat.CapacityMartialArtsBonusAttack),
		"a second spelling would strand previously persisted grants")
}

func (s *SheetLedgerTestSuite) TestDeathSaveCapacityUsesThePersistedDeathSaveKey() {
	char := s.loaded()

	char.BankCapacity(combat.CapacityDeathSave, 1)

	s.Equal(1, char.GetActionEconomy().Granted[GrantedDeathSaves])
	s.NotContains(char.GetActionEconomy().Granted,
		GrantedActionKey(combat.CapacityDeathSave),
		"the capacity and persisted storage vocabularies have one explicit bridge")
}

// Movement is keyed capacity to the gate and a field on the sheet, and they
// are one thing. What a path costs is the path's business — the profile only
// ever says "spend this much".
func (s *SheetLedgerTestSuite) TestMovementIsKeyedCapacityOverTheStoredField() {
	char := s.loaded()
	s.Require().Equal(30, char.CapacityLeft(combat.CapacityMovement))

	s.Require().NoError(combat.Pay(char, &combat.SpendProfile{
		Capacity: map[combat.CapacityType]int{combat.CapacityMovement: 25},
	}))

	s.Equal(5, char.GetActionEconomy().MovementRemaining)
	s.False(combat.CanPay(char, &combat.SpendProfile{
		Capacity: map[combat.CapacityType]int{combat.CapacityMovement: 10},
	}))
}

// The three per-turn slots read from the three fields the sheet keeps, and a
// slot the sheet does not keep reads as empty rather than as unlimited.
func (s *SheetLedgerTestSuite) TestSlotsReadTheStoredEconomy() {
	char := s.loaded()

	s.Equal(1, char.SlotsLeft(coreCombat.ActionStandard))
	s.Equal(1, char.SlotsLeft(coreCombat.ActionBonus))
	s.Equal(1, char.SlotsLeft(coreCombat.ActionReaction))
	s.Equal(0, char.SlotsLeft(coreCombat.ActionFree))
	s.Equal(0, char.SlotsLeft(coreCombat.ActionMovement))

	char.SpendSlots(coreCombat.ActionReaction, 1)
	s.Equal(0, char.GetActionEconomy().ReactionsRemaining)
	s.Equal(1, char.GetActionEconomy().ActionsRemaining)
}

// THE REACTION NEVER GOES BELOW EMPTY, and that floor is what replaced the
// opportunity attack's once-per-turn flag (Kirk, 2026-09-11).
//
// The flag was doing a second job nobody named: it stopped a duplicate
// reaction-taken event from billing twice. With the flag gone the bill can go
// out twice, so the meter itself has to be the guard — you cannot spend a
// reaction you do not have. A sheet that reached -1 would read as owing one,
// and CanReact would keep answering no after the turn that reseeds it.
func (s *SheetLedgerTestSuite) TestAReactionIsNeverSpentBelowEmpty() {
	char := s.loaded()
	s.Require().True(char.CanReact())

	char.SpendSlots(coreCombat.ActionReaction, 1)
	char.SpendSlots(coreCombat.ActionReaction, 1)

	s.Equal(0, char.GetActionEconomy().ReactionsRemaining, "a second bill takes it no further")
	s.False(char.CanReact())
}

// A pool the sheet does not have reads as empty, so a cost in it is refused
// rather than charged to nothing.
func (s *SheetLedgerTestSuite) TestAnAbsentPoolIsEmptyRatherThanFree() {
	char := s.loaded()

	s.Equal(3, char.PoolLeft(resources.Ki))
	s.Equal(0, char.PoolLeft(coreResources.ResourceKey("sorcery_points")))

	s.False(combat.CanPay(char, &combat.SpendProfile{
		Pools: map[coreResources.ResourceKey]int{"sorcery_points": 1},
	}))
}

// A price that gives a slot lands it on the sheet's own economy, marks the
// sheet, and the gift is gone when the next turn starts.
func (s *SheetLedgerTestSuite) TestAGivenSlotLandsOnTheSheetAndEndsWithTheTurn() {
	char := s.loaded()
	gives := &combat.SpendProfile{GrantSlots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}}

	s.True(combat.CanPay(char, gives))
	s.False(char.IsDirty(), "asking marks nothing")

	s.Require().NoError(combat.Pay(char, gives))
	s.Equal(2, char.SlotsLeft(coreCombat.ActionStandard))
	s.True(char.IsDirty())
	s.Equal(2, mustToData(s.T(), char).ActionEconomy.ActionsRemaining)

	_, err := char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 2, Speed: 30})
	s.Require().NoError(err)
	s.Equal(1, char.SlotsLeft(coreCombat.ActionStandard), "the gift ends with the turn")
}

// A sheet that is not in combat refuses a price that only gives, and nothing
// on it changes.
func (s *SheetLedgerTestSuite) TestASlotGrantOutOfCombatIsRefusedAndChangesNothing() {
	char, err := LoadFromData(s.ctx, s.monk(), s.bus)
	s.Require().NoError(err)
	markSaved(char)

	gives := &combat.SpendProfile{GrantSlots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}}
	s.False(combat.CanPay(char, gives))
	s.Error(combat.Pay(char, gives))
	s.False(char.IsDirty())
	s.Nil(char.GetActionEconomy())
}

// The merge of an action's price and a strike's carries what either gives.
func (s *SheetLedgerTestSuite) TestAMergedPriceKeepsTheSlotsEitherGives() {
	action := &combat.SpendProfile{GrantSlots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}}
	strike := &combat.SpendProfile{GrantSlots: map[coreCombat.ActionType]int{
		coreCombat.ActionStandard: 1, coreCombat.ActionBonus: 1,
	}}

	merged := asOnePayment(action, strike)
	s.Equal(map[coreCombat.ActionType]int{
		coreCombat.ActionStandard: 2, coreCombat.ActionBonus: 1,
	}, merged.GrantSlots)
	s.Nil(asOnePayment(&combat.SpendProfile{}, &combat.SpendProfile{}).GrantSlots)
}

// coinPayer is the monk with a wallet of the given copper, loaded and in a
// turn, marked clean so the only thing that can dirty it is the payment.
func (s *SheetLedgerTestSuite) coinPayer(copper int) *Character {
	data := s.monk()
	data.Wallet = currency.FromCopper(copper)
	char, err := LoadFromData(s.ctx, data, s.bus)
	s.Require().NoError(err)

	_, err = char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	markSaved(char)

	return char
}

// Coin is a pool the wallet answers, in copper.
func (s *SheetLedgerTestSuite) TestCoinIsAPoolTheWalletAnswers() {
	rich := s.coinPayer(currency.FromSilver(2).Copper)
	s.Equal(20, rich.PoolLeft(combat.CoinPool))

	// The absence is only worth something beside a sheet that has coin.
	broke := s.coinPayer(0)
	s.Equal(0, broke.PoolLeft(combat.CoinPool))
}

// Paying coin lowers the wallet and reports the change.
func (s *SheetLedgerTestSuite) TestSpendingCoinLowersTheWallet() {
	char := s.coinPayer(20)
	s.Require().False(char.IsDirty())

	s.Require().NoError(combat.Pay(char, &combat.SpendProfile{
		Pools: map[coreResources.ResourceKey]int{combat.CoinPool: 15},
	}))

	s.Equal(5, char.PoolLeft(combat.CoinPool))
	s.Equal(5, mustToData(s.T(), char).Wallet.Copper)
	s.True(char.IsDirty(), "a spend the sheet does not report is a spend that is lost")
}

// A payer who cannot cover the cost is refused with the pool named, and
// nothing on the sheet moved.
func (s *SheetLedgerTestSuite) TestACharacterWhoCannotCoverCoinPaysNothing() {
	char := s.coinPayer(10)
	profile := &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		Pools: map[coreResources.ResourceKey]int{combat.CoinPool: 15},
	}

	s.False(combat.CanPay(char, profile))
	err := combat.Pay(char, profile)
	s.Require().Error(err)
	s.Contains(err.Error(), "coin")
	s.Contains(err.Error(), "15 needed, 10 left")

	s.Equal(10, char.PoolLeft(combat.CoinPool))
	s.Equal(1, char.GetActionEconomy().BonusActionsRemaining, "the slot is not spent either")
	s.False(char.IsDirty())
}

// SpendPool is public and reachable outside the gate (combat.WithPools falls
// through to it): a coin spend the wallet cannot cover is refused here too, and
// the wallet and the sheet are left as they were.
func (s *SheetLedgerTestSuite) TestSpendingCoinPastTheWalletChangesNothing() {
	char := s.coinPayer(10)

	// Positive first: a spend the wallet covers does move it and report it.
	char.SpendPool(combat.CoinPool, 4)
	s.Equal(6, char.PoolLeft(combat.CoinPool))
	s.True(char.IsDirty())
	markSaved(char)

	char.SpendPool(combat.CoinPool, 7)

	s.Equal(6, char.PoolLeft(combat.CoinPool), "a spend past the wallet leaves the wallet as it was")
	s.False(char.IsDirty())
}

// budgetOfItem is a second budget, an item's charges, owned by something other
// than the payer.
type budgetOfItem struct {
	left   map[coreResources.ResourceKey]int
	writes int
}

func (b *budgetOfItem) HasPool(key coreResources.ResourceKey) bool {
	_, ok := b.left[key]
	return ok
}
func (b *budgetOfItem) PoolLeft(key coreResources.ResourceKey) int { return b.left[key] }
func (b *budgetOfItem) SpendPool(key coreResources.ResourceKey, n int) {
	b.writes++
	b.left[key] -= n
}

// outOfFight is the monk loaded and never put in a turn: no action economy.
func (s *SheetLedgerTestSuite) outOfFight(copper int) *Character {
	data := s.monk()
	data.Wallet = currency.FromCopper(copper)
	char, err := LoadFromData(s.ctx, data, s.bus)
	s.Require().NoError(err)
	markSaved(char)
	s.Require().False(char.InCombat())

	return char
}

// A sheet outside a fight pays a cost that names only pools: the ki a monk
// keeps is the sheet's, not the turn's.
func (s *SheetLedgerTestSuite) TestASheetOutOfCombatPaysAPoolOnlyCost() {
	char := s.outOfFight(0)
	profile := &combat.SpendProfile{Pools: map[coreResources.ResourceKey]int{resources.Ki: 1}}

	s.True(combat.CanPay(char, profile))
	s.False(char.IsDirty(), "asking marks nothing")
	s.Require().NoError(combat.Pay(char, profile))

	s.Equal(2, char.GetResource(resources.Ki).Current())
	s.True(char.IsDirty())
	s.Nil(char.GetActionEconomy(), "paying a pool does not start a turn")
}

// Coin is paid at the door by a character who is not in a fight.
func (s *SheetLedgerTestSuite) TestASheetOutOfCombatPaysCoin() {
	char := s.outOfFight(20)
	profile := &combat.SpendProfile{Pools: map[coreResources.ResourceKey]int{combat.CoinPool: 20}}

	s.Require().NoError(combat.Pay(char, profile))

	s.Equal(0, char.PoolLeft(combat.CoinPool))
	s.True(char.IsDirty())
}

// Short of coin, the refusal is the amount.
func (s *SheetLedgerTestSuite) TestASheetOutOfCombatShortOfCoinIsRefusedForTheAmount() {
	char := s.outOfFight(10)
	profile := &combat.SpendProfile{Pools: map[coreResources.ResourceKey]int{combat.CoinPool: 20}}

	err := combat.Pay(char, profile)
	s.Require().Error(err)
	s.True(rpgerr.IsResourceExhausted(err), "%v", err)
	s.Contains(err.Error(), "20 needed")
	s.Contains(err.Error(), "10 left")
	s.NotContains(err.Error(), "not in combat")
	s.Equal(10, char.PoolLeft(combat.CoinPool))
	s.False(char.IsDirty())
}

// An item's charge, held by a second budget, is paid with no turn and the
// sheet's own pool is not touched.
func (s *SheetLedgerTestSuite) TestASheetOutOfCombatPaysABudgetsPool() {
	char := s.outOfFight(0)
	budget := &budgetOfItem{left: map[coreResources.ResourceKey]int{"wand-charges": 3}}
	profile := &combat.SpendProfile{Pools: map[coreResources.ResourceKey]int{"wand-charges": 1}}

	s.Require().NoError(combat.Pay(combat.WithPools(char, budget), profile))

	s.Equal(2, budget.left["wand-charges"])
	s.Equal(3, char.GetResource(resources.Ki).Current(), "the sheet's pool is untouched")
	s.False(char.IsDirty(), "nothing on the sheet moved")
}

// Everything that touches the turn is refused out of a fight, on a fresh
// sheet, with the turn as the reason, and a pool in the same cost is not spent.
func (s *SheetLedgerTestSuite) TestASheetOutOfCombatRefusesEveryCostThatTouchesTheTurn() {
	ki := map[coreResources.ResourceKey]int{resources.Ki: 1}
	costs := map[string]*combat.SpendProfile{
		"an action":        {Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}},
		"a bonus action":   {Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}},
		"a reaction":       {Slots: map[coreCombat.ActionType]int{coreCombat.ActionReaction: 1}},
		"an attack":        {Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1}},
		"movement":         {Capacity: map[combat.CapacityType]int{combat.CapacityMovement: 5}},
		"a capacity grant": {Grants: map[combat.CapacityType]int{combat.CapacityAttack: 1}},
		"a slot grant":     {GrantSlots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}},
		"a requirement":    {Requires: map[combat.CapacityType]int{combat.CapacityAttack: 1}},
		"ki with an action": {
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
			Pools: ki,
		},
		"ki with a bonus action": {
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
			Pools: ki,
		},
		"ki with a reaction": {
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionReaction: 1},
			Pools: ki,
		},
		"ki with an attack": {
			Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1},
			Pools:    ki,
		},
		"ki with a slot grant": {
			GrantSlots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
			Pools:      ki,
		},
		"ki with a capacity grant": {
			Grants: map[combat.CapacityType]int{combat.CapacityAttack: 1},
			Pools:  ki,
		},
	}

	for name, profile := range costs {
		char := s.outOfFight(0)

		s.Falsef(combat.CanPay(char, profile), "%s", name)
		err := combat.Pay(char, profile)
		s.Require().Errorf(err, "%s", name)
		s.Containsf(err.Error(), "not in combat", "%s", name)
		s.Falsef(char.IsDirty(), "%s", name)
		s.Equalf(3, char.GetResource(resources.Ki).Current(), "%s: ki is not spent", name)
		s.Nilf(char.GetActionEconomy(), "%s", name)
	}
}

// In a fight the same pool-only cost is paid as it always was.
func (s *SheetLedgerTestSuite) TestASheetInCombatStillPaysAPoolOnlyCost() {
	char := s.loaded()

	s.Require().NoError(combat.Pay(char,
		&combat.SpendProfile{Pools: map[coreResources.ResourceKey]int{resources.Ki: 1}}))
	s.Equal(2, char.GetResource(resources.Ki).Current())
	s.True(char.IsDirty())
}
