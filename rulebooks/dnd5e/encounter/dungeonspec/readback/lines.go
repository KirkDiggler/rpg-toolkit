// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// lineTarget is who or what a set of lines is said to.
type lineTarget struct {
	name  string  // "Guard (gate-1)", "the prop Altar (altar)"
	short string  // the folded form's name: "the guard"
	about Subject // the statement's subject
	id    string  // the member id, when a creature
	// carriers is, for a conversation's lines written once (rpg-project#1025)
	// with no one creature id, every creature that carries the conversation:
	// each is one the line may be said to, so each takes what the line gives
	// the one spoken to and is whose note its reads ask of, as on its own
	// copy.
	carriers []string
	prop     bool
	// done is whether the option being said back is something done to the
	// prop rather than said to it (rpg-project#959): seen, not heard.
	done bool
}

// spokenTo is every creature a line of t may be said to: the one creature,
// or each carrier of a conversation's lines.
func (t lineTarget) spokenTo() []string {
	if t.id != "" {
		return []string{t.id}
	}
	return t.carriers
}

// lineStatements says every line of one target, each facet its own
// statement at its own path: the line, its check, each requirement, its
// advance, each answer row, each grant. One more facet of a line (its
// loudness, when that lands) is one more statement here.
func (b *builder) lineStatements(opts []encounter.Option, base string, t lineTarget) []Statement {
	paths := make([]string, len(opts))
	for i := range opts {
		paths[i] = fmt.Sprintf("%s[%d]", base, i)
	}
	return b.lineStatementsAt(opts, paths, t)
}

// lineStatementsAt is [builder.lineStatements] with each line at its own
// authored path, paths[i] for opts[i].
func (b *builder) lineStatementsAt(opts []encounter.Option, paths []string, t lineTarget) []Statement {
	var out []Statement
	for i, o := range opts {
		t := t
		t.done = o.Does()
		p := paths[i]
		line := fmt.Sprintf("the line %s (%s)", said(o.Say), quote(o.ID))
		saidTo := Connection{Kind: t.about.Kind, ID: t.about.ID, Role: "said-to"}
		heading := fmt.Sprintf("%s (%s)", said(o.Say), quote(o.ID))
		head := fmt.Sprintf("The speaker can say %s to %s. %s %s", line, t.name, loudnessSentence(o.Loudness), perceivedSentence)
		short := "said to {self}; " + foldedLoudness(o.Loudness)
		if t.done {
			// SOMETHING DONE (rpg-project#959): seen, not heard.
			line = fmt.Sprintf("the thing to do %s (%s)", said(o.Do), quote(o.ID))
			saidTo.Role = "done-to"
			heading = fmt.Sprintf("%s (%s)", said(o.Do), quote(o.ID))
			head = fmt.Sprintf("%s offers something to do: %s; the one who does it is told %s. Nobody hears it; "+
				"whoever sees them sees it done: one shown %s is told %s, one not shown it only that something was done "+
				"where they stand.", capitalize(t.name), line, said(o.Do), t.name, seenWords(o.Seen))
			if secret := b.secretOf(t); secret != "" {
				head += fmt.Sprintf(" It is hidden by the secret %s: a watcher who sees it done, and sees where it stands, "+
					"comes to know the secret by sight and is shown it.", quote(secret))
			}
			short = "done to {self}, seen not heard: a witness shown it is told " + seenWords(o.Seen) + "; "
		}
		if o.Checked() {
			head += " It is a checked line: it costs an action, one round of the world out of a fight."
			short += "checked, an action (a round of the world out of a fight)"
		} else {
			head += " It is a plain line: it rolls nothing, cannot be missed, and costs nothing on either clock."
			short += "plain: rolls nothing, cannot be missed, free"
		}
		out = append(out, b.fstmt(KindLine, t.about, p, head, foldInfo{text: short, line: heading, done: t.done}, saidTo))
		if o.Checked() {
			out = append(out, b.fstmt(KindLineCheck, t.about, p+".check", fmt.Sprintf(
				"To win %s, the speaker rolls %s; beating the DC wins the line and missing it misses.",
				line, checkWords(o.Check)), foldInfo{text: "rolls " + strings.ReplaceAll(checkWords(o.Check), " against ", " vs "), line: heading}))
		}
		ctx := lineContext{me: "the speaker", other: t.name, about: encounter.WhoTheSpeaker, whose: t.spokenTo()}
		fctx := lineContext{me: "the speaker", other: "{self}"}
		for j, req := range o.Requires {
			w, conns := b.triggerWords(req, ctx)
			fw, _ := b.triggerWords(req, fctx)
			fw = shortClause(fw)
			out = append(out, b.fstmt(KindLineRequire, t.about, b.doc.item(p+".requires", j), fmt.Sprintf(
				"%s is offered to a speaker only while %s.", capitalize(line), w),
				foldInfo{text: fw, line: heading, site: quote(o.ID), who: t.about.ID}, conns...))
		}
		if o.Advance != nil {
			out = append(out, b.advanceStatement(o, line, heading, p, t))
		}
		out = append(out, b.rowStatements(o, line, heading, p, t)...)
	}
	return out
}

// advanceStatement says which beat a line's verdict sends its conversation,
// and where that beat moves it from each state.
func (b *builder) advanceStatement(o encounter.Option, line, heading, p string, t lineTarget) Statement {
	conv := string(o.Advance.Interaction)
	var parts []string
	f := foldInfo{line: heading}
	if o.Advance.Success != "" {
		parts = append(parts, fmt.Sprintf("winning it steps the conversation %s with the beat %s, %s",
			quote(conv), quote(string(o.Advance.Success)), b.moveWords(conv, o.Advance.Success, b.offeredIn(o, conv))))
		f.text = fmt.Sprintf("steps %s with %s: %s", quote(conv), quote(string(o.Advance.Success)), b.foldMoveWords(conv, o.Advance.Success, b.offeredIn(o, conv)))
	}
	if o.Advance.Failure != "" {
		parts = append(parts, fmt.Sprintf("missing it steps the conversation %s with the beat %s, %s",
			quote(conv), quote(string(o.Advance.Failure)), b.moveWords(conv, o.Advance.Failure, b.offeredIn(o, conv))))
		f.miss = fmt.Sprintf("steps %s with %s: %s", quote(conv), quote(string(o.Advance.Failure)), b.foldMoveWords(conv, o.Advance.Failure, b.offeredIn(o, conv)))
	}
	if len(parts) == 0 {
		parts = append(parts, fmt.Sprintf("it names the conversation %s and steps it with no beat", quote(conv)))
	}
	return b.fstmt(KindLineAdvance, t.about, p+".advance",
		fmt.Sprintf("Said to %s, %s: %s%s.", t.name, line, strings.Join(parts, "; "), b.offeredWords(o, conv)), f,
		Connection{Kind: "conversation", ID: conv, Role: "advances"})
}

// interaction is a compiled conversation by id.
func (b *builder) interaction(id string) *encounter.InteractionInput {
	for i := range b.c.Field.Interactions {
		if string(b.c.Field.Interactions[i].ID) == id {
			return &b.c.Field.Interactions[i]
		}
	}
	return nil
}

// moveWords says where a beat moves a conversation, from each state that
// listens for it.
func (b *builder) moveWords(conv string, beat machine.Beat, offered map[string]bool) string {
	in := b.interaction(conv)
	if in == nil {
		return "a conversation this file does not compile"
	}
	var moves []string
	for _, s := range statesInOrder(in.Recipe) {
		for _, tr := range in.Recipe.States[s].Transitions {
			if tr.On == beat && tr.To != "" && offered[s] {
				moves = append(moves, fmt.Sprintf("from %s to %s", quote(s), quote(tr.To)))
			}
		}
	}
	if len(moves) == 0 {
		return "which no state the line is offered in listens for, so it moves nothing"
	}
	return "which moves it " + joinOr(moves)
}

// rowStatements says a line's answer rows and the grant each carries.
func (b *builder) rowStatements(o encounter.Option, line, heading, p string, t lineTarget) []Statement {
	var out []Statement
	for _, verdict := range []struct {
		failure bool
		rows    []encounter.Answer
		key     string
	}{{false, o.Success, "success"}, {true, o.Failure, "failure"}} {
		lead, verdictWord, site := "On a win of "+line, "win", "a win of "+quote(o.ID)
		switch {
		case verdict.failure:
			lead, verdictWord, site = "On a miss of "+line, "miss", "a miss of "+quote(o.ID)
		case !o.Checked() && o.Does():
			lead, verdictWord, site = "When "+line+" is done", "said", "doing "+quote(o.ID)
		case !o.Checked():
			lead, verdictWord, site = "When "+line+" is said", "said", "saying "+quote(o.ID)
		}
		total := 0
		for _, r := range verdict.rows {
			total += r.Weight
		}
		for k, row := range verdict.rows {
			path := fmt.Sprintf("%s.%s[%d]", p, verdict.key, k)
			does, conns := rowDoes(row, t, t.name, false)
			fdoes, _ := rowDoes(row, t, "{self}", true)
			// A ROW THAT ONLY GRANTS (rpg-project#958): no words and no fact,
			// its whole effect is the grant said next — "nothing is said"
			// would read as a row that does nothing.
			if row.Say == "" && row.Activity == nil && row.Fact == "" && grantsOnRow(o.Grants, verdict.failure, k) {
				does = []string{"nothing is answered in words, and the row does what the next sentence says"}
				fdoes = []string{"no words"}
			}
			// THE PICK IS TOLD BY HEARING (rpg-project#948): a creature's
			// answer — its die and the rows it chose among — goes to whoever
			// caught the line; one who only sees it answer is told that and
			// nothing more. Said in full; the folded form leaves it to the
			// line's own perception sentence.
			if !t.prop {
				does = append(does, fmt.Sprintf("whoever sees %s answer and caught none of the line is told only that %s answered "+
					"and what %s is seen doing, and, if they see the speaker, sees the line said without its words", t.name, t.name, t.name))
			}
			s := lead + ", " + joinAnd(does)
			short := joinAnd(fdoes)
			if len(verdict.rows) > 1 {
				s += fmt.Sprintf(" (weight %d of %d: one row is picked by weight)", row.Weight, total)
				short += fmt.Sprintf(" (weight %d of %d)", row.Weight, total)
			}
			out = append(out, b.fstmt(KindLineRow, t.about, path, period(s),
				foldInfo{text: short, line: heading, verdict: verdictWord, site: site, who: t.about.ID, loud: rowLoudness(row, t)},
				conns...))
			for _, g := range o.Grants {
				if g.Failure == verdict.failure && g.Row == k && g.Consequence.Recognize != nil {
					out = append(out, b.grantStatement(o, *g.Consequence.Recognize, lead, path+".give", t,
						foldInfo{line: heading, verdict: verdictWord, site: site, who: t.about.ID}))
				}
				if g.Failure == verdict.failure && g.Row == k && g.Consequence.ApplyStatus != nil {
					out = append(out, b.statusGrantStatement(*g.Consequence.ApplyStatus, lead, path, t,
						foldInfo{line: heading, verdict: verdictWord, site: site, who: t.about.ID}))
				}
				if g.Failure == verdict.failure && g.Row == k && (g.Consequence.Tells != "" || g.Consequence.Relocate != nil) {
					out = append(out, b.passageStatement(g.Consequence, row, lead, path, t,
						foldInfo{line: heading, verdict: verdictWord, site: site, who: t.about.ID, loud: tellsLoudness(g.Consequence, row, t)}))
				}
			}
		}
	}
	return out
}

// rowDoes is what a line's answer row does, said about name. Folded, a
// loudness is named and not explained: the fold explains each loudness once
// per thing that speaks at it ([rowLoudness]).
func rowDoes(row encounter.Answer, t lineTarget, name string, folded bool) ([]string, []Connection) {
	var does []string
	var conns []Connection
	if row.Say != "" {
		switch {
		case t.done:
			does = append(does, "the one who did it and every witness shown "+name+" are told "+said(row.Say))
		case t.prop:
			does = append(does, "the speaker is told "+said(row.Say))
		case folded:
			does = append(does, fmt.Sprintf("%s answers %s, at %s", name, said(row.Say), quote(loudnessOf(row.Loudness))))
		default:
			does = append(does, fmt.Sprintf("%s answers %s, at %s: its words reach %s", name, said(row.Say),
				quote(loudnessOf(row.Loudness)), reachWords(row.Loudness, name)))
		}
	}
	if row.Activity != nil {
		does = append(does, fmt.Sprintf("%s plays the activity %s %d times", name, quote(row.Activity.Ref), row.Activity.Cycles))
	}
	if row.Fact != "" {
		switch {
		case t.done:
			does = append(does, fmt.Sprintf("the one who did it and every witness shown %s learn the fact %s", name, quote(row.Fact)))
		case t.prop:
			// A PROP'S ANSWER IS NARRATION, not a voice (rpg-project#933): its
			// fact goes to those who saw the line said.
			does = append(does, fmt.Sprintf("everyone who can see the speaker, the speaker included, learns the fact %s", quote(row.Fact)))
		case folded && row.Say != "":
			// The answer just named the loudness: the fact clause rides on
			// it, said once.
			does[len(does)-1] += fmt.Sprintf("; every member those words reach, seen or not, %s included, learns the fact %s",
				name, quote(row.Fact))
		case folded:
			does = append(does, fmt.Sprintf("every member %s's words reach at %s, seen or not, %s included, learns the fact %s",
				name, quote(loudnessOf(row.Loudness)), name, quote(row.Fact)))
		default:
			does = append(does, fmt.Sprintf("%s learns the fact %s", learnersWords(row.Loudness, name), quote(row.Fact)))
		}
		conns = append(conns, Connection{Kind: "fact", ID: row.Fact, Role: "teaches"})
	}
	if len(does) == 0 {
		does = append(does, "nothing is said")
	}
	return does, conns
}

// rowLoudness is the loudness whose reach a row's full sentence explains —
// its spoken answer, or who learns its fact — or nil for a row that speaks
// to nobody (something done, or a prop's narration).
func rowLoudness(row encounter.Answer, t lineTarget) []string {
	if t.done || t.prop || (row.Say == "" && row.Fact == "") {
		return nil
	}
	return []string{loudnessOf(row.Loudness)}
}

// tellsLoudness is the loudness whose reach a told record's full sentence
// explains: who hears a creature's spoken row.
func tellsLoudness(c encounter.Consequence, row encounter.Answer, t lineTarget) []string {
	if c.Tells == "" || t.done || t.prop {
		return nil
	}
	return []string{loudnessOf(row.Loudness)}
}

// passageStatement says a row's told record or relocate (rpg-project#958):
// who comes to hold the record and what it reveals, or where the speaker is
// set down and what the others are told of it.
func (b *builder) passageStatement(c encounter.Consequence, row encounter.Answer, lead, path string, t lineTarget, f foldInfo) Statement {
	if c.Tells != "" {
		id := b.unqualify(string(c.Tells))
		who, short := "everyone who can see the speaker, the speaker included,", "everyone who sees the speaker"
		switch {
		case t.done:
			who, short = "the one who did it and every witness shown "+t.name+",", "the doer and every witness shown {self}"
		case !t.prop:
			who, short = learnersWords(row.Loudness, t.name), "every member {self}'s words reach"
		}
		s := fmt.Sprintf("%s, %s comes to hold the record %s, as one who carried it would, and learns what it reveals (%s). "+
			"One who holds it already is told nothing again.", lead, who, quote(id), b.recordReveals(c.Tells))
		f.text = short + " comes to hold the record " + quote(id)
		return b.fstmt(KindLineGrant, t.about, path+".tells", s, f, Connection{Kind: "record", ID: id, Role: "tells"})
	}
	r := c.Relocate
	rounds := "No world time passes with it."
	switch {
	case r.Rounds == 1:
		rounds = "One round passes on the world clock with it, and creatures due in it act."
	case r.Rounds > 1:
		rounds = fmt.Sprintf("%d rounds pass on the world clock with it, and creatures due in them act.", r.Rounds)
	}
	s := fmt.Sprintf("%s, the speaker is set down on the first free cell of %s, without walking the way between, and is told %s. %s "+
		"Whoever saw the speaker leave is told they went, never where; whoever sees them arrive is told they arrived, never from "+
		"where. A speaker in a fight, held, or with no free cell to land on is refused the line whole; nobody else goes with them.",
		lead, b.regionWords(string(r.To)), said(r.Words), rounds)
	f.text = fmt.Sprintf("the speaker is set down in %s, told %s", b.regionName(string(r.To)), said(r.Words))
	return b.fstmt(KindLineGrant, t.about, path+".relocate", s, f, Connection{Kind: "region", ID: string(r.To), Role: "sends-to"})
}

// grantStatement says one topic a line's row gives: who is given it, about
// whom they note it, and who else hears it — in that order.
func (b *builder) grantStatement(o encounter.Option, r encounter.Recognition, lead, path string, t lineTarget, f foldInfo) Statement {
	topic := string(r.Topic)
	holder := t.name
	s := fmt.Sprintf("%s, %s — the creature the line is said to — is given the topic %s, and notes it about %s.",
		lead, holder, topicWords(topic, r.As), subjectsWords(r.About, holder))
	conv, _ := optionInteraction(o)
	var heard []Connection
	// A line said to one creature: every other carrier may hear it. A
	// conversation's line said to any of several carriers: each may be the
	// one spoken to, and each may hear it said to another.
	var except []string
	if t.id != "" {
		except = []string{t.id}
	}
	s += " " + b.heardWords(r, conv, except, &heard)
	give := noteGive{topic: topic, as: r.As, about: string(r.About), cause: Connection{Kind: "option", ID: o.ID, Role: "on", Is: verdictOf(o, path)}}
	if spoken := t.spokenTo(); len(spoken) > 0 {
		give.takers = append(give.takers, noteTaker{word: string(encounter.RecognitionSpokenTo), creatures: spoken})
	}
	if r.HeardBy == encounter.RecognitionCarriersWhoWitnessed {
		give.takers = append(give.takers, noteTaker{word: string(r.HeardBy), creatures: idsOf(heard)})
	}
	conns := noteGiveEdges(give)
	f.text = fmt.Sprintf("{self} notes %s about %s", topicWords(topic, r.As), shortSubjects(r.About)) + shortHeard(r, conv)
	return b.fstmt(KindLineGrant, t.about, path, s, f, conns...)
}

// heardWords says who else notes a topic given, having heard it.
func (b *builder) heardWords(r encounter.Recognition, conv string, except []string, conns *[]Connection) string {
	topic := quote(string(r.Topic))
	if r.HeardBy != encounter.RecognitionCarriersWhoWitnessed {
		return "Nobody else notes it."
	}
	// A LINE THAT NAMES NO INTERACTION HAS NO FIXED LIST OF HEARERS
	// (rpg-project#1381): whoever caught its words, up, outside the speaker's
	// party, notes it too.
	if conv == "" {
		return fmt.Sprintf("Every other creature whose ears the line's words reached when it was said, that is up and is not "+
			"of the speaker's party, notes %s about the same members too, having heard it, whether or not it sees them "+
			"itself; one the words did not reach notes nothing, even if it saw the line said. When the one given it notes "+
			"it about nobody, nobody else notes anything either.", topic)
	}
	var others []string
	for _, id := range b.carriers[conv] {
		skip := false
		for _, e := range except {
			skip = skip || e == id
		}
		if !skip {
			others = append(others, id)
			*conns = append(*conns, Connection{Kind: "creature", ID: id, Role: RoleMayNote})
		}
	}
	who := "nobody: no other creature carries it"
	switch {
	case except == nil && len(others) > 0:
		who = "of " + b.creatures(others) + ", each but the one the line was said to"
	case len(others) > 0:
		who = b.creatures(others)
	}
	return fmt.Sprintf("Every other creature that carries the conversation %s (%s), was among those the line's words reached "+
		"when it was said, and is up, notes %s about the same members too, having heard it, whether or not it sees "+
		"them itself; one the words did not reach notes nothing, even if it saw the line said. When the one given it notes "+
		"it about nobody, nobody else notes anything either.",
		quote(conv), who, topic)
}

// shortSubjects is whom a topic given is about, in the folded form.
func shortSubjects(about encounter.RecognitionSubjects) string {
	switch about {
	case encounter.RecognitionPartyInSight:
		return "the speaker and every member of the speaker's party {self} sees then"
	case encounter.RecognitionSpeaker:
		return "the speaker alone, if {self} sees the speaker"
	}
	return fmt.Sprintf("the subjects %q", about)
}

// shortHeard is who else notes a topic given, in the folded form; the
// carriers themselves are named once, on the conversation.
func shortHeard(r encounter.Recognition, conv string) string {
	if r.HeardBy != encounter.RecognitionCarriersWhoWitnessed {
		return "; nobody else notes it"
	}
	if conv == "" {
		return "; so does each other creature the line's words reached who is up and not of the speaker's party, about the same " +
			"members, whether or not that creature sees them (heard); if {self} notes it about nobody, nobody else notes anything"
	}
	return fmt.Sprintf("; so does each other carrier of %s the line's words reached and who is up, about the same members, "+
		"whether or not that carrier sees them (heard); if {self} notes it about nobody, nobody else notes anything", quote(conv))
}

// shortClause drops a requirement's restatement for the folded form: the
// conversation block already says its state is the run's, and "has noted T
// about X" already says who has noted what about whom.
func shortClause(w string) string {
	w = strings.Replace(w, " (one state for the whole run, not per speaker)", "", 1)
	w = strings.Replace(w, "the conversation ", "", 1)
	w = strings.Replace(w, " is in the state ", " is in ", 1)
	w = strings.Replace(w, " is in one of the states ", " is in ", 1)
	if i := strings.Index(w, " ({self} "); i > 0 && strings.HasSuffix(w, ")") {
		w = w[:i]
	}
	return w
}

// foldMoveWords is moveWords grouped by where the beat leads: "moving it to
// `admitted` from `fresh`, `warned-guest` or `warned-troupe`".
func (b *builder) foldMoveWords(conv string, beat machine.Beat, offered map[string]bool) string {
	in := b.interaction(conv)
	if in == nil {
		return "a conversation this file does not compile"
	}
	var order []string
	from := map[string][]string{}
	for _, s := range statesInOrder(in.Recipe) {
		for _, tr := range in.Recipe.States[s].Transitions {
			if tr.On == beat && tr.To != "" && offered[s] {
				if _, ok := from[tr.To]; !ok {
					order = append(order, tr.To)
				}
				from[tr.To] = append(from[tr.To], quote(s))
			}
		}
	}
	if len(order) == 0 {
		return "which moves nothing"
	}
	var parts []string
	for _, to := range order {
		parts = append(parts, fmt.Sprintf("to %s from %s", quote(to), joinOr(from[to])))
	}
	return strings.Join(parts, ", ")
}

// offeredIn is the states of a conversation a line is offered in: every
// state its requirements on that conversation admit (a `not` admits the
// rest), in the recipe's order. A line with no requirement on it is offered
// in every state.
func (b *builder) offeredIn(o encounter.Option, conv string) map[string]bool {
	in := b.interaction(conv)
	out := map[string]bool{}
	if in == nil {
		return out
	}
	for s := range in.Recipe.States {
		out[s] = true
	}
	for _, t := range o.Requires {
		negated := false
		if n, ok := t.(encounter.TriggerNot); ok {
			t, negated = n.Inner, true
		}
		ti, ok := t.(encounter.TriggerInteraction)
		if !ok || string(ti.Interaction) != conv {
			continue
		}
		named := map[string]bool{}
		for _, s := range ti.In {
			named[s] = true
		}
		for s := range out {
			if named[s] == negated {
				delete(out, s)
			}
		}
	}
	return out
}

// offeredWords says the states a line is offered in, when not all of them.
func (b *builder) offeredWords(o encounter.Option, conv string) string {
	in := b.interaction(conv)
	if in == nil {
		return ""
	}
	offered := b.offeredIn(o, conv)
	if len(offered) == len(in.Recipe.States) {
		return ""
	}
	var states []string
	for _, s := range statesInOrder(in.Recipe) {
		if offered[s] {
			states = append(states, quote(s))
		}
	}
	if len(states) == 0 {
		return " (the line is offered in no state of it)"
	}
	return " (the line is offered only in " + joinOr(states) + ")"
}

// recordReveals is what an intel record reveals, in words.
func (b *builder) recordReveals(id encounter.IntelID) string {
	for _, in := range b.c.Intel {
		if in.ID != id {
			continue
		}
		switch {
		case in.Reveals.Concealment != "":
			return "the secret " + quote(b.unqualify(string(in.Reveals.Concealment)))
		case in.Reveals.Fact != "":
			return "the fact " + quote(string(in.Reveals.Fact))
		}
	}
	return "nothing this build can say"
}

// grantsOnRow reports whether any grant hangs on a verdict's row k.
func grantsOnRow(grants []encounter.RowGrant, failure bool, k int) bool {
	for _, g := range grants {
		if g.Failure == failure && g.Row == k {
			return true
		}
	}
	return false
}

// seenWords is what a witness shown a thing done is told: the authored
// `seen` words, or the client's own for using the thing.
func seenWords(seen string) string {
	if seen == "" {
		return "the client's own words for using it (no `seen` is written)"
	}
	return "the doer " + said(seen)
}

// secretOf is the concealment a prop target belongs to, unqualified, or
// empty for a creature or an unhidden prop.
func (b *builder) secretOf(t lineTarget) string {
	if !t.prop {
		return ""
	}
	for _, c := range b.c.Concealments {
		for _, p := range c.Props {
			if string(p) == t.about.ID {
				return b.unqualify(string(c.ID))
			}
		}
	}
	return ""
}

// verdictOf is what a line's row gives on: "win" for a success row of a
// line with a check, "miss" for a failure row, "said" for a line with none.
func verdictOf(o encounter.Option, path string) string {
	switch {
	case strings.Contains(path, ".failure["):
		return "miss"
	case !o.Checked():
		return "said"
	}
	return "win"
}

// idsOf is the ids of conns, in order.
func idsOf(conns []Connection) []string {
	out := make([]string, 0, len(conns))
	for _, c := range conns {
		out = append(out, c.ID)
	}
	return out
}
