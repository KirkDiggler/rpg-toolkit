// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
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
// and a plain reason, never the words a store, a driver or the rules' own
// refusal carried.
type tableStatuses struct {
	m     *Manager
	scope *writeScope
	// table is the sitting the statuses are given for: the source a status
	// names, as a prop's id is for a thing done.
	table string
	// taken is what the verb asked and the rules accepted, in order, until the
	// host gives it.
	taken []encounter.GrantedStatus
	// fault is a failure of the verb itself the giver met: a context that ended.
	// The table treats any error from Give as a refusal and goes on, so the
	// giver keeps it, and the host fails the verb on it ([tableStatuses.failure]).
	fault error
}

// The fixed reasons a table's give is refused for.
const (
	reasonNotDeclared = "it is not a status this place gives"
	reasonNotReadable = "its definition is not one the rules accept"
	reasonNotTaken    = "the rules would not give it to this creature just now"
	reasonNotNow      = "it could not be given just now"
)

// refusedStatus is a give the host declined: a plain reason and nothing else.
// The table writes it after the words that name the status ("the host did not
// give the status \"x\": <reason>"), so it names it no second time.
type refusedStatus struct{ reason string }

func (r refusedStatus) Error() string { return r.reason }

// Give asks for the status the game names for a member, and keeps it to give.
// The status must be one the site declares (one a line or a creature's state of
// the site can give), and the rules must take it for the member now.
func (s *tableStatuses) Give(ctx context.Context, in *giveAsk) error {
	// A CONTEXT THAT ENDED IS A FAILURE OF THE VERB, never a refusal of the status
	// ("could not be given just now" would leave the failed save standing on a
	// move the host then cannot finish). The table treats every error from Give as
	// a refusal, so the giver keeps this one and the host fails the verb on it.
	if err := ctx.Err(); err != nil {
		s.fault = err

		return err
	}
	grant, declared := s.declared(in.Status)
	if !declared {
		return refusedStatus{reasonNotDeclared}
	}
	given := encounter.GrantedStatus{Member: encounter.MemberID(in.Member), Grant: grant}
	roster, err := s.scope.enc.Members()
	if err != nil {
		return refusedStatus{reasonNotNow}
	}
	_, refusal, err := s.m.askStatus(ctx, s.scope, s.table, roster, given)
	switch {
	case err != nil:
		return refusedStatus{reasonNotNow}
	case errors.Is(refusal, ErrUnknownContent):
		return refusedStatus{reasonNotReadable}
	case refusal != nil:
		return refusedStatus{reasonNotTaken}
	}
	s.taken = append(s.taken, given)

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

// declared is the status a site declares under that name: the grant of the one
// any line, thing or creature state of the run's world gives, read from the
// encounter the verb works on, with no time of its own (a status given by a
// game lasts until its own end) and no receiver (the member is the game's).
func (s *tableStatuses) declared(name string) (encounter.StatusGrant, bool) {
	var found encounter.StatusGrant
	var ok bool
	walkValue(reflect.ValueOf(s.scope.enc.ToData()), reflect.TypeOf(encounter.StatusGrant{}), func(v reflect.Value) {
		if grant := v.Interface().(encounter.StatusGrant); !ok && grant.ID == name {
			found, ok = grant, true
		}
	})
	if ok {
		found.Until, found.To = nil, ""
	}

	return found, ok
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
		if _, err := s.m.giveStatusGroup(ctx, s.scope, s.table, []encounter.GrantedStatus{given}, false); err != nil {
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
			return m.othersOf(ctx, scope, sheets, held, payer, true)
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
