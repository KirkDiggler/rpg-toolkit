// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

// foldInfo is what the folded rendering needs of a statement beyond its
// sentence: the short clause it is folded as, and the keys it is grouped by.
// It is set where the statement is made, from the same compiled values, and
// never serialised: the structured statements are unchanged by it.
type foldInfo struct {
	// text is the statement's short clause. "{self}" and "{Self}" stand for
	// the short name of the thing the statement is about ("the guard"), so
	// two creatures' clauses compare equal when they differ only by name.
	text string
	// line is a line facet's heading: “say” (`id`).
	line string
	// done marks a line statement whose option is something done, not said
	// (rpg-project#959): its plain rows fold under "When done".
	done bool
	// state is the routine state a post or a wake belongs to.
	state string
	// answers is the list a routine state's game ask is answered from, when the
	// state names one (a state statement's own fold).
	answers string
	// verdict is a row's or a grant's: "win", "miss" or "said".
	verdict string
	// site names the place a hub lists this statement under ("a win of
	// `straggler`"), and who the creature it belongs to, when any.
	site string
	who  string
	// loud is the loudness whose reach the full sentence explains and the
	// fold only names: the fold explains it once for the thing that speaks.
	loud []string
	// from and fromKind are what a statement repeated under a hub was first
	// said about, and as what kind.
	from     Subject
	fromKind Kind
}

// fstmt is stmt with the statement's fold.
func (b *builder) fstmt(kind Kind, about Subject, path, sentence string, f foldInfo, conns ...Connection) Statement {
	if kind == KindLineGrant {
		conns = append(conns[:len(conns):len(conns)], b.lineOfNotNamed(conns)...)
	}
	s := Statement{Kind: kind, About: about, Sentence: sentence, Path: path, Connects: dedupe(conns), fold: f}
	for _, c := range s.Connects {
		if c.Kind == "topic" || c.Kind == "fact" {
			b.hubs = append(b.hubs, s)
			break
		}
	}
	return s
}

// lineOfNotNamed is the connections saying which line a grant is of, less the
// ones it already names: a note's give already carries the line as the `on`
// connection of its cause, and is left as it was.
func (b *builder) lineOfNotNamed(have []Connection) []Connection {
	var out []Connection
	for _, c := range b.lineOf {
		named := false
		for _, h := range have {
			named = named || (h.Kind == c.Kind && h.ID == c.ID)
		}
		if !named {
			out = append(out, c)
		}
	}

	return out
}
