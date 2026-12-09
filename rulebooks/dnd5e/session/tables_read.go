package session

import (
	"context"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// TablesInput is the input to Manager.Tables.
type TablesInput struct {
	// Session is the run.
	Session string
	// Member is the member asking; they must be in the run. THE HOST MUST BIND
	// Member TO THE AUTHENTICATED CALLER: it decides whose cup is visible, so
	// a Member that was not bound would show one seat another's faces.
	Member string
}

// TablesOutput is the result of Manager.Tables.
type TablesOutput struct {
	// Tables is every table of the run the member sees, in the order the site
	// authored them, each as the member sees it.
	Tables []tableplay.View
	// Offers is the member's own moves at each table listed, by the table's id
	// (the View's ID): see [TableOffers] for what a missing key, nil and empty
	// each say. A table listed in Tables has a key here. Not in the JSON form,
	// for the reason [TableMoveOutput.Offers] is not.
	Offers map[string]*TableOffers `json:"-"`
}

// Tables reads the game tables a member sits at or can see a seat of, as they
// see them; a table they cannot see is not listed.
//
// Returns ErrNilInput, ErrNoMemberID, a member refusal when the asker is not
// in the run, ErrTableFromBeforeTheChange for a table saved before the table
// changed (never migrated; the rest of the run works), and ErrInvalidSession for
// a stored table no verb could have made.
func (m *Manager) Tables(ctx context.Context, in *TablesInput) (*TablesOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("tables: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" {
		return nil, fmt.Errorf("tables: %w", ErrNoMemberID)
	}
	data, err := m.loadSessionData(ctx, in.Session)
	if err != nil {
		return nil, fmt.Errorf("tables: %w", err)
	}
	enc, err := m.loadWorld(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("tables: %w", err)
	}
	if _, err := enc.View(&encounter.ViewInput{Member: encounter.MemberID(in.Member)}); err != nil {
		return nil, translate(err)
	}
	views := make([]tableplay.View, 0, len(data.Tables))
	offers := make(map[string]*TableOffers, len(data.Tables))
	for _, sitting := range data.Tables {
		// A member reads the tables they sit at or can see a seat of, by the
		// encounter's one sight answer; any other table is not listed, old or not.
		if !seesTable(enc, sittingMembers(sitting), in.Member) {
			continue
		}
		if fromBeforeTheChange(sitting) {
			return nil, fmt.Errorf("tables: %w", tableRefusal(ErrTableFromBeforeTheChange, tableFromBeforeWords))
		}
		view, err := viewWithPurses(enc, data, sitting, in.Member, readHost())
		if err != nil {
			return nil, fmt.Errorf("tables: %w: %v", ErrInvalidSession, err)
		}
		views = append(views, view)
		offers[view.ID] = offersOf(view)
	}
	return &TablesOutput{Tables: views, Offers: offers}, nil
}

// seesTable is whether the member sits at the table, or is among those who can
// see one of its seats right now ([encounter.Encounter.Witnesses]). A seat that
// is not placed is seen by no one.
func seesTable(enc *encounter.Encounter, seats []string, member string) bool {
	if slices.Contains(seats, member) {
		return true
	}
	for _, seat := range seats {
		witnesses, err := enc.Witnesses(encounter.MemberID(seat))
		if err != nil {
			continue
		}
		if slices.Contains(witnesses, encounter.MemberID(member)) {
			return true
		}
	}

	return false
}

// sittingMembers is every seat at a sitting, guards and players, read from the
// sitting itself so that a table in an old shape (which ViewFor refuses) can
// still be asked whether a member sees it.
func sittingMembers(sitting tableplay.SittingData) []string {
	out := make([]string, 0, len(sitting.Settings.Seats)+len(sitting.Seats))
	for _, seat := range sitting.Settings.Seats {
		out = append(out, seat.Member)
	}
	for _, seat := range sitting.Seats {
		out = append(out, string(seat))
	}

	return out
}
