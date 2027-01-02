package session_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/internal/notinplay"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// flurry_row_test.go is the flurry strike, the capacity table's fourth row
// (rpg-toolkit#3239), through the one loop over the rulebook's attack
// capacities: no session code names it. Flurry of Blows is not in play
// (features.NotInPlay, rpg-project#2060), so in production nothing banks a
// flurry strike and no row appears; behind the rulebook's test-only
// unlisting, the press banks them and the loop offers the row.

var flurryRef = refs.Features.FlurryOfBlows().String()

// tookTheAttackAction is the level-2 monk's unarmed Attack action against
// the skeleton, which banks her Martial Arts bonus attack.
func tookTheAttackAction(t *testing.T, mgr *session.Manager) {
	t.Helper()
	main := attackDeclarationForSlot(t, panelOf(t, mgr), session.SlotAction)
	_, err := mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: "skeleton", DeclarationID: main.ID,
	})
	require.NoError(t, err)
}

// flurryStrikeRows is her Attack rows that spend no slot: the flurry strike's
// price is one banked strike, its bonus action paid at the press.
func flurryStrikeRows(t *testing.T, mgr *session.Manager) []session.Declaration {
	t.Helper()
	var rows []session.Declaration
	for _, d := range panelOf(t, mgr) {
		if d.Verb == session.VerbAttack && d.Slot == session.SlotNone {
			rows = append(rows, d)
		}
	}
	return rows
}

// TestAMonkIsNeverOfferedAFlurryRowAndHerPressIsRefusedInItsWords: in
// production, a level-2 monk who took the Attack action has no flurry strike
// row; her Flurry of Blows row is listed, unavailable, in the rulebook's
// words; and pressing it is refused in those words with nothing spent: no
// ki, no bonus action, nothing banked.
func TestAMonkIsNeverOfferedAFlurryRowAndHerPressIsRefusedInItsWords(t *testing.T) {
	mgr, characters := monkFight(t)
	tookTheAttackAction(t, mgr)
	require.Empty(t, flurryStrikeRows(t, mgr), "nothing banks a flurry strike")

	var row *session.Declaration
	for _, d := range activations(panelOf(t, mgr)) {
		if d.Ability != nil && d.Ability.Ref == flurryRef {
			row = &d
		}
	}
	require.NotNil(t, row, "her Flurry of Blows row is listed")
	require.False(t, row.Available)
	require.NotNil(t, row.Why)
	words := "Flurry of Blows is not yet implemented, so using it spends nothing"
	require.Equal(t, words, row.Why.Text, "in the rulebook's words")

	before := *storedSheet(t, characters, "alice").ActionEconomy
	kiBefore := ki(t, characters)
	_, err := mgr.Activate(context.Background(), &session.ActivateInput{
		Session: "sess", Member: "alice", DeclarationID: row.ID,
	})
	var refused *session.CannotActivateError
	require.True(t, errors.As(err, &refused), "refused, not stale: %v", err)
	require.Equal(t, words+".", err.Error(), "the press is refused in its words")

	after := storedSheet(t, characters, "alice")
	require.Equal(t, kiBefore, ki(t, characters), "no ki spent")
	require.Equal(t, before.BonusActionsRemaining, after.ActionEconomy.BonusActionsRemaining, "no bonus action spent")
	require.Zero(t, after.ActionEconomy.Granted[character.GrantedFlurryStrikes], "nothing banked")
	require.Empty(t, flurryStrikeRows(t, mgr))
}

// TestAMonkWhoPressedFlurryIsOfferedTheFlurryRow: behind the rulebook's
// test-only unlisting (internal/notinplay.Unlist), a level-2 monk who took
// the Attack action presses Flurry of Blows through the Activate door: one
// ki and her bonus action are paid and two flurry strikes are banked, and
// the one loop over the capacity table offers the flurry strike row: the
// unarmed strike, no slot (the bonus action is spent and it is still
// available), priced in banked strikes alone. The OFFER only: making the
// strike is the next pin pair's (resolution does not set the spends fact on
// it yet).
func TestAMonkWhoPressedFlurryIsOfferedTheFlurryRow(t *testing.T) {
	t.Cleanup(notinplay.Unlist(refs.Features.FlurryOfBlows().ID))
	mgr, characters := monkFight(t)
	tookTheAttackAction(t, mgr)
	require.Empty(t, flurryStrikeRows(t, mgr), "nothing banked before the press")

	var row *session.Declaration
	for _, d := range activations(panelOf(t, mgr)) {
		if d.Ability != nil && d.Ability.Ref == flurryRef {
			row = &d
		}
	}
	require.NotNil(t, row, "her Flurry of Blows row is listed")
	require.True(t, row.Available, "unlisted, the press is hers after the Attack action: %+v", row.Why)
	activate(t, mgr, *row)

	stored := storedSheet(t, characters, "alice")
	require.Equal(t, 1, ki(t, characters).Current, "one ki spent")
	require.Zero(t, stored.ActionEconomy.BonusActionsRemaining, "the bonus action spent")
	require.Equal(t, 2, stored.ActionEconomy.Granted[character.GrantedFlurryStrikes], "two flurry strikes banked")

	rows := flurryStrikeRows(t, mgr)
	require.Len(t, rows, 1, "one flurry strike row")
	require.True(t, rows[0].Available, "priced in banked strikes, not the spent bonus action")
	require.NotNil(t, rows[0].Attack)
	require.Equal(t, "dnd5e:weapons:unarmed-strike", rows[0].Attack.Ref)
	require.NotEmpty(t, rows[0].Candidates, "the skeleton beside her")
}
