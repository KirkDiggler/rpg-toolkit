// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// tableStatuses is the session's side of a status a game gives: the table's
// Statuses seam, over the one road every status the session gives takes
// ([Manager.giveStatusGroup]), the third caller beside a line and a creature's
// machine. A table never holds the status: it names one, the site declares it,
// and the status lands on the member's sheet through the effect machine and
// lasts until its own end (ruling 34, rpg-project#851).
//
// A GIVE IS PROVISIONAL UNTIL THE VERB RETURNS, as the table's Door is. giveStatusGroup
// writes the sheet and the record as it lands, so Give only ASKS: the status must be
// one the site declares, and the rules must take it for the member (the ask half
// every road shares, [Manager.askStatus]). What was asked is kept, and
// [tableStatuses.apply] gives it only once the verb has returned nil and its own
// sheets are saved; a verb that ends in an error drops it, so nothing is given.
//
// WHAT A REFUSAL SAYS IS FIXED. The table copies the error's text into a
// record-only step, so every refusal here is a sentence of ours naming the status
// and a plain reason, never a store or driver fault or a chain of rules
// errors. A kept giving refused for want of a giver sheet gets its own label.
type tableStatuses struct {
	m     *Manager
	scope *writeScope
	// table is the sitting the statuses are given for: the source a status
	// names, as a prop's id is for a thing done.
	table string
	// taken is what the verb asked and the rules accepted, in order, until the
	// host gives it.
	taken []encounter.GrantedStatus
	// fault is a failure of the verb itself the giver met: a context that
	// ended, or a status the rules cannot give at all ([tableStatuses.give]).
	// The table treats any error from Give as a refusal and goes on, so the
	// giver keeps it, and the host fails the verb on it ([tableStatuses.failure]).
	fault error
}

// The fixed reasons a table's give is refused for.
const (
	reasonNotDeclared = "it is not a status this place gives"
	reasonNotTaken    = "the rules would not give it to this creature"
	reasonHeld        = "the creature already holds it"
	reasonNoKeeper    = "The table has no sheet to keep this status on."
)

// refusedStatus is a give the host declined: a plain reason and nothing else.
// The table writes it after the words that name the status ("the host did not
// give the status \"x\": <reason>"), so it names it no second time.
type refusedStatus struct{ reason string }

func (r refusedStatus) Error() string { return r.reason }

// giveOutcome is what a give came to.
type giveOutcome int

const (
	// giveKept: the rules take it, and it is kept to be given when the verb returns.
	giveKept giveOutcome = iota
	// giveNothingApplied: the host makes the change and it applies nothing (the
	// creature already holds the status, or the rules decline it for him). No
	// refusal, no fault.
	giveNothingApplied
	// giveRefused: this place cannot carry the request at all.
	giveRefused
)

// give asks for the status the game names for a member and keeps it to give. The
// status must be one the site declares (giveRefused otherwise, in a fixed reason);
// a creature that already holds it, or whom the rules decline it for, is
// giveNothingApplied; an error is a FAULT (a context that ended, the session's own
// read of a sheet failing), never a refusal, and the table hands it back.
//
// A STATUS THE RULES CANNOT GIVE AT ALL (its world entry broken or gone,
// [ErrUnknownContent]) is a fault too, never a quiet refusal: the world's list
// is live, so an entry can break after launch, and the drink that would give it
// must fail loudly in the rules' own words with nothing spent, as a line's
// giving does (rpg-project#1932). The giver keeps it and the host fails the verb
// on it before anything is written ([tableStatuses.failure]).
func (s *tableStatuses) give(ctx context.Context, in *giveAsk) (giveOutcome, string, error) {
	// A CONTEXT THAT ENDED IS A FAILURE OF THE VERB: the giver keeps it and the host
	// fails the verb on it (rpg-toolkit#2898), whatever the table does with a fault.
	if err := ctx.Err(); err != nil {
		s.fault = err

		return giveKept, "", err
	}
	grant, declared := s.declared(in.Status)
	if !declared {
		return giveRefused, reasonNotDeclared, nil
	}
	given := encounter.GrantedStatus{Member: encounter.MemberID(in.Member), Grant: grant}
	roster, err := s.scope.enc.Members()
	if err != nil {
		return giveKept, "", translate(err)
	}
	asked, refusal, err := s.m.askStatus(ctx, s.scope, s.table, roster, given, statusFromTable, status.OriginOfTable(s.table))
	_, noKeeper := errors.AsType[missingStatusKeeperSheet](refusal)
	switch {
	case err != nil:
		return giveKept, "", err
	case errors.Is(refusal, ErrUnknownContent):
		s.fault = refusal

		return giveKept, "", refusal
	case noKeeper:
		return giveRefused, reasonNoKeeper, nil
	case refusal != nil:
		return giveNothingApplied, reasonNotTaken, nil
	case !asked.given():
		return giveNothingApplied, reasonHeld, nil
	}
	s.taken = append(s.taken, given)

	return giveKept, "", nil
}

// Give is [tableStatuses.give] as an error: a refusal is a refusedStatus (its
// reason alone), a fault is the error itself, and anything else is nil.
func (s *tableStatuses) Give(ctx context.Context, in *giveAsk) error {
	outcome, reason, err := s.give(ctx, in)
	switch {
	case err != nil:
		return err
	case outcome == giveRefused:
		return refusedStatus{reason}
	}

	return nil
}

// failure is what ended the verb for the giver, if anything did: nil for a
// verb that ran its course. Nil-safe.
func (s *tableStatuses) failure() error {
	if s == nil {
		return nil
	}

	return s.fault
}

// declared is the status a table may give under that name: one the verb's
// game has (the rulebook's or the world list's, where a site's listed
// statuses are registered at launch), with no time of its own (a status
// given by a game lasts until its own end) and no receiver (the member is
// the game's). A grant carries the id alone; the game owns the words. A game
// that cannot be built declares nothing.
func (s *tableStatuses) declared(name string) (encounter.StatusGrant, bool) {
	game, err := s.scope.game()
	if err != nil || game == nil || !game.Has(name) {
		return encounter.StatusGrant{}, false
	}
	return encounter.StatusGrant{ID: name}, true
}

// apply gives what the verb asked, once it has returned nil, each as a line's
// status is given: all or nothing for the member, on the sheet the store holds.
// A nil giver, or one that took nothing, gives nothing.
func (s *tableStatuses) apply(ctx context.Context) error {
	if s == nil {
		return nil
	}
	taken := s.taken
	s.taken = nil
	for _, given := range taken {
		if _, err := s.m.giveStatusGroup(ctx, s.scope, s.table, []encounter.GrantedStatus{given}, statusFromTable,
			status.OriginOfTable(s.table)); err != nil {
			return fmt.Errorf("the table's status %q for %q: %w", given.Grant.ID, given.Member, err)
		}
	}

	return nil
}

// tableSeams is every seam one table verb is handed, built once for the verb's
// scope: the dice, the check seam, the teller, the coin door and the status
// giver. A verb that plays guards takes all of them.
type tableSeams struct {
	dice     *diceSeam
	checker  *tableChecker
	teller   tableTeller
	door     *tableDoor
	statuses *tableStatuses
	// host is the one Host every verb and every view of this scope is handed.
	host tableplay.Host
}

// tableSeamsFor builds the seams of one verb on one table.
func (m *Manager) tableSeamsFor(scope *writeScope, sheets sheetStore, held *pendingSheets, table string) *tableSeams {
	dice := &diceSeam{roller: m.dice}

	checker := m.newTableChecker(scope, sheets, held, dice)
	door := &tableDoor{scope: scope, sheets: sheets, held: held,
		others: func(ctx context.Context, payer string) ([]resolution.Participant, error) {
			return m.othersOf(ctx, scope, sheets, held, payer)
		}}
	statuses := &tableStatuses{m: m, scope: scope, table: table}

	return &tableSeams{
		dice: dice,
		// THE CHECKER every verb that plays guards on takes: a guard's answer
		// watches or turns needs it (refused up front otherwise), and a guard's
		// watch or turn is rolled through it, as a player's is.
		checker: checker,
		// THE TELLER: each guard seat is told what a player in his seat would be
		// told, through his own machine (table_teller.go).
		teller: tableTeller{enc: scope.enc, dice: dice},
		// THE DOOR every verb takes: coin is paid at it, from the sheets this verb
		// holds, and lands only when the verb returns nil (table_door.go).
		door:     door,
		statuses: statuses,
		// THE HOST is the one object over all three.
		host: newTableHost(checker, door, statuses),
	}
}
