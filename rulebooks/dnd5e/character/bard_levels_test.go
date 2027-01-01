// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// BardLevelsSuite is the bard's levels 2 and 3 (rpg-project#1949): what the
// rows give, what is asked, and what is said not to play yet.
type BardLevelsSuite struct {
	suite.Suite
	ctx  context.Context
	real rowSource
}

func TestBardLevelsSuite(t *testing.T) { suite.Run(t, new(BardLevelsSuite)) }

func (s *BardLevelsSuite) SetupTest()    { s.ctx, s.real = context.Background(), levelRows }
func (s *BardLevelsSuite) TearDownTest() { levelRows = s.real }

// bardAtTwo is a Charisma 16 bard (Performance, Persuasion, Deception, and
// the Hermit's Medicine and Religion) taken to level 2 with Healing Word.
func (s *BardLevelsSuite) bardAtTwo() *Character {
	char, err := newBardDraft(s.T(), 16).ToCharacter(s.ctx, "bard", events.NewEventBus())
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(3)
	_, err = char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Bard, HitPointMethod: HitPointMethodAverage,
		Choices: []choices.ChoiceData{{Category: shared.ChoiceSpells, Source: shared.SourceClass,
			ChoiceID: choices.SpellChoiceID(classes.Bard, 2), SpellSelection: []spells.Spell{spells.HealingWord}}}})
	s.Require().NoError(err)
	return char
}

// withoutTheSecondLevelSpell stands in for the casting story
// (rpg-project#1951): bard level 3 learns a spell this build has no list
// for, so the level is refused until it has one. The test takes it away to
// reach what the rest of level 3 does.
func (s *BardLevelsSuite) withoutTheSecondLevelSpell() {
	real := s.real
	levelRows.requirements = func(class classes.Class, level int) *choices.Requirements {
		reqs := real.requirements(class, level)
		if class == classes.Bard && level == 3 {
			reqs.Spellbook = nil
		}
		return reqs
	}
}

// heldMark is the held status id's detail, read from the rulebook, and
// whether the sheet holds it.
func heldMark(char *Character, id string) (string, bool) {
	for _, held := range char.statuses {
		if held.ID != id {
			continue
		}
		for _, st := range status.Rulebook() {
			if st.Name == id {
				return st.Detail, status.SaysNotInPlay(st)
			}
		}
	}
	return "", false
}

// Bard level 2 gives Jack of All Trades, which plays (JackOfAllTradesSuite),
// and Song of Rest as a mark: on the sheet, saying it does not play yet.
// Bardic Inspiration is unchanged: the Charisma modifier's uses, back on a
// long rest.
func (s *BardLevelsSuite) TestLevelTwoSaysJackOfAllTradesAndSongOfRest() {
	char := s.bardAtTwo()
	detail, marked := heldMark(char, "song_of_rest")
	s.True(marked, "song_of_rest is held and says it does not play yet: %q", detail)
	detail, marked = heldMark(char, "jack_of_all_trades")
	s.False(marked, "jack_of_all_trades plays: %q", detail)
	s.NotEmpty(detail, "and is held")
	s.Equal(3, char.GetResourceData()["inspiration"].Maximum, "Charisma 16: three uses")
}

// Bard level 3 asks Expertise in two skills and the Bard College, which
// offers the College of Lore and says what it gives at 3: its own question,
// three skills (rpg-project#1949, the college's row carries it), and
// Cutting Words, which plays (an offer on another creature's roll). What the college asks is there
// for a client to put after the pick, with what she holds left out.
func (s *BardLevelsSuite) TestLevelThreeAsksExpertiseAndTheCollege() {
	reqs := s.bardAtTwo().NextLevelRequirements()
	s.Require().NotNil(reqs.Expertise, "expertise is asked")
	s.Equal(choices.BardExpertise3, reqs.Expertise.ID)
	s.Equal(2, reqs.Expertise.Count)
	s.Require().NotNil(reqs.Subclass)
	s.Equal([]classes.Subclass{classes.Lore}, reqs.Subclass.Options)
	plays := map[string]bool{}
	for _, given := range reqs.Subclass.Gives[classes.Lore] {
		plays[given.Title] = given.Plays
	}
	s.Equal(map[string]bool{"Cutting Words": true, loreSkillsLabel: true}, plays)

	asks := reqs.Subclass.Asks[classes.Lore]
	s.Require().NotNil(asks, "what Lore asks is exposed for the pick")
	s.Require().Len(asks.AdditionalSkills, 1)
	lore := asks.AdditionalSkills[0]
	s.Equal(choices.BardLoreSkills, lore.ID)
	s.Equal(3, lore.Count)
	s.Len(lore.Options, len(skills.List())-5, "every skill but the five she holds")
	s.NotContains(lore.Options, skills.Performance)
	s.Contains(lore.Label, "already yours")
	s.Nil(reqs.AdditionalSkills, "the class's own level asks no skills: Lore's come with the pick")
}

// loreSkillsLabel is the College of Lore's question in its own words.
const loreSkillsLabel = "Choose 3 skills (College of Lore)"

// collegeOfLoreSkills is an answer to the College of Lore's three skills.
func collegeOfLoreSkills(picked ...skills.Skill) choices.ChoiceData {
	return choices.ChoiceData{Category: shared.ChoiceSkills, Source: shared.SourceSubclass,
		ChoiceID: choices.BardLoreSkills, SkillSelection: picked}
}

// Choosing Lore without its three skills is refused in the college's
// words, and so are its skills without the college: the question follows
// the pick it belongs to.
func (s *BardLevelsSuite) TestLoresSkillsFollowThePick() {
	s.withoutTheSecondLevelSpell()
	lore := classes.Lore
	expertise := choices.ChoiceData{Category: shared.ChoiceExpertise, Source: shared.SourceClass,
		ChoiceID: choices.BardExpertise3, ExpertiseSelection: []skills.Skill{skills.Performance, skills.Persuasion}}
	college := choices.ChoiceData{Category: shared.ChoiceSubclass, Source: shared.SourceClass,
		ChoiceID: choices.BardCollege, SubclassSelection: &lore}
	for name, c := range map[string]struct {
		answers []choices.ChoiceData
		words   string
	}{
		"the college without its skills": {[]choices.ChoiceData{expertise, college}, loreSkillsLabel},
		"a skill she holds":              {[]choices.ChoiceData{expertise, college, collegeOfLoreSkills(skills.Arcana, skills.History, skills.Medicine)}, "already proficient in Medicine"},
		"two skills":                     {[]choices.ChoiceData{expertise, college, collegeOfLoreSkills(skills.Arcana, skills.History)}, loreSkillsLabel},
	} {
		char := s.bardAtTwo()
		_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Bard, HitPointMethod: HitPointMethodAverage, Choices: c.answers})
		s.Require().Error(err, name)
		s.Contains(err.Error(), c.words, name)
		s.Equal(2, char.GetLevel(), "%s: the level is not taken", name)
		s.NotContains(char.skills, skills.Arcana, name)
	}
}

// A bard takes level 3 as a College of Lore bard with Expertise in two
// skills she is proficient in: both become expert, the college and its
// marks are on the sheet, and save and load keep them.
func (s *BardLevelsSuite) TestLevelThreeTakesExpertiseAndLore() {
	s.withoutTheSecondLevelSpell()
	char := s.bardAtTwo()
	lore := classes.Lore
	_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Bard, HitPointMethod: HitPointMethodAverage,
		Choices: []choices.ChoiceData{
			{Category: shared.ChoiceExpertise, Source: shared.SourceClass, ChoiceID: choices.BardExpertise3,
				ExpertiseSelection: []skills.Skill{skills.Performance, skills.Persuasion}},
			{Category: shared.ChoiceSubclass, Source: shared.SourceClass, ChoiceID: choices.BardCollege, SubclassSelection: &lore},
			collegeOfLoreSkills(skills.Arcana, skills.History, skills.Stealth),
		}})
	s.Require().NoError(err)
	s.Equal(shared.Expert, char.skills[skills.Performance])
	s.Equal(shared.Expert, char.skills[skills.Persuasion])
	s.Equal(shared.Proficient, char.skills[skills.Deception], "a skill not picked keeps its rank")
	for _, skill := range []skills.Skill{skills.Arcana, skills.History, skills.Stealth} {
		s.Equal(shared.Proficient, char.skills[skill], "Lore's %s", skill)
	}
	s.Equal(classes.Lore, char.Subclass())
	_, holds := status.Find(char.Statuses(), "cutting_words")
	s.True(holds, "Cutting Words is held")
	_, marked := heldMark(char, "cutting_words")
	s.False(marked, "and it plays: it no longer says it is not in play")
	_, held := heldMark(char, "lore_bonus_proficiencies")
	s.False(held, "Bonus Proficiencies is the question now, not a mark")

	data, err := char.ToData()
	s.Require().NoError(err)
	back, err := LoadFromData(s.ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	s.Equal(shared.Expert, back.skills[skills.Performance], "expertise is kept across save and load")
	s.Equal(shared.Proficient, back.skills[skills.Stealth], "Lore's skills are kept across save and load")
}

// Expertise names a skill she is proficient in, and one she is not yet
// expert in, each once; anything else is refused in words and the level is
// not taken. (A bard reaches 3 with no expertise; the sheet that already
// holds one is set by hand, as a later level's second pick would find it.)
func (s *BardLevelsSuite) TestLevelThreeExpertiseIsJudged() {
	s.withoutTheSecondLevelSpell()
	for name, c := range map[string]struct {
		picked []skills.Skill
		words  string
	}{
		"not proficient": {[]skills.Skill{skills.Performance, skills.Stealth}, choices.ExpertiseNotProficient(skills.Stealth)},
		"named twice":    {[]skills.Skill{skills.Performance, skills.Performance}, "Performance is chosen for expertise twice"},
		"already expert": {[]skills.Skill{skills.Performance, skills.Deception}, "Deception is already an expertise"},
	} {
		char := s.bardAtTwo()
		char.skills[skills.Deception] = shared.Expert
		_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Bard, HitPointMethod: HitPointMethodAverage,
			Choices: []choices.ChoiceData{{Category: shared.ChoiceExpertise, Source: shared.SourceClass,
				ChoiceID: choices.BardExpertise3, ExpertiseSelection: c.picked}}})
		s.Require().Error(err, name)
		s.Contains(err.Error(), c.words, name)
		s.Equal(2, char.GetLevel(), "%s: the level is not taken", name)
		s.Equal(shared.Proficient, char.skills[skills.Performance], "%s: nothing changed", name)
	}
}

// Without the casting story's second-level spells, bard level 3 is refused
// in words that name the gap (rpg-project#1951).
func (s *BardLevelsSuite) TestLevelThreeWaitsOnSecondLevelSpells() {
	char := s.bardAtTwo()
	_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Bard, HitPointMethod: HitPointMethodAverage})
	s.Require().Error(err)
	s.Contains(err.Error(), "bard level 3 requires choosing from the 2nd-level spells bard knows, and this build has none")
}
