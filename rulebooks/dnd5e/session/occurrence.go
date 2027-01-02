// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// givingApplicationID is the application a giving of statusID to member by
// giver is asked under (rpg-project#2000).
//
// For most statuses it is [statusApplicationID], one per giver: the same
// giver giving again gives under the same link, and the status's Again
// decides what that repeat does. A status whose Again is
// [effects.Deepen] (exhaustion) is different. A second dose from the same
// giver is a new giving that deepens the held copy, so each giving of it is
// its own occurrence:
//
//	status:<session>:<status>:<member>:<giver>|occurrence:<act>[/<window>]/<n>
//
// Here <act> is the open act's id, the wire act id a cast's application is
// formed from too, and never the record's sequence (R30 keeps that off the
// wire). <window> is the window whose answer reopened the act, so a giving in
// the reopened act cannot be named as one made before the pause. <n> counts
// this verb's givings under the per-giver id, from 1.
//
// The id does NOT tell a retry from a repeat. The rules deepen again under
// an id that already deepened; the only id they answer AlreadyHeld is the
// held copy's own link. So a request sent twice is two doses, unless the
// verb's own freshness token refuses the second (rpg-project#2047: an
// idempotency key on every mutating command is the primitive that closes
// this).
//
// Errors: [status.Game.AgainOf]'s, and [ErrInvalidSession] for a deepening
// giving with no open act.
func (s *writeScope) givingApplicationID(
	game *status.Game, statusID string, member encounter.MemberID, giver string,
) (string, error) {
	perGiver := statusApplicationID(s.session, statusID, member, giver)
	if game == nil {
		// No game while statuses are not live ([writeScope.game]): there is
		// no Again to read, so the giving is refused, never guessed.
		return "", fmt.Errorf("%w: no game to read the again of %q", ErrInvalidSession, statusID)
	}
	again, err := game.AgainOf(statusID)
	if err != nil {
		return "", err
	}
	if again != effects.Deepen {
		return perGiver, nil
	}
	act := s.enc.CurrentAct()
	if act == "" {
		return "", fmt.Errorf("%w: no open act to name the giving of %q", ErrInvalidSession, statusID)
	}
	if s.reopenedBy != "" {
		act += "/" + s.reopenedBy
	}
	if s.occurrences == nil {
		s.occurrences = map[string]int{}
	}
	s.occurrences[perGiver]++
	return fmt.Sprintf("%s|occurrence:%s/%d", perGiver, act, s.occurrences[perGiver]), nil
}
