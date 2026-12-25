package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

func wrathHero(t *testing.T) *character.Data {
	t.Helper()
	hero := actionHero()
	f, err := features.CreateFromRef(&features.CreateFromRefInput{Ref: refs.Features.WrathOfTheStorm().String(), CharacterID: heroID})
	require.NoError(t, err)
	raw, err := f.Feature.ToJSON()
	require.NoError(t, err)
	hero.Features = []json.RawMessage{raw}
	hero.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{resources.WrathOfTheStorm: {Current: 2, Maximum: 2, ResetType: coreResources.ResetLongRest}}
	hero.ActionEconomy = &character.ActionEconomyData{ReactionsRemaining: 1}
	return hero
}

func wolfStrikesHero(t *testing.T, hero *character.Data, machine Machine) (*Output, error) {
	t.Helper()
	return resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Character: hero}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{}, Sheets: noSheetsAsked{}, Driver: passDriver{}, Roller: dice.NewRoller(), Actors: Actors},
	}, newSurface(events.NewEventBus()))
}
