// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/rolls"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// courier_test_roll.go throws a pending test's d20 through the rulebook's one
// d20 roller, so the keep record names the statuses that granted and
// imposed, and throws the dice the statuses added through the one dice
// resolver.

// rollTest throws t's d20 for t.Roller with src as the die's source and
// modifier as what the roller's sheet adds, named on the calculation by
// modSrc (the source the legacy path gives that part). The statuses that granted
// advantage and imposed disadvantage go to [rolls.RollD20] as sources, each
// named by its ref ([status.RefOf]), its title and its holder, followed by
// the door's own (GrantedBy, ImposedBy). The dice the
// statuses added are thrown ([courier.settleTest]) and t.Die is filled.
//
// A test with no sheet part (a death save, a bare d20) names no modifier
// source and carries no modifier component; a modifier always has one.
//
// Errors: a test already thrown, or a modifier with no ref ([ErrBadStep]);
// the roller's.
func (c *courier) rollTest(
	ctx context.Context, t *pendingTest, src, modSrc dnd5eEvents.RollSource, modifier int,
) error {
	if t.Die != nil {
		return fmt.Errorf("%w: %s's %s test is already thrown", ErrBadStep, t.Roller, t.Test)
	}
	if modSrc.Ref == nil && modifier != 0 {
		return fmt.Errorf("%w: %s's %s test names no source for its modifier", ErrBadStep, t.Roller, t.Test)
	}
	d20, err := rolls.RollD20(ctx, &rolls.RollD20Input{
		Roller:  c.roller,
		Source:  src,
		Granted: append(labelled(c.rollSources(t.Granted), testModeLabel), t.GrantedBy...),
		Imposed: append(labelled(c.rollSources(t.Imposed), testModeLabel), t.ImposedBy...),
	})
	if err != nil {
		return fmt.Errorf("%s's %s test: %w", t.Roller, t.Test, err)
	}
	faces := []int{d20.Face}
	if d20.Trace != nil && len(d20.Trace.FinalRolls) > 0 {
		faces = append([]int(nil), d20.Trace.FinalRolls...)
	}
	t.Die = &d20Rolled{Faces: faces, Face: d20.Face, Mode: t.mode(), Trace: d20.Trace, Source: src, Modifier: modifier,
		ModifierSource: modSrc,
	}
	return c.settleTest(ctx, t)
}

// settleTest brings a thrown test up to date with what has joined it: when
// the mode changed after the die, one more d20 is thrown (if the new mode
// needs two faces) and the face is kept by the new mode; every added pool
// not yet thrown is thrown; the calculation and total are worked out again.
//
// Errors: the roller's.
func (c *courier) settleTest(ctx context.Context, t *pendingTest) error {
	if t.Die == nil {
		return nil
	}
	if mode := t.mode(); mode != t.Die.Mode {
		if mode != status.ModeNormal && len(t.Die.Faces) < 2 {
			face, err := c.roller.Roll(ctx, 20)
			if err != nil {
				return fmt.Errorf("%s's %s test: one more d20: %w", t.Roller, t.Test, err)
			}
			t.Die.Faces = append(t.Die.Faces, face)
		}
		t.Die.Face = keepFace(t.Die.Faces, mode)
		t.Die.Mode = mode
		t.Die.Trace = keptTrace(t.Die.Faces, t.Die.Face)
	}
	for i := range t.Dice {
		if t.Dice[i].Rolled != nil {
			continue
		}
		resolved, err := rolls.ResolveContributions(ctx, &rolls.ResolveContributionsInput{
			Roller: c.roller,
			Contributions: []dnd5eEvents.DiceContribution{{
				Source: c.contributionSource(t.Dice[i].Source), Dice: t.Dice[i].Dice, Subtract: t.Dice[i].Subtract,
			}},
		})
		if err != nil {
			return fmt.Errorf("%s's %s on %s's test: %w", t.Dice[i].Source.Holder, t.Dice[i].Source.Status, t.Roller, err)
		}
		if len(resolved.Components) != 1 {
			return fmt.Errorf("%w: %s's dice came back as %d parts", ErrBadStep, t.Dice[i].Source.Status, len(resolved.Components))
		}
		t.Dice[i].Rolled = &resolved.Components[0]
	}
	modifier := t.Die.Modifier
	components := []dnd5eEvents.RollComponent{{Source: t.Die.Source, Dice: t.Die.Trace}}
	if t.Die.ModifierSource.Ref != nil {
		components = append(components,
			dnd5eEvents.RollComponent{Source: dnd5eEvents.CloneRollSource(t.Die.ModifierSource), Modifier: &modifier})
	}
	for _, a := range t.Amounts {
		amount := a.Amount
		components = append(components, dnd5eEvents.RollComponent{Source: c.rollSource(a.Source), Modifier: &amount})
	}
	for _, d := range t.Dice {
		components = append(components, *d.Rolled)
	}
	calc := dnd5eEvents.NewRollCalculation(components)
	if t.Die.Trace == nil {
		calc.Total += t.Die.Face
	}
	t.Die.Calc, t.Die.Total = calc, calc.Total
	return nil
}

// keepFace is the face faces keep by mode: the higher with advantage, the
// lower with disadvantage, the first otherwise.
func keepFace(faces []int, mode generic.Value) int {
	kept := faces[0]
	for _, f := range faces[1:] {
		switch mode {
		case status.ModeAdvantage:
			kept = max(kept, f)
		case status.ModeDisadvantage:
			kept = min(kept, f)
		}
	}
	return kept
}

// keptTrace is the trace of a d20 thrown as faces and kept at kept.
func keptTrace(faces []int, kept int) *dnd5eEvents.DiceTrace {
	index := 0
	for i, f := range faces {
		if f == kept {
			index = i
			break
		}
	}
	return &dnd5eEvents.DiceTrace{
		Notation: fmt.Sprintf("%dd20", len(faces)), DieSize: 20,
		OriginalRolls: append([]int(nil), faces...), FinalRolls: append([]int(nil), faces...),
		KeptIndices: []int{index}, Subtotal: kept,
	}
}

// rollSources is each of srcs as a roll's source.
func (c *courier) rollSources(srcs []heldSource) []dnd5eEvents.RollSource {
	out := make([]dnd5eEvents.RollSource, 0, len(srcs))
	for _, src := range srcs {
		out = append(out, c.rollSource(src))
	}
	return out
}

// testModeLabel is the role a held status plays as a source of a save's or
// a check's advantage or disadvantage: "status", the word the root's
// damage kind uses for the same thing ([dnd5eEvents.DamageSourceStatus]),
// carried as the RollSource's Label, which a log prints beside the
// source's name. The legacy word, "condition", is deleted vocabulary.
const testModeLabel = string(dnd5eEvents.DamageSourceStatus)

// labelled is srcs, each labelled label.
func labelled(srcs []dnd5eEvents.RollSource, label string) []dnd5eEvents.RollSource {
	for i := range srcs {
		srcs[i].Label = label
	}
	return srcs
}

// rollSource is the held status src as a roll's source: its ref (the
// status, always), its title, who it names as its source
// ([courier.sourceOf]) and what it came from as its giving recorded it
// ([courier.recordedOrigin]): the Bless whose d4 lands on bob's save names carol,
// who cast it, and the spell.
func (c *courier) rollSource(src heldSource) dnd5eEvents.RollSource {
	return dnd5eEvents.RollSource{Ref: status.RefOf(src.Status), Name: c.nameOf(src), SourceID: c.sourceOf(src), Origin: c.recordedOrigin(src)}
}

// recordedOrigin is what the held status src came from, as its giving recorded
// it ([status.OriginOf]): the zero Origin when it recorded none, never
// mapped from the status's id. It is read as its holder holds it, or, when
// it ended in this call, as it was saved when it ended ([goneRecord.Saved]),
// as [courier.sourceOf] reads the giver.
func (c *courier) recordedOrigin(src heldSource) status.Origin {
	if st, ok := c.heldStatus(src); ok {
		return status.OriginOf(st)
	}
	for i := len(c.gone) - 1; i >= 0; i-- {
		g := c.gone[i]
		if g.Holder == src.Holder && g.Gone.Status == src.Status && g.Gone.Link == src.Link && g.Saved != nil {
			if o, _, err := status.FromOf(*g.Saved); err == nil {
				return o
			}
			return status.Origin{}
		}
	}
	return status.Origin{}
}

// sourceOf is who the held status src names as the source of what it
// contributes ([status.SourceOf]): who gave it when a giver was named, else
// its holder (its own rage, a monster's trait). It is read as its holder
// holds it, or, when it ended in this call, as it was saved when it ended
// ([goneRecord.Saved]), as [courier.titleOf] reads a title: a die taken
// from a status its own drain ends (Resistance, Guidance) is settled after
// the status is gone, and still names who gave it.
func (c *courier) sourceOf(src heldSource) string {
	for _, st := range c.heldBy(src.Holder) {
		if st.Name == src.Status && st.Link == src.Link {
			return status.SourceOf(st, src.Holder)
		}
	}
	for i := len(c.gone) - 1; i >= 0; i-- {
		g := c.gone[i]
		if g.Holder == src.Holder && g.Gone.Status == src.Status && g.Gone.Link == src.Link && g.Saved != nil {
			return status.SourceOf(status.Status{Given: g.Saved.With}, src.Holder)
		}
	}
	return src.Holder
}

// nameOf is what a player is shown for src as the source of an answer:
// the answer's own words when it names its case ([heldSource.Label]),
// otherwise the status's title.
func (c *courier) nameOf(src heldSource) string {
	if src.Label != "" {
		return src.Label
	}
	return c.titleOf(src)
}

// contributionSource is the held status src as a dice contribution's
// source.
func (c *courier) contributionSource(src heldSource) contributions.Source {
	return contributions.Source{Ref: status.RefOf(src.Status), Name: c.nameOf(src), SourceID: c.sourceOf(src), Origin: c.recordedOrigin(src)}
}

// titleOf is src's title: as its holder holds it, or, when it ended in this
// call, as it was read before it ended ([courier.recordGone]) — a die taken
// from a status its own drain ends (Resistance, Guidance) is settled after
// the status is gone, and keeps its title. Its name when it has none.
func (c *courier) titleOf(src heldSource) string {
	if title := status.TitleOf(c.heldBy(src.Holder), src.Status); title != src.Status {
		return title
	}
	for i := len(c.gone) - 1; i >= 0; i-- {
		g := c.gone[i]
		if g.Holder == src.Holder && g.Gone.Status == src.Status && g.Gone.Link == src.Link && g.Title != "" {
			return g.Title
		}
	}
	return src.Status
}
