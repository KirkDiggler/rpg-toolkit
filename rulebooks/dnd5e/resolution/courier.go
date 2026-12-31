// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// courier.go raises an event at a participant's held statuses and carries
// what they do: the answers go back to the door that raised it, the steps
// are carried here ([courier.carry]), and every status that ended is
// recorded and told ([courier.linkEnded]). A question is asked and never
// heard ([courier.ask]).

// courierStepLimit is how many steps one interaction may carry, across all
// its resumes: a status that gives itself on being given stops here rather
// than running forever.
const courierStepLimit = 100

// courierMark is the prefix of the mark the courier sets on each held status
// while it hears, so that it can tell which ended. It is never saved.
const courierMark = "courier "

// heldSource names one held status: who holds it, its name and its link.
// Label, on the source of an answer, is the words the answer names its
// case by ([status.LabelOf]): shown in place of the status's title when
// set ([courier.rollSource]).
type heldSource struct {
	Holder string `json:"holder"`
	Status string `json:"status"`
	Link   string `json:"link,omitempty"`
	Label  string `json:"label,omitempty"`
}

// sourced is one do and the held status that did it, or the door that
// did it: a door names its holder (the actor) and its own id as Status.
// From is what the do came from, written by the courier's give as the
// status given's origin ([status.FromHole]) when the giving names none:
// the door's whole ref (the ability, the spell, the thing, the attack, the
// compelling word, a line's content source) or a site's own origin (a
// line's prop or creature), or the applying status's ref for a held
// status's own step. The zero Origin gives none: a giving nothing gave
// records nothing.
type sourced struct {
	Holder, Status, Link string
	Do                   status.Do
	From                 status.Origin
	// Title is what a player is shown for the held copy that did Do
	// ([copyTitle]); empty for a step no held copy made.
	Title string
}

// heldSourced is the do d of the held status st, held by holder: its
// origin is st itself, or, for a status a place holds, the place
// ([courier.originOf]); its title is st's own ([copyTitle]).
func (c *courier) heldSourced(holder string, st status.Status, d status.Do) sourced {
	return sourced{Holder: holder, Status: st.Name, Link: st.Link, Do: d, From: c.originOf(holder, st.Name), Title: copyTitle(st)}
}

// unfilled is why holder's status st could not be filled with the numbers
// asked on subject ([status.FillFor]). A number the holder does not have
// ([status.ErrNoNumber]: Martial Arts given to a creature with no monk
// level) is a fact about this holder, not a broken rulebook, and is said
// in the player's words ([unreadableStatus]); anything else is a step this
// build cannot read, said in the engine's.
//
// dos are the status's dos on subject; the ones that cannot be filled are
// the step the refusal names ([unreadableStatus.Step]).
func unfilled(holder string, st status.Status, dos []status.Do, numbers map[string]int, subject string, err error) error {
	if errors.Is(err, status.ErrNoNumber) {
		var said []string
		for _, d := range dos {
			if _, one := status.FillFor(st, []status.Do{d}, numbers); one != nil {
				said = append(said, status.SayDo(d))
			}
		}
		return &unreadableStatus{
			Holder: holder, Status: st.Name, Title: copyTitle(st), Link: st.Link,
			Step: strings.Join(said, ", "), Subject: subject, Err: err,
		}
	}
	return fmt.Errorf("%w: %s's %s on %q: %w", ErrBadStep, holder, st.Name, subject, err)
}

// unreadableStatus is a held status whose answer reads a number its holder
// does not have: a fighter given Martial Arts has no monk level, so
// Martial Arts cannot say what die the fighter's dagger rolls. Error is the
// player's words, in the voice of a [status.UseConflict]: the copy's title
// alone ("Martial Arts cannot be used by this creature"). No id is in it:
// not the holder's, the status's, the question's, nor the number's
// ("monk_level"), which stays on Err for logs. A sentence that names the
// number in words ("needs a monk level") waits on the rulebook giving the
// number's name as a field (a typed missing-number error); this package
// does not parse another module's text for it. It is [ErrBadStep] and
// [status.ErrNoNumber] to errors.Is, so
// a caller that refuses the whole interaction on a bad step still does,
// and the projection can refuse only the one attack that needed the number
// ([wieldAll]).
type unreadableStatus struct {
	// Holder is the id of the creature holding the status.
	Holder string
	// Status is the status's name ("martial_arts").
	Status string
	// Title is the held copy's title, as a player is shown it ([copyTitle]).
	Title string
	// Link is the held copy's link; empty for one held under none.
	Link string
	// Step is, in words ([status.SayDo]), what the status would have done
	// that reads the missing number.
	Step string
	// Subject is the question the status was answering ("weapon").
	Subject string
	// Err is the rulebook's: it names the number ("no number called
	// \"monk_level\"").
	Err error
}

func (u *unreadableStatus) Error() string {
	return u.Title + " " + unreadableWhy
}

// unreadableWhy is why an [unreadableStatus] is refused, in a player's
// words, without the status's title.
const unreadableWhy = "cannot be used by this creature"

// refusedSteps is the refusal as a player reads it: the one copy, the step
// that reads the number, and why.
func (u *unreadableStatus) refusedSteps() []RefusedStep {
	return []RefusedStep{{Holder: u.Holder, Status: u.Status, Name: u.Title, Link: u.Link, Step: u.Step, Why: unreadableWhy}}
}

// Unwrap is [ErrBadStep] and the rulebook's error, so errors.Is finds both
// and [status.ErrNoNumber] through it.
func (u *unreadableStatus) Unwrap() []error { return []error{ErrBadStep, u.Err} }

// refusalKind is [RefusedNoNumber].
func (u *unreadableStatus) refusalKind() RefusalKind { return RefusedNoNumber }

// copyTitle is what a player is shown for the one copy st: its own Title
// (typed at its giving, "Poison Immunity"), or its name when it has none.
// A title looked up by id ([status.TitleOf]) is the first copy's, and two
// copies of one id titled apart would both read as the first.
func copyTitle(st status.Status) string {
	if st.Title != "" {
		return st.Title
	}
	return st.Name
}

// originOf is what a step of holder's status id records as the origin of
// what it gives: the status itself, or the place when holder is a place
// (what a place gives an occupant records the place, [status.OriginPlace]).
func (c *courier) originOf(holder, id string) status.Origin {
	if c.isPlace(holder) {
		return status.OriginOfPlace(holder)
	}
	return status.OriginOfRef(status.RefOf(id))
}

// source is the held status that did s.
func (s sourced) source() heldSource {
	return heldSource{Holder: s.Holder, Status: s.Status, Link: s.Link}
}

// answerSource is the held status that did s as the source of its answer,
// named by the answer's own case when it names one ([status.LabelOf]).
func (s sourced) answerSource() heldSource {
	src := s.source()
	src.Label = status.LabelOf(s.Do)
	return src
}

// courierEvent is one event raised at one participant: the holder, the
// event as the facts maker built it, and the parts of the happening a step
// may name ("attacker", "target", "saver").
type courierEvent struct {
	Holder string              `json:"holder"`
	Event  generic.Event       `json:"event"`
	Parts  map[string][]string `json:"parts,omitempty"`
}

// hearing is what one hearing came to: the answers for the door, including
// those the carried steps brought back, and the steps that were carried.
type hearing struct {
	Answers []sourced
	Steps   []sourced
}

// goneRecord is one status that ended in this call.
type goneRecord struct {
	Holder string
	Title  string
	Gone   generic.Gone
	// GivenBy is the status whose giving the holder heard when this one
	// ended, when it ended on that giving ([status.Given]); empty
	// otherwise.
	GivenBy string
	// Saved is the status as it was held when it ended, saved; nil when it
	// could not be saved. A concentration break reads its spell from it.
	Saved *status.Data
	// Inert is why the status was held inert when it ended ([status.InertOf]):
	// a world status whose entry left the list, changed, broke or clashed
	// keeps its link and still truly ends, and is worded by its reason
	// alone ([courier.endedWords]). Empty for a status that played.
	Inert status.InertReason
	// Renewed is whether a giving that starts over replaced this status
	// with its own remade one ([giveStatusMachine.renew]): the giving
	// tells it, so it is no ending of its own ([courier.endedResults]).
	Renewed bool
	// act is one past the index in the call's acts of the status damage
	// whose hurt ended this one, told with that act
	// ([StatusAct.ConcentrationBreaks]); 0 when no act caused it.
	act int
	// place says Holder is a place, not a participant: its ending is told
	// as a place's ([PlaceEnded]), never in a member-addressed list.
	place bool
	// quiet is whether the copy that ended is one no player is told of
	// ([status.Game.QuietHeld], asked of the copy as it was held, so a copy
	// whose world entry is gone or broken keeps its own): a keeper's or a
	// group's record, a place's marker, and every status that declares
	// [status.ToldNever]. Its ending is in no list and named nowhere
	// ([goneRecord.untold]).
	quiet bool
}

// givenRecord is one giving a step made: who was given what by whom, and
// whether a status of the recipient's stopped it. Giver is the giver the
// status was given with ([status.GiverHole]): what the With names, else the
// holder of the status that gave it.
type givenRecord struct {
	Holder, Status, Giver, Link string
	// Given is what the status was given with, as its saved With is keyed
	// ([status.GivenKey]): the text a sighting row carries, which tells two
	// copies one holder holds under one link apart. Empty for a giving
	// stopped before it landed, and for one the holder ignored because it
	// already held the status (no copy of this giving is held).
	Given   string
	Stopped bool
	// Title is what a player is shown for the copy this giving put on the
	// holder ([copyTitle]); empty when no copy of it is held.
	Title string
	// Replaced are the copies this giving replaced and the holder holds
	// again in their place ([courier.renew]): no ending of the call's
	// ([courier.endedResults]), they are told beside the giving, ahead of
	// it, with the reason [generic.Replaced] ([appliedStatuses]).
	Replaced []goneRecord
	// Deepened is the leaf's report when this giving deepened the copy the
	// holder already held ([courier.deepen]): no copy of the giving is
	// held, so Link (the giving's) names nothing held, and the copy a
	// telling names is the report's, by its link ([givenRecord.heldLink]).
	// Given is that copy's, and Title is empty (no copy of this giving is
	// held). Nil for every other giving.
	Deepened *generic.Deepened
	// From is what this giving came from ([status.OriginOf] of the status
	// as this giving gave it), never the held copy's for a deepening;
	// FromLink is the link of the held copy whose step made it (empty for
	// a door's, and for a step of a status held under no link).
	// [ImposedEffect.From] tells them.
	From     status.Origin
	FromLink string
	// Keeper is whether this giving is a cast's keeper, told by the cast
	// as its concentration and lasting and never as a status given
	// ([castMachine.statusKeep]).
	Keeper bool
	// Told is whether a teller has told this giving: a door's own list
	// ([appliedStatuses], [givenEffects]) sets it as it reads it, so what
	// no door told is left for the call's own list
	// ([courier.untoldGivings]). One teller per giving.
	Told bool
	// quiet is whether the status given is one no player is told of
	// ([status.Game.QuietHeld] of the copy given): a keeper's or a group's
	// record, a place's marker, and every status that declares
	// [status.ToldNever]. It is in no list of givings and named nowhere
	// ([givenRecord.untold]).
	quiet bool
}

// heldLink is the link of the copy g's giving left its holder holding:
// the giving's own, or, for a giving that deepened a held copy, that
// copy's, which is the first giving's ([givenRecord.Deepened]).
func (g givenRecord) heldLink() string {
	if g.Deepened != nil {
		return g.Deepened.Link
	}
	return g.Link
}

// instanceDetail is what the status g gave says of itself as given, the
// statuses path's [conditions.InstanceDetailOf]: the word it compels its
// holder to obey ([status.Compelled], Command's approach, grovel or flee),
// asked of the status as its holder holds it on [status.Sheet]. Empty for
// a status that says nothing of itself, and for one no longer held.
func (c *courier) instanceDetail(g givenRecord) string {
	for _, st := range c.heldBy(g.Holder) {
		if st.Name != g.Status || st.Link != g.heldLink() {
			continue
		}
		if compelled, _, ok := status.CompelledBy(status.Held{st}.Ask(generic.Event{Subject: status.Sheet})); ok {
			return compelled.Word
		}
		return ""
	}
	return ""
}

// untold is whether g is no giving anyone is told, in any list of givings
// ([givenEffects], [appliedStatuses]): a giving stopped before it landed
// ([givenRecord.Stopped]), or a giving of a status no player is told of
// ([givenRecord.quiet]): a keeper's record or a group's, which is the
// giving's own keeping and never a status given, a place's marker, and a
// status that declares [status.ToldNever]. Its endings' twin is
// [goneRecord.untold].
func (g givenRecord) untold() bool {
	return g.Stopped || g.quiet
}

// givenTitle is what a player is shown for g's status: the title of the
// copy g put on its holder, or, for a giving the holder ignored because it
// already held the status, the held status's ([status.TitleOf]).
func (c *courier) givenTitle(g givenRecord) string {
	if g.Title != "" {
		return g.Title
	}
	return status.TitleOf(c.heldBy(g.Holder), g.Status)
}

// spoken is what one held status said and did at one firing: its answers
// to the subject, the dos of the effects that applied and, when it ended,
// why and what it did as it ended.
type spoken struct {
	status  status.Status
	answers []status.Answer
	dos     []status.Do
	why     generic.Value
}

// hear raises at's event at everything its holder holds and carries what
// they do. The holder's own numbers lie beneath the event's.
//
// It refuses the whole firing, changing nothing, when any status's answer
// Depends on a fact the event leaves out ([ErrStatusCannotAnswer], naming
// the holder, the status, the subject and why). Otherwise the statuses hear
// the event, each one's dos are filled with the numbers ([status.FillFor]),
// every status that ended is recorded and every link it carried is told
// ([courier.linkEnded]), and the steps are carried in order. The answers,
// each named by its status, come back with the answers the carried steps
// brought back (a save's result, a choice).
//
// Errors: [ErrStatusCannotAnswer]; a number a do names that is missing
// ([ErrBadStep], naming the status); [ErrAskHearDisagree]; whatever
// carrying a step returns.
func (c *courier) hear(ctx context.Context, at courierEvent) (hearing, error) {
	return c.fireAt(ctx, at, -1)
}

// ask is what everything at's holder holds would answer to at's event, each
// named by its status, with its numbers filled. It changes nothing. A
// question (armor class, sheet, speed …) is asked this way and never heard.
//
// Errors: [ErrStatusCannotAnswer]; a missing number ([ErrBadStep]).
func (c *courier) ask(at courierEvent) ([]sourced, error) {
	held := c.heldBy(at.Holder)
	if len(held) == 0 {
		return nil, nil
	}
	e := c.numbered(at)
	said, err := c.said(at.Holder, held, -1, e)
	if err != nil {
		return nil, err
	}
	spoke, err := splitAnswers(held, -1, e.Subject, said)
	if err != nil {
		return nil, err
	}
	var out []sourced
	for _, sp := range spoke {
		filled, err := status.FillFor(sp.status, sp.dos, e.Numbers)
		if err != nil {
			return nil, unfilled(at.Holder, sp.status, sp.dos, e.Numbers, string(e.Subject), err)
		}
		for _, d := range filled {
			out = append(out, c.heldSourced(at.Holder, sp.status, d))
		}
	}
	return out, nil
}

// fireAt is hear with only the status at index only hearing, or everything
// held when only is negative.
func (c *courier) fireAt(ctx context.Context, at courierEvent, only int) (hearing, error) {
	held := c.heldBy(at.Holder)
	if len(held) == 0 || only >= len(held) {
		return hearing{}, nil
	}
	// The taking just answered, when this is its choice's hearing, is
	// claimed before anything this hearing ends can carry a hearing of
	// its own.
	taking := c.taking
	c.taking = nil
	e := c.numbered(at)
	said, err := c.said(at.Holder, held, only, e)
	if err != nil {
		return hearing{}, err
	}
	marked := markHeld(held)
	var dos []status.Do
	var after status.Held
	var gone []generic.Gone
	if only < 0 {
		dos, after, gone = marked.Hear(e)
	} else {
		dos, after, gone = marked.HearAt(only, e)
	}
	spoke, err := attribute(marked, only, e.Subject, said, dos, after, gone)
	if err != nil {
		return hearing{}, fmt.Errorf("%w: %s on %q: %w", ErrAskHearDisagree, at.Holder, e.Subject, err)
	}
	answers, steps, err := c.fillSpoken(at.Holder, e, spoke)
	if err != nil {
		return hearing{}, err
	}
	steps = offersLast(steps)
	c.held[at.Holder] = unmarkHeld(after)
	goneFrom := len(c.gone)
	c.recordGone(at.Holder, held, gone)
	c.goneOnGiving(len(gone), e)
	if err := c.linkEnded(ctx, at.Holder, gone, at.Parts); err != nil {
		return hearing{}, err
	}
	joined, err := c.run(ctx, &courierFrame{Event: at, Remaining: steps, Joined: answers, Taking: taking, goneFrom: goneFrom, goneSet: true})
	if err != nil {
		return hearing{}, err
	}
	return hearing{Answers: joined, Steps: steps}, nil
}

// offersLast is steps with every status that offers moved behind those
// that do not, each status's steps kept whole and in its author's order
// (a roll an author put after its offer still waits behind the offer).
// What a hearing does on its own (a concentration save the hurt asks, a
// giving, an ending) settles before anyone is asked to spend on it: an
// offer that stops the call to ask then stops it after those, so they are
// told at the pause, whatever order the holder's statuses were given in.
func offersLast(steps []sourced) []sourced {
	type whose struct{ holder, status, link string }
	offering := map[whose]bool{}
	for _, s := range steps {
		if _, offer := s.Do.(status.Offer); offer {
			offering[whose{s.Holder, s.Status, s.Link}] = true
		}
	}
	if len(offering) == 0 {
		return steps
	}
	out := make([]sourced, 0, len(steps))
	var later []sourced
	for _, s := range steps {
		if offering[whose{s.Holder, s.Status, s.Link}] {
			later = append(later, s)
			continue
		}
		out = append(out, s)
	}
	return append(out, later...)
}

// numbered is at's event with the holder's own numbers beneath its own.
func (c *courier) numbered(at courierEvent) generic.Event {
	e := at.Event
	numbers := statusHolderNumbers(c.cast, at.Holder)
	maps.Copy(numbers, e.Numbers)
	e.Numbers = numbers
	return e
}

// said is what held (or only the status at only) answers to e, refused
// when any answer Depends on a fact e leaves out ([answerable]).
func (c *courier) said(holder string, held status.Held, only int, e generic.Event) ([]status.Answer, error) {
	var said []status.Answer
	if only < 0 {
		said = held.Ask(e)
	} else {
		said = held.AskAt(only, e)
	}
	if err := c.answerable(holder, held, e.Subject, said); err != nil {
		return nil, err
	}
	return said, nil
}

// answerable refuses said, holder's answers to subject, when any of them
// Depends on a fact the event leaves out: an effect's When or an ending's
// (Answer.Ending, which the leaf says only when its When Depends). A
// missing fact refuses the firing; it never fires as though false.
//
// held is what was asked, so the refusal names the copy that answered by
// its own title, and its words are the game's ([status.Game.WhyInWords]),
// which name a world status the sheet shows and never a quiet one. A copy
// no player is told of ([status.Game.QuietHeld]) still refuses, since a
// missing fact refuses whatever asked it, but is named nowhere: the
// refusal carries no status, no title and no step, only the words of the
// missing fact.
//
// Errors: [ErrStatusCannotAnswer] (a [*cannotAnswer]), naming the status
// and the fact.
func (c *courier) answerable(holder string, held status.Held, subject generic.Subject, said []status.Answer) error {
	for _, a := range said {
		if a.State != generic.Depends {
			continue
		}
		refusal := &cannotAnswer{Holder: holder, Status: a.Status, Link: a.Link, Subject: string(subject), Why: a.Why,
			Words: c.game.WhyInWords(a, "")}
		if a.At >= 0 && a.At < len(held) {
			refusal.Title = copyTitle(held[a.At])
			if c.game.QuietHeld(held[a.At]) {
				refusal.Status, refusal.Title, refusal.Link, refusal.quiet = "", "", "", true
				return refusal
			}
		} else if c.game.Quiet(a.Status) {
			refusal.Status, refusal.Link, refusal.quiet = "", "", true
			return refusal
		}
		if refusal.Title == "" {
			refusal.Title = a.Status
		}
		said := make([]string, 0, len(a.Do))
		for _, d := range a.Do {
			said = append(said, status.SayDo(d))
		}
		refusal.Step = strings.Join(said, ", ")
		return refusal
	}
	return nil
}

// cannotAnswer is [ErrStatusCannotAnswer] for one held copy: its answer to
// Subject Depends on a fact the event leaves out. Its Error is the engine's
// words, naming ids, as it always was; [cannotAnswer.refusedSteps] is how a
// player reads it.
type cannotAnswer struct {
	// Holder is the id of the creature holding the status.
	Holder string
	// Status is the status's name ("shillelagh").
	Status string
	// Title is the held copy's title ([copyTitle]).
	Title string
	// Link is the held copy's link; empty for one held under none.
	Link string
	// Step is, in words ([status.SayDo]), what the effect that could not
	// answer would do; empty for an ending, which does nothing but end.
	Step string
	// Subject is the question asked ("weapon").
	Subject string
	// Why is the leaf's: the fact that is missing ("weapon_slot is missing").
	// The engine's words ([cannotAnswer.Error]) carry it.
	Why string
	// Words is why in a player's words, from the rulebook's words for the
	// missing fact ([status.Game.WhyInWords]): "Depends on which hand holds the
	// weapon". The refused step carries it, never Why.
	Words string
	// quiet says the status that could not answer is one no player is
	// told of: Status, Title, Link and Step are empty, and the engine's
	// words ([cannotAnswer.Error]) name no status either.
	quiet bool
}

func (c *cannotAnswer) Error() string {
	name := c.Status
	if c.quiet {
		name = "status no player is told of"
	}
	return fmt.Sprintf("%s: %s's %s cannot answer %q: %s", ErrStatusCannotAnswer.Error(), c.Holder, name, c.Subject, c.Why)
}

// Unwrap is [ErrStatusCannotAnswer], so errors.Is finds it.
func (c *cannotAnswer) Unwrap() error { return ErrStatusCannotAnswer }

// refusalKind is [RefusedCannotAnswer].
func (c *cannotAnswer) refusalKind() RefusalKind { return RefusedCannotAnswer }

// refusedSteps is the refusal as a player reads it.
func (c *cannotAnswer) refusedSteps() []RefusedStep {
	return []RefusedStep{{Holder: c.Holder, Status: c.Status, Name: c.Title, Link: c.Link, Step: c.Step, Why: c.Words}}
}

// fillSpoken fills each status's dos with e's numbers and the numbers it
// was given with, and splits them into answers and steps, each named by its
// status.
func (c *courier) fillSpoken(holder string, e generic.Event, spoke []spoken) (answers, steps []sourced, err error) {
	for _, sp := range spoke {
		filled, err := status.FillFor(sp.status, sp.dos, e.Numbers)
		if err != nil {
			return nil, nil, unfilled(holder, sp.status, sp.dos, e.Numbers, string(e.Subject), err)
		}
		for _, d := range filled {
			one := c.heldSourced(holder, sp.status, d)
			step, err := isStep(d)
			if err != nil {
				return nil, nil, fmt.Errorf("%s's %s on %q: %w", holder, sp.status.Name, e.Subject, err)
			}
			if step {
				steps = append(steps, one)
			} else {
				answers = append(answers, one)
			}
		}
	}
	return answers, steps, nil
}

// isStep says whether d is a step the courier carries rather than an
// answer the door reads. The rulebook answers it ([status.RoleOf]):
// resolution keeps no list of kinds of its own, so a kind the rulebook
// adds is filed by the role it was made with.
//
// Errors: [ErrBadStep] for a do of no kind (nil), which is neither carried
// nor read.
func isStep(d status.Do) (bool, error) {
	role, err := status.RoleOf(d)
	if err != nil {
		return false, fmt.Errorf("%w: %w", ErrBadStep, err)
	}
	return role == status.RoleStep, nil
}

// markHeld is held with each status marked by its place, on copies of its
// marks, so the courier can tell after a hearing which statuses ended.
func markHeld(held status.Held) status.Held {
	out := make(status.Held, len(held))
	for i, st := range held {
		out[i] = markStatus(st, i)
	}
	return out
}

// markStatus is st marked as the status at place i.
func markStatus(st status.Status, i int) status.Status {
	marks := maps.Clone(st.Marks)
	if marks == nil {
		marks = map[string]bool{}
	}
	marks[courierMark+strconv.Itoa(i)] = true
	st.Marks = marks
	return st
}

// placeOf is the place st was marked with, or -1.
func placeOf(st status.Status) int {
	for mark := range st.Marks {
		if n, ok := strings.CutPrefix(mark, courierMark); ok {
			if i, err := strconv.Atoi(n); err == nil {
				return i
			}
		}
	}
	return -1
}

// unmarkHeld is held without the courier's marks.
func unmarkHeld(held status.Held) status.Held {
	out := make(status.Held, len(held))
	for i, st := range held {
		marks := maps.Clone(st.Marks)
		for mark := range marks {
			if strings.HasPrefix(mark, courierMark) {
				delete(marks, mark)
			}
		}
		if len(marks) == 0 {
			marks = nil
		}
		st.Marks = marks
		out[i] = st
	}
	return out
}

// splitAnswers splits said, the answers of before (or of the status at
// only) to subject, by status: each status answers once per effect on the
// subject, in order. The dos of each status's applying effects are its dos.
func splitAnswers(before status.Held, only int, subject generic.Subject, said []status.Answer) ([]spoken, error) {
	out := make([]spoken, len(before))
	next := 0
	for i, st := range before {
		out[i].status = st
		if only >= 0 && i != only {
			continue
		}
		for _, effect := range st.Effects {
			if !hearsSubject(effect, subject) {
				continue
			}
			if next >= len(said) || said[next].Status != st.Name {
				return nil, fmt.Errorf("the answers of %s run short", st.Name)
			}
			a := said[next]
			next++
			out[i].answers = append(out[i].answers, a)
			if a.State == generic.Applies {
				out[i].dos = append(out[i].dos, a.Do...)
			}
		}
	}
	if next != len(said) {
		return nil, fmt.Errorf("%d answers name no status", len(said)-next)
	}
	return out, nil
}

// hearsSubject says whether effect is on subject.
func hearsSubject(effect status.Effect, subject generic.Subject) bool {
	for _, on := range effect.On {
		if on == subject {
			return true
		}
	}
	return false
}

// attribute names each of dos by the status that did it: before is what
// was held (marked, [markHeld]), said what it answered, dos, after and gone
// what the hearing returned. A status whose mark is missing from after
// ended, with the next why in gone; what it did as it ended comes after its
// applying dos, as the leaf returns them (a fleeting status gone Done does
// nothing more). The dos named must be dos, in order, or the leaf's ask and
// hear disagree.
func attribute(before status.Held, only int, subject generic.Subject, said []status.Answer, dos []status.Do,
	after status.Held, gone []generic.Gone,
) ([]spoken, error) {
	spoke, err := splitAnswers(before, only, subject, said)
	if err != nil {
		return nil, err
	}
	stayed := map[int]bool{}
	for _, st := range after {
		stayed[placeOf(st)] = true
	}
	next := 0
	var named []status.Do
	for i := range spoke {
		if !stayed[i] {
			if next >= len(gone) {
				return nil, fmt.Errorf("%s ended and nothing says why", spoke[i].status.Name)
			}
			spoke[i].why = gone[next].Why
			next++
			if spoke[i].why != generic.Done {
				last, _, _ := status.Held{spoke[i].status}.Leave(func(status.Status) bool { return true }, spoke[i].why)
				spoke[i].dos = append(spoke[i].dos, last...)
			}
		}
		named = append(named, spoke[i].dos...)
	}
	if next != len(gone) {
		return nil, fmt.Errorf("%d statuses ended that were not held", len(gone)-next)
	}
	if len(named) != len(dos) || (len(dos) > 0 && !reflect.DeepEqual(named, dos)) {
		return nil, fmt.Errorf("asking said %d dos and hearing did %d", len(named), len(dos))
	}
	for i := range spoke {
		spoke[i].status = unmarkHeld(status.Held{spoke[i].status})[0]
	}
	return spoke, nil
}

// recordGone records each of gone, ended on holder, with its title read
// from what holder held before and the status as it was saved.
//
// A Gone names a status and its link only, and one holder can hold two
// copies of one status under one link (the animated armor's two
// immunities, one giving's status twice), so each is matched to the copy
// that left: of what holder held before, what it still holds now
// (c.held, set before this is called) is set aside by name, link and what
// it was given with ([givenKeyOf]), and each Gone takes the first copy
// of its name and link that is not still held.
func (c *courier) recordGone(holder string, before status.Held, gone []generic.Gone) {
	type copyKey struct{ name, link, given string }
	keyOf := func(st status.Status) copyKey {
		given, _ := givenKeyOf(st)
		return copyKey{st.Name, st.Link, given}
	}
	stays := map[copyKey]int{}
	for _, st := range c.held[holder] {
		stays[keyOf(st)]++
	}
	left := make([]bool, len(before))
	for i, st := range before {
		if k := keyOf(st); stays[k] > 0 {
			stays[k]--
			continue
		}
		left[i] = true
	}
	for _, g := range gone {
		record := goneRecord{Holder: holder, Title: status.TitleOf(before, g.Status), Gone: g, place: c.isPlace(holder),
			quiet: c.game.Quiet(g.Status)}
		match := -1
		for i, st := range before {
			if st.Name != g.Status || st.Link != g.Link {
				continue
			}
			if left[i] {
				match = i
				break
			}
			if match < 0 {
				match = i
			}
		}
		if match >= 0 {
			left[match] = false
			record.Title = copyTitle(before[match])
			record.Inert, _ = status.InertOf(before[match])
			record.quiet = c.game.QuietHeld(before[match])
			if d, err := status.ToData(before[match]); err == nil {
				record.Saved = &d
			}
		}
		c.gone = append(c.gone, record)
	}
	c.clearCounts(holder, before, gone)
}

// goneOnGiving names, on the last n statuses recorded gone, the status
// whose giving e is, when e is a giving ([status.Given]) and it says
// which. An ending's reason "given" then tells which giving ended it
// ([courier.endedResults]), as the legacy path's "given_<status>" did.
func (c *courier) goneOnGiving(n int, e generic.Event) {
	if e.Subject != status.Given || n == 0 {
		return
	}
	by := string(e.Facts[status.FacetStatus])
	for i := len(c.gone) - n; i < len(c.gone); i++ {
		c.gone[i].GivenBy = by
	}
}

// linkEnded tells everyone who still holds a status with the link of one of
// gone: each hears [status.LinkEnded] with the link and how many statuses
// with it the others hold, a holder the link's statuses reach that was not
// handed in counting as one ([courier.absentReach]). First, a holder left
// holding nothing under the link is let go of by its giver's reach
// ([courier.releaseReach]). The hearings cannot pause.
//
// Errors: [HolderNotHandedInError] for a giver to tell that was not handed
// in; whatever hearing returns.
func (c *courier) linkEnded(ctx context.Context, holder string, gone []generic.Gone, parts map[string][]string) error {
	for _, g := range gone {
		if g.Link == "" {
			continue
		}
		if err := c.releaseReach(holder, g); err != nil {
			return err
		}
		absent := c.absentReach(g.Link)
		count, total := map[string]int{}, 0
		holders := c.holders()
		for _, id := range holders {
			for _, st := range c.held[id] {
				if st.Link == g.Link {
					count[id]++
					total++
				}
			}
		}
		for _, id := range holders {
			if count[id] == 0 {
				continue
			}
			e := generic.Event{Subject: status.LinkEnded, Facts: generic.Facts{
				status.FacetLink: generic.Value(g.Link),
				status.FacetLeft: generic.Value(strconv.Itoa(total - count[id] + absent)),
			}}
			if _, err := c.sealedHear(ctx, courierEvent{Holder: id, Event: e, Parts: parts}); err != nil {
				return fmt.Errorf("telling %s that %s's %s ended: %w", id, holder, g.Status, err)
			}
		}
	}
	return nil
}

// sealedHear is hear for a hearing that cannot pause: an offer carried
// inside it is refused.
func (c *courier) sealedHear(ctx context.Context, at courierEvent) (hearing, error) {
	c.sealed++
	defer func() { c.sealed-- }()
	return c.hear(ctx, at)
}

// fireBack fires e at the one held status that asked (found by its name and
// link, the first that matches) and returns what it answered and what its
// steps brought back. A status no longer held hears nothing.
func (c *courier) fireBack(ctx context.Context, asker heldSource, e generic.Event, parts map[string][]string) ([]sourced, error) {
	at := -1
	for i, st := range c.heldBy(asker.Holder) {
		if st.Name == asker.Status && st.Link == asker.Link {
			at = i
			break
		}
	}
	if at < 0 {
		return nil, nil
	}
	h, err := c.fireAt(ctx, courierEvent{Holder: asker.Holder, Event: e, Parts: parts}, at)
	return h.Answers, err
}

// keepersGone is the holder of each concentrating and spell_lasting that
// ended in this call, in the order they ended: the casters whose holds
// ended, whose areas end with them ([interactionAreas]). A nil courier
// ended nothing.
func (c *courier) keepersGone() []string {
	if c == nil {
		return nil
	}
	var out []string
	for _, g := range c.gone {
		if g.Gone.Status == status.ConcentratingID || g.Gone.Status == status.SpellLastingID {
			out = append(out, g.Holder)
		}
	}
	return out
}

// renew marks, among the endings from mark on, holder's id that a giving
// of id replaced ([generic.Replaced]) and that holder holds again in its
// place, as renewed ([goneRecord.Renewed]): the status started over, at
// the same address when the giving names the same link, so it stopped
// being held at no moment and is no ending ([courier.endedResults]). Told
// as one, a host landing its removal would take off the new holding with
// the old. Every giving runs it ([courier.give]): a regiving's, a cast's
// own (a second Blade Ward), an activation's (a second Dodge), a thing's.
func (c *courier) renew(holder, id string, mark int) {
	if !slices.ContainsFunc(c.heldBy(holder), func(st status.Status) bool { return st.Name == id }) {
		return
	}
	for i := mark; i < len(c.gone); i++ {
		g := &c.gone[i]
		if g.Holder == holder && g.Gone.Status == id && g.Gone.Why == generic.Replaced {
			g.Renewed = true
		}
	}
}

// toldAsBreak reports whether g is a hold a concentration break tells
// ([courier.concentrationRecord]) and its Removed does not: a
// concentrating, every one of which is a break, or the spell_lasting its
// keeper kept under the same link. What came off under the hold keeps its
// own row here, with its own reason, and its Removed entry on the break.
func (c *courier) toldAsBreak(g goneRecord) bool {
	switch g.Gone.Status {
	case status.ConcentratingID:
		return true
	case status.SpellLastingID:
		return slices.ContainsFunc(c.gone, func(o goneRecord) bool {
			return o.Holder == g.Holder && o.Gone.Status == status.ConcentratingID && o.Gone.Link == g.Gone.Link
		})
	}
	return false
}

// underBreak is whether g is told under a concentration break's Removed
// ([removedUnder]): a status, not the keeper's own (concentrating,
// spell_lasting), under the link of a concentration that ended in this
// call. It is told there and nowhere else: one removal, told once.
func (c *courier) underBreak(g goneRecord) bool {
	if g.Gone.Status == status.ConcentratingID || g.Gone.Status == status.SpellLastingID {
		return false
	}
	return slices.ContainsFunc(c.gone, func(o goneRecord) bool {
		return o.Gone.Status == status.ConcentratingID && o.Gone.Link == g.Gone.Link
	})
}

// untold is whether g is no removal anyone is told, in any list of
// removals ([courier.endedResults], a hold's break's Removed
// [removedUnder]): a fleeting status, gone [generic.Done] without ever
// being held; a status a giving started over ([goneRecord.Renewed]); a
// bookkeeping record, a keeper's record or a
// group's, whose ending is the keeper's; and any other status no player is
// told of ([goneRecord.quiet]).
func (g goneRecord) untold() bool {
	return g.Gone.Why == generic.Done || g.Renewed || g.quiet
}

// endedResults is every status a participant held that ended in this call
// as the encounter records a removed condition: the member, the status's
// ref and its link, its title (or its name) and why it ended. A place's
// endings are told apart ([courier.placesEnded]). Left out, so no ending is
// told in two lists of one call (as the legacy path's [endingsHeard.told]
// leaves out a break's own hold and a restart's renewed records):
//   - a fleeting status, gone [generic.Done] without ever being held: no
//     sheet lost it, and its giving and what it did are told ([Output.Acts]);
//   - a status a giving started over ([goneRecord.Renewed]): the giving
//     tells it, started over ([GiveStatusOutcome.StartedOver]);
//   - a bookkeeping record ([status.Game.QuietHeld]): a keeper's record of
//     a kept giving or a group's record, which a keeper holds to keep a
//     giving and no creature is under; its ending is the keeper's;
//   - a hold whose break tells it ([courier.toldAsBreak]), and every
//     status its break's Removed tells ([courier.underBreak]): a removal
//     is told once, under the break and nowhere else.
//
// A nil courier ended nothing.
//
// Errors: [courier.removal]'s, an ending no one can word.
func (c *courier) endedResults() ([]encounter.ActivationResult, error) {
	if c == nil {
		return nil, nil
	}
	var out []encounter.ActivationResult
	for _, g := range c.gone {
		if g.untold() || g.place || c.toldAsBreak(g) || c.underBreak(g) {
			continue
		}
		removed, err := c.removal(g)
		if err != nil {
			return nil, err
		}
		out = append(out, removed)
	}
	return out, nil
}

// PlaceEnded is a status a place held that ended in the call: the place
// ([Place.ID]), the status's ref, its link and its title, and why it ended
// ([endedReason]: a lasting spell's lapse passed on as expired, a rest's
// rested, a broken concentration's concentration_broken). A place is no
// participant, so its endings are never in a member-addressed list (an
// output's Ended, a concentration break's Removed); a host reads them here
// and tells the place's area ending with the reason. Description is why it
// ended in the rulebook's words ([status.Game.EndedWords]), shown as given
// beside the reason id.
type PlaceEnded struct {
	Place       string
	Status      string
	Link        string
	Name        string
	Reason      string
	Description string
}

// placesEnded is every status a place held that ended in this call, in
// the order they ended, less what no one is told ([goneRecord.untold]). A
// nil courier ended none.
//
// Errors: [courier.endedWords]'s, an ending no one can word.
func (c *courier) placesEnded() ([]PlaceEnded, error) {
	if c == nil {
		return nil, nil
	}
	var out []PlaceEnded
	for _, g := range c.gone {
		if !g.place || g.untold() {
			continue
		}
		words, err := c.endedWords(g)
		if err != nil {
			return nil, err
		}
		out = append(out, PlaceEnded{Place: g.Holder, Status: status.RefOf(g.Gone.Status).String(), Link: g.Gone.Link,
			Name: g.Title, Reason: endedReason(g), Description: words})
	}
	return out, nil
}

// removal is g as the encounter records a removed condition: the member,
// the status's ref and its link, its title and why it ended
// ([endedReason], and in words, [courier.endedWords]), and beside the address who gave it and what it was
// given with, read from the status as it was saved when it ended
// ([goneRecord.removedGiving]), so of two copies at one address the
// removal says which ended. It is the one row an ending is told by, in every list
// of one call ([courier.endedResults], a hold's break's Removed
// [courier.removedUnder]), so one ending is told with one reason.
//
// Errors: [courier.endedWords]'s, an ending no one can word.
func (c *courier) removal(g goneRecord) (encounter.ActivationResult, error) {
	words, err := c.endedWords(g)
	if err != nil {
		return encounter.ActivationResult{}, err
	}
	giver, given := g.removedGiving()
	return encounter.ActivationResult{
		Kind: encounter.ResultStatusEnded,
		Address: &encounter.StatusAddress{
			MemberID: encounter.MemberID(g.Holder),
			StatusKey: encounter.StatusKey{
				StatusRef: status.RefOf(g.Gone.Status).String(), Link: g.Gone.Link,
			},
		},
		Name:        g.Title,
		Reason:      endedReason(g),
		Description: words,
		Giver:       giver,
		Given:       given,
	}, nil
}

// endedWords is why g ended in the rulebook's words
// ([status.Game.EndedWords]): its status's own line for its reason, the
// reason's line, or for one a giving ended ([status.ReasonGiven]) the given
// status's title: GivenBy names the giving every status that ended while it
// was heard, and only one that ended by it is worded by it. A status held
// inert is said to be ([goneRecord.Inert]), so its true ending is worded,
// not refused as a status the game no longer has. Words
// are the rulebook's alone: resolution never builds them, from an id or
// otherwise.
//
// Errors: an ending the game cannot word, refused loudly with the holder
// named, never told with no words.
func (c *courier) endedWords(g goneRecord) (string, error) {
	in := &status.EndedWordsInput{Status: g.Gone.Status, Why: g.Gone.Why, Inert: g.Inert}
	if g.Gone.Why == status.ReasonGiven {
		in.GivenBy = g.GivenBy
	}
	out, err := c.game.EndedWords(in)
	if err != nil {
		return "", fmt.Errorf("%w: %q's ending cannot be told: %w", ErrBadStep, g.Holder, err)
	}
	return out.Words, nil
}

// removedGiving is who gave the status g ended and what it was given
// with ([status.GivenKey]), from the status as saved when it ended; both
// empty when it could not be saved.
func (g goneRecord) removedGiving() (giver, given string) {
	if g.Saved == nil {
		return "", ""
	}
	giver, _ = g.Saved.With[status.GiverHole].(string)
	given, err := status.GivenKey(g.Saved.With)
	if err != nil {
		return giver, ""
	}
	return giver, given
}

// givenKeyOf is what st was given with as its saved With is keyed
// ([status.GivenKey]), the text a sighting row carries.
//
// Errors: a status [status.ToData] cannot save, or a With GivenKey cannot
// write.
func givenKeyOf(st status.Status) (string, error) {
	d, err := status.ToData(st)
	if err != nil {
		return "", err
	}
	return status.GivenKey(d.With)
}

// endedReason is why g ended as the record tells it: the status's own
// reason, and for one a giving ended ([status.ReasonGiven] heard on
// [status.Given]) the status given after it, "given_<status>", as the
// legacy path named it.
func endedReason(g goneRecord) string {
	if g.Gone.Why == status.ReasonGiven && g.GivenBy != "" {
		return string(status.ReasonGiven) + "_" + g.GivenBy
	}
	return string(g.Gone.Why)
}

// statusActs is every act a step asked for in this call; a nil courier
// asked for none.
func (c *courier) statusActs() []StatusAct {
	if c == nil {
		return nil
	}
	return c.acts
}
