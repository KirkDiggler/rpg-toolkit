// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Any save a held status asks for on a hit is rolled and answered as it says,
// and only a concentration save is told as concentration (rpg-project#1713, on
// the rules half rpg-project#1712 and v0.302.0). The bard keeps what the hero
// receives; the wolf bites. The hit's difficulty is the floor, 10.

const (
	// A d20 that fails or passes every save below, with the bard's modifiers
	// (constitution +1, wisdom +0, charisma +3) and the hero's (wisdom +1).
	failsEverySave  = 5
	hitsAnyone      = 18
	passesEverySave = 15
)

// concentratesOn is a blessing its giver keeps up by concentrating on a save.
func concentratesOn(name, ability string) string {
	return `{"name":"` + name + `","kept_by":"giver","changes":[{"advantage":"saves"}],` +
		`"maintenance":[{"concentration":"` + ability + `"}],"again":"refused"}`
}

// aSongOnly is the same song with no save asked of a hit.
func aSongOnly(name string) string {
	return `{"name":"` + name + `","kept_by":"giver","changes":[{"advantage":"saves"}],` +
		`"maintenance":[{"one_at_a_time":"song"},{"ends_on":"rest"}],"again":"refused"}`
}

// aFear is a fear its holder may throw off when it takes damage: a Wisdom save of 12, a
// success ends it.
const aFear = `{"name":"Fear","changes":[{"disadvantage":"attacks"}],` +
	`"maintenance":[{"save_when":{"on":"damaged","ability":"wisdom","dc":12,"ends_on":"success"}}],"again":"refused"}`

// compiledAs compiles a status the low-level way a site cannot.
func (s *GiveStatusTestSuite) compiledAs(id, words string) *status.CompileOutput {
	compiled, err := status.Compile(&status.CompileInput{ID: id, Status: json.RawMessage(words), AllowUnreleased: true})
	s.Require().NoError(err)

	return compiled
}

// handed is who holds what once a giving is done.
type handed struct {
	hero, bard *character.Data
	out        *Output
}

// gives gives a compiled status to the hero from the giver, on the sheets as
// they stand, naming the status as the source so a roll says whose it is.
func (s *GiveStatusTestSuite) gives(fixtures *ContestDamageTestSuite, compiled *status.CompileOutput, giver string, hero, bard *character.Data) handed {
	out, err := GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: s.interaction(fixtures, Participant{Character: hero}, Participant{Character: bard}),
		Member:      heroID, Library: compiled.Library, StatusID: compiled.DefinitionID,
		SourceID: giver, Source: StatusSourceRef(compiled.DefinitionID), ApplicationID: compiled.DefinitionID + ":" + heroID,
		WhenGiven: compiled.WhenGiven, Again: compiled.Again,
	})
	s.Require().NoError(err)

	return handed{
		hero: s.sheetOr(fixtures, out.Resolved, heroID, hero),
		bard: s.sheetOr(fixtures, out.Resolved, bardID, bard),
		out:  out.Resolved,
	}
}

// bardKeeps is the bard giving the hero each status, in order.
func (s *GiveStatusTestSuite) bardKeeps(fixtures *ContestDamageTestSuite, words ...[2]string) handed {
	held := handed{hero: fixtures.saver(14), bard: fixtures.bard(1)}
	for _, one := range words {
		held = s.gives(fixtures, s.compiledAs(one[0], one[1]), bardID, held.hero, held.bard)
	}

	return held
}

// namesOn is the names of the statuses a sheet holds the records of.
func (s *GiveStatusTestSuite) namesOn(data *character.Data) []string {
	names := make([]string, 0, len(data.Conditions))
	for _, stored := range data.Conditions {
		var linked conditions.LinkedConditionData
		s.Require().NoError(json.Unmarshal(stored, &linked))
		names = append(names, linked.Bindings.Name)
	}

	return names
}

// struckBy is the strike outcome of a bite.
func (s *GiveStatusTestSuite) struckBy(out *Output) StrikeOutcome {
	outcome, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok, "a bite is a strike, got %T", out.Outcome)

	return outcome
}

// rolled asserts a recorded roll's saver, ability, total and difficulty.
func (s *GiveStatusTestSuite) rolled(roll FollowUpOutcome, saver string, ability abilities.Ability, total, dc int) {
	s.Equal(saver, roll.SaverID)
	s.Equal(ability, roll.Ability)
	s.Require().NotNil(roll.Save.Result)
	s.Equal(total, roll.Save.Result.Total)
	s.Equal(dc, roll.Save.Result.DC)
}

// TEST 2a. One keeper concentrating twice: the second replaces the first.
func (s *GiveStatusTestSuite) TestASecondConcentrationReplacesTheFirst() {
	fixtures := s.fixtures()
	first := s.bardKeeps(fixtures, [2]string{"blessing", concentratesOn("Blessing", "constitution")})
	s.Require().Equal([]string{"Blessing"}, s.namesOn(first.bard))
	s.Require().Equal([]string{"Blessing"}, s.namesOn(first.hero))

	second := s.gives(fixtures, s.compiledAs("prayer", concentratesOn("Prayer", "wisdom")), bardID, first.hero, first.bard)
	s.Equal([]string{"Prayer"}, s.namesOn(second.bard), "only the second is kept")
	s.Equal([]string{"Prayer"}, s.namesOn(second.hero), "and only the second is held")
	s.Require().Len(second.out.ConcentrationBreaks, 1)
	s.Equal(conditions.ConcentrationEndedRecast, second.out.ConcentrationBreaks[0].Reason)
	s.Equal("Blessing", second.out.ConcentrationBreaks[0].Spell.Name)
}

// TEST 2b. A song is replaced by a second song, not by a concentration giving.
func (s *GiveStatusTestSuite) TestASongIsReplacedOnlyByASong() {
	fixtures := s.fixtures()
	first := s.bardKeeps(fixtures, [2]string{"song-a", aSongOnly("Song A")})
	s.Require().Equal([]string{"Song A"}, s.namesOn(first.hero))
	s.Require().Equal([]string{"Song A"}, s.namesOn(first.bard), "the keeper keeps the song")

	prayed := s.gives(fixtures, s.compiledAs("prayer", concentratesOn("Prayer", "wisdom")), bardID, first.hero, first.bard)
	s.ElementsMatch([]string{"Song A", "Prayer"}, s.namesOn(prayed.hero), "a concentration giving does not replace a song")
	s.ElementsMatch([]string{"Song A", "Prayer"}, s.namesOn(prayed.bard), "nor on the keeper")

	second := s.gives(fixtures, s.compiledAs("song-b", aSongOnly("Song B")), bardID, prayed.hero, prayed.bard)
	s.ElementsMatch([]string{"Prayer", "Song B"}, s.namesOn(second.hero), "a second song replaced the first")
	s.ElementsMatch([]string{"Prayer", "Song B"}, s.namesOn(second.bard), "on the keeper too")
}
