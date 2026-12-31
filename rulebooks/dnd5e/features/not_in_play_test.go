// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/internal/notinplay"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// wellStockedOwner is an owner every listed feature's press could pay
// from: a monk and cleric of level 5, with Dexterity 16, 5 ki, and the
// Attack action's Martial Arts bonus attack banked. What it holds after a
// refused press is what it held before.
type wellStockedOwner struct {
	ki       int
	level    int
	dex      int
	capacity map[combat.CapacityType]int
}

func newWellStockedOwner() *wellStockedOwner {
	return &wellStockedOwner{ki: 5, level: 5, dex: 16,
		capacity: map[combat.CapacityType]int{combat.CapacityAttackActionTaken: 1}}
}

func (o *wellStockedOwner) GetID() string            { return "stocked" }
func (o *wellStockedOwner) GetType() core.EntityType { return "character" }
func (o *wellStockedOwner) ClassLevel(classes.Class) int {
	return o.level
}
func (o *wellStockedOwner) AbilityScores() shared.AbilityScores {
	return shared.AbilityScores{abilities.DEX: o.dex, abilities.WIS: 16}
}
func (o *wellStockedOwner) IsResourceAvailable(key coreResources.ResourceKey) bool {
	return key == resources.Ki && o.ki > 0
}
func (o *wellStockedOwner) UseResource(key coreResources.ResourceKey, amount int) error {
	if key != resources.Ki || amount > o.ki {
		return rpgerr.New(rpgerr.CodeResourceExhausted, "not enough")
	}
	o.ki -= amount
	return nil
}
func (o *wellStockedOwner) BankCapacity(key combat.CapacityType, n int) { o.capacity[key] += n }
func (o *wellStockedOwner) CapacityLeft(key combat.CapacityType) int    { return o.capacity[key] }

// RULED (rpg-toolkit#3226's closure): a feature that is not in play refuses
// its press in player words, and spends nothing. Every listed feature is
// held to it: neither CanActivate nor Activate lets it through, the owner
// keeps its ki and its bank, and nothing is published.
func TestEveryNotInPlayFeatureRefusesItsPress(t *testing.T) {
	require.NotEmpty(t, notInPlay)
	for id := range notInPlay {
		t.Run(id, func(t *testing.T) {
			ref := core.Ref{Module: "dnd5e", Type: "features", ID: id}
			out, err := CreateFromRef(&CreateFromRefInput{Ref: ref.String(), Config: json.RawMessage(`{}`), CharacterID: "stocked"})
			require.NoError(t, err)
			owner := newWellStockedOwner()
			bus := events.NewEventBus()
			published := 0
			for _, topic := range []func() error{
				func() error {
					_, err := dnd5eEvents.DeflectMissilesTriggerTopic.On(bus).Subscribe(context.Background(),
						func(context.Context, dnd5eEvents.DeflectMissilesTriggerEvent) error { published++; return nil })
					return err
				},
				func() error {
					_, err := dnd5eEvents.DeflectMissilesThrowTopic.On(bus).Subscribe(context.Background(),
						func(context.Context, dnd5eEvents.DeflectMissilesThrowEvent) error { published++; return nil })
					return err
				},
			} {
				require.NoError(t, topic())
			}
			input := FeatureInput{Bus: bus, Roller: fixedRoll(4)}

			for name, press := range map[string]func() error{
				"CanActivate": func() error { return out.Feature.CanActivate(context.Background(), owner, input) },
				"Activate":    func() error { return out.Feature.Activate(context.Background(), owner, input) },
			} {
				err := press()
				require.Error(t, err, "%s lets a feature not in play through", name)
				require.Equal(t, rpgerr.CodeNotAllowed, rpgerr.GetCode(err), "%s: %v", name, err)
				require.True(t, strings.HasSuffix(err.Error(), "is not yet implemented, so using it spends nothing"),
					"%s says it in player words: %q", name, err.Error())
			}
			require.Equal(t, 5, owner.ki, "no ki is spent")
			require.Equal(t, map[combat.CapacityType]int{combat.CapacityAttackActionTaken: 1}, owner.capacity, "nothing is banked")
			require.Zero(t, published, "nothing is published")
		})
	}
}

// The list is the one place a feature is said to be out of play: NotInPlay
// answers it for a ref, and a feature not on it is in play.
func TestNotInPlayAnswersTheList(t *testing.T) {
	for id, lifts := range notInPlay {
		got, listed := NotInPlay(&core.Ref{Module: "dnd5e", Type: "features", ID: id})
		require.True(t, listed, id)
		require.Equal(t, lifts, got, id)
	}
	_, listed := NotInPlay(refs.Features.Rage())
	require.False(t, listed)
	_, listed = NotInPlay(nil)
	require.False(t, listed)
}

// fixedRoll rolls one face for every die.
type fixedRoll int

func (r fixedRoll) Roll(context.Context, int) (int, error) { return int(r), nil }
func (r fixedRoll) RollN(_ context.Context, count, _ int) ([]int, error) {
	out := make([]int, count)
	for i := range out {
		out[i] = int(r)
	}
	return out, nil
}

// A feature taken off the list for a test ([notinplay.Unlist]) presses, and
// is listed again once the test's restore runs: the flip is proven before
// it is made, and nothing outlives the test.
func TestAFeatureUnlistedForATestPressesUntilItsRestore(t *testing.T) {
	ref := refs.Features.FlurryOfBlows()
	restore := notinplay.Unlist(ref.ID)
	_, listed := NotInPlay(ref)
	require.False(t, listed)
	created, err := CreateFromRef(&CreateFromRefInput{Ref: ref.String(), CharacterID: "stocked"})
	require.NoError(t, err)
	owner := newWellStockedOwner()
	require.NoError(t, created.Feature.Activate(context.Background(), owner, FeatureInput{}))
	require.Equal(t, 4, owner.ki)

	restore()
	_, listed = NotInPlay(ref)
	require.True(t, listed)
	require.Error(t, created.Feature.Activate(context.Background(), owner, FeatureInput{}))
	require.Equal(t, 4, owner.ki)
}
