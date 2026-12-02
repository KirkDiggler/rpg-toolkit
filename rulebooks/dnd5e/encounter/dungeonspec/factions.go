// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// factions.go is WHO FIGHTS WHOM, IN THE FILE (rpg-project#375, the hold-out
// design §2): the factions an author declares, the members in them, the
// dispositions between them, and every predicate an `until` may carry —
// each defect reported at the YAML path of the thing that is wrong, in the
// words a form-filler can act on.
//
// THE FACTION HALF OF THE ONE GAMEPLAY GRAMMAR (rpg-project#484). Every
// function here is a method on [grammar], reads no document, and asks about
// the cast through [members] — so the same refusals reach an author whichever
// dialect drew the room. grammar.go holds the value, its two inputs, and the
// orders half.
//
// The run's own compiler refuses the same shapes (encounter/disposition.go),
// in the composition's words; this file exists so the builder can draw the
// refusal at the field it names, and so every defect is reported rather
// than the first.

// stances is the closed stance vocabulary, the words [encounter.Stance]
// carries.
var stances = map[string]bool{
	string(encounter.StanceHostile): true,
	string(encounter.StanceNeutral): true,
	string(encounter.StanceAllied):  true,
}

// stanceWords is the one sentence every stance refusal points at.
const stanceWords = "hostile, neutral or allied"

// factions checks the declared factions: an id, not the reserved `party`,
// no id twice. RUN BEFORE place(), which asks whether a placement's faction
// exists.
func (g *grammar) factions() {
	g.factionIDs = map[string]int{}
	g.factionMembers = map[string][]int{}
	g.mindValid = map[string]bool{}
	for i, fa := range g.declaredFactions {
		p := fmt.Sprintf("factions[%d]", i)
		switch fa.ID {
		case "":
			g.fail(p+".id", "the faction has no id")
		case encounter.FactionParty:
			g.fail(p+".id", "`party` is the players' side and is never declared — name the faction the monsters are in")
		default:
			if prev, dup := g.factionIDs[fa.ID]; dup {
				g.fail(p+".id", "faction %q is already declared at factions[%d]", fa.ID, prev)
			} else {
				g.factionIDs[fa.ID] = i
			}
		}
		// AND THE TABLE IT NAMES, which is [bindingTable]'s refusal one level
		// up (rpg-toolkit#1897): a name that names nothing is refused at the
		// author's own path, naming the faction and the id it wrote.
		g.factionTable(p, fa.ID, fa.Table)
	}
}

// factionTable refuses a faction naming a root table this document does not
// declare — [bindingTable]'s shape and sentence, said about a side.
//
// AN EMPTY ID IS NOT A REFUSAL: it is a faction whose orders are its own
// `on:` alone, which is what every faction authored before this key does.
func (g *grammar) factionTable(path, id, table string) {
	if table == "" {
		return
	}
	if _, ok := g.tables[table]; ok {
		return
	}
	g.fail(path+".table",
		"faction %q names the table %q, and no table in this dungeon has that id", id, table)
}

// factionExists reports whether an id names a faction this file has: one
// of the two reserved ones, or one it declared.
func (g *grammar) factionExists(id string) bool {
	if id == encounter.FactionParty || id == encounter.FactionMonsters {
		return true
	}
	_, ok := g.factionIDs[id]
	return ok
}

// placeFaction checks one member's `faction` (called from the dialect, which
// owns the placement loop): a prop cannot have one; a monster's must exist
// and must not be `party`. Records the membership for the faction-of-one
// rule either way.
//
// THE KIND IS THE CALLER'S ANSWER, not one read back off the ref: a dialect
// that places only monsters says so, and a dialect that has already refused a
// malformed ref by name does not get a second defect for it here.
func (g *grammar) placeFaction(p string, i int, m member, kind string) {
	if kind != typeMonsters {
		if m.faction != "" {
			g.fail(p+".faction", "%q is not a monster and cannot be in a faction", m.ref)
		}
		return
	}
	switch {
	case m.faction == encounter.FactionParty:
		g.fail(p+".faction", "%q cannot be in `party`: that is the players' side", m.ref)
		return
	case m.faction != "" && !g.factionExists(m.faction):
		g.fail(p+".faction", "%q is in faction %q, and no faction in this dungeon has that id — declare it under `factions:`",
			m.ref, m.faction)
		return
	}
	g.factionMembers[m.side()] = append(g.factionMembers[m.side()], i)
}

// minds checks every declared mind: a placement that exists, a monster, and
// one standing in its own faction. RUN AFTER place(), which built the
// placement index and the memberships.
func (g *grammar) minds() {
	for i, fa := range g.declaredFactions {
		if fa.Mind == "" {
			continue
		}
		p := fmt.Sprintf("factions[%d].mind", i)
		m, ok := g.members.at(fa.Mind)
		if !ok {
			g.fail(p, "faction %q names %q as its mind, and no placement in this dungeon has that id", fa.ID, fa.Mind)
			continue
		}
		if !m.isMonster() {
			g.fail(p, "faction %q names %q as its mind, and %q is a prop — a mind is a monster in the faction",
				fa.ID, fa.Mind, m.ref)
			continue
		}
		if m.side() != fa.ID {
			g.fail(p, "faction %q names %q as its mind, but %q is in faction %q — a mind is a monster in its own faction",
				fa.ID, fa.Mind, m.ref, m.side())
			continue
		}
		g.mindValid[fa.ID] = true
	}
}

// cannotLearn reports why a faction cannot come to know a fact, or "" when
// it can: it has a valid mind, or it is a DECLARED faction of one — whose
// sole member the compiler declares as its mind ([singletonMind]). `party`
// never learns; `monsters` learns only once declared, which is how the
// unauthored side is given a mind (design §2, R4).
func (g *grammar) cannotLearn(id string) string {
	if id == encounter.FactionParty {
		return "`party` is the players' side and has no mind"
	}
	if g.mindValid[id] {
		return ""
	}
	if _, declared := g.factionIDs[id]; !declared {
		return fmt.Sprintf("faction %q is not declared, so it has no mind — declare it under `factions:` to give it one", id)
	}
	switch roster := g.factionMembers[id]; len(roster) {
	case 1:
		if g.members.all[roster[0]].id == "" {
			return fmt.Sprintf("faction %q's one monster has no id to be its mind", id)
		}
		return ""
	case 0:
		return fmt.Sprintf("faction %q has nobody in it", id)
	default:
		return fmt.Sprintf("faction %q has %d monsters and no mind", id, len(roster))
	}
}

// normalizedPair is the one key both orders of a pair share.
func normalizedPair(a, b string) [2]string {
	if b < a {
		a, b = b, a
	}
	return [2]string{a, b}
}

// declaredStance is the stance a pair was authored with, or its default,
// and every stance its until steps can turn it to — empty for a static
// stance.
func (g *grammar) declaredStance(pair [2]string) (stance string, turns []string) {
	if idx, ok := g.dispositionAt[pair]; ok {
		d := g.declaredDispositions[idx]
		if d.Until != nil {
			for _, step := range d.Until.Steps {
				turns = append(turns, turnsTo(d.Stance, step.Then))
			}
		}
		return d.Stance, turns
	}
	return string(encounter.DefaultStance(pair[0], pair[1])), nil
}

// dispositions checks every declared disposition, in two passes: the pairs
// and stances first, so the whole table is indexed; then every until as a
// predicate against that table, and the fact-untils against who can learn.
// RUN AFTER place() and minds(): a `{ down }` names a placement, and the
// faction-of-one rule counts them.
//
// AN UNTIL TAKES ALL FOUR FORMS (rpg-project#493, R2) and turns the pair to
// the other of hostile and neutral (R1). Only `allied` refuses one outright,
// because it has no other side to move to.
func (g *grammar) dispositions() {
	g.dispositionAt = map[[2]string]int{}
	for i, d := range g.declaredDispositions {
		p := fmt.Sprintf("dispositions[%d]", i)
		pairOK := true
		for j, id := range d.Between {
			bp := fmt.Sprintf("%s.between[%d]", p, j)
			switch {
			case id == "":
				g.fail(bp, "the disposition does not say which faction")
				pairOK = false
			case !g.factionExists(id):
				g.fail(bp, "%q is not a faction in this dungeon — declare it under `factions:`, or write `party`", id)
				pairOK = false
			}
		}
		if pairOK && d.Between[0] == d.Between[1] {
			g.fail(p+".between", "a disposition is between two different factions, and this one names %q twice", d.Between[0])
			pairOK = false
		}
		switch {
		case d.Stance == "":
			g.fail(p+".stance", "the disposition does not say its stance: %s", stanceWords)
		case !stances[d.Stance]:
			g.fail(p+".stance", "%q is not a stance: %s", d.Stance, stanceWords)
		}
		g.steps(p, d)
		if !pairOK {
			continue
		}
		key := normalizedPair(d.Between[0], d.Between[1])
		if prev, dup := g.dispositionAt[key]; dup {
			g.fail(p+".between", "%s and %s already have a disposition at dispositions[%d], and one pair has one",
				key[0], key[1], prev)
			continue
		}
		g.dispositionAt[key] = i
	}

	for i, d := range g.declaredDispositions {
		if d.Until == nil {
			continue
		}
		key := normalizedPair(d.Between[0], d.Between[1])
		if idx, ok := g.dispositionAt[key]; !ok || idx != i {
			continue // a pair that failed above has nothing to wait on
		}
		for j := range d.Until.Steps {
			step := &d.Until.Steps[j]
			p := stepPath(i, d.Until, j)
			g.predicate(p, &step.Predicate, &key)
			// EVERY FORM TURNS A PAIR NOW (rpg-project#493, R2). The "in
			// this version a disposition turns only on a fact" refusal that
			// stood here is gone; what survives it is the MIND rule, and
			// only a fact needs one. A round starts, a monster falls and
			// another pair turns whether or not anybody in this pair has a
			// mind to notice — those are the world's truth, not somebody's
			// knowledge.
			if step.Predicate.Form() == predicateFact {
				g.requireALearner(p, key)
			}
		}
	}
}

// untilOnAllied is the one sentence an `until` on an allied pair that names
// no `then` gets, in the file and in the run alike (rpg-project#493, R1;
// revised for rpg-project#717).
const untilOnAllied = "an allied pair has nothing to become unless `then` names where it goes"

// untilListOnFacts is the one sentence a list of steps naming a predicate
// other than a fact gets, in the file and in the run alike (rpg-project#717).
const untilListOnFacts = "a list of until steps turns on facts only: a round, a fall or a stance is a public " +
	"turn and cannot keep its place in the list, so give it a disposition of its own step"

// stepPath is the path a refusal names for one until step: `until` for a
// step written alone, `until[j]` for a step in a list.
func stepPath(i int, u *UntilSpec, j int) string {
	if u.List {
		return fmt.Sprintf("dispositions[%d].until[%d]", i, j)
	}

	return fmt.Sprintf("dispositions[%d].until", i)
}

// steps checks a disposition's until steps' `then` (rpg-project#717): a
// stance word, never the stance the pair is declared with; on an allied pair
// every step names one ([untilOnAllied]); and a list of more than one step
// names facts only ([untilListOnFacts]). The run's own compiler refuses the
// same shapes (encounter's validateSteps).
func (g *grammar) steps(p string, d DispositionSpec) {
	if d.Until == nil {
		return
	}
	for j, step := range d.Until.Steps {
		at := stepPath(0, d.Until, j)
		at = p + at[len("dispositions[0]"):]
		switch {
		case step.Then != "" && !stances[step.Then]:
			g.fail(at+".then", "%q is not a stance: %s", step.Then, stanceWords)
		case step.Then == "" && d.Stance == string(encounter.StanceAllied):
			g.fail(at, "%s: name a `then: hostile` or `then: neutral`, drop the until, or make the pair "+
				"hostile or neutral", untilOnAllied)
		case step.Then != "" && step.Then == d.Stance:
			g.fail(at+".then", "the pair is %s and `then` turns it %s, which it already is", d.Stance, step.Then)
		case len(d.Until.Steps) > 1 && step.Predicate.Form() != predicateFact:
			g.fail(at, "%s", untilListOnFacts)
		}
	}
}

// requireALearner is the mind rule (design §2): a fact-until between two
// factions needs one of them able to come to know the fact — a valid mind,
// or a faction of one. A pair where nobody can learn is an until that can
// never hold.
func (g *grammar) requireALearner(p string, pair [2]string) {
	var reasons []string
	for _, id := range pair {
		why := g.cannotLearn(id)
		if why == "" {
			return
		}
		reasons = append(reasons, why)
	}
	g.fail(p, "this until waits for a fact, and %s — name a mind, or the faction cannot learn", strings.Join(reasons, ", and "))
}

// predicate checks one authored predicate at its path: a round that starts,
// a placement that exists and can fall, a stance a pair can actually reach.
// self is the pair an until belongs to, so it cannot wait on itself; nil
// for a predicate that is not an until.
func (g *grammar) predicate(path string, p *PredicateSpec, self *[2]string) {
	switch p.Form() {
	case "":
		g.fail(path, "this predicate says nothing — %s", predicateForms)
	case predicateRound:
		if *p.Round < 1 {
			g.fail(path+".round", "round %d: a round is counted from 1", *p.Round)
		}
	case predicateDown:
		m, ok := g.members.at(p.Down)
		if !ok {
			g.fail(path+".down", "%q is not a placement in this dungeon", p.Down)
			return
		}
		if !m.isMonster() {
			g.fail(path+".down", "%q is a prop, and only a monster can be down", p.Down)
		}
	case predicateFact:
		// Declared by mention: the dungeon allows a fact no record reveals
		// (R8), and the scenario is where "a hold-out nobody can win" is
		// refused.
	case predicateStance:
		g.stancePredicate(path+".stance", p.Stance, self)
	case predicateCarries:
		g.fail(path+".carries", "%s", carriesOnlyRequires)
	case predicateRetiredHolds:
		// NOTHING HERE SPEAKS: neither word that replaced `holds` is legal
		// in a waited-for predicate, so neither is suggested.
		g.fail(path+".holds", "%s", holdsRetiredWhereNothingSpeaks)
	case predicateLeft:
		g.fail(path+".left", "%s", leftOnlyEndings(p.Left))
	case predicateNoted:
		g.fail(path+".noted", "%s", notedOnlyRequires)
	case predicateHas:
		g.fail(path+".has", "%s", hasOnlyLines)
	case predicateNot:
		g.not(path+".not", p.Not, self)
	}
}

// leftOnlyEndings is the sentence `left` is refused with anywhere but an
// ending's `when`, bare or under a `not`.
func leftOnlyEndings(exit string) string {
	return "`left` waits for the party to walk out, and only an ending waits for that " +
		"(`endings: [{ id, when: { left: " + exit + " }, outcome: success|failure }]`)"
}

// notOfNot is the sentence a `not` wrapping a `not` is refused with, in the
// file and in the run alike (rpg-project#719; encounter's notOfNot).
const notOfNot = "a not of a not is the predicate itself: write the inner one"

// notHoldsFromTheStart is the sentence a WAITED-FOR `not` of a form that only
// ever becomes true is refused with, in the file and in the run alike
// (rpg-project#719): a fact is never unlearned, a round never unstarts, a
// fall stays a fall.
const notHoldsFromTheStart = "a not of a fact, a round or a fall is true from the start and can only stop being true, " +
	"so nothing can fire it: a not is read by an option's requires or a leave ending's if, " +
	"and waited for only on a stance a pair can turn away from"

// not checks the inner predicate of a WAITED-FOR `not` — an until, an
// arrival, an ending's `when` (rpg-project#719). Scoped by what it wraps: a
// `carries`, a `noted` or a `left` inside is refused in its own sentence, as
// it is bare. The liveness law turned over: a `not` of a fact, a round or a
// fall holds from the start ([notHoldsFromTheStart]), and a `not` of a stance waits for
// the pair to turn AWAY, so the pair must hold the stance from the start and
// be able to leave it. path is the `not`'s own path (`….not`).
func (g *grammar) not(path string, p *PredicateSpec, self *[2]string) {
	switch form := p.Form(); form {
	case "":
		g.fail(path, "this predicate says nothing — %s", predicateForms)
	case predicateNot:
		g.fail(path, "%s", notOfNot)
	case predicateCarries, predicateRetiredHolds, predicateLeft, predicateNoted, predicateHas:
		g.predicate(path, p, self)
	case predicateStance:
		g.notStance(path+".stance", p.Stance, self)
	default:
		// The inner form's own refusals first (a fall of nobody placed is
		// that, not a liveness question); the liveness one only if it was a
		// well-formed predicate.
		failed, add := false, g.add
		g.add = func(at, message string) { failed = true; add(at, message) }
		g.predicate(path, p, self)
		g.add = add
		if !failed {
			g.fail(path, "%s", notHoldsFromTheStart)
		}
	}
}

// notStance is [grammar.stancePredicate] turned over: `{ not: { stance: S } }`
// fires when the pair turns away from S, so it must be S from the start and
// something must turn it — its own until, or a blow across a neutral pair (R3).
func (g *grammar) notStance(path string, s *StancePredicateSpec, self *[2]string) {
	if !g.stanceShape(path, s) {
		return
	}
	key := normalizedPair(s.Between[0], s.Between[1])
	if self != nil && *self == key {
		g.fail(path, "a disposition cannot wait on its own stance")
		return
	}
	declared, turns := g.declaredStance(key)
	if declared != s.Is {
		g.fail(path, "%s and %s are %s from the start, not %s, so this is true from the start and nothing can fire it",
			key[0], key[1], declared, s.Is)
		return
	}
	leaves := declared == string(encounter.StanceNeutral)
	for _, to := range turns {
		leaves = leaves || to != s.Is
	}
	if !leaves {
		g.fail(path, "%s and %s are %s, and nothing turns them, so they can never stop being %s",
			key[0], key[1], declared, s.Is)
	}
}

// stanceShape judges the half of a stance predicate that does not depend on
// what it is for: two different factions that exist, and a stance word. It
// reports whether the shape held, so a caller asks its own question after.
func (g *grammar) stanceShape(path string, s *StancePredicateSpec) bool {
	ok := true
	for j, id := range s.Between {
		bp := fmt.Sprintf("%s.between[%d]", path, j)
		switch {
		case id == "":
			g.fail(bp, "the stance does not say which faction")
			ok = false
		case !g.factionExists(id):
			g.fail(bp, "%q is not a faction in this dungeon — declare it under `factions:`, or write `party`", id)
			ok = false
		}
	}
	if ok && s.Between[0] == s.Between[1] {
		g.fail(path+".between", "a stance is between two different factions, and this one names %q twice", s.Between[0])
		ok = false
	}
	if !stances[s.Is] {
		g.fail(path+".is", "%q is not a stance: %s", s.Is, stanceWords)
		ok = false
	}

	return ok
}

// holdsRetiredWhereNothingSpeaks is the sentence a `holds` is refused with
// in a waited-for predicate — an ending's `when`, an `until`, an `arrives`
// (rpg-project#1005) — where neither `carries` nor `noted` is legal either.
const holdsRetiredWhereNothingSpeaks = "`holds` is retired, and nothing here speaks: a prop carried and a topic noted " +
	"are only asked by a line's requires (`carries`, `noted`) or a post's pass (`noted`)"

// carriesOnlyRequires is the sentence `carries` is refused with anywhere but
// an option's `requires` (rpg-project#569, #1005): it is read when somebody
// speaks, and an until, an arrival or an ending is waited for — nothing
// notices what somebody carries change in order to fire one.
const carriesOnlyRequires = "`carries` is only something an option requires: it reads what the speaker carries, " +
	"and nothing here speaks"

// notedOnlyRequires is the sentence `noted` is refused with anywhere but a
// creature's option's `requires` or a post's `pass` (rpg-project#928, #1005).
const notedOnlyRequires = "`noted` is only something a creature's line or a post's pass requires: " +
	"it reads what the creature spoken to, or the post's holder, has noted about someone, and nothing waits on it"

// hasOnlyLines is the sentence `has` is refused with anywhere but a line's
// `requires` (rpg-project#1448): the encounter looks it up in what the host
// says the speaker meets when a line is weighed, and nothing else has a speaker
// to ask. A post's verdict is cached and a routine has no member; they are
// later.
const hasOnlyLines = "`has` is only something a line requires, for now: it asks what the speaker has, which the host " +
	"tells when a line is weighed, and nothing here has a speaker to ask"

// stancePredicate checks the stance form: two factions that exist and
// differ, a stance word, and a pair that can reach it — not one it holds
// from the start, and not one it can never hold (design §3.8's liveness
// rule, in the file's own words).
func (g *grammar) stancePredicate(path string, s *StancePredicateSpec, self *[2]string) {
	if !g.stanceShape(path, s) {
		return
	}
	key := normalizedPair(s.Between[0], s.Between[1])
	if self != nil && *self == key {
		g.fail(path, "a disposition cannot wait on its own stance")
		return
	}
	declared, turns := g.declaredStance(key)
	switch {
	case declared == s.Is:
		g.fail(path, "%s and %s are %s from the start, so nothing can fire this", key[0], key[1], s.Is)
	case slices.Contains(turns, s.Is):
		// Reachable: the pair turns to its `then`, or the other of hostile
		// and neutral, when its own until holds (rpg-project#493, R1;
		// rpg-project#717).
	case declared == string(encounter.StanceNeutral) && s.Is == string(encounter.StanceHostile):
		// Reachable with nothing authored: somebody attacks across a neutral
		// pair and it is hostile (R3). Every neutral pair can come to blows,
		// so this arm is why a `{ stance: ..., is: hostile }` over one is
		// never refused as unreachable any more.
	default:
		g.fail(path, "%s and %s can never be %s: they are %s, and nothing turns them", key[0], key[1], s.Is, declared)
	}
}

// turnsTo is the stance a declared one moves to when its `until` holds — its
// `then` when it names one (rpg-project#717), else the OTHER of hostile and
// neutral ([encounter.DispositionInput.Until]). Allied with no `then` never
// turns, and answers itself. THE RUN'S OWN COPY OF THIS RULE is encounter's
// unexported `turnsTo`; both are a few lines over a closed set, and
// exporting it would put a stance-arithmetic verb on the composition's
// public surface for one caller.
func turnsTo(declared, then string) string {
	if then != "" {
		return then
	}
	switch declared {
	case string(encounter.StanceHostile):
		return string(encounter.StanceNeutral)
	case string(encounter.StanceNeutral):
		return string(encounter.StanceHostile)
	default:
		return declared
	}
}
