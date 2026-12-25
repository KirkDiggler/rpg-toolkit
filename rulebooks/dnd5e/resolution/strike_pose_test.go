package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
)

// heroSwings resolves one attack by the hero on the wolf, with the hero's
// sheet supplied by the caller so a test can choose whether a die is offered.
func heroSwings(t *testing.T, hero *character.Data, roller dice.Roller, others ...Participant) (*Output, error) {
	t.Helper()
	machine, err := NewAction(&ActionInput{
		Definition: validMeleeDefinition(), AttackerID: heroID, TargetID: wolfID, Roller: roller,
	})
	require.NoError(t, err)
	return resolveHeroStrike(t, hero, machine, others...)
}

func resolveHeroStrike(t *testing.T, hero *character.Data, machine Machine, others ...Participant) (*Output, error) {
	t.Helper()
	return resolveHeroStrikeOn(t, hero, machine, newSurface(events.NewEventBus()), others...)
}

func resolveHeroStrikeOn(
	t *testing.T, hero *character.Data, machine Machine, surf *surface, others ...Participant,
) (*Output, error) {
	t.Helper()
	return resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World: actionWorld(t, 2),
		Participants: append([]Participant{
			{Monster: monsters.NewWolf(wolfID).ToData()},
			{Character: hero},
		}, others...),
		Machine: machine,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Driver:        passDriver{},
			Roller:        dice.NewRoller(),
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Actors:        Actors,
		},
	}, surf)
}

// TestAStrikeNobodyOffersAnythingOnIsUnchanged is the regression that matters:
// the offer chain folds on every attack now, and a roll with no subscriber
// must produce the same outcome and no pose at all.
func TestAStrikeNobodyOffersAnythingOnIsUnchanged(t *testing.T) {
	roller := &actionRoller{singles: []int{15}, damage: [][]int{{3}}}

	out, err := heroSwings(t, actionHero(), roller)

	require.NoError(t, err)
	require.Nil(t, out.Posed, "nobody offered anything, so nothing was asked")
	outcome := out.Outcome.(StrikeOutcome)
	require.Equal(t, 15, outcome.Roll)
	require.Equal(t, 19, outcome.Total)
	require.True(t, outcome.Hit)
	require.Equal(t, 5, outcome.Damage)
}

// TestARequestedMachineCannotPause: a sub-machine's requester is a Go closure
// on the stack, and nothing serializes it. Refused by name rather than
// silently dropping the question.
func TestARequestedMachineCannotPause(t *testing.T) {
	_, err := drive(context.Background(), nil, posingMachine{}, &Participants{})
	require.ErrorIs(t, err, ErrBadStep)
}

type posingMachine struct{}

func (posingMachine) Start(_ context.Context, _ *Participants) (Step, error) {
	return Pause{Ask: Ask{Audience: "somebody"}, Frozen: []byte("{}")}, nil
}
