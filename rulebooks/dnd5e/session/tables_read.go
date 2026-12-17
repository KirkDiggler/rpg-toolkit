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
	// Refused is each table the member sees that was saved before the table changed
	// (its game is not a written game, or it holds a key only an older table wrote), by
	// name: its id and the sentence a player reads. Such a table is not in Tables or
	// Offers, is never migrated and never reset, and does not stop the run's other
	// tables from being read. Its moves refuse it with [ErrTableFromBeforeTheChange].
	Refused []TableRefused `json:",omitempty"`
}

// TableRefused is one table a read left out because it was saved before the table changed.
type TableRefused struct {
	// Table is the table's id, as the site authored it.
	Table string
	// Words is the sentence a player reads: the table is set up again from the site.
	Words string
}

// Tables reads the game tables a member sits at or can see a seat of, as they
// see them; a table they cannot see is not listed.
//
// Returns ErrNilInput, ErrNoMemberID, a member refusal when the asker is not
// in the run, and ErrInvalidSession for a stored table no verb could have made. A
// table saved before the table changed is not returned as an error: it is named in
// [TablesOutput.Refused] and the run's other tables are read.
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
	enc, err := m.loadCurrent(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("tables: %w", err)
	}
	if _, err := enc.View(&encounter.ViewInput{Member: encounter.MemberID(in.Member)}); err != nil {
		return nil, translate(err)
	}
	views := make([]tableplay.View, 0, len(data.Tables))
	var refused []TableRefused
	offers := make(map[string]*TableOffers, len(data.Tables))
	for _, sitting := range data.Tables {
		// A member reads the tables they sit at or can see a seat of, by the
		// encounter's one sight answer; any other table is not listed, old or not.
		if !seesTable(enc, sitting, in.Member) {
			continue
		}
		if fromBeforeTheChange(sitting) {
			refused = append(refused, TableRefused{Table: sitting.Settings.ID, Words: tableFromBeforeWords})

			continue
		}
		view, err := viewWithPurses(enc, data, sitting, in.Member, readHost())
		if err != nil {
			return nil, fmt.Errorf("tables: %w: %v", ErrInvalidSession, err)
		}
		views = append(views, view)
		offers[view.ID] = offersOf(view)
	}
	return &TablesOutput{Tables: views, Offers: offers, Refused: refused}, nil
}

// seesTable is whether the member sits at the table, or is among those who can
// see one of its seats right now ([encounter.Encounter.Witnesses]). A seat that
// is not placed is seen by no one. A table that seats no guard is nowhere in
// particular: every player of the run sees it.
func seesTable(enc *encounter.Encounter, sitting tableplay.SittingData, member string) bool {
	if len(sitting.Settings.Seats) == 0 {
		// A table that seats no guard is seen by every player of the run, from anywhere, and has no reach
		// door (refuseOutOfReachOfTable has no seat to measure from).
		return true
	}
	seats := sittingMembers(sitting)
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
