// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

// WaysCastleSuite holds the ways through the castle's joins (rpg-project#981)
// to the file: read off the site, each countable by its connections alone.
type WaysCastleSuite struct {
	suite.Suite
	rb *readback.ReadBack
}

func TestWaysCastleSuite(t *testing.T) { suite.Run(t, new(WaysCastleSuite)) }

func (s *WaysCastleSuite) SetupSuite() {
	_, s.rb = theCastle(s.T())
}

// waysThrough is every way through the join with id.
func waysThrough(rb *readback.ReadBack, join string) []readback.Statement {
	var out []readback.Statement
	for _, st := range rb.Statements() {
		if st.About.Kind == "way" && connected(st, "join", join, "through") {
			out = append(out, st)
		}
	}
	return out
}

// methods is a way's method ids.
func methods(st readback.Statement) []string {
	var out []string
	for _, c := range st.Connects {
		if c.Kind == "method" {
			out = append(out, c.ID)
		}
	}
	return out
}

// lineWay is the line way through a join carried by the line on the creature.
func (s *WaysCastleSuite) lineWay(join, creature, line string) readback.Statement {
	for _, w := range waysThrough(s.rb, join) {
		if w.Kind == readback.KindWayLine && connected(w, "line", creature+"/"+line, "by") && connected(w, "creature", creature, "by") {
			return w
		}
	}
	s.Require().Failf("no way", "no line way %s of %s through %s", line, creature, join)
	return readback.Statement{}
}

const gateJoin = "door:region-courtyard:region-gatehouse:gate-wall-door"

// approaches is a way's method connections read as a consumer reads them,
// with no sentence: each `by` method is one alternative, and each `with`
// method that follows it is a part of that same approach. Each approach is
// "primary=DC" and "+part" for each part.
func approaches(st readback.Statement) []string {
	var out []string
	for _, c := range st.Connects {
		if c.Kind != "method" {
			continue
		}
		switch c.Role {
		case "by":
			out = append(out, fmt.Sprintf("%s=%d", c.ID, c.Value))
		case "with":
			out[len(out)-1] += "+" + c.ID
		}
	}
	return out
}

// TestWays_OnlyWaysCarryAValue: no statement but a way carries a number,
// so the line, lock and secret statements read as before.
func (s *WaysCastleSuite) TestWays_OnlyWaysCarryAValue() {
	for _, st := range s.rb.Statements() {
		if st.About.Kind == "way" {
			continue
		}
		for _, c := range st.Connects {
			s.Zero(c.Value, "%s %s", st.Kind, st.Path)
		}
	}
}

// TestWays_Castle_StandAsideDrawsEveryHolderOff: the captain's stand-aside
// teaches `gate-cowed`, and each of the three holders' routines leaves its
// post on that fact, so it is a way through, said with its reach and weight.
func (s *WaysCastleSuite) TestWays_Castle_StandAsideDrawsEveryHolderOff() {
	w := s.lineWay(gateJoin, "captain", "stand-aside")
	s.Equal([]string{"skill:intimidation"}, methods(w))
	for _, h := range []string{"gate-1", "gate-2", "captain"} {
		s.True(connected(w, "creature", h, "draws-off"), "%s leaves its post on `gate-cowed`", h)
	}
	s.Contains(w.Sentence, "on the row of weight 3 of 4, teaches `gate-cowed` to whoever its words reach")
	s.Contains(w.Sentence, "a holder the words do not reach keeps holding")
}

// TestWays_Castle_TheGateFight: one fight way, by the three holders.
func (s *WaysCastleSuite) TestWays_Castle_TheGateFight() {
	var fights []readback.Statement
	for _, w := range waysThrough(s.rb, gateJoin) {
		if w.Kind == readback.KindWayFight {
			fights = append(fights, w)
		}
	}
	s.Require().Len(fights, 1)
	s.Equal([]string{"fight"}, methods(fights[0]))
	for _, h := range []string{"gate-1", "gate-2", "captain"} {
		s.True(connected(fights[0], "creature", h, "by"))
	}
}

// TestWays_Castle_TheLockedDoors: the kitchen door's two approaches and the
// cells door's one, each its own way.
func (s *WaysCastleSuite) TestWays_Castle_TheLockedDoors() {
	got := map[string][]string{}
	for _, join := range []string{"door:region-great-hall:region-kitchen:kitchen-wall-door", "door:region-barracks:region-cells:cells-wall-door"} {
		for _, w := range waysThrough(s.rb, join) {
			s.Equal(readback.KindWayLock, w.Kind, w.Sentence)
			s.True(connected(w, "bar", "lock", "lifts"))
			s.NotContains(w.Sentence, "also barred")
			got[join] = append(got[join], strings.Join(methods(w), "+"))
		}
	}
	s.Equal([]string{"ability:str", "ability:dex+tool:dnd5e:tools:thieves-tools"}, got["door:region-great-hall:region-kitchen:kitchen-wall-door"])
	s.Equal([]string{"ability:dex+tool:dnd5e:tools:thieves-tools"}, got["door:region-barracks:region-cells:cells-wall-door"])
}

// TestWays_Castle_TheGratesWaysAreHiddenUntilKnown: each of the grate's two
// passages is found by a search, revealed by the record `kitchen-way`, and
// used by its free line once the secret is known.
func (s *WaysCastleSuite) TestWays_Castle_TheGratesWaysAreHiddenUntilKnown() {
	for _, to := range []string{"region-chapel", "region-cells"} {
		kinds := map[readback.Kind]readback.Statement{}
		for _, w := range waysThrough(s.rb, "passage:region-kitchen:"+to+":prop-grate") {
			kinds[w.Kind] = w
		}
		s.Require().Len(kinds, 3, to)
		s.Equal([]string{"skill:investigation"}, methods(kinds[readback.KindWaySearch]))
		s.True(connected(kinds[readback.KindWaySearch], "concealment", "kitchen-passage", "by"))
		s.Equal([]string{"knowledge"}, methods(kinds[readback.KindWayTold]))
		s.True(connected(kinds[readback.KindWayTold], "record", "kitchen-way", "by"))
		s.True(connected(kinds[readback.KindWaySearch], "bar", "hidden", "lifts"))
		s.True(connected(kinds[readback.KindWayTold], "bar", "hidden", "lifts"))
		p := kinds[readback.KindWayPassage]
		s.Equal([]string{"free"}, methods(p))
		s.True(connected(p, "concealment", "kitchen-passage", "needs"))
		s.True(connected(p, "prop", "grate", "by"))
		s.True(connected(p, "line", "grate/"+map[string]string{"region-chapel": "to-chapel", "region-cells": "to-cells"}[to], "by"))
		s.Contains(p.Sentence, "not an alternative to it")
		for _, c := range p.Connects {
			s.NotEqual("bar", c.Kind, "the passage's carrier lifts no bar")
		}
	}
}

// TestWays_Castle_EveryJoinHasAWay: every join has at least one way, the
// free doors and the open floors a free one, and no way is none.
func (s *WaysCastleSuite) TestWays_Castle_EveryJoinHasAWay() {
	for _, j := range joinsOf(s.rb) {
		ways := waysThrough(s.rb, j.About.ID)
		s.NotEmpty(ways, "%s has a way", j.About.ID)
		for _, w := range ways {
			s.NotEqual(readback.KindWayNone, w.Kind)
			s.NotEmpty(methods(w), "%s: its method is countable", w.About.ID)
		}
	}
	for _, j := range []string{"open:region-armoury:region-courtyard", "door:region-chapel:region-great-hall:chapel-wall-door"} {
		ways := waysThrough(s.rb, j)
		s.Require().Len(ways, 1)
		s.Equal(readback.KindWayFree, ways[0].Kind)
	}
}

// TestWays_Castle_StableAndUniqueIDs: a way's id is its join's and its
// carrier's, the same on a second read, never shared.
func (s *WaysCastleSuite) TestWays_Castle_StableAndUniqueIDs() {
	raw, err := os.ReadFile(castlePath)
	s.Require().NoError(err)
	again, err := readback.Of(raw)
	s.Require().NoError(err)
	ids := func(rb *readback.ReadBack) []string {
		var out []string
		for _, st := range rb.Statements() {
			if st.About.Kind == "way" {
				out = append(out, st.About.ID)
			}
		}
		return out
	}
	first := ids(s.rb)
	s.Equal(first, ids(again))
	seen := map[string]bool{}
	for _, id := range first {
		s.False(seen[id], "way id %s said twice", id)
		seen[id] = true
	}
	s.Contains(first, "way:"+gateJoin+":line:gate-1:vouch")
}

// TestWays_Castle_HubsDoNotDoubleUp: a way names the carrier's needs, which
// the carrier's own statements already put in the hubs; a way is never a hub
// entry.
func (s *WaysCastleSuite) TestWays_Castle_HubsDoNotDoubleUp() {
	for _, sec := range s.rb.Sections {
		if sec.Title != "Topics" && sec.Title != "Facts" {
			continue
		}
		for _, g := range sec.Groups {
			for _, st := range g.Statements {
				s.NotEqual("way", st.About.Kind, "%s lists a way", g.Title)
			}
		}
	}
}

// TestWays_FoldedUnderTheirJoin: in both folds the gate's join is one
// entry and its ways are exactly the entries beneath it.
func (s *WaysCastleSuite) TestWays_FoldedUnderTheirJoin() {
	var want []string
	for _, w := range waysThrough(s.rb, gateJoin) {
		want = append(want, w.Path)
	}
	for _, secs := range [][]readback.FoldedSection{s.rb.Folded(), s.rb.FoldedEach()} {
		var got []string
		walkItems(secs, func(it readback.Item) {
			if strings.Contains(it.Text, "join at the door `gate-wall-door`") {
				for _, c := range it.Items {
					got = append(got, c.Paths...)
				}
			}
		})
		s.Equal(want, got)
	}
}

// TestWays_Site_OpenFloorIsFree: the small site's two rooms on one floor
// have one free way between them.
func (s *JoinsSiteSuite) TestWays_Site_OpenFloorIsFree() {
	rb, err := readback.Of([]byte(s.raw))
	s.Require().NoError(err)
	ways := waysThrough(rb, "open:region-east:region-west")
	s.Require().Len(ways, 1)
	s.Equal(readback.KindWayFree, ways[0].Kind)
	s.Equal([]string{"free"}, methods(ways[0]))
}

// TestWays_Site_AClosedDoorIsFree: a door neither locked, held nor hidden
// between the walled rooms is a free way through its join.
func (s *JoinsSiteSuite) TestWays_Site_AClosedDoorIsFree() {
	rb, err := readback.Of(s.withWalls(wallAt("seam-wall", seamX, true, true, "seam-door"), "seam-door"))
	s.Require().NoError(err)
	ways := waysThrough(rb, "door:region-east:region-west:seam-door")
	s.Require().Len(ways, 1)
	s.Equal(readback.KindWayFree, ways[0].Kind)
	s.True(connected(ways[0], "door", "seam-door", "by"))
}

// WaysSiteSuite is the review's probes of rpg-toolkit#2443 on the small ways
// site: two holders on one door, judged per holder by the engine's pass.
type WaysSiteSuite struct {
	suite.Suite
	raw string
}

func TestWaysSiteSuite(t *testing.T) { suite.Run(t, new(WaysSiteSuite)) }

func (s *WaysSiteSuite) SetupTest() {
	raw, err := os.ReadFile("testdata/ways-site.yaml")
	s.Require().NoError(err)
	s.raw = string(raw)
}

const siteGate = "door:region-east:region-west:gate-door"

// read is the site with each old string replaced by its new one.
func (s *WaysSiteSuite) read(edits ...string) *readback.ReadBack {
	raw := s.raw
	for i := 0; i+1 < len(edits); i += 2 {
		s.Require().Contains(raw, edits[i])
		raw = strings.Replace(raw, edits[i], edits[i+1], 1)
	}
	rb, err := readback.Of([]byte(raw))
	s.Require().NoError(err)
	return rb
}

// byLine is the way through the site's gate carried by the line, or nil.
func byLine(rb *readback.ReadBack, line string) *readback.Statement {
	for _, w := range waysThrough(rb, siteGate) {
		if connected(w, "line", line, "by") {
			return &w
		}
	}
	return nil
}

// g2Post is g2's whole post, to take away where a test needs the door held by
// g1 alone.
const g2Post = "        posts:\n          ready:\n            door: gate-door\n            against: entering\n" +
	"            pass: { noted: admitted }\n            at:\n              - { q: 1, r: 0 }\n"

// TestWays_Site_AHeardGiveWithNoConversationIsPartialPastTwoHolders: g1's
// `claim` gives `admitted` heard by whoever caught its words. The read-back
// does not know whose ears those are, so the line is a way past the guard it
// is said to and is partial for g2, which still holds.
func (s *WaysSiteSuite) TestWays_Site_AHeardGiveWithNoConversationIsPartialPastTwoHolders() {
	w := byLine(s.read(), "g1/claim")
	s.Require().NotNil(w)
	s.Equal(readback.KindWayPartial, w.Kind)
	s.True(connected(*w, "creature", "g2", "still-holds"))
	s.False(connected(*w, "creature", "g1", "still-holds"), "the one it is said to is lifted")
}

// g2Pass is g2's post's pass, to replace.
const g2Pass = "            pass: { noted: admitted }\n            at:\n              - { q: 1, r: 0 }"

// TestWays_Site_ALineOnANonHolderIsNoWay (probe m1): `bribe` on a creature
// holding no post, with no conversation and no heard_by, reaches no holder.
func (s *WaysSiteSuite) TestWays_Site_ALineOnANonHolderIsNoWay() {
	s.Nil(byLine(s.read(), "idle/bribe"))
}

// TestWays_Site_APartialDrawOffIsPartial (mutant C): `scare` teaches `cowed`,
// which only g1's routine leaves its post on; g2 still holds.
func (s *WaysSiteSuite) TestWays_Site_APartialDrawOffIsPartial() {
	w := byLine(s.read(), "g1/scare")
	s.Require().NotNil(w)
	s.Equal(readback.KindWayPartial, w.Kind)
	s.True(connected(*w, "creature", "g1", "draws-off"))
	s.True(connected(*w, "creature", "g2", "still-holds"))
	s.Contains(w.Sentence, "It is not enough on its own: Guard (g2) still holds.")
}

// TestWays_Site_APasswordPassIsKnowledge (probe m4): g2 lets through only
// whoever knows `password`. `claim` no longer passes g2; knowing the
// password passes g2 but not g1. Both are partial; only the fight is a way.
func (s *WaysSiteSuite) TestWays_Site_APasswordPassIsKnowledge() {
	rb := s.read(g2Pass, "            pass: { fact: password }\n            at:\n              - { q: 1, r: 0 }")
	claim := byLine(rb, "g1/claim")
	s.Require().NotNil(claim)
	s.Equal(readback.KindWayPartial, claim.Kind)
	s.True(connected(*claim, "creature", "g2", "still-holds"))
	var known []readback.Statement
	for _, w := range waysThrough(rb, siteGate) {
		if connected(w, "fact", "password", "needs") && w.Kind != readback.KindWayLine {
			known = append(known, w)
		}
	}
	s.Require().Len(known, 1)
	s.Equal(readback.KindWayPartial, known[0].Kind)
	s.Equal([]string{"knowledge"}, methods(known[0]))
	s.True(connected(known[0], "creature", "g1", "still-holds"))
}

// TestWays_Site_EveryHolderOnAPasswordIsAKnownWay: when both holders pass
// on the password alone, knowing it is a way.
func (s *WaysSiteSuite) TestWays_Site_EveryHolderOnAPasswordIsAKnownWay() {
	rb := s.read(g2Pass, "            pass: { fact: password }\n            at:\n              - { q: 1, r: 0 }",
		"            pass: { noted: admitted }\n            at:\n              - { q: 2, r: 0 }",
		"            pass: { fact: password }\n            at:\n              - { q: 2, r: 0 }")
	var kinds []readback.Kind
	for _, w := range waysThrough(rb, siteGate) {
		kinds = append(kinds, w.Kind)
	}
	s.Contains(kinds, readback.KindWayKnown)
	s.Nil(byLine(rb, "g1/claim"), "a grant meets no pass made only of a fact")
}

// TestWays_Site_AMixedPassNeedsItsFact (probe m3): g2's post is taken away, so
// g1 alone holds the door, and its pass is `admitted` AND the password;
// `claim`, said to g1, is a way that needs the password too.
func (s *WaysSiteSuite) TestWays_Site_AMixedPassNeedsItsFact() {
	rb := s.read(g2Post, "", g1Pass, "            pass: [{ noted: admitted }, { fact: password }]\n            at:\n              - { q: 2, r: 0 }")
	w := byLine(rb, "g1/claim")
	s.Require().NotNil(w)
	s.Equal(readback.KindWayLine, w.Kind)
	s.True(connected(*w, "fact", "password", "needs"))
	s.Contains(w.Sentence, "the walker must also know the fact `password`")
}

// TestWays_Site_ALockedAndHeldDoorHasTwoBars (probe m5): the lock's ways
// lift the lock, the holder's ways the hold, and each says the other bar. g2's
// post is taken away, so g1 alone holds the door and `claim`, said to g1,
// lifts the hold.
func (s *WaysSiteSuite) TestWays_Site_ALockedAndHeldDoorHasTwoBars() {
	rb := s.read(g2Post, "", "      gate-door: {closed: true}", "      gate-door:\n        closed: true\n        locked:\n          - ability: str\n            dc: 12")
	bars := map[string][]readback.Kind{}
	for _, w := range waysThrough(rb, siteGate) {
		for _, c := range w.Connects {
			if c.Kind == "bar" {
				bars[c.ID] = append(bars[c.ID], w.Kind)
			}
		}
		if w.Kind == readback.KindWayLock || w.Kind == readback.KindWayFight {
			s.Contains(w.Sentence, "lifting this bar alone does not get a walker through", w.Sentence)
		}
	}
	s.Equal([]readback.Kind{readback.KindWayLock}, bars["lock"])
	s.Contains(bars["hold"], readback.KindWayFight)
	s.Contains(bars["hold"], readback.KindWayLine)
}

// TestWays_Site_TwoApproachesWithOneToolKeepBothParts: a check whose two
// alternatives each use the same tool at the same DC keeps the tool under
// each, so neither approach loses its part.
func (s *WaysSiteSuite) TestWays_Site_TwoApproachesWithOneToolKeepBothParts() {
	rb := s.read("              - ability: persuasion\n                dc: 12",
		"              - ability: dex\n                tool: dnd5e:tools:thieves-tools\n                dc: 12\n"+
			"              - ability: int\n                tool: dnd5e:tools:thieves-tools\n                dc: 12")
	w := byLine(rb, "g1/claim")
	s.Require().NotNil(w)
	s.Equal([]string{"ability:dex=12+tool:dnd5e:tools:thieves-tools", "ability:int=12+tool:dnd5e:tools:thieves-tools"}, approaches(*w))
}

// g1Pass is g1's post's pass, to replace.
const g1Pass = "            pass: { noted: admitted }\n            at:\n              - { q: 2, r: 0 }"

// TestWays_Site_AHolderWithNoPassStillHolds (probe m6): g1 lets through a
// walker who knows the password; g2's post has no pass, so it lets nobody
// but allies through. Knowing the password is partial: g2 still holds.
func (s *WaysSiteSuite) TestWays_Site_AHolderWithNoPassStillHolds() {
	rb := s.read(g1Pass, "            pass: { fact: password }\n            at:\n              - { q: 2, r: 0 }",
		g2Pass, "            at:\n              - { q: 1, r: 0 }")
	var known []readback.Statement
	for _, w := range waysThrough(rb, siteGate) {
		if connected(w, "fact", "password", "needs") {
			known = append(known, w)
		}
	}
	s.Require().Len(known, 1)
	s.Equal(readback.KindWayPartial, known[0].Kind, known[0].Sentence)
	s.True(connected(known[0], "creature", "g2", "still-holds"))
}

// TestWays_Site_ANotInAPassIsSaidAsACondition: both holders let through a
// walker who knows the password and does NOT know `traitor`. Knowing the
// password is a way, and says that a walker who knows `traitor` is still
// barred.
func (s *WaysSiteSuite) TestWays_Site_ANotInAPassIsSaidAsACondition() {
	pass := "            pass: [{ fact: password }, { not: { fact: traitor } }]\n            at:\n"
	rb := s.read(g1Pass, pass+"              - { q: 2, r: 0 }", g2Pass, pass+"              - { q: 1, r: 0 }")
	var known *readback.Statement
	for _, w := range waysThrough(rb, siteGate) {
		if connected(w, "fact", "password", "needs") {
			known = &w
		}
	}
	s.Require().NotNil(known)
	s.Equal(readback.KindWayKnown, known.Kind)
	s.True(connected(*known, "fact", "traitor", "unless"))
	s.False(connected(*known, "fact", "traitor", "needs"))
	s.Contains(known.Sentence, "a walker who knows the fact `traitor` is still barred")
}
