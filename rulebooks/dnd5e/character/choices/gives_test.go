// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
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

// A subclass chosen at creation says what its row and its modifications
// give at that level: the Trickery Domain's Blessing of the Trickster (its
// row, rpg-project#2083) and its two domain spells, none in play yet.
func (s *GivesSuite) TestTheTrickeryDomainsSpellsDoNotPlay() {
	s.Equal([]Given{
		{Kind: GivenFeature, Ref: refs.Features.BlessingOfTheTrickster().String(),
			Title: "Blessing of the Trickster (Not yet implemented)", Plays: false},
		{Kind: GivenSpell, Ref: "charm-person", Title: "Charm Person", Plays: false},
		{Kind: GivenSpell, Ref: "disguise-self", Title: "Disguise Self", Plays: false},
	}, SubclassGives(classes.TrickeryDomain, 1))
}

// The War Domain's War Priest, a mark that does not play yet
// (rpg-project#2084), then its armour and weapons and its domain spells,
// which all play.
func (s *GivesSuite) TestTheWarDomainsProficienciesAndSpellsPlay() {
	gives := SubclassGives(classes.WarDomain, 1)

	s.Equal([]Given{
		{Kind: GivenStatus, Ref: "war_priest", Title: "War Priest", Plays: false},
		{Kind: GivenProficiency, Ref: "heavy", Title: "Heavy Armor", Plays: true},
		{Kind: GivenProficiency, Ref: "martial", Title: "Martial Weapons", Plays: true},
		{Kind: GivenSpell, Ref: "divine-favor", Title: "Divine Favor", Plays: true},
		{Kind: GivenSpell, Ref: "shield-of-faith", Title: "Shield of Faith", Plays: true},
	}, gives)
}

// A status that belongs to a feature the level lists (classes.StatusRef.From)
// is that feature's, so it is not said again: the Light and Tempest
// domains say their reaction once, as the feature (rpg-project#2083).
func (s *GivesSuite) TestAFeaturesOwnStatusIsNotSaidAgain() {
	for sub, feature := range map[classes.Subclass]string{
		classes.LightDomain:   refs.Features.WardingFlare().String(),
		classes.TempestDomain: refs.Features.WrathOfTheStorm().String(),
	} {
		var said []Given
		for _, g := range SubclassGives(sub, 1) {
			if g.Kind == GivenFeature || g.Kind == GivenStatus {
				said = append(said, g)
			}
		}
		s.Require().Len(said, 1, sub)
		s.Equal(GivenFeature, said[0].Kind, sub)
		s.Equal(feature, said[0].Ref, sub)
	}
}

// The rule is any row's, not the two domains': a status From a feature
// the level does not list is said, and a status From nothing is said.
func (s *GivesSuite) TestOnlyAListedFeaturesStatusIsLeftUnsaid() {
	flare := refs.Features.WardingFlare()
	gives := Gives(&GivesInput{Grants: []classes.Grant{{
		Statuses: []classes.StatusRef{{ID: flare.ID, From: flare}, {ID: "rage"}},
	}}})
	s.Len(gives, 2, "Warding Flare's feature is not listed, so its status is said")
	gives = Gives(&GivesInput{Grants: []classes.Grant{
		{Features: []classes.FeatureRef{{Ref: flare.String()}}},
		{Statuses: []classes.StatusRef{{ID: flare.ID, From: flare}}},
	}})
	s.Equal([]GivenKind{GivenFeature}, kindsOf(gives), "a feature another row of the level lists owns it too")
}

func kindsOf(gives []Given) []GivenKind {
	out := make([]GivenKind, len(gives))
	for i, g := range gives {
		out[i] = g.Kind
	}
	return out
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

// Each level 1 subclass feature the 2014 text gives is said by its offer
// (rpg-project#2084): the Life Domain's Disciple of Life plays, which a
// cast reads; the Draconic Bloodline's Dragon Ancestor does not play yet;
// the Knowledge Domain's skill choice says its bonus is doubled, as the
// choice gives expertise.
func (s *GivesSuite) TestEachLevelOneSubclassFeatureIsSaid() {
	s.Contains(SubclassGives(classes.LifeDomain, 1),
		Given{Kind: GivenStatus, Ref: "disciple_of_life", Title: "Disciple of Life", Plays: true})
	s.Equal([]Given{
		{Kind: GivenStatus, Ref: "draconic_resilience", Title: "Draconic Resilience", Plays: true},
		{Kind: GivenStatus, Ref: "dragon_ancestor", Title: "Dragon Ancestor", Plays: false},
	}, SubclassGives(classes.DraconicBloodline, 1))
	s.Contains(SubclassGives(classes.KnowledgeDomain, 1), Given{Kind: GivenChoice, Ref: "cleric-knowledge-skills",
		Title: "Choose 2 Knowledge Domain skills (your proficiency bonus is doubled for them)", Plays: true})
	s.Equal(shared.Expert, GetSubclassRequirementsGainedAtLevel(classes.KnowledgeDomain, 1).AdditionalSkills[0].Proficiency,
		"the words say what the choice gives")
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

// A row's skills and languages are said, by their names: a skill as a
// proficiency, a language as known (the rogue's Thieves' Cant).
func (s *GivesSuite) TestARowsSkillsAndLanguagesAreSaid() {
	gives := Gives(&GivesInput{Grants: []classes.Grant{{
		Level:              1,
		SkillProficiencies: []skills.Skill{skills.Stealth},
		Languages:          []languages.Language{languages.ThievesCant},
	}}})

	s.Equal([]Given{
		{Kind: GivenProficiency, Ref: "stealth", Title: "Stealth", Plays: true},
		{Kind: GivenLanguage, Ref: string(languages.ThievesCant), Title: languages.Display(languages.ThievesCant), Plays: true},
	}, gives)
	s.NotEqual(string(languages.ThievesCant), gives[1].Title, "said by its name")
}

// A weapon proficiency by kind reads in Title Case, like a status's title.
func (s *GivesSuite) TestProficiencyTitlesAreTitleCase() {
	gives := Gives(&GivesInput{Grants: []classes.Grant{{
		Level:               1,
		WeaponProficiencies: []proficiencies.Weapon{proficiencies.WeaponHandCrossbow},
		ArmorProficiencies:  []proficiencies.Armor{proficiencies.ArmorShields},
	}}})

	s.Equal("Shields", gives[0].Title)
	s.Equal("Hand Crossbows", gives[1].Title)
}
