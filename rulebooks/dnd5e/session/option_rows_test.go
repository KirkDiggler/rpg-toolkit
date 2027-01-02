package session_test

import (
	"context"
	"slices"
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
// Two features describe options at this pin: the monk's Step of the Wind
// (Dash, Disengage; a ki each) and the rogue's Cunning Action (Dash,
// Disengage; no pool).

var stepOfTheWindRef = refs.Features.StepOfTheWind().String()

// The keys of Step of the Wind's two options, and Cunning Action's ref.
const (
	stepOfTheWindDisengage = "disengage"
	stepOfTheWindDash      = "dash"
)

var cunningActionRef = refs.Features.CunningAction().String()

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

// levelTwoRogue is alice, a level-1 rogue who has earned level 2, taken there
// through LevelUp: Cunning Action is what the level gave her.
func levelTwoRogue(t *testing.T) *character.Data {
	t.Helper()
	data := advancingFighter("alice")
	data.Name = "alice"
	data.ClassID = classes.Rogue
	data.Levels = syntheticLevels(classes.Rogue, 1)
	data.AbilityScores[abilities.DEX] = 16
	data.Statuses = session.CreatedStatusesForTest(classes.Rogue, 1)
	mgr, chars := advancementManager(t, testDice{}, data)
	_, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character: "alice", HitPointMethod: session.HitPointsAverage,
	})
	require.NoError(t, err)
	require.Equal(t, 2, chars.byID["alice"].Level)
	return chars.byID["alice"]
}

// rogueFight is the level-2 rogue beside a skeleton, on her turn.
func rogueFight(t *testing.T) (*session.Manager, *fakeCharacters) {
	t.Helper()
	mgr, _, _, characters := aFight(t, levelTwoRogue(t), []int{1, 1})
	return mgr, characters
}

// panelOf is alice's panel.
func panelOf(t *testing.T, mgr *session.Manager) []session.Declaration {
	t.Helper()
	panel, err := mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	return panel.Declarations
}

// optionRow is her Activate row for a feature's option, found by what names
// it; it fails the test when there is none.
func optionRow(t *testing.T, mgr *session.Manager, ref, option string) session.Declaration {
	t.Helper()
	for _, d := range activations(panelOf(t, mgr)) {
		if d.Ability != nil && d.Ability.Ref == ref && d.Ability.Option == option {
			return d
		}
	}
	t.Fatalf("no row for %s option %q", ref, option)
	return session.Declaration{}
}

// moveRemaining is the movement her Move row says she has left, in feet.
func moveRemaining(t *testing.T, mgr *session.Manager) int {
	t.Helper()
	for _, d := range panelOf(t, mgr) {
		if d.Verb == session.VerbMove {
			require.NotNil(t, d.Remaining, "a Move row on a turn carries what is left")
			return *d.Remaining
		}
	}
	t.Fatalf("no Move row")
	return 0
}

// activate presses one row.
func activate(t *testing.T, mgr *session.Manager, row session.Declaration) *session.ActivateOutput {
	t.Helper()
	out, err := mgr.Activate(context.Background(), &session.ActivateInput{
		Session: "sess", Member: "alice", DeclarationID: row.ID,
	})
	require.NoError(t, err)
	return out
}

// tableResults is every activation result the skeleton saw: what the table
// is told.
func tableResults(t *testing.T, mgr *session.Manager) []activationResult {
	t.Helper()
	var out []activationResult
	for _, beat := range beatsNamed(storyBeats(t, mgr, "sess", "skeleton"), encounter.BeatActivationResult) {
		out = append(out, resultOf(t, beat))
	}
	return out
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

	row := optionRow(t, mgr, stepOfTheWindRef, stepOfTheWindDisengage)
	require.Equal(t, "Step of the Wind: Disengage", row.Ability.Name)
	require.Nil(t, row.Ability.Giver)
	require.Equal(t, session.SlotBonus, row.Slot)
	require.True(t, row.Available, "with ki and a bonus action: %+v", row.Why)
}

// TestAMonksTwoStepOfTheWindRowsHaveDistinctIDsAndATotalOrder: Dash and
// Disengage are two rows of one ref with two ids, Dash listed before
// Disengage every time the panel is built.
func TestAMonksTwoStepOfTheWindRowsHaveDistinctIDsAndATotalOrder(t *testing.T) {
	mgr, _ := monkFight(t)

	dash := optionRow(t, mgr, stepOfTheWindRef, stepOfTheWindDash)
	disengage := optionRow(t, mgr, stepOfTheWindRef, stepOfTheWindDisengage)
	require.Equal(t, "Step of the Wind: Dash", dash.Ability.Name)
	require.NotEqual(t, dash.ID, disengage.ID)

	for range 3 {
		var order []string
		for _, d := range activations(panelOf(t, mgr)) {
			if d.Ability != nil && d.Ability.Ref == stepOfTheWindRef {
				order = append(order, d.Ability.Option)
			}
		}
		require.Less(t, slices.Index(order, stepOfTheWindDash), slices.Index(order, stepOfTheWindDisengage),
			"Dash before Disengage: %v", order)
	}
}

// TestActivatingStepOfTheWindDisengageSpendsKiAndBonusAndGivesDisengaging:
// one ki and the bonus action are paid at the door, the action is not, she
// holds disengaging, and walking out of the skeleton's reach provokes nothing
// (the same walk without it draws a swing).
func TestActivatingStepOfTheWindDisengageSpendsKiAndBonusAndGivesDisengaging(t *testing.T) {
	mgr, characters := monkFight(t)
	require.Equal(t, 2, ki(t, characters).Current, "precondition: a level 2 monk holds 2 ki")

	activate(t, mgr, optionRow(t, mgr, stepOfTheWindRef, stepOfTheWindDisengage))

	stored := storedSheet(t, characters, "alice")
	require.Equal(t, 1, ki(t, characters).Current, "one ki spent")
	require.Equal(t, 0, stored.ActionEconomy.BonusActionsRemaining, "the bonus action spent")
	require.Equal(t, 1, stored.ActionEconomy.ActionsRemaining, "the action is still hers")
	_, held := status.Find(stored.Statuses, refs.Statuses.Disengaging().ID)
	require.True(t, held, "she is disengaging")

	_, err := mgr.Move(context.Background(), &session.MoveInput{
		Session: "sess", Member: "alice", Path: pathAwayFromSkeleton(),
		DeclarationID: currentMoveID(t, mgr, "sess", "alice"),
	})
	require.NoError(t, err)
	events := storyOf(t, mgr, "alice")
	require.Empty(t, eventsOf(t, events, encounter.BeatWindowOpened, "", ""), "no opportunity window")
	require.Empty(t, eventsOf(t, events, string(encounter.OutcomeStruck), "", ""), "no swing at her")
	require.Empty(t, eventsOf(t, events, string(encounter.OutcomeMissed), "", ""), "no swing at her")
}

// TestActivatingStepOfTheWindDashBanksHerSpeed: one ki and the bonus action
// are paid, her Move row's movement goes from 40 (30 and Unarmored
// Movement's 10, the speed her turn seeds) to 80 feet: a Dash banks its
// payer's speed (rpg-toolkit#3275), her 40, never the sheet's 30, and she
// and the table are told "40 feet of movement".
func TestActivatingStepOfTheWindDashBanksHerSpeed(t *testing.T) {
	mgr, characters := monkFight(t)
	require.Equal(t, 40, moveRemaining(t, mgr), "precondition: her speed, Unarmored Movement's 10 on her 30")

	out := activate(t, mgr, optionRow(t, mgr, stepOfTheWindRef, stepOfTheWindDash))

	require.Equal(t, 1, ki(t, characters).Current, "one ki spent")
	stored := storedSheet(t, characters, "alice")
	require.Equal(t, 0, stored.ActionEconomy.BonusActionsRemaining, "the bonus action spent")
	require.Equal(t, 1, stored.ActionEconomy.ActionsRemaining, "the action is still hers")
	require.Equal(t, 80, moveRemaining(t, mgr), "her speed of 40 banked, not the sheet's 30")
	const monkDash = "40 feet of movement"
	require.Equal(t, monkDash, out.GrantedCapacity)
	require.Contains(t, tableResults(t, mgr), activationResult{
		Actor: "alice", Kind: encounter.ResultCapacityGranted, Target: "alice", Description: monkDash,
	}, "the table is told")
}

// dashWords are the words a Dash is told in for a payer whose speed is 30.
const dashWords = "30 feet of movement"

// TestARoguesCunningActionDashSpendsOnlyTheBonusAction: Dash banks her speed
// for the bonus action and no pool; then Disengage, the other option of the
// same slot, is refused for the spent bonus action.
func TestARoguesCunningActionDashSpendsOnlyTheBonusAction(t *testing.T) {
	mgr, characters := rogueFight(t)
	before := storedSheet(t, characters, "alice").Resources
	require.Equal(t, 30, moveRemaining(t, mgr))

	out := activate(t, mgr, optionRow(t, mgr, cunningActionRef, "dash"))

	stored := storedSheet(t, characters, "alice")
	require.Equal(t, before, stored.Resources, "no pool is spent")
	require.Equal(t, 0, stored.ActionEconomy.BonusActionsRemaining, "the bonus action spent")
	require.Equal(t, 60, moveRemaining(t, mgr))
	require.Equal(t, dashWords, out.GrantedCapacity)

	disengage := optionRow(t, mgr, cunningActionRef, "disengage")
	require.False(t, disengage.Available, "the bonus action is spent")
	_, err := mgr.Activate(context.Background(), &session.ActivateInput{
		Session: "sess", Member: "alice", DeclarationID: disengage.ID,
	})
	require.ErrorIs(t, err, session.ErrStaleDeclaration)
	_, held := status.Find(storedSheet(t, characters, "alice").Statuses, refs.Statuses.Disengaging().ID)
	require.False(t, held)
}

// TestARoguesCunningActionDisengageGivesDisengaging: Disengage spends the
// bonus action and no pool and leaves her disengaging; then Dash is refused.
func TestARoguesCunningActionDisengageGivesDisengaging(t *testing.T) {
	mgr, characters := rogueFight(t)
	before := storedSheet(t, characters, "alice").Resources

	activate(t, mgr, optionRow(t, mgr, cunningActionRef, "disengage"))

	stored := storedSheet(t, characters, "alice")
	require.Equal(t, before, stored.Resources, "no pool is spent")
	require.Equal(t, 0, stored.ActionEconomy.BonusActionsRemaining, "the bonus action spent")
	_, held := status.Find(stored.Statuses, refs.Statuses.Disengaging().ID)
	require.True(t, held, "she is disengaging")

	dash := optionRow(t, mgr, cunningActionRef, "dash")
	require.False(t, dash.Available, "the bonus action is spent")
	_, err := mgr.Activate(context.Background(), &session.ActivateInput{
		Session: "sess", Member: "alice", DeclarationID: dash.ID,
	})
	require.ErrorIs(t, err, session.ErrStaleDeclaration)
	require.Equal(t, 30, moveRemaining(t, mgr), "nothing banked")
}

// TestAStaleOptionIsRefusedNotRedirected: the option row is compiled, then the
// sheet stops describing it (she no longer holds the feature); the old id is
// stale and nothing is spent.
func TestAStaleOptionIsRefusedNotRedirected(t *testing.T) {
	mgr, characters := monkFight(t)
	row := optionRow(t, mgr, stepOfTheWindRef, stepOfTheWindDisengage)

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

// TestAnOptionRowOffATurnIsRefused: on the world clock both of Step of the
// Wind's rows are listed, unavailable, "only in a fight", and the door
// refuses each with nothing spent.
func TestAnOptionRowOffATurnIsRefused(t *testing.T) {
	s := newSurgeScene(t, levelTwoMonk(t), false)
	requireOnlyInAFight(t, s, stepOfTheWindRef, stepOfTheWindDisengage)
	requireOnlyInAFight(t, s, stepOfTheWindRef, stepOfTheWindDash)
}

// TestRowIDsArePinned: the ids of rows Afford builds, as golden values. Rage
// and Action Surge are the ones computed before a row could carry an option;
// the Disengage row's is the one this slice gave it, and it stays across the
// rulebook bump that added Dash. A row whose option did not reach its id
// would get the bare feature's id and fail here.
func TestRowIDsArePinned(t *testing.T) {
	rage := activationFor(t, affordFor(t, ragingBarbarian("alice", 2)).Declarations,
		refs.Features.Rage().String())
	require.Empty(t, rage.Ability.Option)
	require.Equal(t, goldenRageID, rage.ID)

	surge := newSurgeScene(t, levelTwoFighter(t), true).row()
	require.NotNil(t, surge)
	require.Empty(t, surge.Ability.Option)
	require.Equal(t, goldenActionSurgeID, surge.ID)

	mgr, _ := monkFight(t)
	require.Equal(t, goldenDisengageID, optionRow(t, mgr, stepOfTheWindRef, stepOfTheWindDisengage).ID)
}

// The golden ids. Rage's and Action Surge's were read from the session before
// a row could carry an option (origin/main ebbb7b193 with rpg-toolkit#3180
// merged; activationIdentity unchanged from main). The Disengage row's was
// read at rulebooks/dnd5e v0.336.1 and again at v0.337.3, unchanged.
const (
	goldenRageID        = "v2.SnztibiIkle-I6WHFLQobKNv9cYI669de7BFeESL8kQ"
	goldenActionSurgeID = "v2.k3QSaTCjXJzpoVsJwhBikwygcka8yHW2zdX3hVEBY6E"
	goldenDisengageID   = "v2.cIUz5H5yKADb38DgVru1XG49vl3292RCCu1vJHDjEFk"
)
