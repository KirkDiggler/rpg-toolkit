// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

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
		of := lineOfConnections(o)
		out = append(out, b.fstmt(KindLine, t.about, p, head, foldInfo{text: short, line: heading, done: t.done}, append([]Connection{saidTo}, of...)...))
		if o.Checked() {
			// WHILE ITS ROLL WAITS (rollscene.go): a line said is not said
			// again to those who caught it; a thing done is not done again at
			// the thing, and nobody hears it, so nobody "caught" it.
			waits := "While its roll waits, the line is not offered again to those who caught it, and saying it to them is refused."
			if t.done {
				waits = "While its roll waits, it is not offered again at this thing, and doing it is refused."
			}
			out = append(out, b.fstmt(KindLineCheck, t.about, p+".check", fmt.Sprintf(
				"To win %s, the speaker rolls %s; beating the DC wins the line and missing it misses. %s",
				line, b.checkWords(o.Check), waits), foldInfo{text: "rolls " + strings.ReplaceAll(b.checkWords(o.Check), " against ", " vs "), line: heading}))
		}
		ctx := lineContext{me: "the speaker", other: t.name, about: encounter.WhoTheSpeaker, whose: t.spokenTo()}
		fctx := lineContext{me: "the speaker", other: "{self}"}
		// THE REQUIREMENTS THE AUTHOR WROTE come first, and the ones the compiler
		// added come after (rpg-project#1470): a line that takes requires what it
		// takes, and is read as that and not as a `has` the author wrote.
		authored := 0
		if n := b.doc.node(p + ".requires"); n != nil {
			authored = 1
			if n.Kind == yaml.SequenceNode {
				authored = len(n.Content)
			}
		}
		for j, req := range o.Requires {
			w, conns := b.triggerWords(req, ctx)
			fw, _ := b.triggerWords(req, fctx)
			fw = shortClause(fw)
			sentence := fmt.Sprintf("%s is offered to a speaker only while %s.", capitalize(line), w)
			at := b.doc.item(p+".requires", j)
			if j >= authored {
				sentence = fmt.Sprintf("%s is offered to a speaker only while %s, because a row of this line takes it: "+
					"nobody who does not have it is offered the line.", capitalize(line), w)
				at = takeAt(o, p, req)
				if _, spoken := req.(encounter.TriggerSpokenToHolds); spoken {
					sentence = fmt.Sprintf("%s is offered to a speaker only while %s, because a row of this line hands it to the speaker: "+
						"once it is gone from their hands the line is not offered.", capitalize(line), w)
					at = handsAt(o, p, req)
				}
			}
			out = append(out, b.fstmt(KindLineRequire, t.about, at, sentence,
				foldInfo{text: fw, line: heading, site: quote(o.ID), who: t.about.ID}, conns...))
		}
		b.lineOf = of
		out = append(out, b.rowStatements(o, line, heading, p, t)...)
		b.lineOf = nil
	}
	return out
}

// ConnOption is the kind of a connection naming a line by its id: the `option`
// key of the `spoke` beat a said line writes, so a reader joins the beat to the
// line's statements without reading a sentence. A line's id is its target's
// own: the statement's subject says whose.
//
// THE CONVERSATION IS NOT REPEATED. A line written once under a conversation is
// already said to it (the `line` statement's `said-to` of kind
// [ConnSharedLines]), and a conversation's statements are exactly its copies on
// each carrier (sharedlines_edges_test.go), which are of no conversation; so a
// grant carries only the line, and its path (`conversations.<id>.lines[n]…`)
// names the conversation.
const ConnOption = "option"

// RoleOf says the statement is of that line.
const RoleOf = "of"

// lineOfConnections is the connection that says which line a statement is of,
// none for a line with no id.
func lineOfConnections(o encounter.Option) []Connection {
	if o.ID == "" {
		return nil
	}

	return []Connection{{Kind: ConnOption, ID: o.ID, Role: RoleOf}}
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
			// A ROW THAT GIVES A LIST OF NOTES (rpg-project#1417) says each one,
			// in the order written, at its own `give[n]`, named as the author
			// wrote it: a list is `give[n]` even of one note, as the grammar
			// names it; a give written bare is `give`, as it always was. A row
			// of two or more notes says the order matters (rpg-project#1418):
			// each note lands and wakes before the next lands.
			// The row's notes, items and coins are one list, `give`, and each is
			// said at its own index (rpg-project#1451).
			gives := func(c encounter.Consequence) bool {
				return c.Recognize != nil || c.Item != nil || c.Coins != "" || c.Prop != ""
			}
			notes, onlyNotes := 0, true
			for _, g := range o.Grants {
				if g.Failure == verdict.failure && g.Row == k && gives(g.Consequence) {
					notes++
					onlyNotes = onlyNotes && g.Consequence.Recognize != nil
				}
			}
			noted, taken := 0, 0
			for _, g := range o.Grants {
				if g.Failure == verdict.failure && g.Row == k && gives(g.Consequence) {
					at := b.doc.item(path+".give", noted)
					noted++
					var st Statement
					if g.Consequence.Recognize != nil {
						st = b.grantStatement(o, *g.Consequence.Recognize, lead, at, t,
							foldInfo{line: heading, verdict: verdictWord, site: site, who: t.about.ID})
					} else {
						st = b.thingStatement(g.Consequence, lead, at, t,
							foldInfo{line: heading, verdict: verdictWord, site: site, who: t.about.ID})
					}
					if notes > 1 {
						what := "notes"
						if !onlyNotes {
							what = "things and notes"
						}
						st.Sentence += fmt.Sprintf(" This row gives %d %s, told in the order written: one who is woken by an earlier "+
							"note has not yet been told the later ones.", notes, what)
					}
					out = append(out, st)
				}
				if g.Failure == verdict.failure && g.Row == k && g.Consequence.Take != nil {
					at := b.doc.item(path+".take", taken)
					taken++
					// WHAT THE ROW COSTS COMES BEFORE WHAT IT GRANTS, and rows are
					// alternatives: say both where they are true (amendment 1).
					grantAfter := false
					for _, other := range o.Grants {
						grantAfter = grantAfter || (other.Failure == verdict.failure && other.Row == k && other.Consequence.Take == nil)
					}
					st := b.takeStatement(*g.Consequence.Take, lead, at, t,
						foldInfo{line: heading, verdict: verdictWord, site: site, who: t.about.ID})
					if grantAfter {
						st.Sentence += " It is handed over first, and then the row's own grant lands."
					}
					if len(verdict.rows) > 1 {
						st.Sentence += " Rows are alternatives: this is handed over only when this row is the one picked, " +
							"and the line is offered only to one who has what ANY of its rows takes."
					}
					out = append(out, st)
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
	s += " " + heardWords(r)
	give := noteGive{topic: topic, as: r.As, about: string(r.About), cause: Connection{Kind: "option", ID: o.ID, Role: "on", Is: verdictOf(o, path)}}
	if spoken := t.spokenTo(); len(spoken) > 0 {
		give.takers = append(give.takers, noteTaker{word: string(encounter.RecognitionSpokenTo), creatures: spoken})
	}
	if r.HeardBy == encounter.RecognitionCarriersWhoWitnessed {
		give.takers = append(give.takers, noteTaker{word: string(r.HeardBy), creatures: []string{}})
	}
	conns := noteGiveEdges(give)
	f.text = fmt.Sprintf("{self} notes %s about %s", topicWords(topic, r.As), shortSubjects(r.About)) + shortHeard(r)
	return b.fstmt(KindLineGrant, t.about, path, s, f, conns...)
}

// heardWords says who else notes a topic given, having heard it: whoever
// caught the line's words (rpg-project#1381), up, outside the speaker's party.
func heardWords(r encounter.Recognition) string {
	topic := quote(string(r.Topic))
	if r.HeardBy != encounter.RecognitionCarriersWhoWitnessed {
		return "Nobody else notes it."
	}
	return fmt.Sprintf("Every other creature whose ears the line's words reached when it was said, that is up and is not "+
		"of the speaker's party, notes %s about the same members too, having heard it, whether or not it sees them "+
		"itself; one the words did not reach notes nothing, even if it saw the line said. When the one given it notes "+
		"it about nobody, nobody else notes anything either.", topic)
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

// shortHeard is who else notes a topic given, in the folded form.
func shortHeard(r encounter.Recognition) string {
	if r.HeardBy != encounter.RecognitionCarriersWhoWitnessed {
		return "; nobody else notes it"
	}
	return "; so does each other creature the line's words reached who is up and not of the speaker's party, about the same " +
		"members, whether or not that creature sees them (heard); if {self} notes it about nobody, nobody else notes anything"
}

// shortClause drops a requirement's restatement for the folded form: the
// "has noted T about X" already says who has noted what about whom.
func shortClause(w string) string {
	if i := strings.Index(w, " ({self} "); i > 0 && strings.HasSuffix(w, ")") {
		w = w[:i]
	}
	return w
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

// lineSite is one line of one creature, with where it is set.
type lineSite struct {
	member string
	option encounter.Option
	path   string
}

// lineSites is every creature line in declaration order, each at its own
// path (a creature's own, else its faction's).
func (b *builder) lineSites() []lineSite {
	var out []lineSite
	for _, d := range b.spec.Room.Gameplay.MonsterDeclarations {
		m := b.monsters[d.ID]
		if m == nil {
			continue
		}
		// EACH LINE AT ITS AUTHORED PATH (rpg-project#1025): the creature's
		// own, its faction's, or the conversation's it uses.
		sources := b.lineSourcesOf(d.ID)
		if len(sources) != len(m.Options) {
			continue
		}
		for i, o := range m.Options {
			out = append(out, lineSite{member: d.ID, option: o, path: sources[i].Path})
		}
	}
	return out
}

// contains reports whether ids holds id.
func contains(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// takeStatement says one item or one sum of coins a line's row takes: from the
// speaker, every time the row lands (a toll is paid each time), handed back by
// the encounter for its host to take off the sheet (rpg-project#1470).
func (b *builder) takeStatement(t encounter.TakeGrant, lead, path string, lt lineTarget, f foldInfo) Statement {
	if t.Prop != "" {
		return b.handsOverStatement(t.Prop, "the speaker hands the one spoken to", false, lead, path, lt, f)
	}
	every := "every time the row lands: the encounter tells the host, which takes it off the speaker's sheet."
	if t.Item != nil {
		name := b.itemName(t.Item.ID)
		s := fmt.Sprintf("%s, the speaker hands over the item %s (%s), %s", lead, said(name), quote(t.Item.ID), every)
		f.text = fmt.Sprintf("the speaker hands over the item %s, every time", said(name))
		return b.fstmt(KindLineGrant, lt.about, path, s, f, Connection{Kind: ConnItem, ID: t.Item.ID, Role: RoleTakes})
	}
	s := fmt.Sprintf("%s, the speaker hands over %s, %s", lead, quote(t.Coins), every)
	f.text = fmt.Sprintf("the speaker hands over %s, every time", quote(t.Coins))

	return b.fstmt(KindLineGrant, lt.about, path, s, f)
}

// thingStatement says one item or one sum of coins a line's row gives: to the
// speaker, once to each character in a run, handed back by the encounter for
// its host to land (rpg-project#1451).
func (b *builder) thingStatement(c encounter.Consequence, lead, path string, t lineTarget, f foldInfo) Statement {
	if c.Prop != "" {
		return b.handsOverStatement(c.Prop, "the one spoken to hands the speaker", true, lead, path, t, f)
	}
	once := "once to each character in a run: the encounter hands it back to the host that lands it, and a character who says " +
		"the line again is not given it again."
	if c.Item != nil {
		name := b.itemName(c.Item.ID)
		s := fmt.Sprintf("%s, the speaker is given the item %s (%s), %s", lead, said(name), quote(c.Item.ID), once)
		f.text = fmt.Sprintf("the speaker is given the item %s, once to each character in a run", said(name))
		return b.fstmt(KindLineGrant, t.about, path, s, f, Connection{Kind: ConnItem, ID: c.Item.ID, Role: RoleGives})
	}
	s := fmt.Sprintf("%s, the speaker is given %s, %s", lead, quote(c.Coins), once)
	f.text = fmt.Sprintf("the speaker is given %s, once to each character in a run", quote(c.Coins))

	return b.fstmt(KindLineGrant, t.about, path, s, f)
}

// handsOverStatement says one held thing a line's row hands over (rpg-project#1496):
// a prop the creature hands the speaker while it holds it, or one the speaker
// hands the creature, by its own id and the label its scene node carries. It
// moves in the encounter's own record, and whoever sees it is told who holds
// it now.
func (b *builder) handsOverStatement(prop encounter.PropID, who string, given bool, lead, path string, t lineTarget, f foldInfo) Statement {
	id := b.unqualify(string(prop))
	named := "the thing " + quote(id)
	if label := b.keyLabel(id); label != "" {
		named += " (" + label + ")"
	}
	when, role := "every time the row lands", RoleTakes
	short := "every time"
	if given {
		when, role = "every time the row lands and only while they hold it", RoleGives
		short = "while they hold it"
	}
	s := fmt.Sprintf("%s, %s %s, %s: it changes hands in the encounter's own record, and whoever sees it is told who holds it now.",
		lead, who, named, when)
	f.text = fmt.Sprintf("%s %s, %s", who, named, short)

	return b.fstmt(KindLineGrant, t.about, path, s, f, Connection{Kind: "prop", ID: id, Role: role})
}

// takeAt is where a line's implied requirement is written: the `take` of the
// first row that takes the thing, success rows first, a path the document has.
// An implied requirement the author wrote nothing for has no node of its own.
func takeAt(o encounter.Option, p string, req encounter.Trigger) string {
	if held, ok := req.(encounter.TriggerHolds); ok {
		for _, g := range o.Grants {
			if g.Consequence.Take != nil && g.Consequence.Take.Prop == held.Prop {
				verdict := "success"
				if g.Failure {
					verdict = "failure"
				}

				return fmt.Sprintf("%s.%s[%d].take", p, verdict, g.Row)
			}
		}

		return p
	}
	has, ok := req.(encounter.TriggerHas)
	if !ok {
		return p
	}
	for _, g := range o.Grants {
		if g.Consequence.Take == nil {
			continue
		}
		t := g.Consequence.Take
		key := encounter.HasKey(strings.TrimSpace(t.Coins))
		if t.Item != nil {
			key = encounter.HasKey(t.Item.ID)
		}
		if key == has.Key {
			verdict := "success"
			if g.Failure {
				verdict = "failure"
			}

			return fmt.Sprintf("%s.%s[%d].take", p, verdict, g.Row)
		}
	}

	return p
}

// handsAt is where a line's implied requirement that the creature holds a prop
// is written: the `give` of the first row that hands it over, success rows
// first, a path the document has.
func handsAt(o encounter.Option, p string, req encounter.Trigger) string {
	spoken, ok := req.(encounter.TriggerSpokenToHolds)
	if !ok {
		return p
	}
	for _, g := range o.Grants {
		if g.Consequence.Prop != spoken.Prop {
			continue
		}
		verdict := "success"
		if g.Failure {
			verdict = "failure"
		}

		return fmt.Sprintf("%s.%s[%d].give", p, verdict, g.Row)
	}

	return p
}
