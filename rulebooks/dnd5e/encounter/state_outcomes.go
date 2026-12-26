// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

// state_outcomes.go is A CREATURE'S MACHINE GIVES A NOTE ON ENTERING A STATE
// (rpg-project#989): [MemberInput.Outcomes] binds, by state of the body
// machine, consequences done once each time a step enters that state. The one
// kind is [Consequence.Recognize]: the creature itself notes a topic about the
// one the beat names.

// validateStateOutcomes refuses state outcomes nobody could author on
// purpose, in state order, each naming its state: outcomes on a member with
// no recipe, a state the recipe lacks, a state with no consequence, a state no
// transition enters, a consequence of any kind but recognize, a recognize with
// no topic or with words this place does not allow, and a note about the one
// the beat names where a beat entering the state names nobody.
func validateStateOutcomes(r *machine.Recipe, outcomes map[string][]Consequence) error {
	return validateStateOutcomesWith(r, outcomes, nil)
}

// validateStateOutcomesWith is [validateStateOutcomes] where the beats in
// naming (a sender's moments that name who they are about) name someone too:
// entering a state has the same outcomes whoever landed the moment.
func validateStateOutcomesWith(r *machine.Recipe, outcomes map[string][]Consequence, naming []string) error {
	if len(outcomes) == 0 {
		return nil
	}
	if r == nil {
		return fmt.Errorf("state outcomes name states of no recipe: a machine's note needs authored states")
	}
	for _, state := range slices.Sorted(maps.Keys(outcomes)) {
		if _, ok := r.States[state]; !ok {
			return fmt.Errorf("state outcome %q is not a state of its recipe", state)
		}
		if len(outcomes[state]) == 0 {
			return fmt.Errorf("state outcome %q names no consequence", state)
		}
		entering := beatsEntering(r, state)
		if len(entering) == 0 {
			return fmt.Errorf("state outcome %q is entered by no transition of its recipe, so its outcomes could never run", state)
		}
		entering = slices.DeleteFunc(slices.Clone(entering), func(on machine.Beat) bool { return slices.Contains(naming, string(on)) })
		for i, c := range outcomes[state] {
			what := fmt.Sprintf("state outcome %q consequence %d", state, i)
			if err := validateStateConsequence(what, state, c, entering, naming); err != nil {
				return err
			}
		}
	}
	return nil
}

// validateRoleOutcomes judges, routine by routine, the outcomes of a
// creature's other routines (rpg-project#989, slice 8n): each against THAT
// routine's own recipe with every refusal [validateStateOutcomes] has, each
// naming the routine. A routine the creature does not run is refused, and so
// is the body, whose outcomes are [MemberInput.Outcomes].
func validateRoleOutcomes(b *behaviorRuntime, roles map[string]map[string][]Consequence, naming []string) error {
	for _, id := range slices.Sorted(maps.Keys(roles)) {
		if len(roles[id]) == 0 {
			continue
		}
		i, ok := b.byIDOf(id)
		switch {
		case !ok:
			return fmt.Errorf("routine %q: the creature does not run it, so its outcomes could never run", id)
		case id == b.input.BodyInstance:
			return fmt.Errorf("routine %q: it moves the creature, so its outcomes are Outcomes, not RoleOutcomes", id)
		}
		if err := validateStateOutcomesWith(&b.input.Instances[i].Instance.Recipe, roles[id], naming); err != nil {
			return fmt.Errorf("routine %q: %w", id, err)
		}
	}
	return nil
}

// byIDOf is the index of the instance with the id given.
func (b *behaviorRuntime) byIDOf(id string) (int, bool) {
	if b == nil {
		return 0, false
	}
	i, ok := b.byID[id]
	return i, ok
}

// cloneRoleOutcomes is a copy of a creature's other routines' outcomes; nil
// and empty are nil, which is what the saved form omits.
func cloneRoleOutcomes(roles map[string]map[string][]Consequence) map[string]map[string][]Consequence {
	var out map[string]map[string][]Consequence
	for id, outcomes := range roles {
		if len(outcomes) == 0 {
			continue
		}
		if out == nil {
			out = make(map[string]map[string][]Consequence, len(roles))
		}
		out[id] = cloneOutcomes(outcomes)
	}
	return out
}

// notesOf is every state-outcome map of one creature, the body's then each
// other routine's: what [grantedTopics] reads to know which topics a machine gives.
func notesOf(outcomes map[string][]Consequence, roles map[string]map[string][]Consequence) []map[string][]Consequence {
	out := []map[string][]Consequence{outcomes}
	for _, id := range slices.Sorted(maps.Keys(roles)) {
		out = append(out, roles[id])
	}
	return out
}

// beatsEntering is the beat of every transition of r that steps into state,
// in state and transition order.
func beatsEntering(r *machine.Recipe, state string) []machine.Beat {
	var out []machine.Beat
	for _, name := range slices.Sorted(maps.Keys(r.States)) {
		for _, t := range r.States[name].Transitions {
			if t.To == state {
				out = append(out, t.On)
			}
		}
	}
	return out
}

// validateStateConsequence refuses one consequence a machine's state may not
// give, saying where it belongs.
func validateStateConsequence(what, state string, c Consequence, entering []machine.Beat, naming []string) error {
	kinds := 0
	for _, set := range []bool{c.Recognize != nil,
		c.Tells != "", c.Relocate != nil, c.ApplyStatus != nil, c.Take != nil, c.Prop != "", c.OpenPlace != "", c.ClosePlace != ""} {
		if set {
			kinds++
		}
	}
	switch {
	case kinds > 1:
		return fmt.Errorf("%s is of two kinds: one consequence is one kind", what)
	case c.ApplyStatus != nil:
		if err := validateStatusGrantAt(what, *c.ApplyStatus, WhoInStateApplyStatusTo); err != nil {
			return err
		}
		return namesSomeone(what, "gives a status to", c.ApplyStatus.To, state, entering, naming)
	case c.OpenPlace != "" || c.ClosePlace != "":
		return nil
	case c.Prop != "":
		return fmt.Errorf("%s hands a prop over: a line's row hands over what the creature or its speaker holds; a state hands over nothing", what)
	case c.Take != nil:
		return fmt.Errorf("%s takes a thing: a line's row hands over what its speaker has; a state takes nothing", what)
	case c.Tells != "":
		return fmt.Errorf("%s tells a record: a line's row tells whoever caught its answer; a state has no answer", what)
	case c.Relocate != nil:
		return fmt.Errorf("%s relocates: a line's row moves the speaker; a state moves nobody yet", what)
	case c.Recognize == nil:
		return fmt.Errorf("%s is of no kind: the kinds are recognize, apply_status, open_place and close_place", what)
	}
	r := c.Recognize
	switch {
	case r.Topic == "":
		return fmt.Errorf("%s recognizes on no topic", what)
	case r.From != "" && r.In != "":
		return fmt.Errorf("%s reads %q and writes in %q: a consequence is one of them", what, r.From, r.In)
	case r.From != "" && isWhoWordText(string(r.From)):
		return fmt.Errorf("%s reads %q, which is also a who-word: a give cannot tell which is meant", what, r.From)
	case r.From != "" && string(r.Holder) != WhoItself:
		return fmt.Errorf("%s reads and its holder is %q: a read is held by %q", what, r.Holder, WhoItself)
	case r.From != "" && (r.About != "" || r.As != "" || r.HeardBy != ""):
		return fmt.Errorf("%s reads %q and names about %q, as %q or heard_by %q: a thing's notes are taken whole", what, r.From, r.About, r.As, r.HeardBy)
	case r.In != "" && r.Holder != "":
		return fmt.Errorf("%s writes in %q and has a holder %q: a note written in a thing is held by the thing", what, r.In, r.Holder)
	case r.In != "" && isWhoWordText(string(r.In)):
		return fmt.Errorf("%s writes in %q, which is also a who-word: a give cannot tell which is meant", what, r.In)
	case r.In == "" && string(r.Holder) != WhoItself:
		return fmt.Errorf("%s holder %q: the holder is %q", what, r.Holder, WhoItself)
	case r.From != "":
		return nil
	case !slices.Contains(WhoWordsIn(WhoInStateGiveAbout), string(r.About)):
		return fmt.Errorf("%s about %q: the subject is %s", what, r.About, joinWords(quotedWords(WhoWordsIn(WhoInStateGiveAbout)), "or"))
	case r.HeardBy != "":
		return fmt.Errorf("%s heard_by %q: a state's note has no line, so nobody else hears it", what, r.HeardBy)
	}
	return namesSomeone(what, "notes about", string(r.About), state, entering, naming)
}

// namesSomeone refuses a state's consequence about the one the beat names
// where a beat entering the state names nobody: what is the consequence in
// words ("notes about", "gives a status to"), word the one it is written.
func namesSomeone(what, does, word, state string, entering []machine.Beat, naming []string) error {
	for _, on := range entering {
		if b, ok := BeatWordOf(string(on)); !ok || !b.Names {
			return fmt.Errorf("%s %s `%s`, and the recipe enters %q on `%s`, which names nobody: "+
				"it is read on %s", what, does, word, state, on, joinWords(append(familyNaming.beats(), naming...), "and"))
		}
	}
	return nil
}

// useStateOutcomes gives a member its own copy of its state outcomes, refused
// as [validateStateOutcomes] refuses them.
//
// Errors: the refusal, wrapped in [ErrBadMember].
func (e *Encounter) useStateOutcomes(m *memberRecord, outcomes map[string][]Consequence, roles map[string]map[string][]Consequence) error {
	naming := e.senders.namingMoments()
	if err := validateStateOutcomesWith(m.behaviors.bodyRecipe(), outcomes, naming); err != nil {
		return fmt.Errorf("member %s: %w: %w", m.ID, err, ErrBadMember)
	}
	if err := validateRoleOutcomes(m.behaviors, roles, naming); err != nil {
		return fmt.Errorf("member %s: %w: %w", m.ID, err, ErrBadMember)
	}
	if err := e.refuseUnknownThings(outcomes, roles); err != nil {
		return fmt.Errorf("member %s: %w: %w", m.ID, err, ErrBadMember)
	}
	m.Outcomes = cloneOutcomes(outcomes)
	m.RoleOutcomes = cloneRoleOutcomes(roles)
	return nil
}

// isWhoWordText reports whether word is a who-word anywhere the table writes
// one.
func isWhoWordText(word string) bool {
	for _, w := range whoWords {
		if w.Word == word {
			return true
		}
	}
	return false
}

// refuseUnknownThings refuses a state's note written in a thing the field does
// not have (rpg-project#1409): a prop, of either kind, by its id.
func (e *Encounter) refuseUnknownThings(outcomes map[string][]Consequence, roles map[string]map[string][]Consequence) error {
	for _, set := range notesOf(outcomes, roles) {
		for _, state := range slices.Sorted(maps.Keys(set)) {
			for _, c := range set[state] {
				if err := e.field.checkPlaceNamed(fmt.Sprintf("state outcome %q", state), c); err != nil {
					return err
				}
				if c.Recognize == nil {
					continue
				}
				if id := c.Recognize.In; id != "" && !e.field.isThing(id) {
					return fmt.Errorf("state outcome %q writes in %q, which is not a prop of this field", state, id)
				}
				if id := c.Recognize.From; id != "" && !e.field.isThing(id) {
					return fmt.Errorf("state outcome %q reads %q, which is not a prop of this field", state, id)
				}
			}
		}
	}
	return nil
}

// enteredState does the outcomes bound to a state one of the member's
// routines just stepped into (the body's list, or another routine's: the
// caller says which), once, after its state beat: the creature itself notes
// each topic about named, the one the beat names (nobody writes nothing).
// The note is told to the creature alone, and its testimony names the state
// entered, with no option.
func (e *Encounter) enteredState(m *memberRecord, to string, outcomes []Consequence, named MemberID, now uint64) ([]pendingRead, error) {
	var batch []DueStatus
	var places []DuePlace
	var reads []pendingRead
	for _, c := range outcomes {
		line := recognitionLine{state: to, spokenTo: m.ID, named: named, at: now, holdersOnly: true}
		if change, ok := placeChangeOf(c); ok {
			// HELD DUE, as a status is: the host opens or closes it.
			places = append(places, DuePlace{By: m.ID, State: to, Change: change})
			continue
		}
		if c.ApplyStatus != nil {
			// WHO IS WORKED OUT NOW, AND HELD DUE (rpg-project#989): the
			// encounter applies nothing, and nothing here calls out of it.
			if err := e.dueStatusFrom(m, to, *c.ApplyStatus, line, &batch); err != nil {
				return nil, fmt.Errorf("member %s state %q outcome: %w", m.ID, to, err)
			}
			continue
		}
		if c.Recognize == nil {
			continue
		}
		if c.Recognize.From != "" {
			// A READ IS DONE AFTER THE STEP'S OWN RELIST ([Encounter.behaviorStepped]):
			// what he reads is news to the state that read it.
			reads = append(reads, pendingRead{m: m, r: *c.Recognize, line: line})
			continue
		}
		if c.Recognize.In != "" {
			if err := e.writeInThing(m, *c.Recognize, line); err != nil {
				return nil, fmt.Errorf("member %s state %q outcome: %w", m.ID, to, err)
			}
			continue
		}
		if err := e.grantRecognitionAt(*c.Recognize, line, WhoInStateGiveTo, WhoInStateGiveAbout); err != nil {
			return nil, fmt.Errorf("member %s state %q outcome: %w", m.ID, to, err)
		}
	}
	e.dueStatuses = append(e.dueStatuses, batch...)
	e.duePlaces = append(e.duePlaces, places...)
	return reads, nil
}

// quotedWords is each word in double quotes, in order.
func quotedWords(words []string) []string {
	out := make([]string, 0, len(words))
	for _, w := range words {
		out = append(out, fmt.Sprintf("%q", w))
	}
	return out
}
