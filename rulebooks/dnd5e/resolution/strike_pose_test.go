package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// inspiredHero is the fighter with a bardic die in hand: the same sheet
// actionHero builds, carrying the condition that answers the offer chain.
func inspiredHero(t *testing.T) *character.Data {
	t.Helper()
	hero := actionHero()
	stored, err := conditions.NewInspiredCondition(heroID, "bard-1", conditions.InspiredDie).ToJSON()
	require.NoError(t, err)
	hero.Conditions = []json.RawMessage{stored}
	return hero
}

func banedInspiredHero(t *testing.T) *character.Data {
	t.Helper()
	hero := inspiredHero(t)
	bane := fixtureNamed(t, namedFixtureInput{Ref: refs.Conditions.Baned(), Member: heroID, Source: "bane-caster", Origin: refs.Spells.Bane()})
	stored, err := bane.ToJSON()
	require.NoError(t, err)
	hero.Conditions = append([]json.RawMessage{stored}, hero.Conditions...)
	return hero
}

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

// poseThenAnswer runs the pose and resumes it with one answer, returning the
// finished strike.
func poseThenAnswer(
	t *testing.T, d20 int, answer Answer, resumeRoller *actionRoller,
) StrikeOutcome {
	t.Helper()
	posed, err := heroSwings(t, inspiredHero(t), &actionRoller{singles: []int{d20}})
	require.NoError(t, err)
	require.NotNil(t, posed.Posed)

	machine, err := Resume(&ResumeInput{
		Pause: *posed.Posed, Answer: answer, Roller: resumeRoller,
	})
	require.NoError(t, err)

	out, err := resolveHeroStrike(t, inspiredHero(t), machine)
	require.NoError(t, err)
	require.Nil(t, out.Posed, "a resumed strike finishes")
	return out.Outcome.(StrikeOutcome)
}

// strikeFor is one attack by the hero, ready to hand to a resolve.
func strikeFor(t *testing.T, roller dice.Roller) Machine {
	t.Helper()
	machine, err := NewAction(&ActionInput{
		Definition: validMeleeDefinition(), AttackerID: heroID, TargetID: wolfID, Roller: roller,
	})
	require.NoError(t, err)
	return machine
}

// heroDieState reads the hero's persisted conditions off the sheets the
// resolution handed back: "gone" when the sheet came back without the die,
// "held" when it still carries one or when the sheet was never dirtied at all
// — which is itself the statement that nothing was spent.
func heroDieState(t *testing.T, out *Output) string {
	t.Helper()
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID != heroID {
			continue
		}
		for _, raw := range sheet.Conditions {
			var peek struct {
				Ref core.Ref `json:"ref"`
			}
			require.NoError(t, json.Unmarshal(raw, &peek))
			if peek.Ref.ID == refs.Conditions.Inspired().ID {
				return "held"
			}
		}
		return "gone"
	}
	return "held"
}

// resumeOf re-freezes an edited post-roll state behind a fresh header on the
// pause it came from.
func resumeOf(t *testing.T, pause Pause, frozen frozenPostRoll, answer Answer) *ResumeInput {
	t.Helper()
	raw, err := writeFrozen(machinePostRoll, PausePostRoll, frozen)
	require.NoError(t, err)
	pause.Frozen = raw
	return &ResumeInput{Pause: pause, Answer: answer, Roller: dice.NewRoller()}
}

// TestAnOfferToSomebodyElseIsRefusedRatherThanPosed is R5 failing closed. The
// chain is already wide enough for Cutting Words; the freeze is not, and the
// machine says so instead of posing a window nobody designed.
func TestAnOfferToSomebodyElseIsRefusedRatherThanPosed(t *testing.T) {
	machine := newStrikeMachine(&StrikeInput{
		AttackerID: heroID, TargetID: wolfID, Definition: validMeleeDefinition(),
	})
	machine.outcome = StrikeOutcome{AttackerID: heroID, TargetID: wolfID, Total: 15}

	_, err := machine.pose(dnd5eEvents.AttackChainEvent{AttackBonus: 4}, 11, []dnd5eEvents.Offer{
		{Ref: refs.Conditions.Inspired(), Name: "Cutting Words", Audience: "hostile-bard", Die: "1d6"},
	})

	require.ErrorIs(t, err, ErrNotOffered)
}

// TestTwoOffersOnOneRollAreRefused is the same shelf item from the other side:
// one pause per run is what this slice drives.
func TestTwoOffersOnOneRollAreRefused(t *testing.T) {
	machine := newStrikeMachine(&StrikeInput{
		AttackerID: heroID, TargetID: wolfID, Definition: validMeleeDefinition(),
	})
	machine.outcome = StrikeOutcome{AttackerID: heroID, TargetID: wolfID, Total: 15}

	_, err := machine.pose(dnd5eEvents.AttackChainEvent{AttackBonus: 4}, 11, []dnd5eEvents.Offer{
		{Ref: refs.Conditions.Inspired(), Audience: heroID, Die: "1d6"},
		{Ref: refs.Conditions.Helped(), Audience: heroID, Die: "1d4"},
	})

	require.ErrorIs(t, err, ErrNotOffered)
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
