package session_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// option_rows_test.go is rpg-project#1984: a feature that describes options
// lists one Activate row per option, the option riding in the row's
// identity, and the row is compiled from the option and paid at the door.
// Step of the Wind is the one such feature (rpg-toolkit#3171), with one
// option, disengage.

var stepOfTheWindRef = refs.Features.StepOfTheWind().String()

const stepOfTheWindDisengage = "disengage"

// levelTwoMonk is alice, a level-1 monk who has earned level 2, taken there
// through LevelUp: what she holds (Step of the Wind, her ki) is exactly what
// the level gave her.
func levelTwoMonk(t *testing.T) *character.Data {
	t.Helper()
	data := advancingFighter("alice")
	data.Name = "alice"
	data.ClassID = classes.Monk
	data.Levels = syntheticLevels(classes.Monk, 1)
	data.AbilityScores[abilities.DEX] = 16
	data.AbilityScores[abilities.WIS] = 14
	data.Statuses = session.CreatedStatusesForTest(classes.Monk, 1)
	mgr, chars := advancementManager(t, testDice{}, data)
	_, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character: "alice", HitPointMethod: session.HitPointsAverage,
	})
	require.NoError(t, err)
	require.Equal(t, 2, chars.byID["alice"].Level)
	return chars.byID["alice"]
}

// monkFight is the level-2 monk beside a skeleton, on her turn.
func monkFight(t *testing.T) (*session.Manager, *fakeCharacters) {
	t.Helper()
	mgr, _, _, characters := aFight(t, levelTwoMonk(t), []int{1, 1})
	return mgr, characters
}

// stepRows is every Activate row for Step of the Wind in her panel.
func stepRows(t *testing.T, mgr *session.Manager) []session.Declaration {
	t.Helper()
	panel, err := mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	var found []session.Declaration
	for _, d := range activations(panel.Declarations) {
		if d.Ability != nil && d.Ability.Ref == stepOfTheWindRef {
			found = append(found, d)
		}
	}
	return found
}

// disengageRow is her Step of the Wind row whose option is disengage.
func disengageRow(t *testing.T, mgr *session.Manager) session.Declaration {
	t.Helper()
	for _, row := range stepRows(t, mgr) {
		if row.Ability.Option == stepOfTheWindDisengage {
			return row
		}
	}
	t.Fatalf("no Step of the Wind: Disengage row")
	return session.Declaration{}
}

// ki is her ki, read from her stored sheet.
func ki(t *testing.T, characters *fakeCharacters) character.RecoverableResourceData {
	t.Helper()
	return storedSheet(t, characters, "alice").Resources[coreResources.ResourceKey(resources.Ki)]
}

// TestAMonksBonusSlotOffersStepOfTheWindDisengage: the row names the option,
// carries its key, sits in the bonus slot and is available with ki and a
// bonus action.
func TestAMonksBonusSlotOffersStepOfTheWindDisengage(t *testing.T) {
	mgr, _ := monkFight(t)

	rows := stepRows(t, mgr)
	require.Len(t, rows, 1, "Step of the Wind has one option")
	row := rows[0]
	require.Equal(t, "Step of the Wind: Disengage", row.Ability.Name)
	require.Equal(t, stepOfTheWindDisengage, row.Ability.Option)
	require.Nil(t, row.Ability.Giver)
	require.Equal(t, session.SlotBonus, row.Slot)
	require.True(t, row.Available, "with ki and a bonus action: %+v", row.Why)
}

// TestActivatingStepOfTheWindDisengageSpendsKiAndBonusAndGivesDisengaging:
// one ki and the bonus action are paid at the door, the action is not, she
// holds disengaging, and walking out of the skeleton's reach provokes nothing.
func TestActivatingStepOfTheWindDisengageSpendsKiAndBonusAndGivesDisengaging(t *testing.T) {
	mgr, characters := monkFight(t)
	before := ki(t, characters)
	require.Equal(t, 2, before.Current, "precondition: a level 2 monk holds 2 ki")
	row := disengageRow(t, mgr)

	_, err := mgr.Activate(context.Background(), &session.ActivateInput{
		Session: "sess", Member: "alice", DeclarationID: row.ID,
	})
	require.NoError(t, err)

	stored := storedSheet(t, characters, "alice")
	require.Equal(t, 1, ki(t, characters).Current, "one ki spent")
	require.Equal(t, 0, stored.ActionEconomy.BonusActionsRemaining, "the bonus action spent")
	require.Equal(t, 1, stored.ActionEconomy.ActionsRemaining, "the action is still hers")
	_, held := status.Find(stored.Statuses, refs.Statuses.Disengaging().ID)
	require.True(t, held, "she is disengaging")

	_, err = mgr.Move(context.Background(), &session.MoveInput{
		Session: "sess", Member: "alice", Path: pathAwayFromSkeleton(),
		DeclarationID: currentMoveID(t, mgr, "sess", "alice"),
	})
	require.NoError(t, err)
	events := storyOf(t, mgr, "alice")
	require.Empty(t, eventsOf(t, events, encounter.BeatWindowOpened, "", ""), "no opportunity window")
	require.Empty(t, eventsOf(t, events, string(encounter.OutcomeStruck), "", ""), "no swing at her")
	require.Empty(t, eventsOf(t, events, string(encounter.OutcomeMissed), "", ""), "no swing at her")
}

// TestAStaleOptionIsRefusedNotRedirected: the option row is compiled, then the
// sheet stops describing it (she no longer holds the feature); the old id is
// stale and nothing is spent.
func TestAStaleOptionIsRefusedNotRedirected(t *testing.T) {
	mgr, characters := monkFight(t)
	row := disengageRow(t, mgr)

	stored := characters.byID["alice"]
	kept := stored.Features[:0]
	for _, raw := range stored.Features {
		if !strings.Contains(string(raw), `"id":"`+refs.Features.StepOfTheWind().ID+`"`) {
			kept = append(kept, raw)
		}
	}
	require.Less(t, len(kept), len(stored.Features), "precondition: she held Step of the Wind")
	stored.Features = kept

	_, err := mgr.Activate(context.Background(), &session.ActivateInput{
		Session: "sess", Member: "alice", DeclarationID: row.ID,
	})
	require.ErrorIs(t, err, session.ErrStaleDeclaration)
	require.Equal(t, 2, ki(t, characters).Current, "no ki spent")
	require.Equal(t, 1, storedSheet(t, characters, "alice").ActionEconomy.BonusActionsRemaining, "no bonus spent")
}

// TestAnOptionRowOffATurnIsRefused: on the world clock the row is listed,
// unavailable, "only in a fight", and the door refuses it with nothing spent.
func TestAnOptionRowOffATurnIsRefused(t *testing.T) {
	s := newSurgeScene(t, levelTwoMonk(t), false)
	row := requireOnlyInAFight(t, s, stepOfTheWindRef)
	require.Equal(t, stepOfTheWindDisengage, row.Ability.Option)
}

// TestARowWithoutAnOptionKeepsItsSelector: Rage's and Action Surge's ids are
// the ones computed before a row could carry an option, as golden values.
func TestARowWithoutAnOptionKeepsItsSelector(t *testing.T) {
	rage := activationFor(t, affordFor(t, ragingBarbarian("alice", 2)).Declarations,
		refs.Features.Rage().String())
	require.Empty(t, rage.Ability.Option)
	require.Equal(t, goldenRageID, rage.ID)

	surge := newSurgeScene(t, levelTwoFighter(t), true).row()
	require.NotNil(t, surge)
	require.Empty(t, surge.Ability.Option)
	require.Equal(t, goldenActionSurgeID, surge.ID)
}

// The two golden ids, read from the session before a row could carry an
// option (origin/main ebbb7b193 with rpg-toolkit#3180 merged and the
// rulebook at v0.336.1; activationIdentity unchanged from main).
const (
	goldenRageID        = "v2.SnztibiIkle-I6WHFLQobKNv9cYI669de7BFeESL8kQ"
	goldenActionSurgeID = "v2.k3QSaTCjXJzpoVsJwhBikwygcka8yHW2zdX3hVEBY6E"
)
