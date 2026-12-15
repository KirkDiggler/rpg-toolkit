// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// words.go turns the engine's compiled vocabulary into plain clauses. Every
// function returns a clause, never a whole sentence, so a statement can add
// one more facet as one more clause.

// quote marks an authored id as a word the file uses.
func quote(id string) string { return "`" + id + "`" }

// joinAnd joins words as "a, b and c".
func joinAnd(words []string) string {
	switch len(words) {
	case 0:
		return ""
	case 1:
		return words[0]
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}

// joinOr joins words as "a, b or c".
func joinOr(words []string) string {
	switch len(words) {
	case 0:
		return ""
	case 1:
		return words[0]
	}
	return strings.Join(words[:len(words)-1], ", ") + " or " + words[len(words)-1]
}

// quoteAll quotes every id.
func quoteAll(ids []string) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = quote(id)
	}
	return out
}

// capitalize upper-cases a clause's first letter.
func capitalize(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 || !unicode.IsLower(r) {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

// said renders authored speech in typographic quotes.
func said(s string) string { return "“" + s + "”" }

// cellWords is an authored axial cell.
func cellWords(q, r int) string { return fmt.Sprintf("q %d, r %d", q, r) }

// posWords is a compiled position carried in the author's axial frame (a
// selector's `at`, a route stop, a post cell).
func posWords(p spatial.Position) string { return cellWords(int(p.X), int(p.Y)) }

// checkWords says what a check rolls: "Persuasion against DC 13, or
// Deception against DC 15".
func checkWords(approaches []encounter.CheckApproach) string {
	return checkWordsLabelled(approaches, nil, nil)
}

// checkWords is the package's [checkWords] with a way's tool said by its name
// (rpg-project#1821): the site's custom item, or the rulebook's own name.
func (b *builder) checkWords(approaches []encounter.CheckApproach) string {
	return checkWordsLabelled(approaches, nil, b.toolName)
}

// toolName is a tool's name for a way's words: a custom item's `name`, else the
// rulebook's name for it, else "" (the caller says the raw id).
func (b *builder) toolName(id string) string {
	if _, declared := b.spec.CustomItems[id]; declared {
		return b.itemName(id)
	}

	return b.tools[id]
}

// checkWordsLabelled is [checkWords] with a key's own words from its scene
// node, when label knows them (rpg-project#1492).
func checkWordsLabelled(approaches []encounter.CheckApproach, label, tool func(string) string) string {
	parts := make([]string, 0, len(approaches))
	for _, a := range approaches {
		if a.Key != "" {
			words := ""
			if label != nil {
				words = label(a.Key)
			}
			parts = append(parts, keyWords(a.Key, words))
			continue
		}
		p := fmt.Sprintf("%s against DC %d", abilityWords(a.Ability), a.DC)
		if a.Tool != "" {
			named := a.Tool
			if tool != nil {
				if name := tool(a.Tool); name != "" {
					named = name
				}
			}
			p = fmt.Sprintf("%s with %s against DC %d", abilityWords(a.Ability), quote(named), a.DC)
		}
		parts = append(parts, p)
	}
	return strings.Join(parts, ", or ")
}

// keyWords is a key way through a lock (rpg-project#1476, #1492): the prop the
// scene holds as a key, with its own words when the scene node has some, and
// that holding it opens the door with no roll.
func keyWords(key, label string) string {
	named := quote(key)
	if label != "" {
		named += " (" + label + ")"
	}
	return fmt.Sprintf("holding the key %s: whoever holds it opens the door with no roll", named)
}

// lockWords is what opening a lock takes, said once for a door: its checks, and
// its keys beside them; a lock with only a key says it cannot be picked or
// forced.
func lockWords(lock encounter.Lock, label, tool func(string) string) string {
	s := checkWordsLabelled(lock.Approaches, label, tool)
	if len(lock.Checks()) == 0 {
		s += "; it cannot be picked or forced"
	}
	return s
}

// abilityWords is a skill or ability word as a person reads it.
func abilityWords(a string) string {
	switch a {
	case "str":
		return "Strength"
	case "dex":
		return "Dexterity"
	case "con":
		return "Constitution"
	case "int":
		return "Intelligence"
	case "wis":
		return "Wisdom"
	case "cha":
		return "Charisma"
	}
	words := strings.Split(a, "-")
	for i, w := range words {
		if w != "of" && w != "and" {
			words[i] = capitalize(w)
		}
	}
	return strings.Join(words, " ")
}

// lineContext is who "me" and "the other party" are when a requirement is
// read: on a line, the speaker and the creature spoken to; on a post's pass,
// the walker and the post's holder.
type lineContext struct {
	me    string // "the speaker", "the walker"
	other string // the display name of the one spoken to or holding the post
	// about is the who-word a read of a note asks about ([encounter.WhoTheSpeaker],
	// [encounter.WhoTheWalker]).
	about string
	// whose is each creature whose note it may be, by id: the one spoken to
	// or holding the post, or each carrier of a conversation's line.
	whose []string
}

// triggerWords says one compiled requirement or predicate as a clause about
// who knows, carries or has noted what. It also returns the connections the
// clause reads.
func (b *builder) triggerWords(t encounter.Trigger, ctx lineContext) (string, []Connection) {
	switch v := t.(type) {
	case encounter.TriggerFact:
		if ctx.me == "" {
			return fmt.Sprintf("the fact %s is known", quote(string(v.Fact))),
				[]Connection{{Kind: "fact", ID: string(v.Fact), Role: "asks"}}
		}
		return fmt.Sprintf("%s knows the fact %s", ctx.me, quote(string(v.Fact))),
			[]Connection{{Kind: "fact", ID: string(v.Fact), Role: "asks"}}
	case encounter.TriggerHolds:
		me := ctx.me
		if me == "" {
			me = "someone"
		}
		return fmt.Sprintf("%s carries the prop %s", me, quote(b.unqualify(string(v.Prop)))),
			[]Connection{{Kind: "prop", ID: b.unqualify(string(v.Prop)), Role: "asks"}}
	case encounter.TriggerSpokenToHolds:
		return fmt.Sprintf("%s carries the prop %s", ctx.other, quote(b.unqualify(string(v.Prop)))),
			[]Connection{{Kind: "prop", ID: b.unqualify(string(v.Prop)), Role: "asks"}}
	case encounter.TriggerHas:
		me := ctx.me
		if me == "" {
			me = "someone"
		}
		return hasWords(me, v.Key, false), nil
	case encounter.TriggerRecognized:
		about, aboutWho := ctx.me, ctx.about
		if v.Anyone {
			// ABOUT ANYBODY (rpg-project#989): the who-word is the one the
			// table lists for `requires`.
			about, aboutWho = "anyone", encounter.WhoAnyone
		}
		return fmt.Sprintf("%s has noted %s about %s",
				ctx.other, topicWords(string(v.Topic), v.As), about),
			noteAskEdges(string(v.Topic), v.As, "asks", false, aboutWho, ctx.whose...)
	case encounter.TriggerNot:
		me := ctx.me
		if me == "" {
			me = "someone"
		}
		switch in := v.Inner.(type) {
		case encounter.TriggerRecognized:
			about, aboutWho := ctx.me, ctx.about
			if in.Anyone {
				about, aboutWho = "anyone", encounter.WhoAnyone
			}
			return fmt.Sprintf("%s has NOT noted %s about %s",
					ctx.other, topicWords(string(in.Topic), in.As), about),
				noteAskEdges(string(in.Topic), in.As, "asks", true, aboutWho, ctx.whose...)
		case encounter.TriggerFact:
			return fmt.Sprintf("%s does NOT know the fact %s", me, quote(string(in.Fact))),
				[]Connection{{Kind: "fact", ID: string(in.Fact), Role: "asks"}}
		case encounter.TriggerHolds:
			return fmt.Sprintf("%s does NOT carry the prop %s", me, quote(b.unqualify(string(in.Prop)))),
				[]Connection{{Kind: "prop", ID: b.unqualify(string(in.Prop)), Role: "asks"}}
		case encounter.TriggerHas:
			return hasWords(me, in.Key, true), nil
		}
		inner, conns := b.triggerWords(v.Inner, ctx)
		return "NOT (" + inner + ")", conns
	case encounter.TriggerMemberDown:
		return fmt.Sprintf("%s is down", b.creature(string(v.Member))),
			[]Connection{{Kind: "creature", ID: string(v.Member), Role: "asks"}}
	case encounter.TriggerLeft:
		return fmt.Sprintf("the last standing member of the party leaves by the exit %s", quote(string(v.Exit))),
			[]Connection{{Kind: "exit", ID: string(v.Exit), Role: "asks"}}
	case encounter.TriggerExitedHolding:
		return fmt.Sprintf("a party member leaves by the exit %s carrying the prop %s",
				quote(string(v.Exit)), quote(b.unqualify(string(v.Item)))),
			[]Connection{{Kind: "exit", ID: string(v.Exit), Role: "asks"}}
	case encounter.TriggerRound:
		return fmt.Sprintf("round %d is reached", v.Round), nil
	case encounter.TriggerReachedPosition:
		return fmt.Sprintf("a party member reaches %s", posWords(v.Position)), nil
	case encounter.TriggerStance:
		return fmt.Sprintf("the factions %s and %s stand %s", quote(string(v.Between[0])),
			quote(string(v.Between[1])), v.Stance), nil
	case encounter.TriggerExternal:
		return "the host says so", nil
	}
	return fmt.Sprintf("a requirement this build cannot say (%T)", t), nil
}

// subjectsWords says whom a topic given is about.
func subjectsWords(about encounter.RecognitionSubjects, holder string) string {
	switch about {
	case encounter.RecognitionPartyInSight:
		return fmt.Sprintf("the speaker and each member of the speaker's party that %s sees at that moment "+
			"(%s notes nothing about a member out of its sight)", holder, holder)
	case encounter.RecognitionSpeaker:
		return fmt.Sprintf("the speaker alone, if %s sees the speaker (not whoever stands beside the speaker)", holder)
	}
	return fmt.Sprintf("the subjects %q (a word this build cannot say)", about)
}

// period ends a sentence, unless it already ends in a quotation that does.
func period(s string) string {
	for _, end := range []string{".”", "!”", "?”", "…”"} {
		if strings.HasSuffix(s, end) {
			return s
		}
	}
	return s + "."
}

// count says a number of things: "1 beat", "3 beats".
func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// hasWords says a `has` requirement as a clause about who carries or has what:
// an item is carried, a sum is had at least (rpg-project#1448). A sum has a
// space in its key (`5 gp`) and an item's id has none, as the compiler held
// both to. Negated, it says what the speaker must NOT have: any sum is a
// sum the speaker does not have, as `not` reads it.
func hasWords(who string, key encounter.HasKey, negated bool) string {
	if strings.Contains(string(key), " ") {
		if negated {
			return fmt.Sprintf("%s does NOT have %s", who, key)
		}
		return fmt.Sprintf("%s has at least %s", who, key)
	}
	if negated {
		return fmt.Sprintf("%s does NOT carry the item %s", who, quote(string(key)))
	}
	return fmt.Sprintf("%s carries the item %s", who, quote(string(key)))
}

// keyLabel is a key prop's own words from its scene node ("Brass key"), or "".
func (b *builder) keyLabel(id string) string {
	for _, p := range b.c.Field.PropPresentations {
		if string(p.ID) == id {
			return p.Label
		}
	}

	return ""
}
