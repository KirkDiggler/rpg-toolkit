// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode"
)

// WHAT A WRITTEN GAME MAY NOT SAY (rpg-project#1680, ruling 39).
//
// Every closed list below is the whole of what may be written there; a word
// outside it is refused BY NAME, with the words that may be written. Every name
// a game uses must be one the game (or, for a status, the site) declares. The
// compiler is the validator: the load path judges the same.
//
// ASSUMPTION THE LISTS REST ON: the step, test, moment and receiver words
// mirror the closed lists of play/game, and the pick words those of
// handplay, written out here because this package imports neither (as
// [skillKeys] mirrors the rulebook's skills). A word added there is offered
// here the day this list is changed; the session pins that the two agree where
// the game is built.

// The closed lists a written game is read against.
var (
	pieceKinds    = []string{"die"}
	seenByWords   = []string{"everyone", "owner"}
	showWords     = []string{"count"}
	costWords     = []string{"stake"}
	pickWords     = []string{"any", "highest", "lowest"}
	verbWords     = []string{"roll", "reveal", "move", "turn"}
	receiverWords = []string{"the_player", "everyone_in"}
	momentWords   = []string{"ask_answered", "ask_failed", "player_folded", "go_ended", "step_started",
		"step_ended", "steps_ended", "hand_started", "hand_ended", "paid", "settled"}
	// groupMethods are the two ways a group step combines the answers it reads.
	groupMethods = []string{"best", "total"}
	// abilityNames are the six abilities a save is asked in, written out as
	// [skillKeys] is.
	abilityNames = []string{"charisma", "constitution", "dexterity", "intelligence", "strength", "wisdom"}
	// tableOwnScores are the scores the table keeps for itself; an author may
	// not use them.
	tableOwnScores = []string{"rolls", "watch-next", "watch-marked"}
)

// skillKeys are the rulebook's skill ids, written out rather than imported:
// the rulebook's skills package is content, and this package does not import
// content for a string check (as [abilityKeys]).
var skillKeys = map[string]bool{
	"acrobatics": true, "animal-handling": true, "arcana": true, "athletics": true,
	"deception": true, "history": true, "insight": true, "intimidation": true,
	"investigation": true, "medicine": true, "nature": true, "perception": true,
	"performance": true, "persuasion": true, "religion": true, "sleight-of-hand": true,
	"stealth": true, "survival": true,
}

// verbOwners says which verbs a modifier key of `does:` goes with.
var verbOwners = map[string][]string{
	"into": {"roll", "reveal", "move"}, "rest": {"move"}, "atLeast": {"move"}, "pick": {"turn"}, "to": {"turn"},
}

// writtenCheck is one game being judged: the names it declares.
type writtenCheck struct {
	p         string
	game      GameSpec
	statusIDs map[string]bool
	add       errSink

	pieces, places, moves, scores []string
	faces                         []int
}

// writtenGameValues judges a game written in keys.
func writtenGameValues(p string, game GameSpec, statusIDs map[string]bool, add errSink) {
	c := &writtenCheck{p: p, game: game, statusIDs: statusIDs, add: add,
		pieces: sortedKeys(game.Pieces), places: sortedKeys(game.Places),
		moves: sortedKeys(game.Moves), scores: sortedKeys(game.Scores)}
	seen := map[int]bool{}
	for _, id := range c.pieces {
		for _, f := range game.Pieces[id].Faces {
			if !seen[f.Face] {
				seen[f.Face] = true
				c.faces = append(c.faces, f.Face)
			}
		}
	}
	slices.Sort(c.faces)

	c.piecesAndPlaces()
	c.scoreValues()
	c.stepsAndMoves()
	c.effects()
	c.endOfGame()
	c.words()
}

// wordThings are the table's things a game may name.
var wordThings = []string{"button", "hand", "pot", "turn"}

// words judges a game's names for the table's things: a thing outside the four, a
// name that is empty or begins with an article, a hand that is not named in all its
// forms, a form a thing does not take. The compiler derives none of the forms.
func (c *writtenCheck) words() {
	for _, thing := range sortedKeys(c.game.Words) {
		at := c.p + ".words." + thing
		if !slices.Contains(wordThings, thing) {
			c.add(at, fmt.Sprintf("%q is not a thing a game names: the things are %s", thing, strings.Join(wordThings, ", ")))

			continue
		}
		forms := c.game.Words[thing]
		if c.plain(at+".one", forms.One) {
			if strings.TrimSpace(forms.One) == "" {
				c.add(at+".one", "a name is written: write `one: <the word>`")
			} else if c.edges(at+".one", forms.One) {
				c.bareNoun(at+".one", forms.One)
			}
		}
		if thing != "hand" {
			if forms.Many != "" {
				c.add(at+".many", fmt.Sprintf("`many` is not written for the %s: the %s takes `one` only", thing, thing))
			}
			if forms.A != "" {
				c.add(at+".a", fmt.Sprintf("`a` is not written for the %s: the %s takes `one` only", thing, thing))
			}

			continue
		}
		if c.plain(at+".many", forms.Many) {
			if strings.TrimSpace(forms.Many) == "" {
				c.add(at+".many", "a hand's word needs its plural: write `many: <the plural>` (the screen never adds an s)")
			} else if c.edges(at+".many", forms.Many) {
				c.bareNoun(at+".many", forms.Many)
			}
		}
		if c.plain(at+".a", forms.A) {
			c.aForm(at+".a", forms.A)
		}
	}
}

// aForm judges the form that follows "a" or "an": it begins with a lower-case "a "
// or "an ", and the rest is judged exactly as `one` is.
func (c *writtenCheck) aForm(path, form string) {
	if strings.TrimSpace(form) == "" {
		c.add(path, "a hand's word needs the form that follows a or an: write `a: <the word with its article>`, as `a: a round`")

		return
	}
	if !c.edges(path, form) {
		return
	}
	leading, rest := "", ""
	switch {
	case strings.HasPrefix(form, "a "):
		leading, rest = "a ", strings.TrimPrefix(form, "a ")
	case strings.HasPrefix(form, "an "):
		leading, rest = "an ", strings.TrimPrefix(form, "an ")
	default:
		c.add(path, fmt.Sprintf("%q does not begin with a lower-case \"a \" or \"an \": write the whole form, as `a: a round` or `a: an innings`", form))

		return
	}
	if rest != strings.TrimSpace(rest) {
		c.add(path, fmt.Sprintf("%q: the word after %q is %q, which starts or ends with white space: write the name without it", form, leading, rest))

		return
	}
	if article, ok := firstArticle(rest); ok {
		c.add(path, fmt.Sprintf("%q: the word after %q is %q, which begins with the article %q: write the bare noun, because the sentence keeps its own article", form, leading, rest, article))
	}
}

// plain is false, and says so, for a form that holds a control or format character:
// a line break, a tab, a zero-width space, a byte order mark. It judges by the
// Unicode categories (control, and format), not by a list of code points.
func (c *writtenCheck) plain(path, name string) bool {
	for _, r := range name {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			c.add(path, fmt.Sprintf("%q holds a control or format character (a line break, a tab, a zero-width space): write the name in plain letters", name))

			return false
		}
	}

	return true
}

// edges is false, and says so, for a name that starts or ends with white space.
func (c *writtenCheck) edges(path, name string) bool {
	if name != strings.TrimSpace(name) {
		c.add(path, fmt.Sprintf("%q starts or ends with white space: write the name without it", name))

		return false
	}

	return true
}

// firstArticle is the article a name's first word is, in lower case, and whether it is
// one. The first word is what remains after splitting on any white space (the no-break
// space and the ideographic space too), compared in any case, exactly as the table
// judges it: a name that is, or begins with, "the", "a" or "an" is refused.
func firstArticle(name string) (string, bool) {
	words := strings.Fields(name)
	if len(words) == 0 {
		return "", false
	}
	first := strings.ToLower(words[0])
	for _, article := range []string{"the", "a", "an"} {
		if first == article {
			return article, true
		}
	}

	return "", false
}

// bareNoun refuses a name whose first word is an article: the sentence keeps its own.
func (c *writtenCheck) bareNoun(path, name string) {
	if article, ok := firstArticle(name); ok {
		c.add(path, fmt.Sprintf("%q begins with the article %q: write the bare noun, because the sentence keeps its own article", name, article))
	}
}

// namesOf is "the places are a, b", or the game saying it writes none.
func namesOf(kind string, names []string) string {
	if len(names) == 0 {
		return "this game writes no " + kind + "s"
	}

	return "the " + kind + "s are " + strings.Join(names, ", ")
}

// wordsOf is a closed list as "`a`, `b` or `c`" for a sentence.
func orList(words []string) string {
	quoted := make([]string, len(words))
	for i, w := range words {
		quoted[i] = "`" + w + "`"
	}
	if len(quoted) == 1 {
		return quoted[0]
	}

	return strings.Join(quoted[:len(quoted)-1], ", ") + " or " + quoted[len(quoted)-1]
}

// named refuses a name the game does not declare, said once at its path.
func (c *writtenCheck) named(path, name, kind string, names []string) {
	if !slices.Contains(names, name) {
		c.add(path, fmt.Sprintf("%q is not a %s of this game: %s", name, kind, namesOf(kind, names)))
	}
}

func (c *writtenCheck) place(path, name string) { c.named(path, name, "place", c.places) }
func (c *writtenCheck) score(path, name string) { c.named(path, name, "score", c.scores) }
func (c *writtenCheck) move(path, name string)  { c.named(path, name, "move", c.moves) }

func (c *writtenCheck) piecesAndPlaces() {
	for _, id := range c.pieces {
		piece, at := c.game.Pieces[id], c.p+".pieces."+id
		if !slices.Contains(pieceKinds, piece.Kind) {
			c.add(at+".kind", fmt.Sprintf("%q is not a kind of piece: write `kind: %s`", piece.Kind, pieceKinds[0]))
		}
		if len(piece.Faces) == 0 {
			c.add(at+".faces", "a piece has at least one face: write one `{ face: 1, value: 1 }` for each")
		}
		numbered := map[int]bool{}
		for i, f := range piece.Faces {
			if numbered[f.Face] {
				c.add(fmt.Sprintf("%s.faces[%d].face", at, i), fmt.Sprintf("face %d is written twice on piece %q: each face has its own number", f.Face, id))
			}
			numbered[f.Face] = true
		}
	}
	for _, id := range c.places {
		place, at := c.game.Places[id], c.p+".places."+id
		if !slices.Contains(seenByWords, place.SeenBy) {
			c.add(at+".seenBy", fmt.Sprintf("%q is not who sees a place: write `seenBy: everyone` or `seenBy: owner`", place.SeenBy))
		}
		if place.Show != "" && !slices.Contains(showWords, place.Show) {
			c.add(at+".show", fmt.Sprintf("%q is not how a pile is shown: write `show: count`, or leave it out", place.Show))
		}
	}
	for i, start := range c.game.EachPlayerStarts {
		at := fmt.Sprintf("%s.eachPlayerStarts[%d]", c.p, i)
		if start.Pieces < 1 {
			c.add(at+".pieces", "a player starts with at least one piece: write `pieces: 5`")
		}
		c.named(at+".of", start.Of, "piece", c.pieces)
		c.place(at+".in", start.In)
	}
}

func (c *writtenCheck) scoreValues() {
	// The table counts each face-turning move it plays under a name of its own.
	turned := map[string]string{}
	for _, name := range c.moves {
		if d := c.game.Moves[name].Does; d != nil && d.Turn != "" {
			turned[name+"-made"] = name
		}
	}
	for _, id := range c.scores {
		if move, own := turned[id]; own {
			c.add(c.p+".scores."+id, fmt.Sprintf("`%s` is the table's own count of the face-turning move `%s`: name this score something else", id, move))
		}
		score, at := c.game.Scores[id], c.p+".scores."+id
		if slices.Contains(tableOwnScores, id) {
			c.add(at, fmt.Sprintf("`%s` is a score the table keeps for itself: name this score something else", id))
		}
		if score.Shared && score.PerPlayer {
			c.add(at, "a score is `shared` or `perPlayer`, not both")
		}
	}
}

func (c *writtenCheck) stepsAndMoves() {
	if len(c.game.Steps) == 0 {
		c.add(c.p+".steps", "a game has steps: write `steps:` with at least one step")
	}
	c.steps(c.p+".steps", c.game.Steps)
	if len(c.moves) == 0 {
		c.add(c.p+".moves", "a game has moves: write `moves:` with at least one move")
	}
	for _, id := range c.moves {
		c.moveValues(c.p+".moves."+id, c.game.Moves[id])
	}
}

func (c *writtenCheck) steps(path string, steps []StepSpec) {
	for i, step := range steps {
		at := fmt.Sprintf("%s[%d]", path, i)
		var words []string
		for _, w := range []struct {
			word    string
			written bool
		}{{"open", step.Open != nil}, {"turns", step.Turns != nil}, {"round", step.Round != nil},
			{"repeat", step.Repeat != nil}, {"settle", step.Settle != nil}, {"group", step.Group != nil}} {
			if w.written {
				words = append(words, w.word)
			}
		}
		switch {
		case len(words) == 0:
			c.add(at, "a step is written in one word: write one of group, open, repeat, round, settle, turns")
		case len(words) > 1:
			c.add(at, fmt.Sprintf("a step is written in one word, and this one has two (%s): write each as its own step", strings.Join(words, ", ")))
		}
		if o := step.Open; o != nil {
			if !slices.Contains(costWords, o.Cost) {
				c.add(at+".open.cost", fmt.Sprintf("%q is not what a hand opens with: write `cost: stake`", o.Cost))
			}
			c.score(at+".open.into", o.Into)
		}
		if t := step.Turns; t != nil {
			c.moveNames(at+".turns.moves", t.Moves)
			c.tests(at+".turns.doneWhen", t.DoneWhen)
			c.tests(at+".turns.endsWhen", t.EndsWhen)
		}
		if r := step.Round; r != nil {
			c.moveNames(at+".round.moves", r.Moves)
		}
		if r := step.Repeat; r != nil {
			c.tests(at+".repeat.until", r.Until)
			for _, id := range sortedKeys(r.Raise) {
				c.score(at+".repeat.raise."+id, id)
				if r.Raise[id] < 1 {
					c.add(at+".repeat.raise."+id, fmt.Sprintf("a repeat raises a score by at least 1: write `raise: { %s: 1 }`", id))
				}
			}
			c.steps(at+".repeat.steps", r.Steps)
		}
		if s := step.Settle; s != nil {
			c.score(at+".settle.from", s.From)
		}
		if g := step.Group; g != nil {
			c.group(at+".group", *g)
		}
	}
}

func (c *writtenCheck) moveNames(path string, names []string) {
	for i, name := range names {
		c.move(fmt.Sprintf("%s[%d]", path, i), name)
	}
}

func (c *writtenCheck) tests(path string, tests []TestSpec) {
	for i, t := range tests {
		c.test(fmt.Sprintf("%s[%d]", path, i), t)
	}
}

// test judges one test: its shape, then the names it uses.
func (c *writtenCheck) test(at string, t TestSpec) {
	place := t.Place != ""
	onlyPlace := t.PlayersLeft == nil && t.Score == "" && t.Reaches == nil && t.Below == nil
	onlyScore := !place && t.Holds == nil && t.Empty == nil && t.PlayersLeft == nil
	switch {
	case place && t.Holds != nil && t.Empty == nil && onlyPlace:
	case place && t.Empty != nil && t.Holds == nil && onlyPlace:
	case t.PlayersLeft != nil && !place && t.Holds == nil && t.Empty == nil && t.Score == "" && t.Reaches == nil && t.Below == nil:
	case t.Score != "" && onlyScore && t.Reaches != nil && t.Below != nil:
		c.add(at, "a test names both `reaches` and `below`: write one of them, `{ score: <score>, reaches: <number> }` or `{ score: <score>, below: <number> }`")

		return
	case t.Score != "" && onlyScore && (t.Reaches != nil) != (t.Below != nil):
	default:
		c.add(at, "a test is one of `{ place: <place>, holds: <number> }`, `{ place: <place>, empty: <true or false> }`, "+
			"`{ playersLeft: <number> }`, `{ score: <score>, reaches: <number> }` or `{ score: <score>, below: <number> }`")

		return
	}
	if place {
		c.place(at+".place", t.Place)
	}
	if t.Score != "" {
		c.score(at+".score", t.Score)
	}
}

// group judges a group step: each field is written, `method` is one of the two,
// `of` is a per-player score and `beats` and `into` are shared scores.
func (c *writtenCheck) group(at string, g GroupSpec) {
	const shape = "write `group: { of: <score>, method: best, beats: <score>, into: <score> }`"
	for _, f := range []struct{ key, value, what string }{
		{"of", g.Of, "the per-player score whose answers it combines"},
		{"method", g.Method, "how it combines them, `best` or `total`"},
		{"beats", g.Beats, "the shared score its result is read against"},
		{"into", g.Into, "the shared score it raises by one when the result is met"},
	} {
		if f.value == "" {
			c.add(at+"."+f.key, fmt.Sprintf("a group step needs `%s:`, %s: %s", f.key, f.what, shape))
		}
	}
	if g.Method != "" && !slices.Contains(groupMethods, g.Method) {
		c.add(at+".method", fmt.Sprintf("%q is not how a group combines answers: write %s", g.Method, orList(groupMethods)))
	}
	c.scoreKind(at+".of", g.Of, "of", "perPlayer", "a group step combines each player's answer", func(s ScoreSpec) bool { return s.PerPlayer })
	c.scoreKind(at+".beats", g.Beats, "beats", "shared", "a group step reads its result against one count for the table", func(s ScoreSpec) bool { return s.Shared })
	c.scoreKind(at+".into", g.Into, "into", "shared", "a group step raises one count for the table", func(s ScoreSpec) bool { return s.Shared })
}

// scoreKind judges a score a group step names: a score of the game (said once
// when it is not), and of the kind the step needs.
func (c *writtenCheck) scoreKind(at, name, key, kind, why string, is func(ScoreSpec) bool) {
	if name == "" {
		return
	}
	if !slices.Contains(c.scores, name) {
		c.score(at, name)

		return
	}
	if !is(c.game.Scores[name]) {
		var of []string
		for _, id := range c.scores {
			if is(c.game.Scores[id]) {
				of = append(of, id)
			}
		}
		c.add(at, fmt.Sprintf("`%s` names %q, which is not a %s score: %s, so write a score declared with `%s: true` (%s)",
			key, name, kind, why, kind, namesOf(kind+" score", of)))
	}
}

func (c *writtenCheck) moveValues(at string, m MoveSpec) {
	c.tests(at+".when", m.When)
	if m.Does != nil {
		c.does(at+".does", *m.Does)
	}
	if a := m.Asks; a != nil {
		c.asks(at+".asks", *a)
	}
	if m.Sets != "" {
		c.score(at+".sets", m.Sets)
	}
	for _, id := range sortedKeys(m.Pays) {
		c.score(at+".pays."+id, id)
		if m.Pays[id] < 1 {
			c.add(at+".pays."+id, fmt.Sprintf("a move pays at least 1: write `pays: { %s: 1 }`", id))
		}
	}
	if m.OutBelow != "" {
		c.score(at+".outBelow", m.OutBelow)
	}
}

func (c *writtenCheck) does(at string, d DoesSpec) {
	var verbs []string
	from := map[string]string{"roll": d.Roll, "reveal": d.Reveal, "move": d.Move, "turn": d.Turn}
	for _, v := range verbWords {
		if from[v] != "" {
			verbs = append(verbs, v)
		}
	}
	switch {
	case len(verbs) == 0:
		c.add(at, "`does` holds one verb: write one of roll, reveal, move, turn")

		return
	case len(verbs) > 1:
		c.add(at, fmt.Sprintf("`does` holds one verb, and this has two (%s): write one of roll, reveal, move, turn", strings.Join(verbs, ", ")))

		return
	}
	verb := verbs[0]
	c.place(at+"."+verb, from[verb])

	written := map[string]bool{"into": d.Into != "", "rest": d.Rest != "", "atLeast": d.AtLeast != nil, "pick": d.Pick != "", "to": len(d.To) != 0}
	for _, key := range []string{"into", "rest", "atLeast", "pick", "to"} {
		if written[key] && !slices.Contains(verbOwners[key], verb) {
			c.add(at+"."+key, fmt.Sprintf("`%s` belongs to %s, and this move does `%s`", key, orList(verbOwners[key]), verb))
		}
	}
	if slices.Contains(verbOwners["into"], verb) {
		if d.Into == "" {
			c.add(at+".into", fmt.Sprintf("`%s` needs `into:`, the place its pieces go", verb))
		} else {
			c.place(at+".into", d.Into)
		}
	}
	if d.Rest != "" && verb == "move" {
		c.place(at+".rest", d.Rest)
	}
	if d.AtLeast != nil && verb == "move" && *d.AtLeast < 1 {
		c.add(at+".atLeast", "a move keeps at least one piece: write `atLeast: 1`")
	}
	if verb != "turn" {
		return
	}
	const picks = "write `pick: any`, `pick: highest` or `pick: lowest`"
	switch {
	case d.Pick == "":
		c.add(at+".pick", "`turn` needs `pick:`: "+picks)
	case !slices.Contains(pickWords, d.Pick):
		c.add(at+".pick", fmt.Sprintf("%q is not how a die is picked: %s", d.Pick, picks))
	}
	listed := map[int]bool{}
	for i, f := range d.To {
		switch {
		case listed[f]:
			c.add(fmt.Sprintf("%s.to[%d]", at, i), fmt.Sprintf("face %d is listed twice: a list of faces names each once", f))
		case !slices.Contains(c.faces, f):
			c.add(fmt.Sprintf("%s.to[%d]", at, i), fmt.Sprintf("%d is not a face of any piece of this game: %s", f, c.facesAre()))
		}
		listed[f] = true
	}
}

func (c *writtenCheck) facesAre() string {
	if len(c.faces) == 0 {
		return "this game writes no pieces"
	}
	nums := make([]string, len(c.faces))
	for i, f := range c.faces {
		nums[i] = fmt.Sprint(f)
	}

	return "the faces are " + strings.Join(nums, ", ")
}

func (c *writtenCheck) asks(at string, a AsksSpec) {
	switch {
	case (a.Skill == "") == (a.Save == ""):
		c.add(at, "`asks` is one request: write `{ skill: <skill> }` or `{ save: <ability> }`")
	case a.Skill != "" && !skillKeys[a.Skill]:
		skills := make([]string, 0, len(skillKeys))
		for k := range skillKeys {
			skills = append(skills, k)
		}
		sort.Strings(skills)
		c.add(at+".skill", fmt.Sprintf("%q is not a skill: write one of %s", a.Skill, strings.Join(skills, ", ")))
	case a.Save != "" && !slices.Contains(abilityNames, a.Save):
		c.add(at+".save", fmt.Sprintf("%q is not an ability: write one of %s", a.Save, strings.Join(abilityNames, ", ")))
	}
}

func (c *writtenCheck) effects() {
	for i, e := range c.game.On {
		at := fmt.Sprintf("%s.on[%d]", c.p, i)
		if !slices.Contains(momentWords, e.Moment) {
			c.add(at+".moment", fmt.Sprintf("%q is not a moment an effect hangs on: write one of %s", e.Moment, strings.Join(momentWords, ", ")))
		}
		switch {
		case e.Moment == "steps_ended" && e.To == "":
			c.add(at+".to", "`steps_ended` names no player: write `to: everyone_in`")
		case e.Moment == "steps_ended" && e.To != "everyone_in" && slices.Contains(receiverWords, e.To):
			c.add(at+".to", fmt.Sprintf("`steps_ended` names no player: write `to: everyone_in`, not %q", e.To))
		case !slices.Contains(receiverWords, e.To):
			c.add(at+".to", fmt.Sprintf("%q is not who an effect is for: write `to: the_player` or `to: everyone_in`", e.To))
		}
		if e.Move != "" {
			c.move(at+".move", e.Move)
		}
		if e.Moment == "steps_ended" {
			if e.Move != "" {
				c.add(at+".move", "`steps_ended` is not a moment of a move: leave `move:` out")
			}
		}
		for j, t := range e.When {
			if t.Score == "" || t.Place != "" || t.Holds != nil || t.Empty != nil || t.PlayersLeft != nil {
				c.add(fmt.Sprintf("%s.when[%d]", at, j), "an effect's `when` takes score tests only: write `{ score: <score>, reaches: <number> }` or `{ score: <score>, below: <number> }`")

				continue
			}
			c.test(fmt.Sprintf("%s.when[%d]", at, j), t)
		}
		switch g := e.Give; {
		case g == nil:
			c.add(at+".give", "an effect gives something: write `give: { status: <id> }`")
		case g.Status == "":
			c.add(at+".give.status", fmt.Sprintf("`give` names the status given: write `status: <id>` (%s)", declaredStatusList(c.statusIDs)))
		case !c.statusIDs[g.Status]:
			c.add(at+".give.status", fmt.Sprintf("%q is not a status of this site: %s", g.Status, declaredStatusList(c.statusIDs)))
		}
	}
}

func (c *writtenCheck) endOfGame() {
	const winners = "a game says who wins: write `winner: { lowest: total }` or `winner: { highest: total }`"
	settles := hasSettle(c.game.Steps)
	switch w := c.game.Winner; {
	case w == nil && !settles:
	case w == nil || (w.Lowest == "") == (w.Highest == ""):
		c.add(c.p+".winner", winners)
	default:
		key, word := "lowest", w.Lowest
		if w.Highest != "" {
			key, word = "highest", w.Highest
		}
		if word != "total" {
			c.add(c.p+".winner."+key, fmt.Sprintf("%q is not what a winner is read from: write `%s: total`", word, key))
		}
		if w.Of != "" {
			c.place(c.p+".winner.of", w.Of)
		}
	}
	switch tie := c.game.Tie; {
	case tie == "" && !settles:
	case tie == "":
		c.add(c.p+".tie", "a game says what a tie does: write `tie: split`")
	case tie != "split":
		c.add(c.p+".tie", fmt.Sprintf("%q is not how a tie is settled: write `tie: split`", tie))
	}
	if c.game.ShowBeatSeconds < 0 {
		c.add(c.p+".showBeatSeconds", "showBeatSeconds is how many seconds the beat lasts on a show, zero or more: write `showBeatSeconds: 3`")
	}
}

// namesPot is whether any step, at any depth, opens a hand with a stake or
// settles a pot: a game with neither names no pot, and its table needs no stake.
func namesPot(steps []StepSpec) bool {
	for _, s := range steps {
		if s.Open != nil || s.Settle != nil || (s.Repeat != nil && namesPot(s.Repeat.Steps)) {
			return true
		}
	}

	return false
}

// hasSettle is whether any step, at any depth, settles: only a game that pays
// out has to say who wins and what a tie does.
func hasSettle(steps []StepSpec) bool {
	for _, s := range steps {
		if s.Settle != nil || (s.Repeat != nil && hasSettle(s.Repeat.Steps)) {
			return true
		}
	}

	return false
}
