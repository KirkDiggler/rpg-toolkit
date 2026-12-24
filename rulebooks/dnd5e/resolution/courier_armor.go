// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// courier_armor.go is armor class without the chain (courier plan, B): the
// sheet's own armor class, from [character.Character.SheetAC] or
// [monster.Monster.SheetAC], with what the holder's statuses answer to the
// [status.ArmorClass] question on top. Nothing is published and nothing is
// heard: armor class is a question, asked, and asking changes nothing.

// armorClass is holder's armor class on the statuses path: the sheet's own
// breakdown, then one [combat.ACSourceCondition] component per status that
// moved it, sourced to [status.RefOf] the status's id, so
// [character.ACNote] names each one. A [status.Base] that beats the sheet's
// own number is one component worth the difference; each untyped
// [status.Bonus] is one component worth its amount (a Subtract bonus is
// negative). The total is [status.ArmorClassOf] over the same answers.
//
// The question carries armored (left out for a monster, whose stat block
// names a number, not what it wears) and shield, and the holder's own
// numbers ([statusArmorClassEvent]). A status whose when reads a fact the
// question leaves out refuses the read: unarmored defense or defense held
// by a monster is [ErrStatusCannotAnswer], naming the monster and the
// status, never "no".
//
// A holder that holds nothing, or a cast with no courier, has the sheet's
// own armor class. Bonus dice on armor class are not rolled: no status
// writes them, and [status.ArmorClassOf] reads only amounts.
//
// Errors: a holder that is not in the cast ([ErrBadParticipant]);
// [ErrStatusCannotAnswer]; a number a status names that the holder does not
// have ([ErrBadStep]).
func (p *Participants) armorClass(holder string) (*combat.ACBreakdown, error) {
	var sheet *combat.ACBreakdown
	if c, ok := p.Character(holder); ok {
		sheet = c.SheetAC()
	} else if m, ok := p.Monster(holder); ok {
		sheet = m.SheetAC()
	} else {
		return nil, fmt.Errorf("%w: %q is not in the cast, so it has no armor class", ErrBadParticipant, holder)
	}
	said, err := p.courier.ask(courierEvent{Holder: holder, Event: statusArmorClassEvent(p, holder)})
	if err != nil {
		return nil, err
	}
	dos := make([]status.Do, 0, len(said))
	for _, s := range said {
		dos = append(dos, s.Do)
	}
	numbers := statusHolderNumbers(p, holder)
	total, err := status.ArmorClassOf(sheet.Total, dos, numbers)
	if err != nil {
		return nil, fmt.Errorf("%w: %s's armor class: %w", ErrBadStep, holder, err)
	}

	out := &combat.ACBreakdown{}
	for _, c := range sheet.Components {
		out.AddComponent(c)
	}
	if won, by, ok := winningBase(said, numbers, sheet.Total); ok {
		out.AddComponent(combat.ACComponent{Type: combat.ACSourceCondition, Source: status.RefOf(by), Value: won - sheet.Total})
	}
	for _, s := range said {
		b, ok := s.Do.(status.Bonus)
		if !ok || b.Type != "" {
			continue
		}
		if n := status.Tally([]status.Bonus{b}).Amount; n != 0 {
			out.AddComponent(combat.ACComponent{Type: combat.ACSourceCondition, Source: status.RefOf(s.Status), Value: n})
		}
	}
	if out.Total != total {
		return nil, fmt.Errorf("%w: %s's armor class breakdown comes to %d, not %d", ErrBadStep, holder, out.Total, total)
	}
	return out, nil
}

// winningBase is the highest [status.Base] in said and the status that
// answered it, when it is above sheet; the first to reach the highest wins a
// tie. numbers are read as [status.ArmorClassOf] reads them; a Base whose
// number is missing is skipped here, since ArmorClassOf has refused it
// already.
func winningBase(said []sourced, numbers map[string]int, sheet int) (int, string, bool) {
	best, by := sheet, ""
	for _, s := range said {
		b, ok := s.Do.(status.Base)
		if !ok {
			continue
		}
		n, err := status.ArmorClassOf(0, []status.Do{b}, numbers)
		if err != nil {
			continue
		}
		if n > best {
			best, by = n, s.Status
		}
	}
	return best, by, by != ""
}
