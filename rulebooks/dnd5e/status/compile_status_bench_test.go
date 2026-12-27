// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// compileStatusAuthored is one author's status, by the id a game knows it
// by, with the length its giving gives it.
type compileStatusAuthored struct {
	id, doc string
	until   *status.Until
}

// compileStatusBench plays the game's courier for statuses compiled by
// CompileStatus, at the status level: it gives statuses (raising Given
// first), raises events on the holders, and carries out the steps they
// return: Apply gives, End ends by link on everyone, AskSave rolls the
// bench's dice and fires the result back, and Count is remembered as world
// time would arm it. When a linked status leaves someone, everyone else
// holding that link hears LinkEnded.
type compileStatusBench struct {
	r      *require.Assertions
	game   *status.Game
	out    map[string]*status.CompileStatusOutput
	held   map[string]status.Held
	rolls  map[string][]int
	links  int
	counts map[string][]status.Count
	asked  map[string][]status.AskSave
	acts   map[string][]status.Do
	gone   map[string][]effects.Gone
	// running is world time's counts on each holder, by name: what a
	// Count step started, halved by a Count with Halve.
	running map[string]map[string]int
	// fighting is who is in a fight's turn order, not on the world clock:
	// world time starts no OutsideFight count for them.
	fighting map[string]bool
}

// newCompileStatusBench compiles every status with CompileStatus into one
// game, which must check clean. The stories work below the line, as the
// old bench does: words held back from sites are allowed.
func newCompileStatusBench(r *require.Assertions, authored ...compileStatusAuthored) *compileStatusBench {
	b := &compileStatusBench{r: r, out: map[string]*status.CompileStatusOutput{}, held: map[string]status.Held{},
		rolls: map[string][]int{}, counts: map[string][]status.Count{}, asked: map[string][]status.AskSave{},
		acts: map[string][]status.Do{}, gone: map[string][]effects.Gone{}, running: map[string]map[string]int{},
		fighting: map[string]bool{}}
	site := map[string]json.RawMessage{}
	for _, a := range authored {
		out, err := status.CompileStatus(&status.CompileInput{ID: a.id, Status: json.RawMessage(a.doc), Until: a.until, AllowUnreleased: true})
		r.NoError(err, a.id)
		b.out[a.id] = out
		maps.Copy(site, out.Statuses)
	}
	g, err := status.RulebookGame().WithShapes(site)
	r.NoError(err)
	// Each output was checked against the rulebook by CompileStatus.
	b.game = g
	return b
}

// members is everyone the bench has seen, in order.
func (b *compileStatusBench) members() []string {
	return slices.Sorted(maps.Keys(b.held))
}

// give is giver giving id to who: Given first, then the status, under a
// new link; a kept status's record goes to its giver under the same link.
func (b *compileStatusBench) give(giver, who, id string) {
	b.giveWith(giver, who, id, nil)
}

// giveWith is give with what the giving supplies beside its link (a
// relocate's place).
func (b *compileStatusBench) giveWith(giver, who, id string, with map[string]any) {
	b.links++
	link := fmt.Sprintf("giving#%d", b.links)
	b.hear(who, status.Given, effects.Facts{status.FacetStatus: effects.Value(id), status.FacetGiver: effects.Value(giver)}, nil)
	given := map[string]any{status.LinkHole: link}
	for k, v := range with {
		given[k] = v
	}
	b.take(who, id, link, given)
	if out := b.out[id]; out != nil && out.KeeperID != "" {
		b.take(giver, out.KeeperID, link, map[string]any{status.LinkHole: link})
	}
}

// take is who taking the status id under link, given with with.
func (b *compileStatusBench) take(who, id, link string, with map[string]any) {
	given, err := b.game.Give(&status.GiveInput{ID: id, With: with})
	b.r.NoError(err, id)
	st := given.Status
	st.Link = link
	dos, after, gone, err := b.held[who].Take(st)
	b.r.NoError(err, id)
	b.held[who] = after
	b.ended(who, gone)
	b.carry(who, dos, nil)
}

// hear is who hearing subject with facts, its steps filled with numbers.
func (b *compileStatusBench) hear(who string, subject effects.Subject, facts effects.Facts, numbers map[string]int) {
	dos, after, gone := b.held[who].Hear(effects.Event{Subject: subject, Facts: facts})
	b.held[who] = after
	b.ended(who, gone)
	b.carry(who, dos, numbers)
}

// hurt is who taking damage; a blow that takes the last hit point drops
// the holder to zero first, as the game's resolution raises it.
func (b *compileStatusBench) hurt(who string, damage int, last bool) {
	if last {
		b.hear(who, status.DroppedToZero, nil, nil)
	}
	b.hear(who, status.Hurt, nil, map[string]int{status.NumberDamage: damage})
}

// carry does what the steps dos say, for who.
func (b *compileStatusBench) carry(who string, dos []status.Do, numbers map[string]int) {
	if numbers == nil {
		numbers = map[string]int{}
	}
	dos, err := status.Fill(dos, numbers)
	b.r.NoError(err)
	for _, do := range dos {
		switch do := do.(type) {
		case status.Apply:
			b.r.Equal("holder", do.To)
			b.take(who, do.Status, do.Link, do.With)
		case status.End:
			b.r.Equal("everyone", do.To)
			for _, m := range b.members() {
				ends, after, gone := b.held[m].Leave(func(st status.Status) bool { return st.Link == do.Link }, effects.Ended)
				b.held[m] = after
				b.ended(m, gone)
				b.carry(m, ends, nil)
			}
		case status.AskSave:
			b.asked[who] = append(b.asked[who], do)
			b.r.NotEmpty(b.rolls[who], "%s is asked for a save and the bench has no roll", who)
			roll := b.rolls[who][0]
			b.rolls[who] = b.rolls[who][1:]
			result := status.Failed
			if roll >= do.DC {
				result = status.Passed
			}
			b.hear(who, status.SaveResult, effects.Facts{status.FacetSave: result, status.FacetFor: do.For}, nil)
		case status.Count:
			b.counts[who] = append(b.counts[who], do)
			b.count(who, do)
		default:
			b.acts[who] = append(b.acts[who], do)
		}
	}
}

// count is world time carrying out a Count for who: a count started, or
// a running one halved, an odd number rounding down; halved to nothing it
// lapses at once, with FacetHalved Yes.
func (b *compileStatusBench) count(who string, do status.Count) {
	if b.running[who] == nil {
		b.running[who] = map[string]int{}
	}
	if !do.Halve {
		if do.OutsideFight && b.fighting[who] {
			return
		}
		b.running[who][do.Name] = do.Rounds
		return
	}
	left, ok := b.running[who][do.Name]
	if !ok {
		return
	}
	left /= 2
	b.running[who][do.Name] = left
	if left == 0 {
		delete(b.running[who], do.Name)
		b.hear(who, status.Lapsed, effects.Facts{status.FacetCount: effects.Value(do.Name), status.FacetHalved: status.Yes}, nil)
	}
}

// roundWraps is world time passing n rounds: each running count goes down
// by one, and one run out lapses, with FacetHalved No, at its holder.
func (b *compileStatusBench) roundWraps(n int) {
	for range n {
		for _, who := range slices.Sorted(maps.Keys(b.running)) {
			for _, name := range slices.Sorted(maps.Keys(b.running[who])) {
				b.running[who][name]--
				if b.running[who][name] > 0 {
					continue
				}
				delete(b.running[who], name)
				b.hear(who, status.Lapsed, effects.Facts{status.FacetCount: effects.Value(name), status.FacetHalved: status.No}, nil)
			}
		}
	}
}

// ended remembers what left who, and tells everyone still holding its link
// how many statuses with that link others than they still hold (FacetLeft).
func (b *compileStatusBench) ended(who string, gone []effects.Gone) {
	b.gone[who] = append(b.gone[who], gone...)
	for _, g := range gone {
		if g.Link == "" {
			continue
		}
		holding := map[string]int{}
		total := 0
		for _, m := range b.members() {
			for _, st := range b.held[m] {
				if st.Link == g.Link {
					holding[m]++
					total++
				}
			}
		}
		for _, m := range b.members() {
			if holding[m] == 0 {
				continue
			}
			left := total - holding[m]
			b.hear(m, status.LinkEnded, effects.Facts{status.FacetLink: effects.Value(g.Link), status.FacetLeft: effects.Value(strconv.Itoa(left))}, nil)
		}
	}
}

// names is what who holds, by name; never nil.
func (b *compileStatusBench) names(who string) []string { return heldNames(b.held[who]) }

// mode is what who's statuses come to on subject.
func (b *compileStatusBench) mode(who string, subject effects.Subject) effects.Value {
	return rollMode(asked(b.held[who], effects.Event{Subject: subject}))
}

// reload saves and loads everything who holds.
func (b *compileStatusBench) reload(who string) {
	var loaded status.Held
	for _, st := range b.held[who] {
		data, err := status.ToData(st)
		b.r.NoError(err)
		raw, err := json.Marshal(data)
		b.r.NoError(err)
		var back status.Data
		b.r.NoError(json.Unmarshal(raw, &back))
		out, err := b.game.Load(&status.LoadInput{Saved: back})
		b.r.NoError(err)
		loaded = append(loaded, out.Status)
	}
	b.r.Equal(b.held[who], loaded, "%s is the same after a save and a load", who)
	b.held[who] = loaded
}

// whys is why each status that left who left, by name.
func (b *compileStatusBench) whys(who string) map[string]effects.Value {
	out := map[string]effects.Value{}
	for _, g := range b.gone[who] {
		out[g.Status] = g.Why
	}
	return out
}
