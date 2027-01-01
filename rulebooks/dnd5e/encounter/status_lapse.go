// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"errors"
	"fmt"
	"math/bits"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/play/clock"
)

// status_lapse.go keeps a status's rounds of world time. There is one timer
// per holder, application and count, saved with the run (Kirk's ruling 23a,
// rpg-project#1949: a status given to several holders under one link, as a
// place's occupants or a song's hearers are, is one timer per holder). Empty count is the giving's
// own timer. Each timer fires one [StatusLapsed] boundary to its holder when
// due; the host can also scale its remaining rounds down, possibly firing it
// at once without spending a round.
//
// A COUNT RUNS ON ITS HOLDER'S CLOCK (rpg-project#1932, the operator: "the
// clock you are on is what ticks the round"). A place's count, and a member's
// on the world clock, reads the world's high-water, whoever raised it: Alice
// exploring runs down standing Bob's Bless. A member's count in a fight reads
// THAT FIGHT's round, which moves only at its wrap ([Encounter.noticeRounds]),
// so nothing a free-roamer does runs it down. A member changing clock carries
// what is left onto the clock it joins ([Encounter.carryLapses]), at the four
// places a member does: forming, joining, leaving and dissolving a fight.
// Which clock a saved count is on is never stored: it is the holder's, read
// off the restored clocks.
//
// THE ENCOUNTER NEVER SEES A STATUS ENDING. A timer whose status already ended
// another way fires harmlessly: no rules part reacts to it. The host owns
// the names and decides when to arm a timer, replace that count's timer,
// stop one count, or clear all counts of the application so none can end a
// later giving.

const (
	minStatusLapseRounds = 1
	maxStatusLapseRounds = 1000
)

// StatusLapseData is one armed timer: who holds the status, which status,
// its application and count, and the world round it is due.
type StatusLapseData struct {
	// Member is the holder when a member holds it; empty when a place does.
	Member MemberID `json:"member,omitempty"`
	// Place is the authored place holding it ([PlaceInput]); empty when a
	// member does. Exactly one of Member and Place is set.
	Place string `json:"place,omitempty"`
	// Status is the status's id in the world's list or the rulebook's.
	Status string `json:"status"`
	// Application is the host's opaque id for this status. Several holders
	// may share one (a link a status was given to each of them under); the
	// timer is still each holder's own.
	Application string `json:"application"`
	// Count is the host's opaque count name. Empty is the giving's own
	// count and is omitted from the saved run.
	Count string `json:"count,omitempty"`
	// At is the round it is due ON ITS HOLDER'S CLOCK: the world's
	// high-water for a place or a member on the world clock, which fires it
	// when it reaches At; the fight's round for a member in a fight, which
	// fires it at the wrap to At.
	At uint64 `json:"at"`
}

// StatusUntilRefusal is the sentence for a rounds count no status can be
// given for, or "" when rounds is 1 to 1000. The content compiler and the
// engine say the same thing.
func StatusUntilRefusal(rounds int) string {
	if rounds < minStatusLapseRounds || rounds > maxStatusLapseRounds {
		return "rounds must be a whole number of one or more, at most 1000, such as 3"
	}
	return ""
}

// ArmStatusLapseInput is [Encounter.ArmStatusLapse]'s input.
type ArmStatusLapseInput struct {
	// Member is the holder when a member holds the count; it must be a
	// member.
	Member MemberID
	// Place is the holder when an authored place holds the count (its own
	// `until: { rounds }`); it must be one of the field's places. Exactly
	// one of Member and Place is set. The place's count is armed, lapsed,
	// cleared and scaled exactly as a member's is; whether the place stands
	// is the host's, as whether a member's status still holds is.
	Place string
	// Status is the status's id.
	Status string
	// Application is the host's id for this status; several holders may
	// share one, each with its own timer.
	Application string
	// Count is the host's opaque count name; empty is the giving's own count.
	Count string
	// Rounds is how many rounds of world time, 1 to 1000.
	Rounds int
}

// ArmStatusLapse starts a timer at its holder's clock's reading plus Rounds —
// the world's high-water, or the fight's round for a member in one —
// replacing only the timer with the same holder, application and count: another
// holder's count of the same application and name keeps running.
//
// Errors: [ErrNilInput]; [ErrInvalidData] for both or neither of a member
// and a place, an empty status or application, or rounds outside 1 to 1000;
// [ErrNotMember] for a member not in the run; [ErrNoPlace] for a place the
// field does not have.
func (e *Encounter) ArmStatusLapse(in *ArmStatusLapseInput) error {
	if in == nil {
		return fmt.Errorf("arm status lapse: %w", ErrNilInput)
	}
	if (in.Member == "") == (in.Place == "") {
		return fmt.Errorf("arm status lapse: a holder is a member or a place, exactly one, given member %q and place %q: %w",
			in.Member, in.Place, ErrInvalidData)
	}
	if err := e.lapseHolderExists(in.Member, in.Place); err != nil {
		return fmt.Errorf("arm status lapse: %w", err)
	}
	if in.Status == "" || in.Application == "" {
		return fmt.Errorf("arm status lapse: a status and an application are required: %w", ErrInvalidData)
	}
	if why := StatusUntilRefusal(in.Rounds); why != "" {
		return fmt.Errorf("arm status lapse: %s: %w", why, ErrInvalidData)
	}
	fight, now, err := e.lapseClock(in.Member)
	if err != nil {
		return fmt.Errorf("arm status lapse: %w", err)
	}
	e.armLapse(StatusLapseData{Member: in.Member, Place: in.Place, Status: in.Status, Application: in.Application, Count: in.Count, At: now + uint64(in.Rounds)}, fight)
	return nil
}

// ClearStatusLapseInput is [Encounter.ClearStatusLapse]'s input.
//
// With Member and Count both empty it clears every timer of Application,
// whoever holds it. With both set it stops that member's one count and
// nothing else: another holder's count of the same name keeps running. One
// without the other is refused.
type ClearStatusLapseInput struct {
	// Application identifies the timers to take off: all of them, including
	// its own count, unless Member and Count name one.
	Application string
	// Member is the holder of the one count to stop. Empty, with Count
	// empty, clears every count of Application; set, Count must be set too.
	Member MemberID
	// Count is the host's opaque name of the one count to stop, the count
	// ArmStatusLapse armed it under. Empty, with Member empty, clears every
	// count of Application; set, Member must be set too. The giving's own
	// count (empty name) is stopped only by the clear-all.
	Count string
}

// ClearStatusLapse takes timers of an application off, so a stale count can
// never end a later giving of the same status. With neither Member nor Count
// it takes every timer of the application. With both it stops only the timer
// of that count held by that member, and every other count of the
// application, that member's or another holder's, keeps running and lapses
// on time. Neither form announces a
// lapse, and an application or count with no timer is no error. A clearing
// changes only the saved timers ([EncounterData]'s lapses), as the clear-all
// does; it writes no beat.
//
// Errors: [ErrNilInput]; [ErrInvalidData] when only one of Member and Count is
// set.
func (e *Encounter) ClearStatusLapse(in *ClearStatusLapseInput) error {
	if in == nil {
		return fmt.Errorf("clear status lapse: %w", ErrNilInput)
	}
	if (in.Member == "") != (in.Count == "") {
		return fmt.Errorf("clear status lapse %q: stopping one count needs both a member and a count, given member %q and count %q: %w",
			in.Application, in.Member, in.Count, ErrInvalidData)
	}
	if in.Count != "" {
		e.disarmLapse(lapseKey(in.Member, "", in.Application, in.Count))
		return nil
	}
	for key, d := range e.lapseAt {
		if d.Application == in.Application {
			e.disarmLapse(key)
		}
	}
	return nil
}

// ScaleStatusLapseInput is [Encounter.ScaleStatusLapse]'s input.
type ScaleStatusLapseInput struct {
	// Member is the holder when a member holds the count. Exactly one of
	// Member and Place is set: a count is its holder's, and several holders
	// may hold one application and count, each its own timer.
	Member MemberID
	// Place is the holder when an authored place holds the count.
	Place string
	// Application is the host's id for this status, as armed.
	Application string
	// Count is the host's opaque count name; empty is the giving's own count.
	Count string
	// Times is the ratio's numerator, from zero through Over.
	Times int
	// Over is the ratio's denominator, at least one.
	Over int
	// Cause is the host's optional word for why, carried only if this scale
	// announces a lapse at once.
	Cause string
}

// ScaleStatusLapseOutput reports whether a timer was found and its remaining rounds.
type ScaleStatusLapseOutput struct {
	// Found is whether the named timer was armed when the verb was called.
	Found bool
	// RoundsLeft is the new remaining rounds: zero if it lapsed or wasn't armed.
	RoundsLeft uint64
}

// ScaleStatusLapse multiplies the named holder's timer's remaining rounds, on
// its clock, by
// Times/Over, rounding down without advancing either clock. If none remain,
// it deletes the timer and announces one [StatusLapsed] boundary immediately.
// A missing timer is not an error: another holder's count of the same
// application and name is not this holder's, and is left as it is.
//
// Errors: [ErrNilInput], [ErrInvalidData] for both or neither of a member and
// a place, or a ratio outside 0 <= Times <= Over with Over >= 1, or an
// [Announcer] error after deletion. As with other
// verbs, the caller discards the encounter unsaved on error; the timer is
// not restored when the announcement fails.
func (e *Encounter) ScaleStatusLapse(in *ScaleStatusLapseInput) (*ScaleStatusLapseOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("scale status lapse: %w", ErrNilInput)
	}
	if (in.Member == "") == (in.Place == "") {
		return nil, fmt.Errorf("scale status lapse: a holder is a member or a place, exactly one, given member %q and place %q: %w",
			in.Member, in.Place, ErrInvalidData)
	}
	if in.Over < 1 || in.Times < 0 || in.Times > in.Over {
		return nil, fmt.Errorf("scale status lapse: a lapse scale needs 0 <= times <= over and over >= 1: %w", ErrInvalidData)
	}
	key := lapseKey(in.Member, in.Place, in.Application, in.Count)
	d, found := e.lapseAt[key]
	if !found {
		return &ScaleStatusLapseOutput{}, nil
	}
	fight, now, err := e.lapseClock(d.Member)
	if err != nil {
		return nil, fmt.Errorf("scale status lapse: %w", err)
	}
	out := &ScaleStatusLapseOutput{Found: true}
	if d.At > now {
		// The product can overflow a word, but the quotient always fits:
		// Times <= Over, so it is no greater than the original rounds left.
		hi, lo := bits.Mul64(d.At-now, uint64(in.Times))
		out.RoundsLeft, _ = bits.Div64(hi, lo, uint64(in.Over))
	}
	if out.RoundsLeft > 0 {
		d.At = now + out.RoundsLeft
		e.armLapse(d, fight)
		return out, nil
	}
	e.disarmLapse(key)
	if err := e.announceBoundaries([]Boundary{d.lapsed(in.Cause, 0)}); err != nil {
		return nil, fmt.Errorf("scale status lapse: %w", err)
	}
	return out, nil
}

// statusLapseKey is the heap and record key, never saved or sent to the host.
type statusLapseKey string

// lapseKey frames a timer's application, count and holder as one ordered
// heap key. Escape each NUL in the application and the count as NUL-1, then
// end each with NUL-0; the holder follows, "m" and the member or "p" and the
// place. The terminator sorts before any continuation, so ties pop by
// application, then count, then holder (members before places): a single
// holder's timers pop exactly as they did before the holder was in the key.
func lapseKey(member MemberID, place, application, count string) statusLapseKey {
	holder := "m" + string(member)
	if place != "" {
		holder = "p" + place
	}
	return statusLapseKey(lapseKeyPart(application) + lapseKeyPart(count) + holder)
}

// lapseKeyPart is one opaque string of [lapseKey], escaped and terminated.
func lapseKeyPart(s string) string {
	return strings.ReplaceAll(s, "\x00", "\x00\x01") + "\x00\x00"
}

// key is d's [lapseKey].
func (d StatusLapseData) key() statusLapseKey {
	return lapseKey(d.Member, d.Place, d.Application, d.Count)
}

// armLapse puts one timer in the record and, when its holder is on the world
// clock, on the heap the world's rounds pop. A count in a fight stays off the
// heap: its fight's wrap finds it in the record ([Encounter.fightLapsesDue]).
func (e *Encounter) armLapse(d StatusLapseData, fight bool) {
	if e.lapseAt == nil {
		e.lapseAt = make(map[statusLapseKey]StatusLapseData)
	}
	key := d.key()
	if fight {
		e.lapses.Disarm(key)
	} else {
		e.lapses.Arm(key, d.At)
	}
	e.lapseAt[key] = d
}

// lapseClock is the clock a holder's count runs on and its reading now: the
// fight's round for a member in a fight (fight true), else the world's
// high-water — a place's count is always the world's.
func (e *Encounter) lapseClock(member MemberID) (fight bool, now uint64, err error) {
	if member != "" {
		bubble, berr := e.bubbleFor(member)
		if berr != nil && !errors.Is(berr, errNotInBubble) {
			return false, 0, berr
		}
		if bubble != nil {
			round, rerr := bubble.Round()
			if rerr != nil {
				return false, 0, rerr
			}
			return true, uint64(round), nil //nolint:gosec // a fight's round is never negative
		}
	}
	return false, uint64(e.clock.ToData().HighWater), nil //nolint:gosec // the world round is never negative
}

// carryLapses moves a member's counts from the clock it left to the clock it
// joined: what is left (At less the reading it left at) is carried, so At
// becomes the reading it joined at plus that. CALLED AT EVERY PLACE A MEMBER
// CHANGES CLOCK — [Encounter.Form], both arms of [Encounter.Transfer] and
// [Encounter.dissolveBubble] — beside the creature due heap's own disarm and
// arm, which follow the same four moves.
//
// A count already due on the clock it left fires now rather than being
// carried: a world round raised and not yet told (a fight formed inside the
// wake pass that raised it) is told its lapse here, under the round it came
// due on. A fight's count is never due unfired, every wrap pops it.
func (e *Encounter) carryLapses(member MemberID, from, to uint64, toFight bool) error {
	var due []Boundary
	for _, key := range e.lapseKeysOf(member) {
		d := e.lapseAt[key]
		if d.At <= from {
			e.disarmLapse(key)
			if toFight {
				due = append(due, d.lapsed("", d.At))
			} else {
				b := d.lapsed("", 0)
				b.Round = int(d.At) //nolint:gosec // a fight's round fits an int
				due = append(due, b)
			}
			continue
		}
		d.At = to + (d.At - from)
		e.armLapse(d, toFight)
	}
	return e.announceBoundaries(due)
}

// lapseKeysOf is a member's timers' keys, sorted: application, then count.
func (e *Encounter) lapseKeysOf(member MemberID) []statusLapseKey {
	var keys []statusLapseKey
	for key, d := range e.lapseAt {
		if d.Member == member && member != "" {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys
}

// fightLapsesDue fires every count a member of bubble holds that is due at
// or before round, the round its wrap just started: [StatusLapsed] carrying
// the fight's Round, by application, count and holder. Each is deleted before it is
// announced.
func (e *Encounter) fightLapsesDue(bubble *clock.Turn, round int) error {
	if len(e.lapseAt) == 0 {
		return nil
	}
	var keys []statusLapseKey
	for key, d := range e.lapseAt {
		if d.Member == "" || d.At > uint64(round) { //nolint:gosec // a fight's round is never negative
			continue
		}
		in, err := bubble.Contains(&clock.ContainsInput{ID: core.EntityID(d.Member)})
		if err != nil {
			return err
		}
		if in {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	crossed := make([]Boundary, 0, len(keys))
	for _, key := range keys {
		d := e.lapseAt[key]
		e.disarmLapse(key)
		b := d.lapsed("", 0)
		b.Round = round
		crossed = append(crossed, b)
	}
	return e.announceBoundaries(crossed)
}

// disarmLapse takes one timer off both the heap and the record.
func (e *Encounter) disarmLapse(key statusLapseKey) {
	e.lapses.Disarm(key)
	delete(e.lapseAt, key)
}

func (d StatusLapseData) lapsed(cause string, round uint64) Boundary {
	return Boundary{Kind: StatusLapsed, Subject: d.Member, Place: d.Place, Application: d.Application, Count: d.Count, Cause: cause, WorldRound: round}
}

// lapseHolderExists refuses a holder that is not in the run: a member not in
// the roster ([ErrNotMember]) or a place the field does not have
// ([ErrNoPlace]).
func (e *Encounter) lapseHolderExists(member MemberID, place string) error {
	if place != "" {
		if _, ok := e.field.place(place); !ok {
			return fmt.Errorf("place %q: %w", place, ErrNoPlace)
		}
		return nil
	}
	if _, ok := e.members[member]; !ok {
		return fmt.Errorf("member %q: %w", member, ErrNotMember)
	}
	return nil
}

// worldRoundsDue tells the host every world round raised since the last it
// was told, in order, in ONE Announce call: for each round, the timers due on
// it ([StatusLapsed], by application, count and holder) and then the round itself
// ([WorldRoundPassed]), told whether or not anything was due. Each fired
// timer is deleted BEFORE it is announced, so it cannot fire twice.
//
// A JUMP IS ITS ROUNDS. A rest's hundreds of rounds are hundreds of small
// values in the one call, each round's lapses in their own round, never one
// lump at the end. Nothing raised, nothing told.
func (e *Encounter) worldRoundsDue() error {
	high := uint64(e.clock.ToData().HighWater)
	if high <= e.announcedThrough {
		return nil
	}
	crossed := make([]Boundary, 0, high-e.announcedThrough)
	for round := e.announcedThrough + 1; round <= high; round++ {
		if len(e.lapseAt) > 0 {
			for _, key := range e.lapses.Pop(round) {
				d, ok := e.lapseAt[key]
				delete(e.lapseAt, key)
				if !ok {
					continue
				}
				crossed = append(crossed, d.lapsed("", round))
			}
		}
		crossed = append(crossed, Boundary{Kind: WorldRoundPassed, WorldRound: round})
	}
	e.announcedThrough = high
	return e.announceBoundaries(crossed)
}

// dropLapsesOf takes every timer of a member off, for a member leaving the
// run: nothing fires about somebody who is gone.
func (e *Encounter) dropLapsesOf(member MemberID) {
	for key, d := range e.lapseAt {
		if d.Member == member {
			e.disarmLapse(key)
		}
	}
}

// lapsesData is a detached snapshot sorted by application, count and holder,
// as the heap pops them; nil when none.
func (e *Encounter) lapsesData() []StatusLapseData {
	if len(e.lapseAt) == 0 {
		return nil
	}
	out := make([]StatusLapseData, 0, len(e.lapseAt))
	for _, d := range e.lapseAt {
		out = append(out, d)
	}
	slices.SortFunc(out, func(a, b StatusLapseData) int {
		return strings.Compare(string(a.key()), string(b.key()))
	})
	return out
}

// restoreLapses validates the saved timers against the restored roster and
// field and arms the heap. Refused with [ErrInvalidData]: both or neither of
// a member and a place, a member not in the roster, a place the field does
// not have, an empty application, one holder's application/count pair listed
// twice, or a round of 0. A saved timer without Count is that application's own count.
//
// It also sets the last world round told to the restored high-water: every
// round raised before the save was told in the verb that raised it. Which
// clock each count runs on is its holder's, read off the restored clocks —
// the bubbles are restored before this.
func (e *Encounter) restoreLapses(saved []StatusLapseData) error {
	e.lapses = machine.Due[statusLapseKey]{}
	e.lapseAt = nil
	e.announcedThrough = uint64(e.clock.ToData().HighWater)
	for _, d := range saved {
		if (d.Member == "") == (d.Place == "") {
			return fmt.Errorf("status lapse %q names member %q and place %q: one holder: %w", d.Application, d.Member, d.Place, ErrInvalidData)
		}
		if err := e.lapseHolderExists(d.Member, d.Place); err != nil {
			return fmt.Errorf("status lapse %q names a holder who is not in the run: %v: %w", d.Application, err, ErrInvalidData)
		}
		if d.Application == "" {
			return fmt.Errorf("a status lapse has no application: %w", ErrInvalidData)
		}
		if d.At == 0 {
			return fmt.Errorf("status lapse %q is due at round 0: %w", d.Application, ErrInvalidData)
		}
		if _, dup := e.lapseAt[d.key()]; dup {
			holder := string(d.Member)
			if d.Place != "" {
				holder = d.Place
			}
			if d.Count != "" {
				return fmt.Errorf("status lapse %q count %q of %q is listed twice: %w", d.Application, d.Count, holder, ErrInvalidData)
			}
			return fmt.Errorf("status lapse %q of %q is listed twice: %w", d.Application, holder, ErrInvalidData)
		}
		fight, _, err := e.lapseClock(d.Member)
		if err != nil {
			return fmt.Errorf("status lapse %q: %w", d.Application, err)
		}
		e.armLapse(d, fight)
	}
	return nil
}
