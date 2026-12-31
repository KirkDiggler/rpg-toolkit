// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// linkSite are site statuses that tie themselves to a partner under the
// link they were given under (rpg-project#2013), Frenzy's shape:
//
//	starter   when doused, gives its holder tied under link tie-1
//	tied      as taken, gives its holder partner under its own link
//	          ($link); ends when no copy of its link is left elsewhere,
//	          and on its way out gives its holder spent
//	partner   ends when its link's "partner" count lapses
//	spent     what tied leaves behind
const linkSite = `"starter": {"again": "replace", "effects": [{"on": ["doused"], "do": [
    {"kind": "apply", "status": "tied", "to": "holder", "link": "tie-1"}]}]},
  "tied": {"title": "Tied", "again": "ignore",
    "ends": [{"on": ["link_ended"], "when": [{"link": ["$link"], "left": ["0"]}], "why": "expired"}],
    "effects": [
      {"on": ["taken"], "do": [{"kind": "apply", "status": "partner", "to": "holder", "link": "$link"}]},
      {"on": ["ends"], "do": [{"kind": "apply", "status": "spent", "to": "holder"}]}]},
  "partner": {"title": "Partner", "again": "ignore",
    "ends": [{"on": ["lapsed"], "when": [{"count": ["partner"]}], "why": "expired"}]},
  "spent": {"title": "Spent", "again": "replace"},
  `

// LinkFillTestSuite drives a giving's link into a status that reads it,
// through a status's apply step and the courier's link hearing.
type LinkFillTestSuite struct {
	courierScenes
}

func TestLinkFillSuite(t *testing.T) {
	suite.Run(t, new(LinkFillTestSuite))
}

func (s *LinkFillTestSuite) SetupTest() {
	s.courierScenes.SetupTest()
	s.game = s.gameOf(strings.Replace(boundarySite, `"dispel":`, linkSite+`"dispel":`, 1))
}

// tie is the hero, holding starter, doused: starter's step gives tied
// under tie-1.
func (s *LinkFillTestSuite) tie() *Output {
	out, err := s.resolve(&courierProbe{at: doused(heroID)}, s.member(heroID, status.Data{ID: "starter"}))
	s.Require().NoError(err)
	return out
}

// Door: a status's apply step. tied reads $link and is given under tie-1
// with no link in its With: the courier fills it, and tied gives partner
// under the same link.
func (s *LinkFillTestSuite) TestAStatusGivenUnderALinkReadsItsLink() {
	held := links(statusesOf(s.tie(), heroID))
	s.Equal("tie-1", held["tied"], "tied is held under the giving's link")
	s.Equal("tie-1", held["partner"], "and gave partner under it")
}

// Door: a boundary's lapse, then the courier's link hearing. partner ends
// by its own ending; tied hears its link ended with none left, ends, and
// on its way out gives spent.
func (s *LinkFillTestSuite) TestAStatusEndsWhenItsLinkPartnerLeaves() {
	saved := statusesOf(s.tie(), heroID)
	machine, err := NewBoundary(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "tie-1", CountName: "partner"}}})
	s.Require().NoError(err)
	out, err := s.resolve(machine, s.member(heroID, saved...))
	s.Require().NoError(err)

	held := links(statusesOf(out, heroID))
	s.NotContains(held, "partner", "partner lapsed")
	s.NotContains(held, "tied", "tied ended with its partner")
	s.Contains(held, "spent", "and left spent behind")
}

// Door: a status's apply step. A giving under a link whose status reads no
// link saves exactly what it saved before: no link key in its With. The
// fill runs only where the game refused the giving without it.
func (s *LinkFillTestSuite) TestALinkedGivingThatReadsNoLinkSavesNoLinkKey() {
	out, err := s.resolve(&courierProbe{at: doused(heroID)}, s.member(heroID, status.Data{ID: "rager"}))
	s.Require().NoError(err)
	raging, ok := status.Find(statusesOf(out, heroID), "raging")
	s.Require().True(ok)
	s.Equal("rage-1", raging.Link)
	s.NotContains(raging.With, status.LinkHole, "raging reads no link, so none is saved")
}

// Door: activation (a thing's grant gives tied to its user under the
// activation's link). A feature's status reads its link as a status's
// apply step's does.
func (s *EffectGiveRoundsTestSuite) TestAFeatureStatusReadsItsLink() {
	s.scenes.game = s.scenes.gameOf(strings.Replace(boundarySite, `"dispel":`, linkSite+`"dispel":`, 1))
	s.fixtures.game = s.scenes.game
	given, err := features.GiveStatus(&features.GiveStatusInput{
		ID: "tied", Statuses: s.scenes.game, Action: features.HealActionBonus,
	})
	s.Require().NoError(err)
	data := s.fixtures.holder(s.fixtures.ownedThing(tonicItem, tonicDescription(given)))

	held := links(statusesOf(s.use(data), activationFighterID))
	s.Equal(tonicLink, held["tied"], "tied is held under the activation's link")
	s.Equal(tonicLink, held["partner"], "and gave partner under it")
}

// tonicDescription is the quick tonic granting given, one charge.
func tonicDescription(given *features.GiveStatusOutput) magicitems.Description {
	return magicitems.Description{
		Ref: core.Ref{Module: "site", Type: "items", ID: "quick-tonic"}, Name: tonicWords,
		Pools: map[string]magicitems.Pool{"charges": {Maximum: 1}},
		Grants: map[string]magicitems.Grant{
			bullsGrant: {Ability: given.Ability, Parameters: given.Parameters, Pool: "charges", Uses: 1},
		},
	}
}
