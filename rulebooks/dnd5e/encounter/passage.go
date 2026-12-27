// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// passage.go is A LINE THAT TELLS, AND A LINE THAT TAKES YOU SOMEWHERE
// (rpg-project#958, Passages S1 of #848): two grants a line's row may carry,
// enough to author a secret passage with nothing passage-only in the engine.
//
//   - TELLS: whoever caught the answer — the members its words reached, or
//     a prop's witnesses, the speech rule every fact on a row already uses —
//     comes to hold an intel record, exactly as a member who picks one up,
//     loots one or has one carried into their presence does: the holding is
//     written ([holdings.holdIntel]) and what the record reveals follows
//     through [Encounter.applyReveals]. THE SECRET IS THE RECORD'S: a record
//     whose `reveals` names a concealment teaches it; the spoken word only
//     lands the record. The servant who tells you the way.
//   - RELOCATE: the SPEAKER is set down on the first free cell of a region
//     ([Encounter.FreeCellsIn]) through the exported [Encounter.Relocate] —
//     so a held member is refused, a member in a fight is refused — with the
//     row's words and rounds and a cause ref that names no place
//     ([relocateCause]). The flagstone that takes you to the chapel.
//
// A PASSAGE IS CONTENT: a floor prop that belongs to a concealment, unseen and
// unsayable until known ([Encounter.speakableProp]), carrying one line per
// destination whose row relocates. No prop at the far end means no line back:
// one-way. Each player says the line themselves, standing within reach of the
// tile; not saying it is staying. Two travellers who go at different moments
// land on the next free cells, in the region's own order.
//
// A LINE THAT WOULD RELOCATE IS ASKED BEFORE IT WRITES ANYTHING
// ([Encounter.refuseRelocateAhead]): in a fight, held, unplaced, or with no
// free cell at the far end, the line is refused whole.

// relocateCause is the cause every row's relocation names: told to every
// observer of either end, so it names the grant and never the place.
var relocateCause = core.Ref{Module: "dnd5e", Type: "consequences", ID: "relocate"}

// RelocateGrant is a line's row setting its speaker down in a region
// (rpg-project#958): the destination, what the speaker is told, and how many
// world rounds the move takes.
type RelocateGrant struct {
	// To is the region the speaker is set down in. REQUIRED, a region of the
	// field.
	To RegionID `json:"to"`

	// Words is what the speaker is told. REQUIRED.
	Words string `json:"words"`

	// Rounds is how many world rounds pass with the move; zero or more.
	Rounds int `json:"rounds,omitempty"`
}

// validatePassageGrant refuses a told record or a relocate nobody could author on
// purpose: two kinds in one grant, a relocate with no region or no words, or
// with negative rounds. Whether the region or the record exists is the
// field's question ([Encounter.checkGrantTargets]).
func validatePassageGrant(what string, c Consequence) error {
	kinds := 0
	for _, set := range []bool{c.Recognize != nil, c.Tells != "", c.Relocate != nil, c.ApplyStatus != nil, c.Item != nil, c.Coins != "", c.Take != nil, c.Prop != "",
		c.OpenPlace != "", c.ClosePlace != ""} {
		if set {
			kinds++
		}
	}
	if kinds > 1 {
		return fmt.Errorf("%s is of two kinds: one grant is one kind", what)
	}
	if g := c.ApplyStatus; g != nil {
		return validateStatusGrant(what, *g)
	}
	if g := c.Item; g != nil {
		return validateItemGrant(what, *g)
	}
	if g := c.Take; g != nil {
		return validateTakeGrant(what, *g)
	}
	if c.Coins != "" {
		if refusal := CoinsRefusal(c.Coins); refusal != "" {
			return fmt.Errorf("%s gives coins %q: %s", what, c.Coins, refusal)
		}
	}
	if r := c.Relocate; r != nil {
		switch {
		case r.To == "":
			return fmt.Errorf("%s relocates to no region", what)
		case r.Words == "":
			return fmt.Errorf("%s relocates and tells the speaker nothing: name its words", what)
		case r.Rounds < 0:
			return fmt.Errorf("%s relocates over %d rounds", what, r.Rounds)
		}
	}
	return nil
}

// errNoGrantTarget is the refusal of a row grant naming a region or an intel
// record the field does not have.
var errNoGrantTarget = errors.New("a line's grant names something this site does not have")

// checkGrantTargets refuses, at construction, a row grant on any line of the
// options given that names a region or an intel record the field lacks.
func (f *field) checkGrantTargets(owner string, options []Option, ownerIsProp bool) error {
	for _, o := range options {
		if err := f.checkHandOvers(owner, o, ownerIsProp); err != nil {
			return err
		}
		for i, g := range o.Grants {
			c := g.Consequence
			if r := c.Relocate; r != nil {
				if _, ok := f.regionCells[r.To]; !ok {
					return fmt.Errorf("%s option %q grant %d relocates to %q, which is not a region of this site: %w",
						owner, o.ID, i, r.To, errNoGrantTarget)
				}
			}
			if err := f.checkPlaceNamed(fmt.Sprintf("%s option %q grant %d", owner, o.ID, i), c); err != nil {
				return err
			}
			if _, ok := f.intelByID[c.Tells]; c.Tells != "" && !ok {
				return fmt.Errorf("%s option %q grant %d tells %q, which is not an intel record of this site: %w",
					owner, o.ID, i, c.Tells, errNoGrantTarget)
			}
		}
	}
	return nil
}

// toldCause is the cause a told record's concealment is journalled under.
const toldCause = "told the way to it"

// grantTells lands an intel record on everyone who caught the answer that
// told it, each as a holder of it: the holding written, then what it reveals
// through [Encounter.applyReveals] — the path a looted record and one
// carried into a mind's presence already take. One who holds it already is
// told nothing again.
func (e *Encounter) grantTells(id IntelID, line recognitionLine) error {
	if _, ok := e.field.intelByID[id]; !ok {
		return fmt.Errorf("tells %q: %w", id, errNoGrantTarget)
	}
	cause := "told it in answer to line " + line.option
	if line.spokenTo != "" {
		cause = "told it by " + string(line.spokenTo)
	}
	for _, m := range line.learners {
		if _, ok := e.members[m]; !ok || e.holdings.holdsRecord(m, id) {
			continue
		}
		if err := e.holdings.holdIntel(m, id, cause); err != nil {
			return fmt.Errorf("tells %q to %q: %w", id, m, err)
		}
		if err := e.applyReveals(m, id, toldCause, line.at); err != nil {
			return err
		}
	}
	return nil
}

// grantRelocate sets the line's speaker down on the first free cell of the
// grant's region, through the exported verb, and returns the fight arriving
// formed, if one did.
func (e *Encounter) grantRelocate(g RelocateGrant, line recognitionLine) (*FormedBubble, error) {
	cells, err := e.FreeCellsIn(g.To, 1)
	if err != nil {
		return nil, fmt.Errorf("relocate: %w", err)
	}
	out, err := e.Relocate(&RelocateInput{
		Moves: []Relocation{{Member: line.speaker, To: cells[0]}},
		Cause: RelocationCause{Ref: relocateCause, Words: g.Words, Rounds: g.Rounds},
		Reach: line.reach,
	})
	if err != nil {
		return nil, err
	}
	return out.Formed, nil
}

// refuseRelocateAhead asks, before a line writes anything, whether a row of
// the verdict it would land relocates its speaker, and if so whether that
// relocation would refuse: the line is then refused whole. Every relocating
// row of the verdict is asked — the row is rolled after the line is written,
// so a line one of whose rows could not move the speaker is refused.
func (e *Encounter) refuseRelocateAhead(option Option, beaten bool, speaker MemberID) error {
	for _, g := range option.Grants {
		if g.Failure == beaten || g.Consequence.Relocate == nil {
			continue
		}
		cells, err := e.FreeCellsIn(g.Consequence.Relocate.To, 1)
		if err != nil {
			return fmt.Errorf("relocate: %w", err)
		}
		if _, _, err := e.validateRelocation(&RelocateInput{
			Moves: []Relocation{{Member: speaker, To: cells[0]}},
			Cause: RelocationCause{Ref: relocateCause, Words: g.Consequence.Relocate.Words, Rounds: g.Consequence.Relocate.Rounds},
		}); err != nil {
			return err
		}
	}
	return nil
}
