// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// Leaving a run takes what was held on you with you (rpg-project#542, gate
// ruling on #1983): a player who Exits — or every player, when End closes
// the run — is put through resolution's Depart. Every effect another member's
// concentration held on the leaver comes off it, and that caster's hold drops
// the leaver and carries on for its other targets; a hold the leaver was
// concentrating on itself ends, its effects coming off every remaining
// target. The rules are resolution's; this file loads every sheet the run
// holds, hands them over, saves what came back, and tells every removal on
// the exit (or ended) beat.
//
// Because no member ever leaves a run still holding, or still held by,
// another's concentration, a rest can never meet a departed target: a hold
// naming a member the run does not hold is an invariant the run broke
// (ErrInvalidSession), not a bad sheet.

// departure is what a run's leavers took with them: every removal, by the
// member it came off, the concentrations their leaving ended, and the sheets
// it changed — not yet saved: the caller saves them only after the encounter
// has accepted the exit or the ending, so a refused one writes nothing.
type departure struct {
	removedFrom map[string][]encounter.ActivationResult
	breaks      []encounter.ConcentrationBreak
	changed     *pendingSheets
	// emptied is every place the leaving left holding nothing: its area
	// ends once the exit is accepted ([departure.closePlaces]).
	emptied []areaEnd
	// told is every status a leaving's step gave (a frenzy's exhaustion as
	// it ends with its leaver) and every step a sheet refused, told while
	// the leavers are still members to be told ([departure.tell]).
	told restTold
}

// tell tells what the departure's steps gave and refused ([restTold]). It
// runs before the encounter takes the leavers off the board: once gone, a
// leaver is no member to tell, so a giving is told just ahead of the leave
// that carries the ending which gave it.
//
// Errors: [restTold.tell]'s.
func (d *departure) tell(scope *writeScope) error {
	return d.told.tell(scope.enc)
}

// closePlaces ends the sight areas the departure leaves standing, as
// [closeBrokenAreas] does for a rest: those a leaver's broken concentration
// opened under the caster's id, and those of every place whose ending
// emptied it, under the place's id ([closePlaceAreas]). Called after the
// encounter accepted the exit, which tells who stood in each.
func (d *departure) closePlaces(scope *writeScope) error {
	sources := make([]areaEnd, 0, len(d.breaks)+len(d.emptied))
	for _, broken := range d.breaks {
		sources = append(sources, areaEnd{source: string(broken.Caster)})
	}
	return closePlaceAreas(scope, append(sources, d.emptied...))
}

// save writes every sheet the departure changed, in the order each was first
// changed. Called after the encounter accepted the exit or the ending.
func (d *departure) save(ctx context.Context, sheets sheetStore) error {
	for _, record := range d.changed.ordered() {
		if err := sheets.save(ctx, record); err != nil {
			return err
		}
	}
	return nil
}

// all is every removal the departure made, ordered by the id of the member
// each came off (the order given), then in rulebook order.
func (d *departure) all(order []string) []encounter.ActivationResult {
	var out []encounter.ActivationResult
	for _, member := range order {
		out = append(out, d.removedFrom[member]...)
	}
	return out
}

// depart resolves the departure of each leaver, in id order, over every
// other sheet the run holds as it stands after the earlier leavers left. It
// writes nothing: the changed sheets ride the answer ([departure.save]). A leaver who is not a
// player held nothing a character sheet can answer for and is passed over.
//
// A player with no sheet is refused (the store's own error): Exit and End
// are write verbs, and a write verb stages every seated player when it
// opens and refuses an absent one before it gets here. A seated monster
// with no stat block is passed over and named to the courier ([reachOf]);
// a reach through it is let go of and told to the host's log
// ([Manager.logReachDropped]). Returns ErrInvalidSession for a hold whose
// caster the run does not hold or for a holder not handed in
// ([holderNotHandedIn]), or ErrBadCharacter for a sheet resolution cannot
// attach.
func (m *Manager) depart(ctx context.Context, scope *writeScope, leavers []string) (*departure, error) {
	ordered := append([]string(nil), leavers...)
	sort.Strings(ordered)

	sheets := m.sheetsFor(scope)
	pending := &pendingSheets{}
	out := &departure{removedFrom: map[string][]encounter.ActivationResult{}, changed: pending}
	for _, leaver := range ordered {
		if scope.standing.kinds[leaver] != encounter.KindPlayer {
			continue
		}
		record, err := pending.load(ctx, sheets, "leaver", leaver)
		if err != nil {
			return nil, err
		}
		others, passed, err := m.othersPassing(ctx, scope, sheets, pending, leaver)
		if err != nil {
			return nil, err
		}
		game, err := scope.game()
		if err != nil {
			return nil, err
		}
		// WHO EXIT AND END PASSED OVER is named to the courier ([reachOf]): a
		// reach through one of them is let go of and told to the host's log,
		// never silently ([Manager.logReachDropped]).
		places := placesOf(scope.data)
		left, err := resolution.Depart(ctx, &resolution.DepartInput{Character: record, Others: others, Game: game,
			Places: places, NotHandedIn: reachOf(holdersOf(record, others, places), passed)})
		if err != nil {
			return nil, translateDepart(leaver, err)
		}
		m.logReachDropped("depart", left.ReachDropped)
		if left == nil || left.Character == nil {
			return nil, fmt.Errorf("leaver %q: depart returned no character data: %w", leaver, ErrBadCharacter)
		}
		// A PLACE THE LEAVING CHANGED is stored on the session (saved only if
		// the verb commits), and one whose ending emptied it closes its area
		// once the exit is accepted (rpg-project#1932).
		scope.landPlaces(left.DirtyPlaces)
		out.emptied = append(out.emptied, endedPlaces(left.PlacesEnded, left.DirtyPlaces)...)

		if leaverChanged(leaver, left) {
			pending.hold(left.Character)
		}
		for _, dirty := range left.DirtyCharacters {
			if dirty != nil {
				pending.hold(dirty)
			}
		}
		for _, dirty := range left.DirtyMonsters {
			if dirty != nil {
				if err := scope.replaceMonsterSheet(dirty); err != nil {
					return nil, fmt.Errorf("leaver %q: %w", leaver, err)
				}
			}
		}

		out.told.add(left.Given, left.Refused)
		for _, removed := range left.Ended {
			out.add(removed)
		}
		for _, broken := range left.ConcentrationBreaks {
			for _, removed := range broken.Removed {
				out.add(removed)
			}
		}
		out.breaks = append(out.breaks, breaksWithoutBookkeeping(left.ConcentrationBreaks)...)
	}

	return out, nil
}

// leaverChanged reports whether a departure changed the leaver's own sheet:
// something came off them, or a hold they were concentrating on ended. A
// leaver nothing held and holding nothing is not written.
func leaverChanged(leaver string, left *resolution.DepartOutput) bool {
	for _, given := range left.Given {
		if given.RecipientID == leaver {
			return true
		}
	}
	for _, removed := range left.Ended {
		if removed.Address != nil && string(removed.Address.MemberID) == leaver {
			return true
		}
	}
	for _, broken := range left.ConcentrationBreaks {
		if string(broken.Caster) == leaver {
			return true
		}
		// A hold that ended because the leaver was its last target takes its
		// effects off the leaver too, and says so only here (resolution's
		// Ended leaves out what a break accounts for).
		for _, removed := range broken.Removed {
			if removed.Address != nil && string(removed.Address.MemberID) == leaver {
				return true
			}
		}
	}
	return false
}

// add files one removal under the member it came off.
func (d *departure) add(removed encounter.ActivationResult) {
	if bookkeepingRecord(removed) {
		return // a bookkeeping record is no status ending on its holder
	}
	member := ""
	if removed.Address != nil {
		member = string(removed.Address.MemberID)
	}
	d.removedFrom[member] = append(d.removedFrom[member], removed)
}

// members is every member something came off, in id order.
func (d *departure) members() []string {
	out := make([]string, 0, len(d.removedFrom))
	for member := range d.removedFrom {
		out = append(out, member)
	}
	sort.Strings(out)
	return out
}

// translateDepart names a departure's refusal in this package's words: a
// hold whose caster the run does not hold is the run's fault
// (ErrInvalidSession); a sheet resolution cannot attach is ErrBadCharacter.
func translateDepart(leaver string, err error) error {
	if invalid := holderNotHandedIn(err); invalid != nil {
		return fmt.Errorf("leaver %q: %w", leaver, invalid)
	}
	if errors.Is(err, resolution.ErrBadParticipant) {
		return fmt.Errorf("leaver %q: %w: %v", leaver, ErrInvalidSession, err)
	}
	translated := translateResolution(err)
	if translated == err {
		return fmt.Errorf("leaver %q: %w: %v", leaver, ErrBadCharacter, err)
	}
	return translated
}
