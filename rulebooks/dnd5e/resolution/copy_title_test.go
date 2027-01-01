// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// armorID is the animated armor these scenes hold.
const armorID = "armor"

// CopyTitleTestSuite holds the animated armor's two immunities, one
// status id given twice and titled apart by type at its giving ("Poison
// Immunity", "Psychic Immunity"), and tells each copy by its own title.
type CopyTitleTestSuite struct {
	suite.Suite

	ctx context.Context
	// courier is the armor's, loaded fresh for each test.
	courier *courier
}

// TestCopyTitleSuite runs [CopyTitleTestSuite].
func TestCopyTitleSuite(t *testing.T) {
	suite.Run(t, new(CopyTitleTestSuite))
}

// SetupTest loads the catalog armor and its statuses into a courier.
func (s *CopyTitleTestSuite) SetupTest() {
	s.ctx = context.Background()
	m, err := monster.Load(s.ctx, monsters.NewAnimatedArmor(armorID).ToData())
	s.Require().NoError(err)
	cast := &Participants{monsters: map[string]*monster.Monster{armorID: m}, order: []string{armorID}}
	s.Require().NoError(loadCourier(cast, rulebookGame()))
	s.Require().NotNil(cast.courier)
	s.courier = cast.courier
}

// immunityTitles is the title of each immunity copy the armor holds, in
// order.
func (s *CopyTitleTestSuite) immunityTitles() []string {
	var titles []string
	for _, st := range s.courier.heldBy(armorID) {
		if st.Name == "immunity" {
			titles = append(titles, st.Title)
		}
	}
	return titles
}

// TestTheSecondCopyEndsToldByItsOwnTitle: the armor's psychic immunity,
// the second of its two copies, ends; the record tells the ending by that
// copy's title, not by the first copy's. Catches: a gone record titled by
// id, which reads the first held copy ("Poison Immunity") for either.
func (s *CopyTitleTestSuite) TestTheSecondCopyEndsToldByItsOwnTitle() {
	s.Require().Equal([]string{"Poison Immunity", "Psychic Immunity"}, s.immunityTitles(), "precondition: the copies are titled apart")
	psychic := func(st status.Status) bool { return st.Name == "immunity" && st.Title == "Psychic Immunity" }

	s.Require().NoError(s.courier.leave(s.ctx, armorID, psychic, effects.Value("test")))

	s.Equal([]string{"Poison Immunity"}, s.immunityTitles(), "the poison copy stays")
	s.Require().Len(s.courier.gone, 1)
	s.Equal("Psychic Immunity", s.courier.gone[0].Title, "the ending is told by the copy that ended")
}

// TestAThirdCopyGivenIsToldByItsOwnTitle: a fire immunity given to the
// armor, which already holds two immunities, is told given by its own
// title. Catches: a giving titled by id, which reads the first held copy.
func (s *CopyTitleTestSuite) TestAThirdCopyGivenIsToldByItsOwnTitle() {
	mark := len(s.courier.given)
	_, err := s.courier.giveOne(s.ctx, sourced{Holder: armorID, Status: "blindsight_only"},
		status.Apply{Status: "immunity", To: armorID, With: map[string]any{"type": "fire"}}, courierEvent{Holder: armorID})
	s.Require().NoError(err)

	s.Require().Len(s.courier.given, mark+1)
	s.Equal("Fire Immunity", s.courier.givenTitle(s.courier.given[mark]))
	s.Equal([]string{"Poison Immunity", "Psychic Immunity", "Fire Immunity"}, s.immunityTitles())
	effects := givenEffects(s.courier, mark)
	s.Require().Len(effects, 1)
	s.Equal("Fire Immunity", effects[0].Name, "the activation's applied effect carries the copy's title")
}

// TestAnAnswerCarriesTheTitleOfTheCopyThatGaveIt: each held copy's step
// carries that copy's own title ([courier.heldSourced]), which the
// strike's Use titles read. Catches: a step titled by id.
func (s *CopyTitleTestSuite) TestAnAnswerCarriesTheTitleOfTheCopyThatGaveIt() {
	var titles []string
	for _, st := range s.courier.heldBy(armorID) {
		if st.Name == "immunity" {
			titles = append(titles, s.courier.heldSourced(armorID, st, nil).Title)
		}
	}
	s.Equal([]string{"Poison Immunity", "Psychic Immunity"}, titles)
}

// TestASaveAgainstATypedStatusIsToldByTheCopyItWouldGive: a save the
// armor makes against psychic immunity names the status by the title the
// copy would carry once given ([courier.titleGiven]), not by the first
// immunity the armor already holds. Catches: the contest's stake titled by
// id over the saver's held copies.
func (s *CopyTitleTestSuite) TestASaveAgainstATypedStatusIsToldByTheCopyItWouldGive() {
	s.Equal("Psychic Immunity", s.courier.titleGiven("immunity", map[string]any{"type": "psychic"}))
	s.Equal("not_a_status", s.courier.titleGiven("not_a_status", nil), "a giving the game refuses is told by its id")
}

// TestARemovalIsToldByTheCopyUnderItsLink: a removal names its status and
// link, and is told by the copy held under that link ([courier.linkedTitle]), not
// by the first copy of the id held under another.
func (s *CopyTitleTestSuite) TestARemovalIsToldByTheCopyUnderItsLink() {
	held := s.courier.heldBy(armorID)
	s.Require().NotEmpty(held)
	linked := held[1]
	linked.Link = "cast-1"
	both := status.Held{held[0], linked}
	title := func(id, link string) string {
		name, told := s.courier.linkedTitle(both, id, link)
		s.True(told, id)
		return name
	}
	s.Equal("Psychic Immunity", title("immunity", "cast-1"))
	s.Equal("Poison Immunity", title("immunity", ""))
	s.Equal("Helped", title("helped", ""), "a status not held is told by its name")
}
