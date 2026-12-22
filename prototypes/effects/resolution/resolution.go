// Package resolution runs one thing that happens in a fight over the
// statuses of everyone it happens to. It is the courier: it asks each
// creature's statuses what they do, combines the answers, rolls, and carries
// out the steps, which may make more things happen.
//
// It is a small stand-in for rulebooks/dnd5e/resolution, with the parts of
// it this prototype wants: everyone in a happening is asked together, an
// attack and a save are one procedure, and every answer comes back as a
// value.
package resolution

import (
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Outside is everything a Table needs that is not in the statuses: a die,
// and someone to ask. It is the whole of what a host has to bring.
type Outside interface {
	// Roll is the next d20.
	Roll() int
	// Choose is who's answer to offer.
	Choose(who string, offer status.Offer) bool
}

// Parts names the creatures in a happening by the part they play in it,
// such as "attacker" or "target". "holder" and "everyone" need no naming.
type Parts map[string][]string

// Happening is one thing that happens, to everyone it happens to. Each part
// hears it under its own name: an attack is "attack" to the attacker and
// "attacked" to the target. A part not in Hears is in the happening, and
// can be aimed at, but hears nothing.
type Happening struct {
	Hears   map[string]mechanics.Subject
	Parts   Parts
	Facts   mechanics.Facts
	Numbers map[string]int
}

// Happened is one thing a Table did that someone outside may care about.
type Happened interface{ happened() }

// Dealt says To takes damage that a status dealt. Nobody's is taken off.
type Dealt struct {
	To string
	status.DealDamage
}

// Tested says a d20 was rolled: by Who, for What, with the mode and the
// bonus dice the statuses gave, and how it came out.
type Tested struct {
	Who     string
	What    mechanics.Value
	Mode    mechanics.Value
	Total   int
	Dice    []string
	Against int
	Passed  bool
}

// Hurt says an attack landed: Damage from the attack itself, and the Dice
// the attacker's statuses added.
type Hurt struct {
	Attacker, Target string
	Damage           int
	Dice             []string
}

// Offered says Chooser was asked, and what they said.
type Offered struct {
	Chooser string
	Offer   status.Offer
	Yes     bool
}

func (Dealt) happened()   {}
func (Tested) happened()  {}
func (Hurt) happened()    {}
func (Offered) happened() {}

// Sheet is what the Table has to know of a creature that is not a status:
// its armor class before anything is added, and the attack it makes when a
// status has it attack.
type Sheet struct {
	ArmorClass int
	Weapon     mechanics.Facts
	Damage     int
}

// Table is who holds what, and the carrying out of what their statuses do.
type Table struct {
	Book    status.Book
	Holds   map[string]status.Held
	Sheets  map[string]Sheet
	Outside Outside
	// Limit is how many steps one call may set off before it is refused.
	// Zero means 100.
	Limit int
}

// run is one call in progress.
type run struct {
	Table
	steps    int
	happened []Happened
}

// Happen makes h happen: every creature in a part that hears it is asked,
// part by part in the order of the parts' names, and what they do is
// carried out. It returns everything done and everything that happened.
//
// It fails when a status cannot be given, when an end names neither a
// status nor a link, when a step is for a part h does not have, when a roll
// or an answer is needed and there is no Outside, and when more than Limit
// steps follow. What was changed before a failure stays changed.
func (t Table) Happen(h Happening) ([]status.Do, []Happened, error) {
	r := &run{Table: t}
	dos, err := r.happen(h)
	return dos, r.happened, err
}

// Fire is Happen for something with one part: e happens to holder alone.
func (t Table) Fire(holder string, e mechanics.Event) ([]status.Do, []Happened, error) {
	return t.Happen(Happening{Hears: map[string]mechanics.Subject{"holder": e.Subject},
		Parts: Parts{"holder": {holder}}, Facts: e.Facts, Numbers: e.Numbers})
}

func (r *run) happen(h Happening) ([]status.Do, error) {
	var all []status.Do
	for _, part := range slices.Sorted(maps.Keys(h.Hears)) {
		for _, who := range h.Parts[part] {
			dos, err := r.fire(who, mechanics.Event{Subject: h.Hears[part], Facts: h.Facts, Numbers: h.Numbers}, h.Parts)
			all = append(all, dos...)
			if err != nil {
				return all, err
			}
		}
	}
	return all, nil
}

func (r *run) fire(holder string, e mechanics.Event, who Parts) ([]status.Do, error) {
	dos, after := r.Holds[holder].Fire(e)
	r.Holds[holder] = after
	more, err := r.carry(holder, dos, who)
	return append(dos, more...), err
}

// Test is a d20 test: an attack roll, a save or a check. The happening is
// asked for a mode, bonuses and an automatic failure; Who rolls; the total
// is held against Against.
type Test struct {
	Happening
	Who     string
	What    mechanics.Value
	Against int
}

func (r *run) test(t Test) (Tested, []status.Do, error) {
	if r.Outside == nil {
		return Tested{}, nil, fmt.Errorf("a roll for %q needs a die, and there is no outside", t.What)
	}
	dos, err := r.happen(t.Happening)
	if err != nil {
		return Tested{}, dos, err
	}
	mode := status.Cancel(status.Of[status.Mode](dos))
	bonus, dice := status.Sum(status.Of[status.Bonus](dos))
	rolled := r.Outside.Roll()
	switch mode {
	case status.ModeAdvantage:
		rolled = max(rolled, r.Outside.Roll())
	case status.ModeDisadvantage:
		rolled = min(rolled, r.Outside.Roll())
	}
	out := Tested{Who: t.Who, What: t.What, Mode: mode, Total: rolled + bonus, Dice: dice, Against: t.Against,
		Passed: len(status.Of[status.AutoFail](dos)) == 0 && rolled+bonus >= t.Against}
	r.happened = append(r.happened, out)
	return out, dos, nil
}

// Strike is one attack. Facts say what kind of attack it is and Damage how
// much it does; left empty, they are the attacker's sheet's. Cost is what
// making it costs the attacker.
type Strike struct {
	Attacker, Target string
	Facts            mechanics.Facts
	Damage           int
	Cost             mechanics.Cost
}

// Strike resolves s. The attacker and the target are asked together and
// one d20 test is made of their answers, against the target's armor class:
// its sheet's, and what its statuses add. If the roll hits, the target
// hears "hit" before anything else, which is where a reaction goes; the
// armor class is then read again, and the roll held against it again. On a
// hit that stands, the attacker's statuses are asked what they add, with
// the attack's mode as a fact, and then the target hears that it was
// damaged. It reports whether it hit.
//
// The door pays: the attacker pays s.Cost before anything is asked or
// rolled, and a strike that cannot be paid for does nothing.
func (t Table) Strike(s Strike) (bool, []Happened, error) {
	r := &run{Table: t}
	if err := r.pay(s.Attacker, s.Cost); err != nil {
		return false, nil, err
	}
	hit, err := r.strike(s)
	return hit, r.happened, err
}

// pay takes cost from who, all of it or none of it.
func (r *run) pay(who string, cost mechanics.Cost) error {
	after, err := r.Holds[who].Pay(cost)
	if err != nil {
		return fmt.Errorf("%s cannot pay: %w", who, err)
	}
	r.Holds[who] = after
	return nil
}

// armorClass is who's armor class now. Asking changes nothing.
func (r *run) armorClass(who string) int {
	asked, _ := r.Holds[who].Fire(mechanics.Event{Subject: "armor_class"})
	added, _ := status.Sum(status.Of[status.Bonus](asked))
	return r.Sheets[who].ArmorClass + added
}

func (r *run) strike(s Strike) (bool, error) {
	if s.Facts == nil {
		s.Facts, s.Damage = r.Sheets[s.Attacker].Weapon, r.Sheets[s.Attacker].Damage
	}
	parts := Parts{"attacker": {s.Attacker}, "target": {s.Target}}
	rolled, _, err := r.test(Test{Who: s.Attacker, What: "attack", Against: r.armorClass(s.Target), Happening: Happening{
		Hears: map[string]mechanics.Subject{"attacker": status.Attack, "target": status.Attacked}, Parts: parts, Facts: s.Facts}})
	if err != nil || !rolled.Passed {
		return false, err
	}
	if _, err := r.happen(Happening{Hears: map[string]mechanics.Subject{"target": "hit"}, Parts: parts, Facts: s.Facts}); err != nil {
		return false, err
	}
	if now := r.armorClass(s.Target); now != rolled.Against {
		rolled.What, rolled.Against, rolled.Passed = "attack, after the reaction", now, rolled.Total >= now
		r.happened = append(r.happened, rolled)
		if !rolled.Passed {
			return false, nil
		}
	}
	landed := maps.Clone(s.Facts)
	if landed == nil {
		landed = mechanics.Facts{}
	}
	landed[status.FacetMode] = rolled.Mode
	numbers := map[string]int{"damage": s.Damage}
	// The damage is not one happening with two sides: what the attacker
	// adds has to be known before the target hears how much it took.
	dos, err := r.happen(Happening{Hears: map[string]mechanics.Subject{"attacker": status.Damage}, Parts: parts, Facts: landed, Numbers: numbers})
	if err != nil {
		return true, err
	}
	_, dice := status.Sum(status.Of[status.Bonus](dos))
	r.happened = append(r.happened, Hurt{Attacker: s.Attacker, Target: s.Target, Damage: s.Damage, Dice: dice})
	_, err = r.happen(Happening{Hears: map[string]mechanics.Subject{"target": status.Damaged}, Parts: parts, Facts: landed, Numbers: numbers})
	return true, err
}

// carry carries out the steps among dos, which holder's statuses did.
func (r *run) carry(holder string, dos []status.Do, who Parts) ([]status.Do, error) {
	if len(dos) == 0 {
		return nil, nil
	}
	limit := r.Limit
	if limit == 0 {
		limit = 100
	}
	if r.steps++; r.steps > limit {
		return nil, fmt.Errorf("more than %d steps followed from one happening", limit)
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
			unnamed = fmt.Errorf("the happening has no %q", to)
		}
		return who[to]
	}
	var more []status.Do
	then := func(d []status.Do, err error) error {
		more = append(more, d...)
		return err
	}
	for _, apply := range status.Of[status.Apply](dos) {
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
	for _, end := range status.Of[status.End](dos) {
		if end.Status == "" && end.Link == "" {
			return more, fmt.Errorf("an end that names neither a status nor a link")
		}
		for _, to := range part(end.To) {
			last, after := r.Holds[to].End(func(held status.Status) bool {
				return (end.Status == "" || held.Name == end.Status) && (end.Link == "" || held.Link == end.Link)
			})
			r.Holds[to] = after
			more = append(more, last...)
			if err := then(r.carry(to, last, who)); err != nil {
				return more, err
			}
		}
	}
	for _, deal := range status.Of[status.DealDamage](dos) {
		for _, to := range part(deal.To) {
			r.happened = append(r.happened, Dealt{To: to, DealDamage: deal})
		}
	}
	// A save a status asks for is a d20 test like any other. Its result goes
	// back to the status that asked, with the saver as a part.
	for _, save := range status.Of[status.AskSave](dos) {
		for _, saver := range part(save.To) {
			saved, _, err := r.test(Test{Who: saver, What: save.For, Against: save.DC, Happening: Happening{
				Hears: map[string]mechanics.Subject{"saver": status.Save}, Parts: Parts{"saver": {saver}},
				Facts: mechanics.Facts{status.FacetAbility: mechanics.Value(save.Ability)}}})
			if err != nil {
				return more, err
			}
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
	for _, offer := range status.Of[status.Offer](dos) {
		for _, chooser := range part(offer.To) {
			if r.Outside == nil {
				return more, fmt.Errorf("an offer of %q needs someone to ask, and there is no outside", offer.For)
			}
			if _, err := r.Holds[chooser].Pay(offer.Costs); err != nil {
				continue // nobody is asked what they cannot pay for
			}
			yes := r.Outside.Choose(chooser, offer)
			r.happened = append(r.happened, Offered{Chooser: chooser, Offer: offer, Yes: yes})
			if yes {
				if err := r.pay(chooser, offer.Costs); err != nil {
					return more, err
				}
			}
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
	// A status that has its holder attack: a strike inside this one, with
	// the holder's own weapon.
	for _, attack := range status.Of[status.MakeAttack](dos) {
		for _, target := range part(attack.To) {
			if _, err := r.strike(Strike{Attacker: holder, Target: target}); err != nil {
				return more, err
			}
		}
	}
	return more, unnamed
}
