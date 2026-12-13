// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monstertraits"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

type slotHolder interface {
	core.Entity
	combat.Ledger
	GetConditions() []dndevents.ConditionBehavior
	IsDirty() bool
}

type slotWorld struct {
	holder   slotHolder
	pc       *character.Character
	creature *monster.Monster
	bus      events.EventBus
	bound    *conditions.ApplicationBinding
}

func newSlotWorld(t *testing.T, kind string) slotWorld {
	t.Helper()
	return newSlotWorldWithSenses(t, kind, monster.SensesData{})
}

func newSlotWorldWithSenses(t *testing.T, kind string, senses monster.SensesData) slotWorld {
	t.Helper()
	ctx := context.Background()
	w := slotWorld{bus: events.NewEventBus()}
	var err error
	w.bound, err = conditions.BindApplications(&conditions.BindApplicationsInput{
		Participants: []conditions.ParticipantConditions{{MemberID: kind}}, Bus: w.bus,
	})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, w.bound.Close(ctx)) })
	if kind == "character" {
		c, err := character.Load(ctx, &character.Data{
			ID: kind, PlayerID: "player", Name: "Payer", Level: 1, ProficiencyBonus: 2,
			ClassID: classes.Fighter, RaceID: races.Human, HitPoints: 10, MaxHitPoints: 10,
			AbilityScores: shared.AbilityScores{abilities.STR: 16, abilities.DEX: 14, abilities.CON: 14,
				abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 8}, Wallet: currency.FromCopper(5),
		})
		require.NoError(t, err)
		require.NoError(t, character.Attach(ctx, c, w.bus))
		_, err = c.StartTurn(ctx, &character.StartTurnInput{TurnNumber: 1, Speed: 30})
		require.NoError(t, err)
		w.holder, w.pc = c, c
	} else {
		m, err := monstertraits.LoadMonster(ctx, &monster.Data{
			ID: kind, Name: "Payer", HitPoints: 10, MaxHitPoints: 10, Wallet: currency.FromCopper(5), Senses: senses,
		})
		require.NoError(t, err)
		require.NoError(t, monstertraits.AttachMonster(ctx, m, w.bus, nil))
		w.holder, w.creature = m, m
	}
	return w
}

func (w slotWorld) give(t *testing.T, what string) {
	t.Helper()
	ctx := context.Background()
	id := w.holder.GetID()
	compiled, err := status.Compile(&status.CompileInput{ID: "only-" + what, AllowUnreleased: true,
		Status: json.RawMessage(`{"name":"Only ` + what + `","changes":[{"cannot":["` + what + `"]}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`),
	})
	require.NoError(t, err)
	defs, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: compiled.Library})
	require.NoError(t, err)
	bound, err := conditions.BindDefinition(&conditions.BindDefinitionInput{
		Definitions: defs.Definitions, DefinitionID: "only-" + what, UserID: id, RecipientID: id,
		ApplicationID: "hold-" + what, Origin: definitionOrigin(),
	})
	require.NoError(t, err)
	prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{
		ID: "hold-" + what, CoordinatorID: bound.CoordinatorID, Spec: bound.Spec, Origin: definitionOrigin(),
		Existing: []conditions.ParticipantConditions{{MemberID: id, Conditions: w.holder.GetConditions()}},
	})
	require.NoError(t, err)
	owner, err := conditions.CreateApplication(&conditions.CreateApplicationInput{Prepared: prepared})
	require.NoError(t, err)
	recipient, err := conditions.CreateRecipient(&conditions.CreateRecipientInput{Prepared: prepared, SpecIndex: 0})
	require.NoError(t, err)
	for _, condition := range []dndevents.ConditionBehavior{owner.Condition, recipient.Condition} {
		require.NoError(t, dndevents.ConditionAppliedTopic.On(w.bus).Publish(ctx, dndevents.ConditionAppliedEvent{
			Target: w.holder, Condition: condition, ApplicationID: prepared.ID(),
		}))
	}
	_, err = w.bound.FinalizeRecipient(ctx, &conditions.FinalizeRecipientInput{
		ApplicationID: prepared.ID(), Key: recipient.Candidate.Key, Delivered: true,
	})
	require.NoError(t, err)
	require.NoError(t, w.bound.CheckComplete())
}

func (w slotWorld) end(t *testing.T) {
	t.Helper()
	require.NoError(t, dndevents.RestTopic.On(w.bus).Publish(context.Background(), dndevents.RestEvent{
		CharacterID: w.holder.GetID(), RestType: coreResources.ResetLongRest,
	}))
	require.Empty(t, w.holder.GetConditions(), "the rest ended the status")
}

func slotPrice(slot coreCombat.ActionType) *combat.SpendProfile {
	return &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{slot: 1}}
}

var turnSlots = []coreCombat.ActionType{coreCombat.ActionStandard, coreCombat.ActionBonus, coreCombat.ActionReaction}

func eachSlotHolder(t *testing.T, test func(*testing.T, slotWorld)) {
	t.Helper()
	for _, kind := range []string{"character", "monster"} {
		t.Run(kind, func(t *testing.T) { test(t, newSlotWorld(t, kind)) })
	}
}

func TestCannotActMakesEachSlotUnaffordable(t *testing.T) {
	eachSlotHolder(t, func(t *testing.T, w slotWorld) {
		for _, slot := range turnSlots {
			require.True(t, combat.CanPay(w.holder, slotPrice(slot)), "before status: %s", slot)
		}
		w.give(t, "act")
		for _, slot := range turnSlots {
			t.Run(string(slot), func(t *testing.T) {
				require.False(t, combat.CanPay(w.holder, slotPrice(slot)), "held: %s should be unaffordable", slot)
			})
		}
	})
}

func TestCannotActRefusesPaymentWithoutChangingTheSheet(t *testing.T) {
	eachSlotHolder(t, func(t *testing.T, w slotWorld) {
		price := slotPrice(coreCombat.ActionStandard)
		price.Pools = map[coreResources.ResourceKey]int{combat.CoinPool: 2}
		require.True(t, combat.CanPay(w.holder, price), "before the status, the same price is payable")
		w.give(t, "act")
		// Read the held sheet back from storage to prove a refusal leaves a clean sheet clean.
		ctx := context.Background()
		var held slotHolder
		var snapshot func() any
		if w.pc != nil {
			data, err := w.pc.ToData()
			require.NoError(t, err)
			c, err := character.Load(ctx, data)
			require.NoError(t, err)
			held = c
			snapshot = func() any { return c.GetActionEconomy() }
		} else {
			m, err := monstertraits.LoadMonster(ctx, w.creature.ToData())
			require.NoError(t, err)
			held = m
			snapshot = func() any { return m.ToData().Economy }
		}
		require.False(t, held.IsDirty(), "saved sheet starts clean")
		before := snapshot()
		require.ErrorContains(t, combat.Pay(held, price), "action: 1 needed, 0 left")
		require.Equal(t, before, snapshot(), "nothing spent from the turn")
		require.Equal(t, 5, held.PoolLeft(combat.CoinPool), "no partial pool spend")
		require.False(t, held.IsDirty(), "refused payment left the sheet clean")
	})
}

func TestCannotActDistinguishesPoolOnlyFromSlotPayment(t *testing.T) {
	eachSlotHolder(t, func(t *testing.T, w slotWorld) {
		w.give(t, "act")
		require.NoError(t, combat.Pay(w.holder, &combat.SpendProfile{
			Pools: map[coreResources.ResourceKey]int{combat.CoinPool: 2},
		}))
		require.Equal(t, 3, w.holder.PoolLeft(combat.CoinPool))
		require.Error(t, combat.Pay(w.holder, slotPrice(coreCombat.ActionStandard)), "only the slot payment is refused")
	})
}

func TestCannotActChangesSlotsButCannotMoveDoesNot(t *testing.T) {
	eachSlotHolder(t, func(t *testing.T, w slotWorld) {
		// A non-full starting budget distinguishes leaving it alone from refilling it.
		require.NoError(t, combat.Pay(w.holder, slotPrice(coreCombat.ActionBonus)))
		left := []int{1, 0, 1}
		w.give(t, "move")
		for i, slot := range turnSlots {
			require.Equal(t, left[i], w.holder.SlotsLeft(slot), "move only: %s", slot)
		}
		w.end(t)
		w.give(t, "act")
		for _, slot := range turnSlots {
			require.Zero(t, w.holder.SlotsLeft(slot), "act only: %s", slot)
		}
	})
}

func TestCannotActLetsAGiftLandButHidesItUntilTheStatusEnds(t *testing.T) {
	eachSlotHolder(t, func(t *testing.T, w slotWorld) {
		require.NoError(t, combat.Pay(w.holder, slotPrice(coreCombat.ActionBonus)))
		gift := &combat.SpendProfile{GrantSlots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}}
		require.True(t, combat.CanPay(w.holder, gift), "before the status, the gift can land")
		require.True(t, combat.CanPay(w.holder, slotPrice(coreCombat.ActionStandard)), "before the status, an action can be paid")
		w.give(t, "act")
		require.NoError(t, combat.Pay(w.holder, gift))
		require.Zero(t, w.holder.SlotsLeft(coreCombat.ActionStandard), "a granted slot is still hidden")
		w.end(t)
		for i, slot := range turnSlots {
			require.Equal(t, []int{2, 0, 1}[i], w.holder.SlotsLeft(slot), "after ending: %s", slot)
		}
	})
}

func TestCannotActChangesTheSavedMonsterSlotAnswer(t *testing.T) {
	w := newSlotWorld(t, "monster")
	before := w.creature.ToData()
	for _, slot := range turnSlots {
		require.Equal(t, 1, before.SlotsLeft(slot), "before status: %s", slot)
	}
	w.give(t, "act")
	saved := w.creature.ToData()
	for _, slot := range turnSlots {
		t.Run(string(slot), func(t *testing.T) {
			require.Zero(t, saved.SlotsLeft(slot), "saved sheet: %s cannot be paid", slot)
		})
	}
	require.Nil(t, saved.Economy, "reading the saved sheet did not create an account")
}

func TestCannotActRefusesWhenStoredConditionsCannotBeRead(t *testing.T) {
	w := newSlotWorld(t, "monster")
	data := w.creature.ToData()
	price := slotPrice(coreCombat.ActionStandard)
	require.Equal(t, 1, data.SlotsLeft(coreCombat.ActionStandard), "the saved sheet can afford an action before the unreadable condition")
	clean, err := monster.Load(context.Background(), data)
	require.NoError(t, err)
	require.True(t, combat.CanPay(clean, price), "the loaded sheet can pay the same price before the unreadable condition")
	data.Conditions = []json.RawMessage{json.RawMessage(`{"ref":"dnd5e:conditions:unknown"}`)}
	loaded, err := monster.Load(context.Background(), data)
	require.NoError(t, err, "the bare load carries the unknown blob without reading its behavior")
	t.Run("saved", func(t *testing.T) {
		require.Zero(t, data.SlotsLeft(coreCombat.ActionStandard), "an unreadable saved condition refuses")
	})
	t.Run("carried", func(t *testing.T) {
		require.Zero(t, loaded.SlotsLeft(coreCombat.ActionStandard), "an unreadable carried condition refuses")
	})
}

func TestCannotActRefusesAnAlreadyBankedStrike(t *testing.T) {
	eachSlotHolder(t, func(t *testing.T, w slotWorld) {
		// Use the same rulebook Attack and Strike prices for both payers.
		pc := w.pc
		if pc == nil {
			pc = newSlotWorld(t, "character").pc
			w.holder.BankCapacity(combat.CapacityMovement, 30)
		}
		attack, err := character.CostOfAttack(pc)
		require.NoError(t, err)
		strike, err := character.CostOfStrike(pc)
		require.NoError(t, err)
		require.NoError(t, combat.Pay(w.holder, attack))
		require.True(t, combat.CanPay(w.holder, strike), "the banked strike can be paid before the status")
		require.Equal(t, 30, w.holder.CapacityLeft(combat.CapacityMovement))
		require.Equal(t, 1, w.holder.CapacityLeft(combat.CapacityObjectInteraction))

		w.give(t, "act")
		require.Equal(t, 30, w.holder.CapacityLeft(combat.CapacityMovement), "the hold takes no movement")
		require.Equal(t, 1, w.holder.CapacityLeft(combat.CapacityObjectInteraction), "the free interaction remains")
		require.False(t, combat.CanPay(w.holder, strike), "the banked strike cannot be offered while held")
		require.ErrorContains(t, combat.Pay(w.holder, strike), "attack: 1 needed, 0 left")

		w.end(t)
		require.Equal(t, 1, w.holder.CapacityLeft(combat.CapacityAttack), "the refused strike did not spend the bank")
		require.NoError(t, combat.Pay(w.holder, strike))
	})
}

func TestCannotActClassifiesEveryCapacity(t *testing.T) {
	w := newSlotWorld(t, "monster")
	unchanged := map[combat.CapacityType]bool{
		combat.CapacityMovement: true, combat.CapacityDeathSave: true, combat.CapacityObjectInteraction: true,
	}
	before := make(map[combat.CapacityType]int)
	for _, key := range combat.CapacityTypes() {
		w.holder.BankCapacity(key, 1)
		before[key] = w.holder.CapacityLeft(key)
		require.Positive(t, before[key], "test fixture banks %s", key)
	}
	w.give(t, "act")
	for _, key := range combat.CapacityTypes() {
		t.Run(string(key), func(t *testing.T) {
			if unchanged[key] {
				require.Equal(t, before[key], w.holder.CapacityLeft(key), "not exclusively action-banked")
				return
			}
			require.Zero(t, w.holder.CapacityLeft(key), "capacity must be masked or explicitly left alone")
		})
	}
}

func TestCannotActMasksSavedMonsterCapacityWithoutSpendingIt(t *testing.T) {
	w := newSlotWorld(t, "monster")
	pc := newSlotWorld(t, "character").pc
	attack, err := character.CostOfAttack(pc)
	require.NoError(t, err)
	require.NoError(t, combat.Pay(w.holder, attack))
	before := w.creature.ToData()
	require.Equal(t, 1, before.CapacityLeft(combat.CapacityAttack), "the saved bank is available before the status")
	w.give(t, "act")
	saved := w.creature.ToData()
	require.Zero(t, saved.CapacityLeft(combat.CapacityAttack), "the saved bank is hidden while held")
	require.Equal(t, 1, saved.Economy.CapacityLeft(combat.CapacityAttack), "the saved account still holds the bank")
}

func TestCannotThingsAreAnsweredByMonster(t *testing.T) {
	t.Run("act", func(t *testing.T) {
		testCreatureCannot(t, "act", func(t *testing.T, m slotHolder) (bool, []string) {
			reader, ok := m.(interface {
				CannotAct() (*conditions.CannotActOutput, error)
			})
			require.True(t, ok, "monster must answer CannotAct")
			answer, err := reader.CannotAct()
			require.NoError(t, err)
			return answer.CannotAct, answer.Sources
		})
	})
	t.Run("notice", func(t *testing.T) {
		testCreatureCannot(t, "notice", func(t *testing.T, m slotHolder) (bool, []string) {
			reader, ok := m.(interface {
				CannotNotice() (*conditions.CannotNoticeOutput, error)
			})
			require.True(t, ok, "monster must answer CannotNotice")
			answer, err := reader.CannotNotice()
			require.NoError(t, err)
			return answer.CannotNotice, answer.Sources
		})
	})
	t.Run("speak", func(t *testing.T) {
		testCreatureCannot(t, "speak", func(t *testing.T, m slotHolder) (bool, []string) {
			reader, ok := m.(interface {
				CannotSpeak() (*conditions.CannotSpeakOutput, error)
			})
			require.True(t, ok, "monster must answer CannotSpeak")
			answer, err := reader.CannotSpeak()
			require.NoError(t, err)
			return answer.CannotSpeak, answer.Sources
		})
	})
}

func testCreatureCannot(t *testing.T, what string, read func(*testing.T, slotHolder) (bool, []string)) {
	t.Helper()
	w := newSlotWorld(t, "monster")
	cannot, sources := read(t, w.holder)
	require.False(t, cannot)
	require.Empty(t, sources)
	w.give(t, what)
	cannot, sources = read(t, w.holder)
	require.True(t, cannot)
	require.Equal(t, []string{"Only " + what}, sources)
}
