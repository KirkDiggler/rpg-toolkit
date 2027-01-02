// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// courier_carry.go carries the steps a held status's effects do, in the
// order they were done: giving and ending statuses, asking for a save or a
// roll and firing the result back at the status that asked, offering, and
// the acts the host carries out (a fade, words, rounds passing, a move).
// Every step but an act counts against [courierStepLimit].

// StatusAct is one act a held status's step asked for, for the host to carry
// out or, for a heal, done already: who holds the status that did it, the
// status, and the act — [WhenGivenDone] as a giving reports its own acts
// (ForCaller for every act but a heal), a move described, or an offer taken.
type StatusAct struct {
	// Holder is who holds the status that acted.
	Holder string
	// Status is the status's name.
	Status string
	// Done is the act, as a giving's acts are reported. Its Kind is empty
	// for a move, an offer taken and damage dealt.
	Done WhenGivenDone
	// Move is the move described, for a move step; nil otherwise.
	Move *MoveDirective
	// Taken is the status's offer its chooser took, for an offer answered
	// yes; nil otherwise. A declined offer, and one passed over (unpayable,
	// or past the DC), is no act.
	Taken *TakenOffer
	// Damage is the damage the status's own step dealt
	// ([status.DealDamage]), for a damage step; nil otherwise. It is the
	// row the encounter records for damage taken: Kind
	// [encounter.ResultDamageApplied], Target who took it, Ref and Name
	// the status's ref and title (Holder is whose), DamageType, Amount
	// applied and Requested, hit points Before and After, and the
	// Calculation that explains it. It follows, in [Output.Acts], the
	// taking that caused it, when one did and was heard in the same call;
	// a save the step waited on is told between ([SaveToTell]).
	Damage *encounter.ActivationResult
	// Continues is the taking this act carries on, when that taking was
	// told in an earlier call: the act lands at the resume of a pause
	// made after the offer was taken (Wrath of the Storm's damage, once
	// the attacker's die on its save is answered). The act is a result
	// of that already told taking, not a new use; nil when the taking,
	// if any, is told in this call.
	Continues *ContinuedTaking
	// ConcentrationChecks and ConcentrationBreaks are the concentration
	// this act's damage tested and ended: the checks made and the holds
	// broken when its target heard the hurt (the attacker's concentration
	// broken by Wrath of the Storm's lightning). They are told with the
	// act, after its damage, as an activation tells its own
	// ([encounter.RecordActivationInput]), and never on
	// [Output.ConcentrationChecks] or [Output.ConcentrationBreaks] too.
	// Empty for every other act, and when the damage tested nobody.
	ConcentrationChecks []encounter.ConcentrationCheck
	ConcentrationBreaks []encounter.ConcentrationBreak
}

// ContinuedTaking names a taking told in an earlier call that an act
// carries on ([StatusAct.Continues]): the status that made the offer,
// whose it is, and the taking as it was told.
type ContinuedTaking struct {
	// Holder is who holds the offering status; Status its name.
	Holder string
	Status string
	// Taken is the taking as it was told: who took it, the choice, whom
	// it acts on and what it cost.
	Taken TakenOffer
}

// TakenOffer is a status's offer its chooser took ([status.Offer] answered
// yes): the reactor's use, told as its own beat, as the legacy path told a
// reaction's activation. It is recorded once, where the answer is heard:
// on the immediate take (a chooser answering inside the call) and on the
// resume of a pause alike, never both. It is told to the audience of the
// moment it answers, with the beat it rides.
type TakenOffer struct {
	// By is who took it: the chooser the offer was put to.
	By string
	// Ref is the offering status's ref; Name its title.
	Ref  string
	Name string
	// Origin is what the offering status came from, as its giving recorded
	// it ([status.OriginOf]); the zero Origin when none was recorded.
	Origin status.Origin
	// For is the choice taken: the offer's For ("wrath of the storm:
	// lightning"), the option a chooser names among several.
	For string
	// Target is whom the yes acts on: the first step the offering status
	// answers the yes with that names a creature (Wrath of the Storm's save
	// asked of the attacker), as the event that made the offer names it.
	// Empty when the yes names nobody (Warding Flare's disadvantage).
	Target string
	// Label is what the choice is called ("Lightning"): the offer's Label
	// as the root gives it, or For when it has none.
	Label string
	// Spent is what taking it cost, as the offer states it: the turn's
	// economy under [status.TurnCost] (a reaction), the payer's sheet pools
	// under [status.PoolCost] (a use of warding_flare), and what the held
	// statuses paid (a use of a status that keeps its own count).
	Spent generic.Cost
}

// carry carries steps, done by the held status from, as one hearing under
// the event being carried now, and returns the answers their results
// brought back (a save's result, a roll's, a choice).
//
// Errors: whatever carrying a step returns.
func (c *courier) carry(ctx context.Context, from heldSource, steps []status.Do, parts map[string][]string) ([]sourced, error) {
	at := courierEvent{Holder: from.Holder, Parts: parts}
	if top := c.top(); top != nil {
		at.Event = top.Event.Event
	}
	remaining := make([]sourced, 0, len(steps))
	for _, d := range steps {
		remaining = append(remaining, sourced{Holder: from.Holder, Status: from.Status, Link: from.Link, Do: d, From: c.originOf(from.Holder, from.Status)})
	}
	return c.run(ctx, &courierFrame{Event: at, Remaining: remaining})
}

// run carries frame's remaining steps in order on top of the stack, adding
// what each brings back to the frame's joined answers, and returns them.
// The frame stays on the stack while a step pauses, so the pause can be
// frozen with it ([courier.freeze]).
func (c *courier) run(ctx context.Context, frame *courierFrame) ([]sourced, error) {
	if !frame.goneSet {
		frame.goneFrom, frame.goneSet = len(c.gone), true
	}
	c.frames = append(c.frames, frame)
	if err := c.drain(ctx, frame); err != nil {
		return nil, err
	}
	c.frames = c.frames[:len(c.frames)-1]
	return frame.Joined, nil
}

// drain carries frame's remaining steps in order, adding what each brings
// back to the frame's joined answers. A question of a status that is not
// to be asked is passed over ([courier.unasked]).
func (c *courier) drain(ctx context.Context, frame *courierFrame) error {
	for len(frame.Remaining) > 0 {
		next := frame.Remaining[0]
		frame.Remaining = frame.Remaining[1:]
		if c.unasked(frame, next) {
			continue
		}
		more, err := c.step(ctx, next, frame.Event)
		if err != nil {
			return err
		}
		frame.Joined = append(frame.Joined, more...)
	}
	return nil
}

// top is the frame being carried now, or nil.
func (c *courier) top() *courierFrame {
	if len(c.frames) == 0 {
		return nil
	}
	return c.frames[len(c.frames)-1]
}

// placeLinked is apply as a place gives it: a place's step that names no
// link gives under the giving status's link, or under the place's own id
// when that status has none (an author's place, opened by no cast). What a
// place gives its occupant is then always linked, so a count it starts
// (an authored floor's once-a-round marker, [status.TouchedSuffix]) can be
// lapsed by its holder, link and name, and two places' markers never share
// a count. Any other holder's apply is as written.
func (c *courier) placeLinked(s sourced, apply status.Apply) status.Apply {
	if apply.Link != "" || !c.isPlace(s.Holder) {
		return apply
	}
	apply.Link = s.Link
	if apply.Link == "" {
		apply.Link = s.Holder
	}
	return apply
}

// step carries one step s did under at.
func (c *courier) step(ctx context.Context, s sourced, at courierEvent) ([]sourced, error) {
	switch d := s.Do.(type) {
	case status.Apply:
		return c.giveOne(ctx, s, c.placeLinked(s, d), at)
	case status.End:
		return c.end(ctx, s, d, at)
	case status.AskSave:
		return c.askSave(ctx, s, d, at)
	case status.AskRoll:
		return c.askRoll(ctx, s, d, at)
	case status.Offer:
		return c.offerStep(ctx, s, d, at)
	case status.MakeAttack:
		return c.hooked(ctx, s, at, d.To, "make_attack", func(to string) ([]sourced, error) {
			if c.makeAttack == nil {
				return nil, nil
			}
			return c.makeAttack(ctx, s.source(), d, to)
		}, c.makeAttack == nil)
	case status.DealDamage:
		return c.dealDamageStep(ctx, s, d, at)
	case status.Count:
		return nil, c.count(s, d, at)
	case status.Grant:
		return nil, c.grant(s, d, at)
	case status.Show:
		if err := c.shown(s, d, at); err != nil {
			return nil, err
		}
		if err := c.spend(s, at); err != nil {
			return nil, err
		}
		return nil, c.act(ctx, s)
	case status.Pass, status.Relocate, status.Heal, status.Move:
		if err := c.spend(s, at); err != nil {
			return nil, err
		}
		return nil, c.act(ctx, s)
	}
	return nil, fmt.Errorf("%w: %s's %s did %s, which is no step", ErrBadStep, s.Holder, s.Status, status.SayDo(s.Do))
}

// shown refuses a show step this courier cannot pass on, before anything
// is spent: one with only What (words for whoever draws the scene, which
// nothing in resolution does), and one with nothing to show at all. A
// screen act or Words is passed to the holder's client ([courier.act]).
// It refuses rather than tell nothing so an author's What is never dropped
// unseen; the first reader that draws a scene brings the act that carries
// it.
//
// Errors: [ErrStepNotHere] for a What alone; [ErrBadStep] for a show of
// nothing.
func (c *courier) shown(s sourced, d status.Show, at courierEvent) error {
	switch {
	case d.Screen != "" || d.Words != "":
		return nil
	case d.What != "":
		return fmt.Errorf("%w: %s's %s shows %q on %q, and nothing here draws the scene",
			ErrStepNotHere, s.Holder, s.Status, d.What, at.Event.Subject)
	}
	return fmt.Errorf("%w: %s's %s shows nothing on %q", ErrBadStep, s.Holder, s.Status, at.Event.Subject)
}

// hooked carries a step a later door owns, once per one it names: refused
// ([ErrStepNotHere]) while the door has not set its hook.
func (c *courier) hooked(ctx context.Context, s sourced, at courierEvent, to, kind string,
	each func(to string) ([]sourced, error), missing bool,
) ([]sourced, error) {
	if missing {
		return nil, fmt.Errorf("%w: %s's %s asks for %s on %q, and this door cannot carry it",
			ErrStepNotHere, s.Holder, s.Status, kind, at.Event.Subject)
	}
	whom, err := c.resolveTo(s, to, at.Parts)
	if err != nil {
		return nil, err
	}
	var out []sourced
	for _, id := range whom {
		if err := c.spend(s, at); err != nil {
			return nil, err
		}
		more, err := each(id)
		if err != nil {
			return nil, err
		}
		out = append(out, more...)
	}
	_ = ctx
	return out, nil
}

// spend counts one step s took under at.
//
// Errors: [ErrStepLimit] for the step past the limit, naming the holder,
// the status and the subject.
func (c *courier) spend(s sourced, at courierEvent) error {
	c.steps++
	if c.steps > courierStepLimit {
		return fmt.Errorf("%w: %s's %s on %q took step %d", ErrStepLimit, s.Holder, s.Status, at.Event.Subject, c.steps)
	}
	return nil
}

// resolveTo is who a step's To names: "holder" (or nothing) the holder;
// "everyone" every participant; a part of the happening its members; a
// participant's id that participant (a "$giver" hole filled), or a place's
// id that place (a cast giving its place its status).
//
// Errors: a name that is none of these ([ErrBadStep]).
func (c *courier) resolveTo(s sourced, to string, parts map[string][]string) ([]string, error) {
	switch to {
	case "", "holder":
		return []string{s.Holder}, nil
	case "everyone":
		return slices.Clone(c.cast.order), nil
	}
	if who, ok := parts[to]; ok {
		return slices.Clone(who), nil
	}
	if slices.Contains(c.cast.order, to) || c.isPlace(to) {
		return []string{to}, nil
	}
	return nil, fmt.Errorf("%w: %s's %s names %q, who is not here", ErrBadStep, s.Holder, s.Status, to)
}

// give gives step's status to each it names: the recipient is ASKED Given
// first, which changes nothing ([status.Given]'s contract); a Stop among the
// answers records the giving as stopped and Given is never heard, so a
// recast ending (a first ward) does not fire for a giving that does not
// land. Otherwise the recipient hears Given, then the game
// gives the status ("giver" filled with s's holder and "from" with s's
// origin, [sourced.From], unless With says), with
// step's link, and the recipient takes it. What the statuses it replaced
// did as they ended and what it does on taken are carried with the
// recipient as holder; every status that ended is recorded and its link
// told. It returns what those steps' results brought back.
//
// Errors: [ErrStepLimit]; [ErrGivingRefused] for a status the game cannot
// give, naming it and what the giving lacks (a number its resource is sized
// by, a hole it fills); [ErrStatusCannotAnswer] from [courier.take].
func (c *courier) give(ctx context.Context, s sourced, step status.Apply, at courierEvent) ([]sourced, error) {
	whom, err := c.recipients(ctx, s, step, at.Parts)
	if err != nil {
		return nil, err
	}
	giver := givenBy(s, step)
	var out []sourced
	for _, to := range whom {
		if err := c.spend(s, at); err != nil {
			return nil, err
		}
		given := courierEvent{Holder: to, Parts: at.Parts, Event: generic.Event{
			Subject: status.Given,
			Facts:   generic.Facts{status.FacetStatus: generic.Value(step.Status), status.FacetGiver: generic.Value(giver)},
		}}
		asked, err := c.ask(given)
		if err != nil {
			return nil, err
		}
		if len(status.Of[status.Stop](dosOf(asked))) > 0 {
			c.given = append(c.given, givenRecord{Holder: to, Status: step.Status, Giver: giver, Link: step.Link, Stopped: true})
			continue
		}
		if _, err := c.sealedHear(ctx, given); err != nil {
			return nil, err
		}
		gone := len(c.gone)
		more, err := c.take(ctx, s, step, to, at.Parts)
		if err != nil {
			return nil, err
		}
		c.renew(to, step.Status, gone)
		c.tellReplaced(to, step.Status, gone)
		out = append(out, more...)
	}
	return out, nil
}

// tellReplaced puts on holder's giving of id, just recorded, the copies
// it replaced from the ending mark on ([givenRecord.Replaced]).
func (c *courier) tellReplaced(holder, id string, mark int) {
	if len(c.given) == 0 {
		return
	}
	last := &c.given[len(c.given)-1]
	if last.Holder != holder || last.Status != id || last.Stopped {
		return
	}
	for _, g := range c.gone[mark:] {
		if g.Renewed && g.Holder == holder && g.Gone.Status == id {
			last.Replaced = append(last.Replaced, g)
		}
	}
}

// givenBy is who gives step: the "giver" its With names, else s's holder.
// Given carries it, so a status that ends on its own giver's recast can
// tell a recast from another caster's giving.
func givenBy(s sourced, step status.Apply) string {
	if giver, ok := step.With[status.GiverHole].(string); ok && giver != "" {
		return giver
	}
	return s.Holder
}

// take is one landing of give: to takes the status step names. A status
// to holds whose again is ignore records a giving and takes nothing. A
// status whose again is deepen, given to a holder of it, is
// [courier.deepen]: the leaf's report ([generic.Held.Deepens]) is asked
// first and the taking recorded by it, with no copy added and no Taken
// heard. Everything else adds the given status as the newest copy, which
// hears Taken.
//
// Errors: [ErrStatusCannotAnswer] when what it does on taken Depends on a
// fact taken leaves out ([answerable]); nothing is taken. [ErrBadStep]
// when the leaf refuses a deepening; [ErrAskHearDisagree] from
// [courier.deepen].
func (c *courier) take(ctx context.Context, s sourced, step status.Apply, to string, parts map[string][]string) ([]sourced, error) {
	st, giver, err := c.built(s, step, to)
	if err != nil {
		return nil, err
	}
	givenKey, err := givenKeyOf(st)
	if err != nil {
		return nil, fmt.Errorf("%s takes %s: %w", to, step.Status, err)
	}
	before := c.heldBy(to)
	if st.Again == generic.Ignore && slices.ContainsFunc(before, func(h status.Status) bool { return h.Name == st.Name }) {
		c.given = append(c.given, givenRecord{
			Holder: to, Status: step.Status, Giver: giver, Link: step.Link, From: status.OriginOf(st), FromLink: s.Link,
			quiet: c.game.QuietHeld(st),
		})
		return nil, nil
	}
	if st.Again == generic.Deepen {
		report, deepens, err := before.Deepens(st)
		if err != nil {
			return nil, fmt.Errorf("%w: %s cannot be taken: %w", ErrBadStep, st.Name, err)
		}
		if deepens {
			return nil, c.deepen(to, step, giver, st, report, s.Link)
		}
	}
	// Mark what is held by its place among what stays (a replaced status
	// leaves before the given one is heard) and the given one last, so the
	// statuses after the take are found by those places.
	var replaced status.Held
	var spoke []spoken
	input := make(status.Held, 0, len(before))
	kept := status.Held{}
	for _, h := range before {
		if st.Again == generic.Replace && h.Name == st.Name {
			replaced = append(replaced, h)
			last, _, _ := status.Held{h}.Leave(func(status.Status) bool { return true }, generic.Replaced)
			spoke = append(spoke, spoken{status: h, dos: last, why: generic.Replaced})
			input = append(input, h)
			continue
		}
		marked := markStatus(h, len(kept))
		kept = append(kept, marked)
		input = append(input, marked)
	}
	newest := len(kept)
	givenMarked := markStatus(st, newest)
	heardBy := append(slices.Clone(kept), givenMarked)
	taken := generic.Event{Subject: generic.Taken}
	said := heardBy.AskAt(newest, taken)
	if err := c.answerable(to, heardBy, generic.Taken, said); err != nil {
		return nil, err
	}
	dos, after, gone, err := c.takeStatus(to, input, givenMarked)
	if err != nil {
		return nil, fmt.Errorf("%s takes %s: %w", to, step.Status, err)
	}
	var replacedDos []status.Do
	for _, sp := range spoke {
		replacedDos = append(replacedDos, sp.dos...)
	}
	if len(dos) < len(replacedDos) || len(gone) < len(replaced) {
		return nil, fmt.Errorf("%w: %s takes %s: the replaced statuses did less than they do", ErrAskHearDisagree, to, step.Status)
	}
	rest, err := attribute(heardBy, newest, generic.Taken, said,
		dos[len(replacedDos):], after, gone[len(replaced):])
	if err != nil {
		return nil, fmt.Errorf("%w: %s takes %s: %w", ErrAskHearDisagree, to, step.Status, err)
	}
	spoke = append(spoke, rest...)
	numbers := statusHolderNumbers(c.cast, to)
	answers, steps, err := c.fillSpoken(to, generic.Event{Subject: generic.Taken, Numbers: numbers}, spoke)
	if err != nil {
		return nil, err
	}
	_ = answers // nothing is pending on a giving: an answer to taken has no place to join
	c.held[to] = unmarkHeld(after)
	if err := c.landReach(to, st, giver); err != nil {
		return nil, err
	}
	c.recordGone(to, append(slices.Clone(before), st), gone)
	c.given = append(c.given, givenRecord{
		Holder: to, Status: step.Status, Giver: giver, Link: step.Link, Given: givenKey, Title: copyTitle(st),
		From: status.OriginOf(st), FromLink: s.Link, quiet: c.game.QuietHeld(st),
	})
	if err := c.linkEnded(ctx, to, gone, parts); err != nil {
		return nil, err
	}
	return c.run(ctx, &courierFrame{Event: courierEvent{Holder: to, Event: taken, Parts: parts}, Remaining: steps})
}

// deepen is a landing of give that deepens the copy of st to already
// holds (Again [generic.Deepen]): the leaf takes st ([courier.takeStatus]), which
// adds no copy, fills the held copy's count up to its Max and fires
// nothing, so there is no Taken to ask or hear, nothing that ended and no
// reach to land. The giving is recorded with report, the leaf's own
// reading of what the taking does ([generic.Held.Deepens]), never derived
// again here: the held copy by name and link, the count before and after,
// and its Max. The record keeps the giving's own link and giver
// ([givenRecord.Link]) beside it, so a door still tells whose giving it
// was, under which link; its given key is the held copy's, the copy a
// telling names, and it carries no title of its own, so it is told by the
// held copy's ([courier.givenTitle]).
//
// fromLink is the link of the held copy whose step made the giving, kept
// on the record as its cause ([givenRecord.FromLink]); the record's From
// is this giving's origin, read from st as given, never the held copy's.
//
// Errors: [ErrBadStep] when the leaf refuses the taking;
// [ErrAskHearDisagree] when the taking did what report says it does not (a
// do, an ending, or a count other than report's).
func (c *courier) deepen(to string, step status.Apply, giver string, st status.Status, report generic.Deepened, fromLink string) error {
	before := c.heldBy(to)
	dos, after, gone, err := c.takeStatus(to, before, st)
	if err != nil {
		return fmt.Errorf("%s takes %s: %w", to, step.Status, err)
	}
	var copyHeld *status.Status
	for i := range after {
		if after[i].Name == report.Status && after[i].Link == report.Link {
			copyHeld = &after[i]
			break
		}
	}
	switch {
	case len(dos) > 0 || len(gone) > 0:
		return fmt.Errorf("%w: %s takes %s: a deepening did something as it was taken", ErrAskHearDisagree, to, step.Status)
	case len(after) != len(before) || copyHeld == nil:
		return fmt.Errorf("%w: %s takes %s: a deepening added or lost a copy", ErrAskHearDisagree, to, step.Status)
	case copyHeld.Resources[report.Resource].Have != report.After:
		return fmt.Errorf("%w: %s takes %s: its %s is %d, and the deepening said %d",
			ErrAskHearDisagree, to, step.Status, report.Resource, copyHeld.Resources[report.Resource].Have, report.After)
	}
	key, err := givenKeyOf(*copyHeld)
	if err != nil {
		return fmt.Errorf("%s takes %s: %w", to, step.Status, err)
	}
	c.held[to] = after
	c.given = append(c.given, givenRecord{
		Holder: to, Status: step.Status, Giver: giver, Link: step.Link,
		Given: key, Deepened: &report, From: status.OriginOf(st), FromLink: fromLink, quiet: c.game.QuietHeld(st),
	})
	return nil
}

// end ends what step names (a status, a link, or both) on each it names,
// with the reason the step says ([status.End.Reason]): its own Why
// (concentrating's concentration_broken, a kept record's let_go), or,
// for [status.WhyAsEnded], the reason the status that carries it ended
// with ([courier.endingWhy]): a lasting spell that ran out ends its
// targets expired, one a rest ended ends them rested. A step naming none
// ends them Ended. Every holder the step reaches is ended before any of
// them is heard: then, holder by holder, its link is told and what its
// statuses do as they end is carried with it as holder. Every one is
// recorded. It returns what
// those steps' results brought back.
//
// Errors: an End naming neither a status nor a link ([ErrBadStep]);
// [ErrStepLimit].
func (c *courier) end(ctx context.Context, s sourced, step status.End, at courierEvent) ([]sourced, error) {
	if step.Status == "" && step.Link == "" {
		return nil, fmt.Errorf("%w: %s's %s ends neither a status nor a link", ErrBadStep, s.Holder, s.Status)
	}
	whom, err := c.resolveTo(s, step.To, at.Parts)
	if err != nil {
		return nil, err
	}
	if step.To == "everyone" {
		// An ending aimed at everyone reaches the places too: a keeper
		// letting go of its link ends a cast's place under it.
		whom = c.holders()
	}
	if step.To == "everyone" && step.Link != "" {
		if err := c.reachAll(s, step.Link); err != nil {
			return nil, err
		}
	}
	if err := c.spend(s, at); err != nil {
		return nil, err
	}
	match := func(h status.Status) bool {
		return (step.Status == "" || h.Name == step.Status) && (step.Link == "" || h.Link == step.Link)
	}
	ended, givenBy := c.endingWhy(s)
	why := step.Reason(ended)
	// Everything the step names ends first, on every holder it reaches;
	// only then does what each does as it ends run. A keeper ending
	// under the step (a lasting spell's concentrating) cannot reach the
	// step's other targets with its own reason before the step does.
	type ending struct {
		to    string
		gone  []generic.Gone
		ends  generic.Event
		steps []sourced
	}
	var endings []ending
	for _, to := range whom {
		before := c.heldBy(to)
		var spoke []spoken
		for _, h := range before {
			if match(h) {
				last, _, _ := status.Held{h}.Leave(func(status.Status) bool { return true }, why)
				spoke = append(spoke, spoken{status: h, dos: last, why: why})
			}
		}
		if len(spoke) == 0 {
			continue
		}
		_, after, gone := before.Leave(match, why)
		ends := generic.Event{Subject: generic.Ends, Facts: generic.Facts{generic.Reason: why}, Numbers: statusHolderNumbers(c.cast, to)}
		_, steps, err := c.fillSpoken(to, ends, spoke)
		if err != nil {
			return nil, err
		}
		c.held[to] = after
		mark := len(c.gone)
		c.recordGone(to, before, gone)
		for i := mark; i < len(c.gone); i++ {
			c.gone[i].GivenBy = givenBy
		}
		endings = append(endings, ending{to: to, gone: gone, ends: ends, steps: steps})
	}
	var out []sourced
	for _, e := range endings {
		if err := c.linkEnded(ctx, e.to, e.gone, at.Parts); err != nil {
			return nil, err
		}
		more, err := c.run(ctx, &courierFrame{Event: courierEvent{Holder: e.to, Event: e.ends, Parts: at.Parts}, Remaining: e.steps})
		if err != nil {
			return nil, err
		}
		out = append(out, more...)
	}
	return out, nil
}

// endingWhy is why s's status is ending, when the End s carries runs
// because it is: it has ended in this call (it is recorded gone) and is
// no longer held. Otherwise, an End an effect carries, it is empty: no
// ending to pass on ([status.End.Reason]).
//
// With the reason comes the giving that ended it, when a giving did
// ([goneRecord.GivenBy]): what it ends is told "given_<status>" as it is.
// A group's record ([status.GroupOf]) replaced by a giving of another of
// its group ends what it kept [status.ReasonRecast], not with the restart word replaced: the
// old status did not start over, another took its place.
func (c *courier) endingWhy(s sourced) (generic.Value, string) {
	for _, h := range c.heldBy(s.Holder) {
		if h.Name == s.Status && h.Link == s.Link {
			return "", ""
		}
	}
	for i := len(c.gone) - 1; i >= 0; i-- {
		g := c.gone[i]
		if g.Holder == s.Holder && g.Gone.Status == s.Status && g.Gone.Link == s.Link {
			if _, group := status.GroupOf(s.Status); group && g.Gone.Why == generic.Replaced {
				return status.ReasonRecast, ""
			}
			return g.Gone.Why, g.GivenBy
		}
	}
	return "", ""
}

// askSave has each step names make a saving throw: the saver hears Save,
// its d20 is thrown with its sheet's save modifier ([courier.rollTest]),
// it hears Rolled, and the total is held against the DC (any AutoFail
// fails it). The result is fired back at the status that asked, with the
// saver as the part "saver". What it answers joins the hearing carrying
// the step, and nothing is returned.
//
// The save is held on that hearing's frame while it is thrown
// ([statusSave]), so it pauses like a door's: an offer on it that no
// chooser answers stops the call, the frame is frozen with the save where
// it stands, and the resume carries it on ([courier.resumeSave]). Inside a
// hearing that cannot pause, the offer is passed over ([PassedOffer]).
//
// Errors: [ErrStepLimit]; an ability the rulebook does not have
// ([ErrBadStep]); an answer out of place ([ErrAnswerOutOfPlace]); the
// roller's; [courierPaused].
func (c *courier) askSave(ctx context.Context, s sourced, step status.AskSave, at courierEvent) ([]sourced, error) {
	if _, err := abilities.GetByID(string(step.Ability)); err != nil {
		return nil, fmt.Errorf("%w: %s's %s asks a save of %q: %w", ErrBadStep, s.Holder, s.Status, step.Ability, err)
	}
	whom, err := c.resolveTo(s, step.To, at.Parts)
	if err != nil {
		return nil, err
	}
	frame := c.top()
	if frame == nil {
		return nil, fmt.Errorf("%w: %s's %s asks a save outside a hearing", ErrBadStep, s.Holder, s.Status)
	}
	frame.Save = &statusSave{Step: s, Savers: whom}
	return nil, c.carrySave(ctx, frame)
}

// savedThrow is one saving throw a step asked for: the status that asked,
// who saved, with which ability, and the test as it was thrown.
type savedThrow struct {
	By      heldSource
	Saver   string
	Ability abilities.Ability
	Test    *pendingTest
	// act is one past the index in the call's acts of the status damage
	// whose hurt asked this save, told with that act
	// ([StatusAct.ConcentrationChecks]); 0 when no act caused it.
	act int
}

// lastSave is the last saving throw by's status asked of saver in this
// call, or nil when it asked none.
func (c *courier) lastSave(by heldSource, saver string) *savedThrow {
	for i := len(c.saves) - 1; i >= 0; i-- {
		if c.saves[i].By == by && c.saves[i].Saver == saver {
			return &c.saves[i]
		}
	}
	return nil
}

// askRoll has each step names throw one d20, nothing added, against
// step.Against, and fires the result back at the status that asked.
//
// Errors: [ErrStepLimit]; the roller's.
func (c *courier) askRoll(ctx context.Context, s sourced, step status.AskRoll, at courierEvent) ([]sourced, error) {
	whom, err := c.resolveTo(s, step.To, at.Parts)
	if err != nil {
		return nil, err
	}
	var out []sourced
	for range whom {
		if err := c.spend(s, at); err != nil {
			return nil, err
		}
		face, err := c.roller.Roll(ctx, 20)
		if err != nil {
			return nil, fmt.Errorf("%s's %s asks a roll: %w", s.Holder, s.Status, err)
		}
		back, err := c.fireBack(ctx, s.source(), generic.Event{
			Subject: status.RollResult,
			Facts:   generic.Facts{status.FacetRoll: pick(face >= step.Against, status.Passed, status.Failed), status.FacetFor: step.For},
			Numbers: map[string]int{statusNumberRoll: face},
		}, at.Parts)
		if err != nil {
			return nil, err
		}
		out = append(out, back...)
	}
	return out, nil
}

// act records the act s asked for: a fade, words, rounds passing or a
// relocation for the host to carry out, a move described, or a heal of the
// holder, done here on the call's bus.
//
// Errors: a move away from someone the status was not given with
// ([ErrBadStep]); a heal no sheet applied.
func (c *courier) act(ctx context.Context, s sourced) error {
	act := StatusAct{Holder: s.Holder, Status: s.Status}
	switch d := s.Do.(type) {
	case status.Show:
		switch d.Screen {
		case status.ScreenFadeOut:
			act.Done = WhenGivenDone{Kind: status.WhenGivenFadeOut, ForCaller: true}
		case status.ScreenFadeIn:
			act.Done = WhenGivenDone{Kind: status.WhenGivenFadeIn, ForCaller: true}
		default:
			act.Done = WhenGivenDone{Kind: status.WhenGivenWords, Text: d.Words, ForCaller: true}
		}
	case status.Pass:
		act.Done = WhenGivenDone{Kind: status.WhenGivenRounds, Amount: d.Rounds, ForCaller: true}
	case status.Relocate:
		act.Done = WhenGivenDone{Kind: status.WhenGivenRelocate, Text: d.To, ForCaller: true}
	case status.Heal:
		// The sheet caps the heal at its maximum over the statuses it holds,
		// so it holds the one just taken first (Feasted's raise is room to
		// heal into).
		if err := c.writeHeld(c.cast, s.Holder); err != nil {
			return err
		}
		// What it gives is [status.Heal.Regains] of the holder as it stands
		// now: the amount, never above its maximum, nor its ceiling when the
		// step has one; the arithmetic a cast's ceiling uses too
		// ([preparedHealing.ceiled]).
		current, maximum, ok := sheetHitPoints(c.cast, s.Holder)
		if !ok {
			return fmt.Errorf("%w: %s's %s heals a holder with no sheet", ErrBadStep, s.Holder, s.Status)
		}
		healed, err := healMember(ctx, c.bus, *status.RefOf(s.Status), c.titleOf(s.source()), s.Holder, s.Holder, d.Regains(current, maximum))
		if err != nil {
			return fmt.Errorf("%s's %s heals: %w", s.Holder, s.Status, err)
		}
		healed.Kind = status.WhenGivenHeal
		act.Done = healed
	case status.Move:
		anchor := ""
		for _, st := range c.heldBy(s.Holder) {
			if st.Name == s.Status && st.Link == s.Link {
				anchor, _ = st.Given[d.Away].(string)
				break
			}
		}
		if anchor == "" {
			return fmt.Errorf("%w: %s's %s moves away from %q, whom it was not given with", ErrBadStep, s.Holder, s.Status, d.Away)
		}
		act.Move = &MoveDirective{Policy: combatActions.MoveAway, AnchorID: anchor, Speed: d.Feet == "speed"}
	}
	c.acts = append(c.acts, act)
	return nil
}

// healMember publishes a fixed heal of amount on bus, sourced to ref by name
// and sourceID, the same healing event every other heal publishes, and
// reads back what member's sheet actually applied.
//
// Errors: the bus's; no sheet applying the heal ([ErrBadStep]).
func healMember(ctx context.Context, bus events.EventBus, ref core.Ref, name, sourceID, member string, amount int) (WhenGivenDone, error) {
	var applied *dnd5eEvents.HealingAppliedEvent
	id, err := dnd5eEvents.HealingAppliedTopic.On(bus).Subscribe(ctx, func(_ context.Context, event dnd5eEvents.HealingAppliedEvent) error {
		if event.TargetID == member {
			applied = &event
		}
		return nil
	})
	if err != nil {
		return WhenGivenDone{}, fmt.Errorf("watch healing applied: %w", err)
	}
	fixed := amount
	calculation := &dnd5eEvents.RollCalculation{
		Components: []dnd5eEvents.RollComponent{{
			Source:   dnd5eEvents.RollSource{Ref: &ref, Name: name, SourceID: sourceID},
			Modifier: &fixed,
		}},
		Total: amount,
	}
	sourceRef := ref
	publishErr := dnd5eEvents.HealingReceivedTopic.On(bus).Publish(ctx, dnd5eEvents.HealingReceivedEvent{
		TargetID: member, Amount: amount, Calculation: calculation,
		Source: ref.ID, SourceRef: &sourceRef, SourceName: name,
	})
	if err := errors.Join(publishErr, bus.Unsubscribe(ctx, id)); err != nil {
		return WhenGivenDone{}, err
	}
	if applied == nil {
		return WhenGivenDone{}, fmt.Errorf("%w: no sheet applied the heal to %q", ErrBadStep, member)
	}
	return WhenGivenDone{
		Amount: amount, Applied: applied.Applied,
		HitPointsBefore: applied.HPBefore, HitPointsAfter: applied.HPAfter,
	}, nil
}

// dosOf is the dos of answers.
func dosOf(answers []sourced) []status.Do {
	out := make([]status.Do, 0, len(answers))
	for _, a := range answers {
		out = append(out, a.Do)
	}
	return out
}

// takeStatus gives st to to, who holds held ([status.Held.Take]): what the
// statuses it replaced and st itself did, what is held after, and what
// ended. It is the one landing of a status on a holder in this package,
// held to that by TestEveryLandingAsksWhetherItsHolderCanHoldIt, and it
// asks first whether to can hold st at all ([status.Holdable] over its own
// sheet): a creature given a status it cannot answer would refuse every
// read of that question for as long as it holds it (a speed: every turn
// crossing of its fight), so the giving is refused here, in words, instead
// (rpg-project#2072). A place holds what it is given: it is asked no sheet
// question.
//
// Errors: a status to cannot hold ([ErrGivingRefused] and
// [status.ErrCannotHold], naming to); a status with a resource whose size
// its giver did not fill ([ErrBadStep]); held is unchanged either way.
func (c *courier) takeStatus(to string, held status.Held, st status.Status) ([]status.Do, status.Held, []generic.Gone, error) {
	if facts, creature := sheetFactsOf(c.cast, to); creature {
		if err := status.Holdable(st, facts); err != nil {
			return nil, held, nil, fmt.Errorf("%w: %s cannot hold %s: %w",
				ErrGivingRefused, c.cast.nameOf(to), status.TitleOf(status.Held{st}, st.Name), err)
		}
	}
	dos, after, gone, err := held.Take(st)
	if err != nil {
		return nil, held, nil, fmt.Errorf("%w: %s cannot be taken: %w", ErrBadStep, st.Name, err)
	}
	return dos, after, gone, nil
}

// built is the status s gives to to by step, as its landing builds it:
// the giver and origin holes filled from s unless step's With says, the
// link filled where the status reads one, given by the game under step's
// link; and who gives it.
//
// Errors: [ErrGivingRefused] when the game cannot give it (a number its
// resource is sized by, a hole it fills, that the giving does not supply).
func (c *courier) built(s sourced, step status.Apply, to string) (status.Status, string, error) {
	with := maps.Clone(step.With)
	if with == nil {
		with = map[string]any{}
	}
	if _, said := with[status.GiverHole]; !said {
		with[status.GiverHole] = s.Holder
	}
	giver, _ := with[status.GiverHole].(string)
	if _, said := with[status.FromHole]; !said && !s.From.IsZero() {
		with[status.FromHole] = s.From.String()
	}
	if err := c.fillLink(step, with); err != nil {
		return status.Status{}, "", fmt.Errorf("%w: %s's %s gives %s to %s: %w", ErrGivingRefused, s.Holder, s.Status, step.Status, to, err)
	}
	given, err := c.game.Give(&status.GiveInput{ID: step.Status, With: with})
	if err != nil {
		return status.Status{}, "", fmt.Errorf("%w: %s's %s gives %s to %s: %w", ErrGivingRefused, s.Holder, s.Status, step.Status, to, err)
	}
	st := given.Status
	st.Link = step.Link
	return st, giver, nil
}

// riderNotHeld asks, before a giving that RIDES another outcome begins,
// whether its receiver can hold it ([status.Holdable] over the receiver's
// sheet, the question the one landing asks, [courier.takeStatus]). One it
// cannot hold is not given: it is told on [Output.Refused] as the
// receiver's sheet's refusal, in its words, and the caller skips the
// giving, so nothing is heard on Given and nothing is spent. A place, or a
// receiver with no sheet in the cast, is asked nothing.
//
// THE RULE (rpg-project#2072, comment 8260614423), the one #1932 drew for
// a second giving: a give that is the POINT of an action (a player's
// chosen giving, an ability's or a cast's effect) refuses the action
// whole; a give that RIDES another outcome (a strike's hit, a failed
// save) is told as not landing for the receiver who cannot take it, and
// the outcome it rode still happens. A monster's blow whose rider its
// target cannot hold still lands, so its turn can pass. The rider doors
// ask this; every other giving reaches the landing's refusal as an error.
//
// Errors: the building's ([courier.built]).
func (c *courier) riderNotHeld(s sourced, step status.Apply) (bool, error) {
	st, refused, err := c.riderRefusal(s, step)
	if err != nil || refused == nil {
		return false, err
	}
	c.refused = append(c.refused, RefusedStep{
		Holder: step.To, Status: step.Status, Name: copyTitle(st), Link: step.Link,
		Why: "cannot be held: " + refused.Error(),
	})
	return true, nil
}

// riderRefusal is [courier.riderNotHeld]'s question, told nowhere: the
// status step gives as built, and why its receiver cannot hold it (nil when
// it can, or when the receiver is a place or has no sheet in the cast). A
// door asks it alone to know, before a die, whether any rider could land.
//
// Errors: the building's ([courier.built]).
func (c *courier) riderRefusal(s sourced, step status.Apply) (st status.Status, refusal error, err error) {
	facts, creature := sheetFactsOf(c.cast, step.To)
	if !creature {
		return status.Status{}, nil, nil
	}
	st, _, err = c.built(s, step, step.To)
	if err != nil {
		return status.Status{}, nil, err
	}
	// Every error Holdable returns is its refusal ([status.ErrCannotHold]
	// wraps each): there is no other failure to tell apart from it.
	return st, status.Holdable(st, facts), nil
}

// heldLink is one holder's application: who holds it and its link.
type heldLink struct{ Holder, Link string }

// unasked says whether s is a question (a save, a roll, an offer) of a
// status that is not to be asked it. THE RULE: an ended status is not
// asked again in the hearing that ended it. A status that ended in
// frame's hearing, by the event itself (ends_on damaged on a blow that
// also asks its save_when) or by an earlier step of the same hearing, and
// is not held again, asks nothing more there: no die, nothing on Saved.
// Likewise a status whose count runs out at the boundary being carried
// ([courier.lapsing]) asks nothing at that boundary: it ends expired.
// What a status does as it ends (its leaving) is no question and is
// carried.
func (c *courier) unasked(frame *courierFrame, s sourced) bool {
	switch s.Do.(type) {
	case status.AskSave, status.AskRoll, status.Offer:
	default:
		return false
	}
	if s.Link != "" && c.lapsing[heldLink{s.Holder, s.Link}] {
		return true
	}
	ended := false
	for _, g := range c.gone[frame.goneFrom:] {
		if g.Holder == s.Holder && g.Gone.Status == s.Status && g.Gone.Link == s.Link && !g.Renewed {
			ended = true
			break
		}
	}
	if !ended {
		return false
	}
	for _, st := range c.heldBy(s.Holder) {
		if st.Name == s.Status && st.Link == s.Link {
			return false
		}
	}
	return true
}

// grant carries a grant step ([status.Grant]) to its holder's own sheet,
// the one door a grant reaches a sheet by: [character.Character]'s
// GrantFromStatus banks it into the turn the holder is in;
// [monster.Monster]'s refuses it (no monster attack spends it yet). A
// sheet's refusal is the sheet's to make and is told on [Output.Refused]
// ([RefusedStep]), never an error: the turn, the giving or the hearing the
// grant was one step of still happens (rpg-project#2013). A character
// with no turn (outside a fight) refuses it the same way; one in a fight
// off its own turn banks into its current turn, which its next seed
// empties. A holder with no sheet in the cast is told the same way.
//
// Errors: [ErrStepLimit]; a grant [status.Grant.Check] refuses, a step
// written wrong past Decode ([ErrBadStep]).
func (c *courier) grant(s sourced, d status.Grant, at courierEvent) error {
	if err := c.spend(s, at); err != nil {
		return err
	}
	if err := d.Check(); err != nil {
		return fmt.Errorf("%w: %s's %s grants: %w", ErrBadStep, s.Holder, s.Status, err)
	}
	var refused error
	if ch, ok := c.cast.Character(s.Holder); ok {
		refused = ch.GrantFromStatus(d)
	} else if mon, ok := c.cast.Monster(s.Holder); ok {
		refused = mon.GrantFromStatus(d)
	} else {
		refused = fmt.Errorf("%s has no sheet in this call to hold %s", s.Holder, d.Words())
	}
	if refused != nil {
		c.refused = append(c.refused, RefusedStep{
			Holder: s.Holder, Status: s.Status, Name: s.Title, Link: s.Link, Step: status.SayDo(d), Why: refused.Error(),
		})
	}
	return nil
}

// fillLink fills step's link into with ([status.LinkHole]) when the status
// given reads one ([status.Game.ReadsLink]): a status given under a link
// that names that link (one that gives its partner under it, or ends when
// its partner leaves; Frenzy's frenzied and its raging). A status that
// reads none saves no link key. A giving with no link, or whose With
// already names one, is left as it is.
//
// Errors: the game's, for a status it does not have or cannot read.
func (c *courier) fillLink(step status.Apply, with map[string]any) error {
	if step.Link == "" {
		return nil
	}
	if _, said := with[status.LinkHole]; said {
		return nil
	}
	reads, err := c.game.ReadsLink(step.Status)
	if err != nil {
		return err
	}
	if reads {
		with[status.LinkHole] = step.Link
	}
	return nil
}
