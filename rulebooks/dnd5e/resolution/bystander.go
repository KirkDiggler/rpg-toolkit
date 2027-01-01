// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/gamectx"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// bystander.go is what a creature hears of a roll that is not its own
// (rpg-toolkit#3312, rpg-project#1949): other_attacked before an attack's
// d20, and other_rolled after any d20, beside the roller's own rolled.
//
// ONE RULE FOR A BYSTANDER THAT CANNOT ANSWER ([courier.hearBystander]):
// a status of a bystander's whose answer Depends on a fact the world
// cannot give (an unknown stance: a creature the encounter does not
// place) refuses that bystander's firing and no one else's. Nothing the
// bystander holds fires on that event, the refusal is told on the
// output in the status's own words ([RefusedStep]), and the roller's
// action goes on. It once failed the attacker's whole strike.
//
// ONE PATH AFTER THE ROLL ([courier.afterTheRoll]): the roller hears
// rolled (its own Bardic Inspiration, Guidance), then each other creature
// in cast order hears other_rolled (Cutting Words). The strike and a
// door's check or save walk the same hearings through the same function;
// what each answers joins the roller's pending test after the die, and
// the test is settled only once every hearer has answered, so a
// subtracted die changes the total before the outcome is decided.

// hearBystander is subject heard by holder, a bystander, under the two
// rules every bystander moment keeps (other_attacked, other_rolled):
//
//   - ONLY A LISTENER IS ASKED. The event is built (by build, which is
//     where the world is read: stance, sight, distance, voice) and heard
//     only when a status holder holds listens on subject
//     ([heldListens]). Nearly every creature in play holds something,
//     and a bystander whose statuses do not listen costs nothing.
//   - A BYSTANDER THAT CANNOT ANSWER IS REFUSED ALONE. The refusal of
//     holder's own firing on subject ([cannotAnswer], made before
//     anything the holder holds fires) is told ([courier.refusedSteps])
//     and the hearing comes back empty, so the roller's action goes on.
//     A refusal made deeper (a taken offer's choice, another creature's
//     status) is not the bystander's and is returned as it is.
//
// A bystander is asked no offer under the roller's stop rule
// ([courier.pastTheDC]): the watch is lifted while it hears, so whether an
// offer is put never tells its chooser the outcome.
//
// Errors: build's; every other the hearing returns, a pause
// ([courierPaused]) included.
func (c *courier) hearBystander(ctx context.Context, holder string, subject generic.Subject, parts map[string][]string,
	build func() (generic.Event, error),
) (hearing, error) {
	if !heldListens(c.heldBy(holder), subject) {
		return hearing{}, nil
	}
	e, err := build()
	if err != nil {
		return hearing{}, err
	}
	at := courierEvent{Holder: holder, Event: e, Parts: parts}
	watched := c.rolled
	c.rolled = nil
	h, err := c.hear(ctx, at)
	c.rolled = watched
	if refusal, own := ownRefusal(err, holder, subject); own {
		c.refused = append(c.refused, refusal.refusedSteps()...)
		return hearing{}, nil
	}
	return h, err
}

// ownRefusal is err's [cannotAnswer] when it is holder's own, on subject:
// the one refusal a bystander moment tells and goes on past. Another
// creature's refusal, or holder's own on another subject (made deeper, by
// what a taken offer set going), is not, and the call fails with it.
func ownRefusal(err error, holder string, subject generic.Subject) (*cannotAnswer, bool) {
	var refusal *cannotAnswer
	if !errors.As(err, &refusal) || refusal.Holder != holder || refusal.Subject != string(subject) {
		return nil, false
	}
	return refusal, true
}

// rolledD20 is a d20 just rolled whose outcome is not yet decided: its
// kind (status.RollAttack, RollCheck or RollSave), its roller, the event
// the roller heard before the die (Base), the face kept, and the parts a
// step may name. open is the door's test the roller's stop rule watches
// ([courier.pastTheDC]), or nil for none (the strike keeps no stop rule).
type rolledD20 struct {
	Kind   generic.Value
	Roller string
	Base   generic.Event
	Face   int
	Parts  map[string][]string
	open   *openTest
}

// afterTheRoll hears the after-the-roll moment at of d: at 0, the roller
// hears rolled ([statusRolledEvent]) under its stop rule when d has one;
// at i > 0, the i-th creature of [courier.rollBystanders] hears
// other_rolled ([statusOtherRolledEvent]) as a bystander
// ([courier.hearBystander]). done is true, and nothing is heard, when at
// is past the last bystander.
//
// Errors: an event that cannot be built; the hearing's, a pause included.
func (c *courier) afterTheRoll(ctx context.Context, d rolledD20, at int) (h hearing, done bool, err error) {
	if at == 0 {
		e, err := statusRolledEvent(d.Kind, d.Base, d.Face)
		if err != nil {
			return hearing{}, false, err
		}
		stop := func() {}
		if d.open != nil {
			stop = c.watchRolled(d.open, len(c.frames))
		}
		h, err := c.hear(ctx, courierEvent{Holder: d.Roller, Event: e, Parts: d.Parts})
		stop()
		return h, false, err
	}
	others := c.rollBystanders(d.Roller)
	if at > len(others) {
		return hearing{}, true, nil
	}
	holder := others[at-1]
	h, err = c.hearBystander(ctx, holder, status.OtherRolled, d.Parts, func() (generic.Event, error) {
		return statusOtherRolledEvent(ctx, c.cast, d.Kind, d.Roller, holder, d.Face)
	})
	return h, false, err
}

// heldListens is whether any status of held would hear subject at all: an
// effect on it, an effect counted once per it (its mark is reset there),
// an ending on it, or an ending put off by it (Unless: its kept mark is
// set there, so the ending's next firing is put off). It reads the
// statuses' own declarations, as the rulebook wrote them ([status.Status]
// Effects' On and OncePer, Ends' On and Unless): resolution keeps no list
// of who listens to what. It is a second reading of what
// [generic.Held.Hear] consumes, so a guard test walks every field of those
// shapes that names subjects and fails on one this does not read.
func heldListens(held status.Held, subject generic.Subject) bool {
	for _, st := range held {
		for _, effect := range st.Effects {
			if slices.Contains(effect.On, subject) || slices.Contains(effect.OncePer, subject) {
				return true
			}
		}
		for _, ending := range st.Ends {
			if slices.Contains(ending.On, subject) || slices.Contains(ending.Unless, subject) {
				return true
			}
		}
	}
	return false
}

// rollBystanders is every creature in the call but roller, in cast order:
// who hears other_rolled ([status.OtherRolled], "heard by each creature
// but the roller"). An attack's target is one: a Lore bard attacked may
// cut the roll against her.
func (c *courier) rollBystanders(roller string) []string {
	var out []string
	for _, id := range c.cast.order {
		if id != roller {
			out = append(out, id)
		}
	}
	return out
}

// statusOtherRolledEvent is roller's d20 as holder hears it:
// [status.OtherRolled], carrying exactly the facts the rulebook lists for
// it, each from the world the call installed, and left out when the
// world cannot give it (a when that reads it Depends; never guessed):
//   - roll_kind: kind.
//   - roller: roller's id.
//   - roller_ally: yes when holder's stance toward roller is allied, no
//     when it is known and not (neutral, hostile, either in no faction);
//     out when the encounter cannot say (a creature it does not place).
//     A NEUTRAL ROLLER IS NO ALLY, so Cutting Words is offered on its
//     roll: the 2014 feature needs no enemy ("a creature that you can see
//     within 60 feet of you"), and roller_ally is the game's one
//     narrowing of it.
//   - seen: whether holder sees roller, as the installed visibility says.
//   - within_60ft: whether roller stands within 60 feet of holder, on the
//     installed room's grid; out when either is not on it.
//   - holder_heard: whether ROLLER hears HOLDER's voice
//     ([LiveWorld.HearsVoiceOf] with roller the listener), out with no
//     world or an answer it cannot work out.
//
// Numbers: holder's own, and roll, the d20's face: never the total, what
// it is rolled against nor the outcome (the post-roll design's R7).
//
// Errors: a roll kind that is not one of the three ([ErrBadAction]); a
// holder that is the roller or empty ([ErrNilInput]).
func statusOtherRolledEvent(ctx context.Context, cast *Participants, kind generic.Value, roller, holder string,
	face int,
) (generic.Event, error) {
	switch kind {
	case status.RollAttack, status.RollSave, status.RollCheck:
	default:
		return generic.Event{}, fmt.Errorf("%w: %q is not a roll kind", ErrBadAction, kind)
	}
	if holder == "" || holder == roller {
		return generic.Event{}, fmt.Errorf("%w: other_rolled is heard by a creature other than the roller, not %q", ErrNilInput, holder)
	}
	facts := generic.Facts{status.FacetRollKind: kind, status.FacetRoller: generic.Value(roller)}
	if view, ok := gamectx.CastOf(ctx); ok {
		if stance, known := authoritativeStance(view, holder, roller).Get(); known {
			facts[status.FacetRollerAlly] = pick(stance == contributions.StanceAllied, status.Yes, status.No)
		}
	}
	if sight, ok := gamectx.Visibility(ctx); ok {
		if sees, known := sight.SeesWithin(holder, roller, math.MaxInt); known {
			facts[status.FacetSeen] = pick(sees, status.Yes, status.No)
		}
	}
	if room, ok := gamectx.Room(ctx); ok {
		from, placed := room.GetEntityPosition(holder)
		to, rollerPlaced := room.GetEntityPosition(roller)
		if placed && rollerPlaced {
			feet := int(math.Round(room.GetGrid().Distance(from, to))) * encounter.FeetPerCell
			facts[status.FacetWithin60ft] = pick(feet <= 60, status.Yes, status.No)
		}
	}
	if live := liveOf(ctx); live != nil {
		if hears, known := live.HearsVoiceOf(encounter.MemberID(roller), encounter.MemberID(holder)); known {
			facts[status.FacetHolderHeard] = pick(hears, status.Yes, status.No)
		}
	}
	numbers := statusHolderNumbers(cast, holder)
	numbers[statusNumberRoll] = face
	return generic.Event{Subject: status.OtherRolled, Facts: facts, Numbers: numbers}, nil
}
