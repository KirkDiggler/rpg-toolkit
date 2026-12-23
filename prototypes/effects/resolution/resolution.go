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
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Outside is everything a Table needs that is not in the statuses: a die,
// and someone to ask. It is the whole of what a host has to bring.
type Outside interface {
	// Roll is the next d20.
	Roll() int
	// Choose is who's answer to offer. now is false when there is no answer
	// yet: the call then stops with a *Paused, changing nothing, and the
	// answer is given later to Resume.
	Choose(who string, offer status.Offer) (yes, now bool)
}

// Call is one thing asked of a Table: a happening, a strike, or a cast.
type Call struct {
	Happening *Happening `json:"happening,omitempty"`
	Strike    *Strike    `json:"strike,omitempty"`
	Cast      *Cast      `json:"cast,omitempty"`
}

// Cast is one casting of a spell. Parts name who it is cast at, Witnesses
// who sees it cast, and Cost what it costs the caster.
type Cast struct {
	Caster    string
	Spell     mechanics.Value
	Parts     Parts
	Witnesses []string
	Cost      mechanics.Cost
}

// Cast resolves c. The door pays. Then the witnesses hear "cast_seen",
// which is where a reaction goes; if nothing stops it, the caster hears
// "cast", and the spell's own effects do the rest. It reports whether the
// spell took hold. A spell that is stopped is still paid for.
func (t Table) Cast(c Cast) (bool, []Happened, error) {
	ok, _, happened, err := t.do(Call{Cast: &c}, Pause{})
	return ok, happened, err
}

func (r *run) cast(c Cast) (bool, error) {
	parts := maps.Clone(c.Parts)
	if parts == nil {
		parts = Parts{}
	}
	parts["caster"], parts["witness"] = []string{c.Caster}, c.Witnesses
	facts := mechanics.Facts{"spell": c.Spell}
	seen, err := r.happen(Happening{Hears: map[string]mechanics.Subject{"witness": "cast_seen"}, Parts: parts, Facts: facts})
	if err != nil {
		return false, err
	}
	if len(status.Of[status.Stop](seen)) > 0 {
		r.happened = append(r.happened, Stopped{What: fmt.Sprintf("%s's %s", c.Caster, c.Spell)})
		return false, nil
	}
	_, err = r.happen(Happening{Hears: map[string]mechanics.Subject{"caster": "cast"}, Parts: parts, Facts: facts})
	return true, err
}

// Pause is a call that stopped to wait for an answer. It is data, and all
// that has to be kept: what was asked for, every die rolled and every
// answer given so far, and the question. Nothing the call did has been
// kept, so what everyone holds is as it was before the call. Resume runs
// the call again from there, with the same dice and the same answers.
type Pause struct {
	Call    Call         `json:"call"`
	Rolls   []int        `json:"rolls,omitempty"`
	Answers []bool       `json:"answers,omitempty"`
	Chooser string       `json:"chooser"`
	Offer   status.Offer `json:"offer"`
}

// Paused is the error a call returns when it stops to wait for an answer.
// SoFar is what had happened by then; it happens again on Resume.
type Paused struct {
	Pause Pause
	SoFar []Happened
}

// Error says who is being waited for.
func (p *Paused) Error() string {
	return fmt.Sprintf("waiting for %s to answer %q", p.Pause.Chooser, p.Pause.Offer.For)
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
	// Before is the damage before the target's resistance, immunity or
	// vulnerability, when that changed it; otherwise nothing.
	Before int
	// Reroll is the highest face of a damage die that is rolled again.
	Reroll int
}

// String is h as who hurt whom, for how much, and the dice still to roll.
func (h Hurt) String() string {
	return fmt.Sprintf("{%s %s %d %v}", h.Attacker, h.Target, h.Damage, h.Dice)
}

// Ended says one of Who's statuses ended, and why.
type Ended struct {
	Who, Status string
	Why         mechanics.Value
}

func (Ended) happened() {}

// Offered says Chooser was asked, and what they said.
type Offered struct {
	Chooser string
	Offer   status.Offer
	Yes     bool
}

// Stopped says something was stopped before it took hold.
type Stopped struct {
	What string
}

func (Stopped) happened() {}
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
	// Wearing is what is true of the creature when its armor class is
	// asked: "armored": "no".
	Wearing mechanics.Facts
	// Numbers are the creature's own numbers a status may read by name:
	// an ability modifier, a class level. They are read as an effect fires.
	Numbers map[string]int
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
	call     Call
	rolls    []int  // every die rolled, the replayed ones first
	answers  []bool // every answer given, the replayed ones first
	replay   Pause  // dice and answers still to be replayed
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
// steps follow.
//
// Nothing is kept unless the whole of it succeeds: on a failure or a pause,
// what everyone holds is as it was before.
func (t Table) Happen(h Happening) ([]status.Do, []Happened, error) {
	_, dos, happened, err := t.do(Call{Happening: &h}, Pause{})
	return dos, happened, err
}

// Resume runs a paused call again with one more answer. It returns what
// the call returns, and may pause again at the next question.
func (t Table) Resume(p Pause, yes bool) (hit bool, dos []status.Do, happened []Happened, err error) {
	p.Answers = append(slices.Clone(p.Answers), yes)
	return t.do(p.Call, p)
}

// do runs one call on a copy of what everyone holds, and keeps the copy
// only if the call succeeds.
func (t Table) do(c Call, replay Pause) (hit bool, dos []status.Do, happened []Happened, err error) {
	before := t.Holds
	t.Holds = maps.Clone(before)
	r := &run{Table: t, call: c, replay: replay}
	switch {
	case c.Strike != nil:
		if err = r.pay(c.Strike.Attacker, c.Strike.Cost); err == nil {
			hit, err = r.strike(*c.Strike)
		}
	case c.Cast != nil:
		if err = r.pay(c.Cast.Caster, c.Cast.Cost); err == nil {
			hit, err = r.cast(*c.Cast)
		}
	case c.Happening != nil:
		dos, err = r.happen(*c.Happening)
	}
	if paused := (*Paused)(nil); errors.As(err, &paused) {
		paused.SoFar = r.happened
		return false, nil, nil, err
	}
	if err != nil {
		return false, nil, nil, err
	}
	maps.Copy(before, t.Holds)
	return hit, dos, r.happened, nil
}

// roll is the next die: a replayed one while there are any, then a new one.
func (r *run) roll() int {
	var rolled int
	if len(r.replay.Rolls) > 0 {
		rolled, r.replay.Rolls = r.replay.Rolls[0], r.replay.Rolls[1:]
	} else {
		rolled = r.Outside.Roll()
	}
	r.rolls = append(r.rolls, rolled)
	return rolled
}

// choose is the next answer: a replayed one while there are any, then a
// new one, and a *Paused when there is none yet.
func (r *run) choose(who string, offer status.Offer) (bool, error) {
	var yes bool
	if len(r.replay.Answers) > 0 {
		yes, r.replay.Answers = r.replay.Answers[0], r.replay.Answers[1:]
	} else {
		now := false
		if yes, now = r.Outside.Choose(who, offer); !now {
			return false, &Paused{Pause: Pause{Call: r.call, Rolls: r.rolls, Answers: r.answers, Chooser: who, Offer: offer}}
		}
	}
	r.answers = append(r.answers, yes)
	return yes, nil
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
	e.Numbers = r.with(holder, e.Numbers)
	// Doing is not asking: an effect that cannot say yes or no stops the
	// call, where a preview would show it as "depends".
	for _, a := range r.Holds[holder].Ask(e) {
		if a.State == mechanics.Depends {
			return nil, fmt.Errorf("%s's %s cannot answer %q: %s", holder, a.Status, e.Subject, a.Why)
		}
	}
	dos, after, gone := r.Holds[holder].Hear(e)
	dos, err := status.Fill(dos, e.Numbers)
	if err != nil {
		return nil, fmt.Errorf("%s, on %q: %w", holder, e.Subject, err)
	}
	r.Holds[holder] = after
	more, err := r.carry(holder, dos, who)
	if err != nil {
		return append(dos, more...), err
	}
	return append(dos, more...), r.left(holder, gone, who)
}

// left records that holder's statuses ended, and tells everyone who still
// holds something with the same link: they hear "link_ended", with the
// fact "link" and the fact "left", how many statuses with that link others
// still hold. A status that gave something out can end when "left" is "0".
func (r *run) left(holder string, gone []mechanics.Gone, who Parts) error {
	for _, g := range gone {
		r.happened = append(r.happened, Ended{Who: holder, Status: g.Status, Why: g.Why})
		if g.Link == "" {
			continue
		}
		count := map[string]int{}
		total := 0
		for name, held := range r.Holds {
			for _, st := range held {
				if st.Link == g.Link {
					count[name]++
					total++
				}
			}
		}
		for _, name := range slices.Sorted(maps.Keys(count)) {
			e := mechanics.Event{Subject: "link_ended", Facts: mechanics.Facts{
				"link": mechanics.Value(g.Link), "left": mechanics.Value(strconv.Itoa(total - count[name]))}}
			if _, err := r.fire(name, e, who); err != nil {
				return err
			}
		}
	}
	return nil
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

// errStopped is test's word that a status stopped the thing before the die.
var errStopped = errors.New("stopped")

func (r *run) test(t Test) (Tested, []status.Do, error) {
	if r.Outside == nil {
		return Tested{}, nil, fmt.Errorf("a roll for %q needs a die, and there is no outside", t.What)
	}
	dos, err := r.happen(t.Happening)
	if err != nil {
		return Tested{}, dos, err
	}
	if len(status.Of[status.Stop](dos)) > 0 {
		return Tested{}, dos, errStopped
	}
	mode := status.Cancel(status.Of[status.Mode](dos))
	bonus, dice := status.Sum(status.Of[status.Bonus](dos))
	rolled := r.roll()
	switch mode {
	case status.ModeAdvantage:
		rolled = max(rolled, r.roll())
	case status.ModeDisadvantage:
		rolled = min(rolled, r.roll())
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
	hit, _, happened, err := t.do(Call{Strike: &s}, Pause{})
	return hit, happened, err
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
func (r *run) armorClass(who string) (int, error) {
	numbers := r.with(who, nil)
	asked, _ := r.Holds[who].Fire(mechanics.Event{Subject: "armor_class", Facts: r.Sheets[who].Wearing, Numbers: numbers})
	asked, err := status.Fill(asked, numbers)
	if err != nil {
		return 0, fmt.Errorf("%s's armor class: %w", who, err)
	}
	added, _ := status.Sum(status.Of[status.Bonus](asked))
	return r.sheet(who).ArmorClass + added, nil
}

// with is numbers and who's own numbers together. The event's own win.
func (r *run) with(who string, numbers map[string]int) map[string]int {
	own := r.Sheets[who].Numbers
	if len(own) == 0 {
		return numbers
	}
	all := maps.Clone(own)
	maps.Copy(all, numbers)
	return all
}

// sheet is who's sheet now: its own, or the one a status has it become.
// Asking changes nothing.
func (r *run) sheet(who string) Sheet {
	asked, _ := r.Holds[who].Fire(mechanics.Event{Subject: "sheet"})
	if forms := status.Of[status.Become](asked); len(forms) > 0 {
		form := forms[len(forms)-1]
		return Sheet{ArmorClass: form.ArmorClass, Weapon: form.Weapon, Damage: form.Damage}
	}
	return r.Sheets[who]
}

func (r *run) strike(s Strike) (bool, error) {
	if s.Facts == nil {
		s.Facts, s.Damage = r.sheet(s.Attacker).Weapon, r.sheet(s.Attacker).Damage
	}
	parts := Parts{"attacker": {s.Attacker}, "target": {s.Target}}
	armor, err := r.armorClass(s.Target)
	if err != nil {
		return false, err
	}
	rolled, _, err := r.test(Test{Who: s.Attacker, What: "attack", Against: armor, Happening: Happening{
		Hears: map[string]mechanics.Subject{"attacker": status.Attack, "target": status.Attacked}, Parts: parts, Facts: s.Facts}})
	if errors.Is(err, errStopped) {
		r.happened = append(r.happened, Stopped{What: fmt.Sprintf("%s's attack on %s", s.Attacker, s.Target)})
		return false, nil
	}
	if err != nil || !rolled.Passed {
		return false, err
	}
	onHit, err := r.happen(Happening{Hears: map[string]mechanics.Subject{"target": "hit"}, Parts: parts, Facts: s.Facts})
	if err != nil {
		return false, err
	}
	if len(status.Of[status.Stop](onHit)) > 0 {
		r.happened = append(r.happened, Stopped{What: fmt.Sprintf("%s's hit on %s", s.Attacker, s.Target)})
		return false, nil
	}
	now, err := r.armorClass(s.Target)
	if err != nil {
		return false, err
	}
	if now != rolled.Against {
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
	added, dice := status.Sum(status.Of[status.Bonus](dos))
	numbers["damage"] += added // flat bonuses are part of what the target takes; the dice are still to roll
	hurt := Hurt{Attacker: s.Attacker, Target: s.Target, Dice: dice}
	for _, again := range status.Of[status.Reroll](dos) {
		hurt.Reroll = max(hurt.Reroll, again.Below)
	}
	// The target is asked before it is told: what it would say to this
	// damage decides how much it takes, and then it hears that much.
	var would []status.Do
	for _, a := range r.Holds[s.Target].Ask(mechanics.Event{Subject: status.Damaged, Facts: landed, Numbers: r.with(s.Target, numbers)}) {
		if a.State == mechanics.Applies {
			would = append(would, a.Do...)
		}
	}
	if taken := status.Taken(numbers["damage"], would); taken != numbers["damage"] {
		hurt.Before, numbers["damage"] = numbers["damage"], taken
	}
	hurt.Damage = numbers["damage"]
	r.happened = append(r.happened, hurt)
	_, err = r.happen(Happening{Hears: map[string]mechanics.Subject{"target": status.Damaged}, Parts: parts, Facts: landed, Numbers: numbers})
	return true, err
}

// Saved is a game as it is stored: the book it started with, what everyone
// holds, and their sheets. The book is part of the game. An author who
// changes or removes a status afterwards changes the games that start
// afterwards, and not this one.
type Saved struct {
	Book   status.Book              `json:"book"`
	Holds  map[string][]status.Data `json:"holds"`
	Sheets map[string]Sheet         `json:"sheets,omitempty"`
}

// Save is t as it is stored. It fails on a held status that has no name.
func (t Table) Save() (Saved, error) {
	out := Saved{Book: t.Book, Holds: map[string][]status.Data{}, Sheets: t.Sheets}
	for who, held := range t.Holds {
		out.Holds[who] = []status.Data{}
		for _, st := range held {
			data, err := status.ToData(st)
			if err != nil {
				return Saved{}, fmt.Errorf("%s: %w", who, err)
			}
			out.Holds[who] = append(out.Holds[who], data)
		}
	}
	return out, nil
}

// Load is the saved game again, with outside for its dice and choices.
// Every status comes from the saved game's own book. It fails on whatever
// that book refuses.
func Load(saved Saved, outside Outside) (Table, error) {
	t := Table{Book: saved.Book, Holds: map[string]status.Held{}, Sheets: saved.Sheets, Outside: outside}
	for who, held := range saved.Holds {
		t.Holds[who] = status.Held{}
		for _, data := range held {
			st, err := saved.Book.Load(data)
			if err != nil {
				return Table{}, fmt.Errorf("%s: %w", who, err)
			}
			t.Holds[who] = append(t.Holds[who], st)
		}
	}
	return t, nil
}

// Turn tells everyone that who's turn has reached at: "turn_start" or
// "turn_end". who hears at; everyone else hears "other_" and at, with the
// fact "whose" saying whose turn it is, so a status can count or end on
// another creature's turn.
func (t Table) Turn(who string, at mechanics.Subject) ([]Happened, error) {
	var others []string
	for _, name := range slices.Sorted(maps.Keys(t.Holds)) {
		if name != who {
			others = append(others, name)
		}
	}
	_, happened, err := t.Happen(Happening{
		Hears: map[string]mechanics.Subject{"whose": at, "others": "other_" + at},
		Parts: Parts{"whose": {who}, "others": others},
		Facts: mechanics.Facts{"whose": mechanics.Value(who)},
	})
	return happened, err
}

// Preview is what every status on both sides would say to s, as rows, and
// changes nothing: nothing is paid, rolled or asked. A fact the asker does
// not know is left out of s.Facts and comes back as "depends".
// Whether the roll has advantage is worked out from the rows that apply;
// if a row that would change it depends, it is unknown to the damage rows.
func (t Table) Preview(s Strike) []status.Row {
	r := &run{Table: t}
	if s.Facts == nil {
		s.Facts, s.Damage = r.sheet(s.Attacker).Weapon, r.sheet(s.Attacker).Damage
	}
	ask := func(who string, e mechanics.Event) []mechanics.Answer[status.Do] {
		e.Numbers = r.with(who, e.Numbers)
		said := t.Holds[who].Ask(e)
		for i, a := range said {
			filled, err := status.Fill(a.Do, e.Numbers)
			if err != nil {
				said[i].State, said[i].Why = mechanics.Depends, err.Error()
				continue
			}
			said[i].Do = filled
		}
		return said
	}
	mine := ask(s.Attacker, mechanics.Event{Subject: status.Attack, Facts: s.Facts})
	theirs := ask(s.Target, mechanics.Event{Subject: status.Attacked, Facts: s.Facts})
	rolling := slices.Concat(mine, theirs)
	rows := append(status.Rows(s.Attacker, mine), status.Rows(s.Target, theirs)...)
	var modes []status.Do
	mode := mechanics.Value("")
	for _, a := range rolling {
		pushes := status.Of[status.Mode](a.Do)
		switch {
		case a.State == mechanics.Applies:
			for _, m := range pushes {
				modes = append(modes, m)
			}
		case a.State == mechanics.Depends && len(pushes) > 0:
			mode = "missing"
		}
	}
	landed := maps.Clone(s.Facts)
	if landed == nil {
		landed = mechanics.Facts{}
	}
	if mode == "" { // nothing that would change the roll is in doubt
		landed[status.FacetMode] = status.Cancel(status.Of[status.Mode](modes))
	}
	numbers := map[string]int{"damage": s.Damage}
	rows = append(rows, status.Rows(s.Attacker, ask(s.Attacker, mechanics.Event{Subject: status.Damage, Facts: landed, Numbers: numbers}))...)
	return append(rows, status.Rows(s.Target, ask(s.Target, mechanics.Event{Subject: status.Damaged, Facts: landed, Numbers: numbers}))...)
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
		if _, creature := r.Holds[to]; creature {
			return []string{to} // a creature by name, as a "$giver" hole is filled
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
			with := maps.Clone(apply.With)
			if with == nil {
				with = map[string]any{}
			}
			if _, said := with["giver"]; !said {
				with["giver"] = holder // a status may name who gave it
			}
			// The receiver hears what it is about to be given, and from
			// whom, before it lands. A status of its own may stop it.
			heard, err := r.fire(to, mechanics.Event{Subject: "given", Facts: mechanics.Facts{
				"status": mechanics.Value(apply.Status), "giver": mechanics.Value(holder)}}, who)
			if err != nil {
				return more, err
			}
			if len(status.Of[status.Stop](heard)) > 0 {
				r.happened = append(r.happened, Stopped{What: fmt.Sprintf("%s given to %s", apply.Status, to)})
				continue
			}
			given, err := r.Book.Give(apply.Status, with)
			if err != nil {
				return more, err
			}
			given.Link = apply.Link
			last, after, gone := r.Holds[to].Take(given)
			r.Holds[to] = after
			more = append(more, last...)
			if err := then(r.carry(to, last, who)); err != nil {
				return more, err
			}
			if err := r.left(to, gone, who); err != nil {
				return more, err
			}
		}
	}
	for _, end := range status.Of[status.End](dos) {
		if end.Status == "" && end.Link == "" {
			return more, fmt.Errorf("an end that names neither a status nor a link")
		}
		for _, to := range part(end.To) {
			last, after, gone := r.Holds[to].Leave(func(held status.Status) bool {
				return (end.Status == "" || held.Name == end.Status) && (end.Link == "" || held.Link == end.Link)
			}, mechanics.Ended)
			r.Holds[to] = after
			more = append(more, last...)
			if err := then(r.carry(to, last, who)); err != nil {
				return more, err
			}
			if err := r.left(to, gone, who); err != nil {
				return more, err
			}
		}
	}
	for _, deal := range status.Of[status.DealDamage](dos) {
		for _, to := range part(deal.To) {
			r.happened = append(r.happened, Dealt{To: to, DealDamage: deal})
		}
	}
	// A plain roll a status asks for: a d20 against a number, nothing
	// added, and the result back to the status that asked.
	for _, ask := range status.Of[status.AskRoll](dos) {
		for _, roller := range part(ask.To) {
			if r.Outside == nil {
				return more, fmt.Errorf("a roll for %q needs a die, and there is no outside", ask.For)
			}
			rolled := r.roll()
			result := mechanics.Value("failed")
			if rolled >= ask.Against {
				result = "passed"
			}
			r.happened = append(r.happened, Tested{Who: roller, What: ask.For, Mode: status.ModeNormal, Total: rolled, Against: ask.Against, Passed: rolled >= ask.Against})
			e := mechanics.Event{Subject: "roll_result", Facts: mechanics.Facts{"for": ask.For, "roll": result}}
			if err := then(r.fire(holder, e, who)); err != nil {
				return more, err
			}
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
			yes, err := r.choose(chooser, offer)
			if err != nil {
				return more, err
			}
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
