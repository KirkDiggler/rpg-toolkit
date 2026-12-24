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
}

// newCompileStatusBench compiles every status with CompileStatus into one
// game, which must check clean. The stories work below the line, as the
// old bench does: words held back from sites are allowed.
func newCompileStatusBench(r *require.Assertions, authored ...compileStatusAuthored) *compileStatusBench {
	b := &compileStatusBench{r: r, out: map[string]*status.CompileStatusOutput{}, held: map[string]status.Held{},
		rolls: map[string][]int{}, counts: map[string][]status.Count{}, asked: map[string][]status.AskSave{},
		acts: map[string][]status.Do{}, gone: map[string][]effects.Gone{}}
	site := map[string]json.RawMessage{}
	for _, a := range authored {
		out, err := status.CompileStatus(&status.CompileInput{ID: a.id, Status: json.RawMessage(a.doc), Until: a.until, AllowUnreleased: true})
		r.NoError(err, a.id)
		b.out[a.id] = out
		maps.Copy(site, out.Site)
	}
	g, err := status.NewGame(&status.GameInput{Site: site})
	r.NoError(err)
	r.Empty(g.Check())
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
	b.links++
	link := fmt.Sprintf("giving#%d", b.links)
	b.hear(who, status.Given, effects.Facts{status.FacetStatus: effects.Value(id), status.FacetGiver: effects.Value(giver)}, nil)
	b.take(who, id, link, map[string]any{status.LinkHole: link})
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
		default:
			b.acts[who] = append(b.acts[who], do)
		}
	}
}

// ended remembers what left who, and tells everyone else still holding
// its link how many of that link they hold.
func (b *compileStatusBench) ended(who string, gone []effects.Gone) {
	b.gone[who] = append(b.gone[who], gone...)
	for _, g := range gone {
		if g.Link == "" {
			continue
		}
		left := 0
		var others []string
		for _, m := range b.members() {
			n := 0
			for _, st := range b.held[m] {
				if st.Link == g.Link {
					n++
				}
			}
			if m != who {
				left += n
			}
			if n > 0 {
				others = append(others, m)
			}
		}
		for _, m := range others {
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
