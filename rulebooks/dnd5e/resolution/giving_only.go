// Copyright (C) 2027 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"maps"
	"slices"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/gamectx"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// giving_only.go answers who receives a giving (call 27a x1,
// rpg-project#1949): a status's giving may carry a condition on its
// recipients ([status.Apply.Only]), today "only the giver's allies"
// ([status.FacetRecipientAlly]). Resolution answers each recipient fact
// per recipient, from the same reads the rest of the game makes, and
// leaves out every recipient the condition does not cover. A recipient
// left out is given nothing and told nothing, and is reported as a
// creature a cast caught and does not affect is ([CastTargetOutcome.Unaffected]).

// UnaffectedRecipient is one recipient a giving's part named that its
// condition ([status.Apply.Only]) left out: given nothing, told nothing,
// no count begun. It is the giving's twin of a cast's unaffected target
// ([CastTargetOutcome.Unaffected], [CastTargetOutcome.UnaffectedWhy]).
type UnaffectedRecipient struct {
	// RecipientID is who was left out.
	RecipientID string
	// Status is the status the giving would have given.
	Status string
	// GiverID is who gave it ([status.GiverHole], else the holder of the
	// status whose step it was).
	GiverID string
	// Link is the giving's link; empty for a giving under none.
	Link string
	// Why is the truth's reason ("not on the giver's side", "its side
	// toward the giver is not known"), for the rules and the record's
	// truth. Nobody is told it: the one left out hears nothing of the
	// giving, and neither does anyone else.
	Why string
}

// onlyAnswer is how resolution answers one recipient fact: read answers it
// for a giver and a recipient (false for no answer), and the words say why
// a recipient was left out when it could not be read, or was read and not
// covered.
type onlyAnswer struct {
	read    func(ctx context.Context, giver, recipient string) (generic.Value, bool)
	unknown string
	refused string
}

// onlyAnswers is every recipient fact resolution answers, one per fact of
// [status.OnlyFacts] (TestEveryOnlyFactHasAnAnswer). A fact the rulebook
// adds needs an entry here, or a giving naming it is refused.
var onlyAnswers = map[generic.Facet]onlyAnswer{
	status.FacetRecipientAlly: {
		read:    recipientAlly,
		unknown: "its side toward the giver is not known",
		refused: "not on the giver's side",
	},
}

// recipientAlly answers [status.FacetRecipientAlly]: the giver's stance
// toward the recipient, as [statusOtherRolledEvent] answers roller_ally
// from the holder's toward the roller ([authoritativeStance]). Allied is
// yes; neutral, hostile and no side are no. With no cast view, or a stance
// the encounter cannot give (no encounter lent, a non-member), there is no
// answer.
func recipientAlly(ctx context.Context, giver, recipient string) (generic.Value, bool) {
	view, ok := gamectx.CastOf(ctx)
	if !ok {
		return "", false
	}
	stance, known := authoritativeStance(view, giver, recipient).Get()
	if !known {
		return "", false
	}
	return pick(stance == contributions.StanceAllied, status.Yes, status.No), true
}

// recipients is who step gives to: whom its To names ([courier.resolveTo]),
// less each recipient its condition ([status.Apply.Only]) does not cover.
// It is THE one place a status's giving becomes ids
// (TestEveryGivingExpandsThroughItsCondition): the condition is judged per
// recipient while the giving still carries it. The giver always receives
// what it gives. A recipient the condition names a fact of that resolution
// cannot read is not covered ([generic.When.Covers]: a missing fact is not
// covered) and is left out; every one left out is kept, with why
// ([UnaffectedRecipient]). step's Only is read, never written: it is the
// rulebook's own map.
//
// Errors: a condition naming a fact resolution has no answer for
// ([ErrBadStep], in words), before anyone is named; whatever
// [courier.resolveTo] returns.
func (c *courier) recipients(ctx context.Context, s sourced, step status.Apply, parts map[string][]string) ([]string, error) {
	facts := slices.Sorted(maps.Keys(step.Only))
	for _, f := range facts {
		if _, ok := onlyAnswers[f]; !ok {
			return nil, fmt.Errorf("%w: %s's %s gives %s only to those with %q, and resolution has no answer for it",
				ErrBadStep, s.Holder, s.Status, step.Status, f)
		}
	}
	whom, err := c.resolveTo(s, step.To, parts)
	if err != nil || step.Only == nil {
		return whom, err
	}
	giver := givenBy(s, step)
	var kept []string
	for _, to := range whom {
		if to == giver {
			kept = append(kept, to)
			continue
		}
		why := leftOutWhy(ctx, step.Only, facts, giver, to)
		if why == "" {
			kept = append(kept, to)
			continue
		}
		c.unaffected = append(c.unaffected, UnaffectedRecipient{
			RecipientID: to, Status: step.Status, GiverID: giver, Link: step.Link, Why: why,
		})
	}
	return kept, nil
}

// leftOutWhy is why only leaves recipient out of giver's giving: the first
// of facts (in order) it does not cover, in words; "" when every one holds.
func leftOutWhy(ctx context.Context, only generic.When, facts []generic.Facet, giver, recipient string) string {
	read := generic.Facts{}
	for _, f := range facts {
		answer := onlyAnswers[f]
		v, ok := answer.read(ctx, giver, recipient)
		if !ok {
			return answer.unknown
		}
		read[f] = v
		if !(generic.When{f: only[f]}).Covers(read) {
			return answer.refused
		}
	}
	return ""
}

// unaffectedRecipients is every recipient a giving's condition left out in
// this call, in order; a nil courier left out none.
func (c *courier) unaffectedRecipients() []UnaffectedRecipient {
	if c == nil {
		return nil
	}
	return c.unaffected
}
