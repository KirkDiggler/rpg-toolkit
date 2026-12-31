// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// GivesSuite holds what an offer says it gives (rpg-project#2081): each
// part a grant and a subclass's creation modifications give, in a player's
// words, and whether it plays.
type GivesSuite struct{ suite.Suite }

func TestGivesSuite(t *testing.T) { suite.Run(t, new(GivesSuite)) }

// The Assassin at rogue 3: Assassinate does not play yet, the two kits do.
func (s *GivesSuite) TestTheAssassinSaysWhatItGivesAndWhatDoesNotPlay() {
	s.Equal([]Given{
		{Kind: GivenStatus, Ref: "assassinate", Title: "Assassinate", Plays: false},
		{Kind: GivenProficiency, Ref: "disguise-kit", Title: "Disguise Kit", Plays: true},
		{Kind: GivenProficiency, Ref: "poisoner-kit", Title: "Poisoner's Kit", Plays: true},
	}, SubclassGives(classes.Assassin, 3))
}

// The Berserker's Frenzy is a feature, and it plays.
func (s *GivesSuite) TestTheBerserkersFrenzyPlays() {
	s.Equal([]Given{
		{Kind: GivenFeature, Ref: refs.Features.Frenzy().String(), Title: "Frenzy", Plays: true},
	}, SubclassGives(classes.Berserker, 3))
}

// A subclass chosen at creation says what its modifications give at that
// level: the Trickery Domain's two domain spells, neither in play yet.
func (s *GivesSuite) TestTheTrickeryDomainsSpellsDoNotPlay() {
	s.Equal([]Given{
		{Kind: GivenSpell, Ref: "charm-person", Title: "Charm Person", Plays: false},
		{Kind: GivenSpell, Ref: "disguise-self", Title: "Disguise Self", Plays: false},
	}, SubclassGives(classes.TrickeryDomain, 1))
}

// The War Domain's armour and weapons, then its domain spells: all play.
func (s *GivesSuite) TestTheWarDomainsProficienciesAndSpellsPlay() {
	gives := SubclassGives(classes.WarDomain, 1)

	s.Equal([]Given{
		{Kind: GivenSpell, Ref: "divine-favor", Title: "Divine Favor", Plays: true},
		{Kind: GivenSpell, Ref: "shield-of-faith", Title: "Shield of Faith", Plays: true},
		{Kind: GivenProficiency, Ref: "heavy", Title: "heavy armor", Plays: true},
		{Kind: GivenProficiency, Ref: "martial", Title: "martial weapons", Plays: true},
	}, gives)
}

// A choice the subclass adds is a part that plays, said by its label: the
// Knowledge Domain's skills and languages.
func (s *GivesSuite) TestAChoiceTheSubclassAddsIsSaidByItsLabel() {
	gives := SubclassGives(classes.KnowledgeDomain, 1)

	var choices []Given
	for _, g := range gives {
		if g.Kind == GivenChoice {
			choices = append(choices, g)
		}
	}
	s.Require().Len(choices, 2)
	for _, c := range choices {
		s.True(c.Plays, c.Title)
		s.NotEmpty(c.Title)
	}
}

// A feature on the not-in-play list does not play, and a status the
// rulebook does not hold does not either: it is said by its id, and the
// sweep over every offered subclass fails on it.
func (s *GivesSuite) TestWhatIsNotInPlayOrNotKnownDoesNotPlay() {
	gives := Gives(&GivesInput{Grants: []classes.Grant{{
		Level:    2,
		Features: []classes.FeatureRef{{Ref: refs.Features.FlurryOfBlows().String()}},
		Statuses: []classes.StatusRef{{ID: "no_such_status"}},
	}}})

	s.Equal([]Given{
		{Kind: GivenFeature, Ref: refs.Features.FlurryOfBlows().String(), Title: "Flurry of Blows", Plays: false},
		{Kind: GivenStatus, Ref: "no_such_status", Title: "no_such_status", Plays: false},
	}, gives)
}

// Every door carries it: the subclass offer holds, for each offered
// subclass and nothing else, what that subclass gives at the level.
func (s *GivesSuite) TestEveryOfferedSubclassSaysWhatItGives() {
	for class, data := range classes.ClassData {
		if data.SubclassLevel == 0 {
			continue
		}
		req := GetClassRequirementsGainedAtLevel(class, data.SubclassLevel).Subclass
		s.Require().NotNil(req, class)
		s.Len(req.Gives, len(req.Options), "%s: one entry per offered subclass", class)
		for _, sub := range req.Options {
			s.Equal(SubclassGives(sub, data.SubclassLevel), req.Gives[sub], "%s %s", class, sub)
			s.NotEmpty(req.Gives[sub], "%s %s is offered and gives something", class, sub)
			for _, g := range req.Gives[sub] {
				s.NotEqual(g.Ref, g.Title, "%s %s: %s is said in words the rulebook holds", class, sub, g.Ref)
			}
		}
		for _, sub := range req.HeldBack {
			_, said := req.Gives[sub]
			s.False(said, "%s %s is held back and says nothing", class, sub)
		}
	}
}

// The doors agree: creation, the level and the level with the subclass's
// modifications all carry the same offer.
func (s *GivesSuite) TestTheDoorsAgree() {
	creation := GetClassRequirements(classes.Cleric).Subclass
	level := GetClassRequirementsGainedAtLevel(classes.Cleric, 1).Subclass
	withSub := GetClassRequirementsWithSubclass(classes.Cleric, 1, classes.WarDomain).Subclass

	s.Equal(creation.Gives, level.Gives)
	s.Equal(creation.Gives, withSub.Gives)
}
