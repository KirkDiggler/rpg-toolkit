// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"
	"slices"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StatusRoundCountChange is what the rules said about one status's round count.
// Member holds the count (the giver for a giver-kept status); ApplicationID
// names the giving. When Rounds is positive, the caller arms CountName for that
// many rounds for that member and application.
// Otherwise the caller scales the giving's unnamed count by Numerator over
// Denominator, rounding down when RoundDown is set. If no rounds remain, the
// caller sends back a Lapse for that count with Cause. Resolution keeps no time.
//
// Cleared asks the host to stop the count by Member, ApplicationID and
// CountName and send back no Lapse for it: the status that counted it has
// ended, and nothing the member still holds under that link counts it
// ([courier.clearCounts]). Rounds and the scale are zero on a clearing.
//
// OutsideFight marks a beginning the host starts only for a member outside
// a fight ([status.Count] OutsideFight): for a member in a fight's turn
// order the host starts nothing, since that member's own turn ends the
// status. Whoever keeps world time knows which clock the member is on;
// resolution does not, and passes the mark through.
type StatusRoundCountChange struct {
	Member        string
	ApplicationID string
	CountName     string
	Rounds        int
	Numerator     int
	Denominator   int
	RoundDown     bool
	Cause         string
	OutsideFight  bool
	Cleared       bool
}

// NextTurnAwaited records a status waiting for Member's next turn, announced
// when the status is attached or when the member's fight ends while it waits.
// The announcement itself arms nothing. A caller that keeps world time may
// count one round under ApplicationID and CountName, but only outside a fight;
// inside a fight the member's turn can end the wait.
type NextTurnAwaited struct {
	Member        string
	ApplicationID string
	CountName     string
}

// count carries a [status.Count] step s did under at, as a change on
// [Output.StatusRoundCountChanges] by {Member: the holder, ApplicationID: the
// status's link, CountName: n.Name}:
//
//   - a beginning asks the host for n.Rounds world rounds (Rounds, read after
//     [status.FillFor], so a RoundsFrom number has filled it);
//   - a halving (n.Halve) asks the host to halve the count it is running,
//     rounding down: Numerator 1, Denominator 2, RoundDown, and Cause the
//     status whose giving halved it (the event's "status" fact; the halving
//     status's own name on any other event). Halved to nothing, the host
//     sends back a Lapse with that Cause at once, and the boundary fires
//     Lapsed with halved yes ([boundaryMachine.hearLapse]).
//
// The host keeps the rounds, in or out of a fight, and sends back a [Lapse]
// by that holder, link and name; the boundary fires [status.Lapsed] at the
// status of that link.
//
// Errors: [ErrStepLimit]; a count on a status with no link, which no Lapse
// could name, or a beginning of no rounds ([ErrBadStep], naming the holder
// and status).
func (c *courier) count(s sourced, n status.Count, at courierEvent) error {
	if err := c.spend(s, at); err != nil {
		return err
	}
	if s.Link == "" {
		return fmt.Errorf("%w: %s's %s counts %q on %q, and a status with no link cannot be lapsed",
			ErrBadStep, s.Holder, s.Status, n.Name, at.Event.Subject)
	}
	change := StatusRoundCountChange{Member: s.Holder, ApplicationID: s.Link, CountName: n.Name}
	switch {
	case n.Halve:
		change.Numerator, change.Denominator, change.RoundDown = 1, 2, true
		change.Cause = s.Status
		if given, ok := at.Event.Facts[status.FacetStatus]; ok && given != "" {
			change.Cause = string(given)
		}
	case n.Rounds <= 0:
		return fmt.Errorf("%w: %s's %s counts %q for %d rounds", ErrBadStep, s.Holder, s.Status, n.Name, n.Rounds)
	default:
		change.Rounds, change.OutsideFight = n.Rounds, n.OutsideFight
	}
	c.cast.counts = append(c.cast.counts, change)
	return nil
}

// clearCounts asks the host, for each status of holder's that is gone,
// to stop every count the status names that nothing holder still holds
// under its link names: a status with two counts that ends on one does
// not leave the other's lapse armed after it. The counts a status names
// are those its effects start ([status.Count], not a halving) and those
// its endings wait on ([status.FacetCount] on [status.Lapsed]); a count a
// thing started for it ([status.CountRounds]) is among the second. A
// status with no link counts nothing. A clearing of a count the host is
// not running stops nothing. The clearings are appended where the ending
// happened, so a status replaced in the same step clears before its
// replacement's beginning.
func (c *courier) clearCounts(holder string, before status.Held, gone []generic.Gone) {
	if c.cast == nil {
		return
	}
	left := func(st status.Status) bool {
		for _, g := range gone {
			if g.Status == st.Name && g.Link == st.Link {
				return false
			}
		}
		return true
	}
	for _, g := range gone {
		if g.Link == "" {
			continue
		}
		for _, st := range before {
			if st.Name != g.Status || st.Link != g.Link {
				continue
			}
			for _, name := range countNames(st) {
				if slices.ContainsFunc(before, func(o status.Status) bool {
					return o.Link == g.Link && left(o) && slices.Contains(countNames(o), name)
				}) {
					continue
				}
				c.cast.counts = append(c.cast.counts, StatusRoundCountChange{
					Member: holder, ApplicationID: g.Link, CountName: name, Cleared: true,
				})
			}
			break
		}
	}
}

// startedCounts are the counts st's own effects start ([status.Count],
// not a halving), in the order it names them, once each.
func startedCounts(st status.Status) []string {
	var names []string
	for _, e := range st.Effects {
		for _, do := range e.Do {
			if n, ok := do.(status.Count); ok && !n.Halve && n.Name != "" && !slices.Contains(names, n.Name) {
				names = append(names, n.Name)
			}
		}
	}
	return names
}

// countNames are the counts st names, in the order it names them, once
// each: those its effects start and those its endings wait on.
func countNames(st status.Status) []string {
	names := startedCounts(st)
	add := func(name string) {
		if name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	for _, end := range st.Ends {
		if !slices.Contains(end.On, status.Lapsed) {
			continue
		}
		for _, w := range end.When {
			for _, v := range w[status.FacetCount] {
				add(string(v))
			}
		}
	}
	return names
}

// countKey is what names one count to the host: its member, its giving and
// its name.
type countKey struct{ member, application, name string }

// NetRoundCounts is changes with every count begun and then cleared taken
// out: a clearing of {Member, ApplicationID, CountName} drops every
// beginning of that count since the last clearing of it, and every scaling
// of it between them, and stays itself. What is left is what a host should
// land; it keeps its order, and nothing left is nil.
//
// Every entry nets its own list with it ([Output], [ShortRestOutput],
// [LongRestOutput]): a status given and ended in one call (a bard's own
// song, paid and ended in her rest) asks for no beginning. A host that
// lands several calls together runs it again over their lists joined in
// the order the calls were made: a party's short rest, where a song is
// begun in the bard's rest and cleared in the hearer's later one, lands
// only the songs still held.
//
// The clearing stays because stopping a count that is not running is no
// error for a host, while dropping it could leave running a count an
// earlier call began under the same key. A beginning after a clearing is a
// new count and stays; a beginning, or a scaling, with no clearing after it
// stays.
func NetRoundCounts(changes ...StatusRoundCountChange) []StatusRoundCountChange {
	drop := make([]bool, len(changes))
	open := map[countKey][]int{} // every beginning and scaling since the key's last clearing
	for i, c := range changes {
		key := countKey{c.Member, c.ApplicationID, c.CountName}
		switch {
		case c.Cleared:
			for _, j := range open[key] {
				drop[j] = true
			}
			delete(open, key)
		case c.Rounds > 0:
			open[key] = append(open[key], i)
		default:
			if run, ok := open[key]; ok {
				open[key] = append(run, i)
			}
		}
	}
	var out []StatusRoundCountChange
	for i, c := range changes {
		if !drop[i] {
			out = append(out, c)
		}
	}
	return out
}
