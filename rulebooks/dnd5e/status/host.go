// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// The rulebook's readers for a host: what a host (the session, character
// and monster) reads of the statuses a creature holds, without owning a
// rule. A host reads held statuses two ways. By id, with no game: [Find]
// over the saved []Data. By the rulebook's questions: [ReadSheet] over the
// statuses loaded with [Game.LoadHeld].

// Find is the first saved status with that id, and whether there is one.
// What a host needs beyond "held" it reads from the found Data: its Link
// (the giving it belongs to; what a concentrating status keeps up is its
// Link) or its With (the giver is With["giver"], [GiverHole]). It replaces
// the old conditions.HoldsRef and the concentration query.
func Find(saved []Data, id string) (Data, bool) {
	at := slices.IndexFunc(saved, func(d Data) bool { return d.ID == id })
	if at < 0 {
		return Data{}, false
	}
	return saved[at], true
}

// FreeReactions is what every combatant holds from its creation with no
// giving of its own: the opportunity attack, given with nothing. It is the
// one list (the old conditions.FreeReactions); a caller that wants the ids
// reads each Data's ID. Each call returns a new slice.
func FreeReactions() []Data {
	return []Data{{ID: standardOpportunityAttack.Name}}
}

// StatusNames is every rulebook status's title by its id, for a host that
// names a status it does not hold loaded (the old conditions.StatusNames).
// A held status's title is [TitleOf] over what is held.
func StatusNames() map[string]string {
	out := map[string]string{}
	for _, st := range Rulebook() {
		out[st.Name] = cmpTitle(st)
	}
	return out
}

// cmpTitle is st's Title, or its Name when it has none.
func cmpTitle(st Status) string {
	if st.Title != "" {
		return st.Title
	}
	return st.Name
}

// LoadHeld is each saved status loaded from g ([Game.Load]), in order: what
// a creature holds, ready to be asked. It fails on the first that does not
// load, naming its id and place.
func (g *Game) LoadHeld(saved []Data) (Held, error) {
	held := make(Held, 0, len(saved))
	for i, d := range saved {
		out, err := g.Load(&LoadInput{Saved: d})
		if err != nil {
			return nil, fmt.Errorf("status: held status %d (%q) does not load: %w", i, d.ID, err)
		}
		held = append(held, out.Status)
	}
	return held, nil
}

// Sourced is one status's flat amount toward a number on the sheet
// (initiative, maximum hit points): the status, its title, and the amount.
type Sourced struct {
	Status, Title string
	Amount        int
}

// SheetRead is what a creature's statuses say of its sheet, asked with no
// facts but the thing asked.
type SheetRead struct {
	// Cannot is, for each of move, act, notice and speak ([CanMove] and the
	// rest) that is taken away, the statuses that take it, in order
	// ([CannotAny]). What is not taken is left out.
	Cannot map[effects.Value][]string
	// Seen is how the creature is seen ([SeenFrom] over [Appearance]).
	Seen Seen
	// Compelled is what compels its turn ([CompelledBy] over [Sheet]), nil
	// when nothing does; CompelledBy is the status it came from.
	Compelled   *Compelled
	CompelledBy string
	// Initiative is each status's flat bonus on [Initiative], in the order
	// held.
	Initiative []Sourced
	// MaxHitPoints is each status's flat bonus on [MaxHitPoints], in the
	// order held.
	MaxHitPoints []Sourced
}

// sheetCans are the things [ReadSheet] asks [Can] about.
var sheetCans = []effects.Value{CanMove, CanAct, CanNotice, CanSpeak}

// ReadSheet asks held the sheet's questions: [Can] for move, act, notice
// and speak, [Appearance], [Sheet], [Initiative] and [MaxHitPoints], each
// with no facts but FacetWhat on Can. Each answer's steps are filled with
// the numbers its own status was given ([FillFor]) and no others. It fails
// on an answer that Depends (law 9: a sheet question has no facts to give,
// so a status that needs one cannot be read here), naming the status, the
// question and the missing fact; on an answer that does not fill; and on a
// bonus on initiative or maximum hit points with dice, which a sheet
// cannot show as one number.
func ReadSheet(held Held) (SheetRead, error) {
	out := SheetRead{Cannot: map[effects.Value][]string{}}
	for _, what := range sheetCans {
		answers, err := askSheet(held, effects.Event{Subject: Can, Facts: effects.Facts{FacetWhat: what}})
		if err != nil {
			return SheetRead{}, err
		}
		if taken, by := CannotAny(answers, what); taken {
			out.Cannot[what] = by
		}
	}
	answers, err := askSheet(held, effects.Event{Subject: Appearance})
	if err != nil {
		return SheetRead{}, err
	}
	out.Seen = SeenFrom(answers)
	if answers, err = askSheet(held, effects.Event{Subject: Sheet}); err != nil {
		return SheetRead{}, err
	}
	if c, by, ok := CompelledBy(answers); ok {
		out.Compelled, out.CompelledBy = &c, by
	}
	if out.Initiative, err = sourced(held, Initiative); err != nil {
		return SheetRead{}, err
	}
	if out.MaxHitPoints, err = sourced(held, MaxHitPoints); err != nil {
		return SheetRead{}, err
	}
	return out, nil
}

// sourced is each status's flat bonus on subject, in the order held, with
// its title; a status whose bonuses come to nothing is left out.
func sourced(held Held, subject effects.Subject) ([]Sourced, error) {
	answers, err := askSheet(held, effects.Event{Subject: subject})
	if err != nil {
		return nil, err
	}
	var out []Sourced
	for _, a := range answers {
		if a.State != effects.Applies {
			continue
		}
		t := Tally(Of[Bonus](a.Do))
		if len(t.Dice)+len(t.Kept)+len(t.Minus)+len(t.Typed) > 0 {
			return nil, fmt.Errorf("status: %q answers %s with dice or a typed bonus, which a sheet cannot show as one number", a.Status, subject)
		}
		if t.Amount == 0 {
			continue
		}
		if n := len(out); n > 0 && out[n-1].Status == a.Status {
			out[n-1].Amount += t.Amount
			continue
		}
		out = append(out, Sourced{Status: a.Status, Title: TitleOf(held, a.Status), Amount: t.Amount})
	}
	return out, nil
}

// askSheet is held's answers to e, each one's steps filled from the
// numbers its own status was given. Held.Ask says once for each effect on
// e's subject, status by status in order, so each answer is matched to the
// status that said it by walking held the same way.
func askSheet(held Held, e effects.Event) ([]Answer, error) {
	answers := held.Ask(e)
	at := 0
	for _, st := range held {
		for _, effect := range st.Effects {
			if !slices.Contains(effect.On, e.Subject) {
				continue
			}
			if at >= len(answers) {
				return nil, fmt.Errorf("status: %q has more effects on %s than answers", st.Name, e.Subject)
			}
			a := &answers[at]
			at++
			if a.State == effects.Depends {
				return nil, fmt.Errorf("status: %q cannot be read on the sheet: its %q on %s depends: %s", st.Name, a.Effect, e.Subject, a.Why)
			}
			if a.State != effects.Applies {
				continue
			}
			filled, err := FillFor(st, a.Do, nil)
			if err != nil {
				return nil, fmt.Errorf("status: %q on %s: %w", st.Name, e.Subject, err)
			}
			a.Do = filled
		}
	}
	return answers, nil
}
