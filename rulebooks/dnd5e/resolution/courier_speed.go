// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// courier_speed.go is speed on the statuses path, armor class's twin
// (courier_armor.go): the sheet's own speed, from
// [character.Character.GetSpeed], with what the holder's statuses answer to
// the [status.Speed] question folded on top by [status.SpeedOf]. Nothing is
// published and nothing is heard: speed is a question, asked, and asking
// changes nothing (rpg-project#2072).

// speed is character holder's speed now, with its breakdown: the race's
// speed first, then each status's addition, then each scale, in
// [status.SpeedOf]'s order. Exhaustion halves it at level 2 and takes it to
// 0 at level 5; a monk's Unarmored Movement adds its feet while she wears
// no armor and holds no shield.
//
// The question carries armored and shield and the holder's own numbers
// ([statusSpeedEvent]), the facts the rulebook lets a speed depend on. It
// is strict, as armor class is: an answer the holder cannot give fails the
// read rather than leaving a status out, so a caller banking a turn's
// movement fails closed instead of banking the wrong feet.
//
// Errors: a holder that is not a character in the cast
// ([ErrBadParticipant]); [ErrStatusCannotAnswer]; a number a status names
// that the holder does not have, or an answer no speed can be
// ([ErrBadStep]).
func (p *Participants) speed(holder string) (*status.SpeedRead, error) {
	sheet, ok := p.Character(holder)
	if !ok {
		return nil, fmt.Errorf("%w: %q is not a character in the cast, so it has no speed here", ErrBadParticipant, holder)
	}
	said, err := p.courier.ask(courierEvent{Holder: holder, Event: statusSpeedEvent(p, holder)})
	if err != nil {
		return nil, err
	}
	in := &status.SpeedInput{Base: sheet.GetSpeed(), Said: make([]status.SpeedSaid, 0, len(said))}
	for _, s := range said {
		in.Said = append(in.Said, status.SpeedSaid{Status: s.Status, Title: s.Title, Do: s.Do})
	}
	read, err := status.SpeedOf(in)
	if err != nil {
		return nil, fmt.Errorf("%w: %s's speed: %w", ErrBadStep, holder, err)
	}
	return read, nil
}

// statusSpeedEvent is the [status.Speed] question as holder hears it:
// armored and shield ([statusArmored], [statusShield]), and the holder's
// own numbers.
func statusSpeedEvent(cast *Participants, holder string) generic.Event {
	facts := generic.Facts{}
	statusArmored(facts, cast, holder)
	statusShield(facts, cast, holder)
	return generic.Event{Subject: status.Speed, Facts: facts, Numbers: statusHolderNumbers(cast, holder)}
}
