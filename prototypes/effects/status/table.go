package status

import (
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
)

// Outside is everything a Table needs that is not in the statuses: a die,
// and someone to ask. It is the whole of what a host has to bring.
type Outside interface {
	// Roll is the next d20.
	Roll() int
	// Choose is who's answer to offer.
	Choose(who string, offer Offer) bool
}

// Happened is one thing a Table did that someone outside may care about.
// It is a Dealt, a Saved or an Offered.
type Happened interface{ happened() }

// Dealt says To takes damage. The Table does not take it off anyone.
type Dealt struct {
	To string
	DealDamage
}

// Saved says Saver made a save: how they rolled, the total, and the result.
type Saved struct {
	Saver  string
	Asked  AskSave
	Mode   mechanics.Value
	Total  int
	Passed bool
}

// Offered says Chooser was asked, and what they said.
type Offered struct {
	Chooser string
	Offer   Offer
	Yes     bool
}

func (Dealt) happened()   {}
func (Saved) happened()   {}
func (Offered) happened() {}

// Table is who holds what, and the carrying out of what their statuses do.
// It is the courier: it gives and ends statuses, makes saves, asks offers,
// and fires each answer back at the status that asked.
type Table struct {
	Book    Book
	Holds   map[string]Held
	Outside Outside
	// Limit is how many steps one Fire may set off before it is refused.
	// Zero means 100.
	Limit int
}

// Parts names the creatures in an event by the part they play in it, such
// as "target" or "attacker". "holder" and "everyone" need no naming.
type Parts map[string][]string

// run is one Fire in progress.
type run struct {
	Table
	steps    int
	happened []Happened
}

// Fire fires e at everything holder holds, keeps what they hold afterwards,
// and carries out what came back, and what that set off, until nothing is
// left to do. It returns everything done and everything that happened.
//
// It fails when a status cannot be given, when an end names neither a
// status nor a link, when a step is for a part the event did not name, when
// a save or an offer is needed and there is no Outside, and when more than Limit steps follow from e. What was changed
// before a failure stays changed.
func (t Table) Fire(holder string, e mechanics.Event, who Parts) ([]Do, []Happened, error) {
	r := &run{Table: t}
	dos, err := r.fire(holder, e, who)
	return dos, r.happened, err
}

func (r *run) fire(holder string, e mechanics.Event, who Parts) ([]Do, error) {
	dos, after := r.Holds[holder].Fire(e)
	r.Holds[holder] = after
	more, err := r.carry(holder, dos, who)
	return append(dos, more...), err
}

// carry carries out the steps among dos, which holder's statuses did.
func (r *run) carry(holder string, dos []Do, who Parts) ([]Do, error) {
	if len(dos) == 0 {
		return nil, nil
	}
	limit := r.Limit
	if limit == 0 {
		limit = 100
	}
	if r.steps++; r.steps > limit {
		return nil, fmt.Errorf("more than %d steps followed from one event", limit)
	}
	var unnamed error
	part := func(to string) []string {
		switch to {
		case "holder":
			return []string{holder}
		case "everyone":
			return slices.Sorted(maps.Keys(r.Holds))
		}
		if _, named := who[to]; !named && unnamed == nil {
			unnamed = fmt.Errorf("the event names no %q", to)
		}
		return who[to]
	}
	var more []Do
	then := func(d []Do, err error) error {
		more = append(more, d...)
		return err
	}
	for _, apply := range Of[Apply](dos) {
		for _, to := range part(apply.To) {
			given, err := r.Book.Give(apply.Status, apply.With)
			if err != nil {
				return more, err
			}
			given.Link = apply.Link
			last, after := r.Holds[to].Give(given)
			r.Holds[to] = after
			more = append(more, last...)
			if err := then(r.carry(to, last, who)); err != nil {
				return more, err
			}
		}
	}
	for _, end := range Of[End](dos) {
		if end.Status == "" && end.Link == "" {
			return more, fmt.Errorf("an end that names neither a status nor a link")
		}
		for _, to := range part(end.To) {
			last, after := r.Holds[to].End(func(held Status) bool {
				return (end.Status == "" || held.Name == end.Status) && (end.Link == "" || held.Link == end.Link)
			})
			r.Holds[to] = after
			more = append(more, last...)
			if err := then(r.carry(to, last, who)); err != nil {
				return more, err
			}
		}
	}
	for _, deal := range Of[DealDamage](dos) {
		for _, to := range part(deal.To) {
			r.happened = append(r.happened, Dealt{To: to, DealDamage: deal})
		}
	}
	for _, save := range Of[AskSave](dos) {
		for _, saver := range part(save.To) {
			if r.Outside == nil {
				return more, fmt.Errorf("a save for %q needs a die, and there is no outside", save.For)
			}
			saved := r.save(saver, save)
			r.happened = append(r.happened, saved)
			result := mechanics.Value("failed")
			if saved.Passed {
				result = "passed"
			}
			back := maps.Clone(who)
			if back == nil {
				back = Parts{}
			}
			back["saver"] = []string{saver}
			e := mechanics.Event{Subject: "save_result", Facts: mechanics.Facts{"for": save.For, "save": result}}
			if err := then(r.fire(holder, e, back)); err != nil {
				return more, err
			}
		}
	}
	for _, offer := range Of[Offer](dos) {
		for _, chooser := range part(offer.To) {
			if r.Outside == nil {
				return more, fmt.Errorf("an offer of %q needs someone to ask, and there is no outside", offer.For)
			}
			yes := r.Outside.Choose(chooser, offer)
			r.happened = append(r.happened, Offered{Chooser: chooser, Offer: offer, Yes: yes})
			answer := mechanics.Value("no")
			if yes {
				answer = "yes"
			}
			e := mechanics.Event{Subject: "choice", Facts: mechanics.Facts{"for": offer.For, "choice": answer}}
			if err := then(r.fire(holder, e, who)); err != nil {
				return more, err
			}
		}
	}
	return more, unnamed
}

// save is the 5e saving throw: the saver's own statuses are asked for a
// mode, a bonus and an automatic failure, the die is rolled once, or twice
// with advantage or disadvantage, and the total is held against the DC.
func (r *run) save(saver string, save AskSave) Saved {
	asked, _ := r.Holds[saver].Fire(mechanics.Event{Subject: Save, Facts: mechanics.Facts{FacetAbility: mechanics.Value(save.Ability)}})
	mode := Cancel(Of[Mode](asked))
	bonus, _ := Sum(Of[Bonus](asked))
	rolled := r.Outside.Roll()
	switch mode {
	case ModeAdvantage:
		rolled = max(rolled, r.Outside.Roll())
	case ModeDisadvantage:
		rolled = min(rolled, r.Outside.Roll())
	}
	passed := len(Of[AutoFail](asked)) == 0 && rolled+bonus >= save.DC
	return Saved{Saver: saver, Asked: save, Mode: mode, Total: rolled + bonus, Passed: passed}
}
