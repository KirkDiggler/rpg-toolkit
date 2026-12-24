// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// FromHole is the reserved key of a giving's With that records what the
// status came from: the thing, feature, spell, class or status that gave
// it, as a ref's string ("dnd5e:spells:bless"), beside [GiverHole], who
// gave it (rpg-project#1932). Every giving may carry it whether or not the
// status reads it; [Game.Give] refuses one that is not a ref. It is saved
// with the status (in [Data.With]) and shown by [View] and [Rows]; read it
// with [FromOf].
const FromHole = "from"

// FromOf is what the saved status d came from ([FromHole]), and whether its
// giving recorded it at all. It fails on a recorded value that is not a ref.
func FromOf(d Data) (*core.Ref, bool, error) {
	return fromOf(d.With)
}

// fromOf is the ref with records under [FromHole], and whether it records
// one.
func fromOf(with map[string]any) (*core.Ref, bool, error) {
	v, ok := with[FromHole]
	if !ok {
		return nil, false, nil
	}
	text, ok := v.(string)
	if !ok {
		return nil, true, fmt.Errorf("given %q as %T, not a ref's text", FromHole, v)
	}
	ref, err := core.ParseString(text)
	if err != nil {
		return nil, true, fmt.Errorf("given %q %q, which is not a ref: %w", FromHole, text, err)
	}
	return ref, true, nil
}

// heldFrom is what the first status called name in held came from, nil when
// none is held or it recorded nothing or nothing readable.
func heldFrom(held Held, name string) *core.Ref {
	for _, st := range held {
		if st.Name == name {
			ref, _, _ := fromOf(st.Given)
			return ref
		}
	}
	return nil
}
