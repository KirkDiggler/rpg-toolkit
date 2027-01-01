// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// OfferGivesSuite holds every subclass offer to what taking it gives
// (rpg-project#2081): what the offer says before the pick is what the
// level then puts on the sheet, so a subclass cannot be offered saying
// less (or more) than it gives.
type OfferGivesSuite struct {
	suite.Suite
	ctx context.Context
	// answered is each subclass's answers to the questions its requirement
	// row asks, at creation as levelOne gave them and at a level with the
	// pick.
	answered map[classes.Subclass][]string
}

func TestOfferGivesSuite(t *testing.T) { suite.Run(t, new(OfferGivesSuite)) }

func (s *OfferGivesSuite) SetupTest() {
	s.ctx = context.Background()
	s.answered = map[classes.Subclass][]string{}
}

// Every subclass every class offers, taken: the statuses, features and
// armour, weapon and tool proficiencies the level puts on the sheet are
// exactly the offer's parts of those kinds, nothing given beside them in
// code (rpg-project#2083); each spell the offer names is held.
func (s *OfferGivesSuite) TestEveryOfferSaysWhatTheLevelGives() {
	swept := 0
	for class, data := range classes.ClassData {
		if data.SubclassLevel == 0 {
			continue
		}
		req := choices.GetClassRequirementsGainedAtLevel(class, data.SubclassLevel).Subclass
		for _, sub := range req.Options {
			swept++
			before, after := s.takeAsSubclass(class, sub, data.SubclassLevel)
			got := gainedParts(before, after, data.SubclassLevel)
			want := offeredParts(req.Gives[sub])
			sort.Strings(want)
			s.Equal(want, got, "%s %d %s: what the offer says is what the level gives", class, data.SubclassLevel, sub)
			for _, g := range req.Gives[sub] {
				if g.Kind == choices.GivenSpell {
					s.True(holdsSpell(after, g.Ref), "%s %s: the offered spell %s is held", class, sub, g.Ref)
				}
			}
			s.Empty(heldNotOffered(before, after, s.siblingBase(class, req.Options), req.Gives[sub], s.answered[sub], data.SubclassLevel),
				"%s %s: the sheet holds no skill, language or spell the offer does not say", class, sub)
		}
	}
	s.Equal(13, swept, "every offered subclass is swept")
}

// A status given in code and recorded from a feature the sheet holds is
// still seen: only a status a ROW gives with From naming a feature the
// level's rows list is that feature's and not said again (choices.Gives).
// Review 6576512691's mutant: a Light cleric born holding dodging recorded
// from Warding Flare, a Tempest cleric from Wrath of the Storm.
func (s *OfferGivesSuite) TestAStatusGivenInCodeFromAHeldFeatureIsSeen() {
	for sub, feature := range map[classes.Subclass]*core.Ref{
		classes.LightDomain:   refs.Features.WardingFlare(),
		classes.TempestDomain: refs.Features.WrathOfTheStorm(),
	} {
		char := s.levelOne(classes.Cleric, sub)
		data, err := char.ToData()
		s.Require().NoError(err)
		data.Statuses = append(data.Statuses, status.Data{
			ID:   refs.Statuses.Dodging().ID,
			With: map[string]any{status.FromHole: status.OriginOfRef(feature).String()},
		})
		given, err := LoadFromData(s.ctx, data, events.NewEventBus())
		s.Require().NoError(err)
		s.Contains(gainedParts(nil, given, 1), "status "+refs.Statuses.Dodging().ID,
			"%s: dodging given in code from %s is a part the offer must say", sub, feature)
	}
}

// At level 1 a status given in code is seen whatever it records: from the
// class, from nothing, or from the race. Only a class row's own status
// (the pair of its id and the class), a race's senses (and the race) and
// the free reactions (recording nothing) are not the subclass's
// (review 6577378076's disguises).
func (s *OfferGivesSuite) TestAStatusGivenInCodeAtLevelOneIsSeenWhateverItRecords() {
	dodging := refs.Statuses.Dodging().ID
	for name, with := range map[string]map[string]any{
		"from the class": {status.FromHole: status.OriginOfRef(classRef(classes.Cleric)).String()},
		"from nothing":   nil,
		"from the race": {status.FromHole: status.OriginOfRef(
			&core.Ref{Module: refs.Module, Type: refs.TypeRaces, ID: core.ID(races.Human)}).String()},
	} {
		char := s.levelOne(classes.Cleric, classes.LightDomain)
		data, err := char.ToData()
		s.Require().NoError(err)
		data.Statuses = append(data.Statuses, status.Data{ID: dodging, With: with})
		given, err := LoadFromData(s.ctx, data, events.NewEventBus())
		s.Require().NoError(err)
		s.Contains(gainedParts(nil, given, 1), "status "+dodging,
			"dodging given in code %s is a part the Light domain's offer must say", name)
	}
}

// siblingBase is, for a class whose subclass is chosen at 1, the skills,
// languages and spells every offered subclass's sheet holds: what the class
// gives, whichever subclass is taken. Nil for a class chosen later (its
// sheet before the level is the base).
func (s *OfferGivesSuite) siblingBase(class classes.Class, offered []classes.Subclass) []string {
	if classes.ClassData[class].SubclassLevel != 1 {
		return nil
	}
	var base []string
	for i, sub := range offered {
		held := skillsLanguagesSpells(s.levelOne(class, sub))
		if i == 0 {
			base = held
			continue
		}
		base = slices.DeleteFunc(base, func(part string) bool { return !slices.Contains(held, part) })
	}
	return base
}

// heldNotOffered is each skill, language and spell after holds that the
// level gave beyond its base (the sheet before, and the class's rows at
// the level; or, at 1, what every sibling holds) that the offer does not
// say and no answer to the subclass's questions chose.
func heldNotOffered(before, after *Character, siblings []string, gives []choices.Given, answers []string, level int) []string {
	base := siblings
	if before != nil {
		base = skillsLanguagesSpells(before)
		for _, grant := range classes.GetGrantsGainedAtLevel(after.classID, level) {
			for _, sk := range grant.SkillProficiencies {
				base = append(base, "skill "+string(sk))
			}
			for _, l := range grant.Languages {
				base = append(base, "language "+string(l))
			}
		}
	}
	said := map[string]bool{}
	for _, g := range gives {
		switch g.Kind {
		case choices.GivenSpell:
			said["spell "+g.Ref] = true
		case choices.GivenLanguage:
			said["language "+g.Ref] = true
		case choices.GivenProficiency:
			said["skill "+g.Ref] = true
		case choices.GivenFeature, choices.GivenStatus, choices.GivenChoice:
		}
	}
	for _, a := range answers {
		said[a] = true
	}
	var out []string
	for _, part := range skillsLanguagesSpells(after) {
		if !slices.Contains(base, part) && !said[part] {
			out = append(out, part)
		}
	}
	return out
}

// skillsLanguagesSpells is c's proficient skills, languages and known
// spells and cantrips, each said "skill x", "language x", "spell x".
func skillsLanguagesSpells(c *Character) []string {
	var out []string
	for sk, rank := range c.skills {
		if rank > 0 {
			out = append(out, "skill "+string(sk))
		}
	}
	for _, l := range c.languages {
		out = append(out, "language "+string(l))
	}
	data, err := c.ToData()
	if err == nil {
		for _, sp := range append(append([]string(nil), data.KnownCantrips...), data.KnownSpells...) {
			out = append(out, "spell "+sp[strings.LastIndex(sp, ":")+1:])
		}
	}
	sort.Strings(out)
	return out
}

// An Assassin's sheet says what its subclass gave, in the offer's words:
// the same list the offer carried before the pick.
func (s *OfferGivesSuite) TestTheSheetSaysWhatTheOfferSaid() {
	_, after := s.takeAsSubclass(classes.Rogue, classes.Assassin, 3)

	offer := choices.GetClassRequirementsGainedAtLevel(classes.Rogue, 3).Subclass.Gives[classes.Assassin]
	s.Equal(offer, after.SubclassGives())
	s.Nil(s.levelOne(classes.Fighter, "").SubclassGives(), "a sheet with no subclass says nothing")
}

// A War cleric at 3 says what each level gave, once: the domain's armour
// and weapons (its row) and first spells at 1, and its spells for 3 when 3
// was taken.
func (s *OfferGivesSuite) TestTheSheetSaysEachLevelsPartsOnce() {
	char := s.levelOne(classes.Cleric, classes.WarDomain)
	char.experience = ExperienceThresholdForLevel(3)
	for char.GetLevel() < 3 {
		answers, ok := firstAnswers(char, char.NextLevelRequirements())
		s.Require().True(ok)
		_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Cleric, HitPointMethod: HitPointMethodAverage, Choices: answers})
		s.Require().NoError(err)
	}

	var refs []string
	for _, g := range char.SubclassGives() {
		refs = append(refs, g.Ref)
	}
	s.Equal([]string{
		"war_priest", "heavy", "martial", "divine-favor", "shield-of-faith",
		"magic-weapon", "spiritual-weapon",
	}, refs)
}

// A Draconic sorcerer taken to 2 is refused 3 in Advance's own words: the
// level asks a 2nd-level spell and this build has none (rpg-project#2077).
// The level is not taken.
func (s *OfferGivesSuite) TestASorcererAtThreeIsRefusedForItsSecondLevelSpell() {
	char := s.levelOne(classes.Sorcerer, classes.DraconicBloodline)
	char.experience = ExperienceThresholdForLevel(3)
	answers, ok := firstAnswers(char, char.NextLevelRequirements())
	s.Require().True(ok, "level 2 is answered")
	_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Sorcerer, HitPointMethod: HitPointMethodAverage, Choices: answers})
	s.Require().NoError(err)

	_, ok = firstAnswers(char, char.NextLevelRequirements())
	s.False(ok, "no answer to 3 can be given")
	out, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Sorcerer, HitPointMethod: HitPointMethodAverage})
	s.Nil(out)
	s.EqualError(err, "sorcerer level 3 requires choosing from the 2nd-level spells sorcerer knows, and this build has none")
	s.Equal(2, char.GetLevel())
}

// takeAsSubclass is class made new and taken to level as sub: the sheet
// before the level that chooses (nil when that level is the first) and
// after it.
func (s *OfferGivesSuite) takeAsSubclass(class classes.Class, sub classes.Subclass, level int) (*Character, *Character) {
	if level == 1 {
		return nil, s.levelOne(class, sub)
	}
	// Bard 3 learns a 2nd-level spell this build has no list for (the
	// casting story, rpg-project#1951); it stands in without it so the
	// College of Lore's offer is held to what the level gives.
	real := levelRows
	defer func() { levelRows = real }()
	levelRows.requirements = func(c classes.Class, l int) *choices.Requirements {
		reqs := real.requirements(c, l)
		if c == classes.Bard && l == 3 && reqs != nil && reqs.Spellbook != nil && len(reqs.Spellbook.Options) < reqs.Spellbook.Count {
			reqs.Spellbook = nil
		}
		return reqs
	}
	char := s.levelOne(class, "")
	char.experience = ExperienceThresholdForLevel(level)
	for char.GetLevel() < level-1 {
		answers, answerable := firstAnswers(char, char.NextLevelRequirements())
		s.Require().True(answerable, "%s %d is answerable", class, char.GetLevel()+1)
		_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: class, HitPointMethod: HitPointMethodAverage, Choices: answers})
		s.Require().NoError(err)
	}
	before := s.reload(char)
	reqs := char.NextLevelRequirements()
	asks := reqs.Subclass.Asks[sub]
	reqs.Subclass = nil
	answers, answerable := firstAnswers(char, reqs)
	s.Require().True(answerable, "%s %d is answerable", class, level)
	// What the subclass asks, answered with it in the same level.
	subAnswers, answerable := firstAnswers(char, asks)
	s.Require().True(answerable, "%s %d as %s is answerable", class, level, sub)
	answers = append(answers, subAnswers...)
	for _, answer := range subAnswers {
		for _, skill := range answer.SkillSelection {
			s.answered[sub] = append(s.answered[sub], "skill "+string(skill))
		}
	}
	_, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID: class, HitPointMethod: HitPointMethodAverage,
		Choices: append(answers, subclassChoice(choices.ChoiceID(classes.ClassData[class].SubclassChoiceID), sub)),
	})
	s.Require().NoError(err, "%s takes %d as %s", class, level, sub)
	return before, char
}

// levelOne is class finalized at level 1 with sub (none when empty), each
// question the subclass adds answered with options the sheet does not
// already hold.
func (s *OfferGivesSuite) levelOne(class classes.Class, sub classes.Subclass) *Character {
	t := s.T()
	draft, err := NewDraft(&DraftConfig{ID: string(class) + "-draft", PlayerID: "player-1"})
	s.Require().NoError(err)
	s.Require().NoError(draft.SetName(&SetNameInput{Name: "Pat"}))
	s.Require().NoError(draft.SetRace(&SetRaceInput{
		RaceID:  races.Human,
		Choices: RaceChoices{Languages: []languages.Language{languages.Dwarvish}},
	}))
	s.Require().NoError(draft.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.Hermit}))
	input := levelOneClassInput(t, class, func([]classes.Subclass) classes.Subclass { return sub })
	input.Choices.SubclassChoices = subclassAnswers(sub, append([]skills.Skill{skills.Medicine, skills.Religion}, input.Choices.Skills...))
	// The class's own picks count as answers too: a domain spell taken out
	// of the prepare list moves the first options a pick takes.
	for _, sp := range append(append([]spells.Spell(nil), input.Choices.Cantrips...), input.Choices.Spells...) {
		s.answered[sub] = append(s.answered[sub], "spell "+string(sp))
	}
	for _, answer := range input.Choices.SubclassChoices {
		for _, value := range answer.Values {
			kind := map[shared.ChoiceCategory]string{shared.ChoiceSkills: "skill ", shared.ChoiceLanguages: "language ", shared.ChoiceCantrips: "spell "}[answer.Category]
			s.answered[sub] = append(s.answered[sub], kind+string(value))
		}
	}
	s.Require().NoError(draft.SetClass(input), "%s as %q", class, sub)
	s.Require().NoError(draft.SetAbilityScores(&SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 14, abilities.DEX: 14, abilities.CON: 14,
			abilities.INT: 14, abilities.WIS: 14, abilities.CHA: 14,
		},
		Method: "standard-array",
	}))
	char, err := draft.ToCharacter(s.ctx, string(class)+"-"+string(sub), events.NewEventBus())
	s.Require().NoError(err, "%s as %q", class, sub)
	return char
}

// subclassAnswers answers each question sub's row asks at creation:
// cantrips by their first options, skills by options not in held, and
// languages by ones the human hermit does not speak.
func subclassAnswers(sub classes.Subclass, held []skills.Skill) []choices.Submission {
	mods := choices.GetSubclassRequirementsGainedAtLevel(sub, 1)
	if mods == nil {
		return nil
	}
	var out []choices.Submission
	for _, req := range mods.AdditionalCantrips {
		values := append([]shared.SelectionID(nil), req.Options[:req.Count]...)
		out = append(out, choices.Submission{Category: shared.ChoiceCantrips, ChoiceID: req.ID, Values: values})
	}
	for _, req := range mods.AdditionalSkills {
		var values []shared.SelectionID
		for _, sk := range req.Options {
			if len(values) < req.Count && !slices.Contains(held, sk) {
				values = append(values, sk)
			}
		}
		out = append(out, choices.Submission{Category: shared.ChoiceSkills, ChoiceID: req.ID, Values: values})
	}
	for _, req := range mods.Languages {
		values := []shared.SelectionID{languages.Elvish, languages.Gnomish}[:req.Count]
		out = append(out, choices.Submission{Category: shared.ChoiceLanguages, ChoiceID: req.ID, Values: values})
	}
	return out
}

// reload is char saved and loaded: a copy the next level cannot touch.
func (s *OfferGivesSuite) reload(char *Character) *Character {
	data, err := char.ToData()
	s.Require().NoError(err)
	back, err := LoadFromData(s.ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	return back
}

// offeredParts are the offer's statuses, features and armour, weapon and
// tool proficiencies, said as gainedParts says them.
func offeredParts(gives []choices.Given) []string {
	var out []string
	for _, g := range gives {
		switch g.Kind {
		case choices.GivenStatus:
			out = append(out, "status "+g.Ref)
		case choices.GivenFeature:
			out = append(out, "feature "+g.Ref)
		case choices.GivenProficiency:
			out = append(out, "proficiency "+g.Ref)
		case choices.GivenSpell, choices.GivenChoice:
		}
	}
	return out
}

// gainedParts is what after holds that the level gave, sorted. With a
// sheet before (a subclass chosen past level 1), it is what after holds
// and before does not. At level 1 it is what the subclass gave: statuses
// recorded from anything but the class, the race or nothing; features the
// class's level-1 rows do not give; and armour, weapon and tool
// proficiencies neither the class's rows nor the draft's other sources
// give, read by comparing with the same class made with no subclass.
func gainedParts(before, after *Character, level int) []string {
	var out []string
	add := func(prefix string, held, had []string) {
		for _, id := range held {
			if !slices.Contains(had, id) {
				out = append(out, prefix+id)
			}
		}
	}
	if before != nil {
		classStatuses, classFeatures, classProfs := classRowParts(after.classID, level)
		add("status ", statusIDs(after), append(statusIDs(before), classStatuses...))
		add("feature ", featureRefs(after), append(featureRefs(before), classFeatures...))
		add("proficiency ", proficiencyIDs(after), append(proficiencyIDs(before), classProfs...))
	} else {
		add("status ", subclassStatusIDs(after), nil)
		add("feature ", featureRefs(after), classFeatureRefs(after.classID))
		add("proficiency ", proficiencyIDs(after), classProficiencyIDs(after))
	}
	owned := rowOwnedStatuses(after, level)
	out = slices.DeleteFunc(out, func(part string) bool { return owned[part] })
	sort.Strings(out)
	return out
}

// rowOwnedStatuses are the statuses c holds that the level's rows (the
// class's and its subclass's, gained at level) give with a From naming a
// feature those rows list, recorded from it: that feature's, said by it and
// not again, as [choices.Gives] reads it. A status given in code, even one
// recording a feature c holds, is not among them.
func rowOwnedStatuses(c *Character, level int) map[string]bool {
	grants := append(classes.GetGrantsGainedAtLevel(c.classID, level), classes.GetSubclassGrantsGainedAtLevel(c.subclassID, level)...)
	listed := map[string]bool{}
	for _, grant := range grants {
		for _, f := range grant.Features {
			listed[f.Ref] = true
		}
	}
	owned := map[string]bool{}
	for _, grant := range grants {
		for _, st := range grant.Statuses {
			if st.From != nil && listed[st.From.String()] {
				owned[st.ID+" "+status.OriginOfRef(st.From).String()] = true
			}
		}
	}
	out := map[string]bool{}
	for _, held := range c.Statuses() {
		if from, _ := held.With[status.FromHole].(string); owned[held.ID+" "+from] {
			out["status "+held.ID] = true
		}
	}
	return out
}

// classRowParts are what class's own rows give at level, not its
// subclass's: the monk's Deflect Missiles arrives at 3 beside the
// tradition.
func classRowParts(class classes.Class, level int) (statuses, features, profs []string) {
	for _, grant := range classes.GetGrantsGainedAtLevel(class, level) {
		for _, st := range grant.Statuses {
			statuses = append(statuses, st.ID)
		}
		for _, f := range grant.Features {
			features = append(features, f.Ref)
		}
		for _, a := range grant.ArmorProficiencies {
			profs = append(profs, string(a))
		}
		for _, w := range grant.WeaponProficiencies {
			profs = append(profs, string(w))
		}
		for _, t := range grant.ToolProficiencies {
			profs = append(profs, string(t))
		}
	}
	return statuses, features, profs
}

// statusIDs are the statuses c holds, by id.
func statusIDs(c *Character) []string {
	var out []string
	for _, held := range c.Statuses() {
		out = append(out, held.ID)
	}
	return out
}

// subclassStatusIDs are the statuses c holds that nothing but its subclass
// gave at level 1. A held status is excused only by the pair of its id and
// what it records: a class level-1 row's status recording the class (or
// the feature the row names), a sense the race's traits list recording the
// race ([raceSenses]), or a free reaction recording nothing
// ([status.FreeReactions]). A status recording the class, the race or
// nothing that is none of those is the subclass's, said or not.
func subclassStatusIDs(c *Character) []string {
	excused := map[string]bool{}
	pair := func(id string, with map[string]any) string {
		from, _ := with[status.FromHole].(string)
		return id + " " + from
	}
	for _, grant := range classes.GetGrantsForLevel(c.classID, 1) {
		for _, giving := range grant.Statuses {
			given := givenFrom(giving, classRef(c.classID))
			excused[pair(given.ID, given.With)] = true
		}
	}
	for _, sense := range raceSenses(c.raceID, c.subraceID) {
		excused[pair(sense.ID, sense.With)] = true
	}
	for _, free := range status.FreeReactions() {
		excused[pair(free.ID, nil)] = true
	}
	var out []string
	for _, held := range c.Statuses() {
		if !excused[pair(held.ID, held.With)] {
			out = append(out, held.ID)
		}
	}
	return out
}

// featureRefs are the features c holds, by ref.
func featureRefs(c *Character) []string {
	var out []string
	for _, f := range c.GetFeatures() {
		out = append(out, f.Ref().String())
	}
	return out
}

// classFeatureRefs are the features class's level-1 rows give.
func classFeatureRefs(class classes.Class) []string {
	var out []string
	for _, grant := range classes.GetGrantsForLevel(class, 1) {
		for _, f := range grant.Features {
			out = append(out, f.Ref)
		}
	}
	return out
}

// proficiencyIDs are c's armour, weapon and tool proficiencies, by id.
func proficiencyIDs(c *Character) []string {
	var out []string
	for _, a := range c.armorProficiencies {
		out = append(out, string(a))
	}
	for _, w := range c.weaponProficiencies {
		out = append(out, string(w))
	}
	for _, t := range c.toolProficiencies {
		out = append(out, string(t))
	}
	return out
}

// classProficiencyIDs are the armour, weapon and tool proficiencies c's
// class, background and other answers give without a subclass: what the
// same draft holds at level 1 when its subclass's questions are left
// out, read from the class's rows and the sheet's other sources.
func classProficiencyIDs(c *Character) []string {
	var out []string
	for _, grant := range classes.GetGrantsForLevel(c.classID, 1) {
		for _, a := range grant.ArmorProficiencies {
			out = append(out, string(a))
		}
		for _, w := range grant.WeaponProficiencies {
			out = append(out, string(w))
		}
		for _, t := range grant.ToolProficiencies {
			out = append(out, string(t))
		}
	}
	// The draft's background (the hermit's herbalism kit).
	out = append(out, "herbalism-kit")
	return out
}

// holdsSpell reports whether c knows or has been given spell id.
func holdsSpell(c *Character, id string) bool {
	data, err := c.ToData()
	if err != nil {
		return false
	}
	for _, sp := range append(append([]string(nil), data.KnownCantrips...), data.KnownSpells...) {
		if sp == id || len(sp) > len(id) && sp[len(sp)-len(id)-1:] == ":"+id {
			return true
		}
	}
	return false
}
