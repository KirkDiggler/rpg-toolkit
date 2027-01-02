// Copyright (C) 2027 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// ally_roll_test.go: an ally's roll is NO offer, never a refused one
// (rpg-toolkit#3211, review 6587444357, item 4). The rule is the leaf's
// (a When one KNOWN fact refuses does not apply, whatever else is
// missing: [generic.When]), so a roll the bard's ally makes is silent
// once the ally is KNOWN. A door's check is cast with no world, so the
// stance was unknown there and every ally's check told the bard a false
// refusal; a worldless roll can now be lent the encounter (Live), which
// answers who is whose ally, sight and voice, and never distance (it has
// no room).

// lent is the scene's encounter, as a host lends it to a worldless roll.
func (s *CuttingWordsTestSuite) lent() LiveWorld {
	live, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: s.room(), Capabilities: s.capabilities()})
	s.Require().NoError(err)
	return live
}

// heroChecks is the hero's Perception check (a 12) with the ally and the
// first bard beside her, lent live (nil lends nothing).
func (s *CuttingWordsTestSuite) heroChecks(live LiveWorld) *CheckOutput {
	out, err := MakeCheck(s.ctx, &CheckInput{
		Character: s.member(heroID).Character, Others: []Participant{s.member(allyID), s.lore(loreOneID, 1)},
		Game: s.game, Approaches: []encounter.CheckApproach{route(skills.Perception, 10)},
		Roller: &d20Script{d20s: []int{12}, other: 1}, Live: live,
	})
	s.Require().NoError(err)
	return out
}

// refusedOf is the statuses refused in refused, by name.
func refusedOf(refused []RefusedStep) map[string]RefusedStep {
	out := map[string]RefusedStep{}
	for _, r := range refused {
		out[r.Status] = r
	}
	return out
}

// Door: an ability check, a saving throw and an attack roll, each made by
// the hero beside a Lore bard of her own party. An ally's roll is no
// offer: nothing is asked of the bard, nothing paused, nothing refused.
// Catches: an ally's check told to the bard as a refusal (the check lent
// the encounter knows she is an ally; lent nothing, see the last case).
func (s *CuttingWordsTestSuite) TestAnAllysRollIsNoOfferAndNothingIsToldTheBard() {
	s.partyBards = true
	s.Run("an ability check, lent the encounter", func() {
		out := s.heroChecks(s.lent())
		s.Nil(out.Posed, "no window")
		s.Empty(out.Refused, "no refusal")
	})
	s.Run("a saving throw, lent the encounter", func() {
		out, err := RollSave(s.ctx, &SaveRollInput{
			Character: s.member(heroID).Character, Others: []Participant{s.member(allyID), s.lore(loreOneID, 1)},
			Ability: abilities.WIS, Roller: &d20Script{d20s: []int{12}, other: 1}, Game: s.game, Live: s.lent(),
		})
		s.Require().NoError(err)
		for _, ch := range out.DirtyCharacters {
			s.NotEqual(loreOneID, ch.ID, "the bard is not touched")
		}
		// SaveRollOutput carries no Refused: a bystander's refusal on a
		// standalone save is not told at all (a finding, not this change).
	})
	s.Run("an attack roll, in the fight's world", func() {
		rec := &askRecorder{}
		s.roll(8, 4)
		out, err := s.resolveOver(NewStrike(s.strikeWith(rec)), s.cast(nil, s.lore(loreOneID, 1))...)
		s.Require().NoError(err)
		s.Empty(rec.asks, "the bard is asked nothing")
		s.Empty(out.Refused, "no refusal")
		s.Equal(-1, reactionsOf(out, loreOneID), "the bard is not touched")
	})
	s.Run("an ability check lent nothing: the stance is unknown, refused as before", func() {
		out := s.heroChecks(nil)
		s.Require().Contains(refusedOf(out.Refused), "cutting_words",
			"a worldless roll cannot know an ally: the host must lend the encounter (session's to do)")
	})
}

// Door: the same three rolls' other side. An enemy's roll near the bard,
// on a check lent the encounter, still Depends on the one thing a check
// cannot know (how far off the roller is: no room) and is refused, told
// (as a worldless check told it before). In a fight's world, an enemy out
// of range and a bard with no reaction are silent, as they were: a known
// fact that refuses is no offer (out of range), and an offer the bard
// cannot pay is never put (TestAnOfferTheBardCannotPayIsNeverPut). A
// neutral roller is no ally, so it is treated as an enemy is, as it was
// (Kirk has not ruled neutrals out). Catches: a fix that silences every
// bystander that cannot answer, rather than the ones a known fact excludes.
func (s *CuttingWordsTestSuite) TestAnEnemysAndANeutralsRollAreToldOrOfferedAsBefore() {
	s.Run("an enemy's check, lent the encounter: told why", func() {
		out := s.heroChecks(s.lent())
		refused := refusedOf(out.Refused)
		s.Require().Contains(refused, "cutting_words")
		s.Equal("Depends on whether the one rolling is within 60 feet of you", refused["cutting_words"].Why)
	})
	s.Run("a neutral's check, lent the encounter: told why, as an enemy's", func() {
		s.neutral = true
		defer func() { s.neutral = false }()
		out := s.heroChecks(s.lent())
		s.Require().Contains(refusedOf(out.Refused), "cutting_words")
	})
	s.Run("an enemy's attack out of range: silent, as before", func() {
		s.pos[loreOneID] = spatial.Position{X: 19, Y: 3}
		defer delete(s.pos, loreOneID)
		rec := &askRecorder{}
		s.roll(8, 4)
		out, err := s.resolveOver(NewStrike(s.strikeWith(rec)), s.cast(nil, s.lore(loreOneID, 1))...)
		s.Require().NoError(err)
		s.Empty(rec.asks)
		s.Empty(out.Refused)
	})
}

// spiteSite is a bystander's status that reads only the roller's stance:
// on any creature's roll that is not its ally, it takes 1d4 off, and
// grudge offers the same, asked.
const spiteSite = `"spite": {"again": "replace", "effects": [
    {"on": ["other_rolled"], "when": [{"roller_ally": ["no"]}], "do": [{"kind": "bonus", "dice": "1d4", "subtract": true}]}]},
  "grudge": {"again": "replace", "effects": [
    {"on": ["other_rolled"], "when": [{"roller_ally": ["no"]}], "do": [{"kind": "offer", "to": "holder", "for": "grudge"}]},
    {"on": ["choice"], "when": [{"for": ["grudge"], "choice": ["yes"]}], "do": [{"kind": "bonus", "dice": "1d4", "subtract": true}]}]},
  `

// Door: every worldless roll lent the encounter (a check, its resume, a
// skill roll, a save roll, a death save). The enemy bard holding spite
// hears the hero's roll with her stance known, and its 1d4 (a 1) comes off
// the total; at the check's resume the second bard's spite is heard with
// the stance too. Catches: a door that takes Live and does not lend it.
func (s *CuttingWordsTestSuite) TestEveryWorldlessRollLendsTheEncounterItIsGiven() {
	s.game = s.gameOf(strings.Replace(courierSite, `"watchful":`, guardianSite+spiteSite+`"watchful":`, 1))
	spiteful := func(id string, held string) Participant { return s.member(id, status.Data{ID: held}) }
	others := func() []Participant { return []Participant{s.member(allyID), spiteful(loreOneID, "spite")} }
	hero := func() *character.Data { return s.member(heroID).Character }
	script := func() *d20Script { return &d20Script{d20s: []int{12}, other: 1} }

	s.Run("a skill roll", func() {
		plain, err := RollSkill(s.ctx, &SkillRollInput{Character: hero(), Skill: skills.Perception, Roller: script(), Game: s.game})
		s.Require().NoError(err)
		out, err := RollSkill(s.ctx, &SkillRollInput{Character: hero(), Others: others(), Skill: skills.Perception,
			Roller: script(), Game: s.game, Live: s.lent()})
		s.Require().NoError(err)
		s.Equal(plain.Total-1, out.Total)
	})
	s.Run("a save roll", func() {
		plain, err := RollSave(s.ctx, &SaveRollInput{Character: hero(), Ability: abilities.WIS, Roller: script(), Game: s.game})
		s.Require().NoError(err)
		out, err := RollSave(s.ctx, &SaveRollInput{Character: hero(), Others: others(), Ability: abilities.WIS,
			Roller: script(), Game: s.game, Live: s.lent()})
		s.Require().NoError(err)
		s.Equal(plain.Total-1, out.Total)
	})
	s.Run("a death save", func() {
		dying := func() *character.Data {
			ch := hero()
			ch.HitPoints, ch.DeathSaveState = 0, &saves.DeathSaveState{}
			ch.ActionEconomy = &character.ActionEconomyData{TurnNumber: 1,
				Granted: map[character.GrantedActionKey]int{character.GrantedDeathSaves: 1}}
			return ch
		}
		out, err := DeathSave(s.ctx, &DeathSaveInput{Character: dying(), Others: others(), Roller: script(), Game: s.game, Live: s.lent()})
		s.Require().NoError(err)
		s.Empty(out.Refused)
		s.Equal(11, out.Result.Calculation.Total, "the 12, less spite's 1")
	})
	s.Run("a check and its resume", func() {
		cast := []Participant{s.member(allyID), spiteful(loreOneID, "grudge"), spiteful(loreTwoID, "spite")}
		in := &CheckInput{Character: hero(), Others: cast, Game: s.game,
			Approaches: []encounter.CheckApproach{route(skills.Perception, 10)}, Roller: script(), Live: s.lent()}
		paused, err := MakeCheck(s.ctx, in)
		s.Require().NoError(err)
		s.Require().NotNil(paused.Posed, "the first bard's grudge is offered, with nobody to ask")
		s.Empty(paused.Refused)
		out, err := ResumeCheck(s.ctx, &CheckResumeInput{Pause: *paused.Posed, Answer: Decline(), Character: hero(),
			Others: []Participant{s.member(allyID), spiteful(loreOneID, "grudge"), spiteful(loreTwoID, "spite")},
			Game:   s.game, Roller: &d20Script{other: 1}, Live: s.lent()})
		s.Require().NoError(err)
		s.Empty(out.Refused, "the second bard hears the resume with the stance known")
		s.Require().NotNil(out.Result)
		s.Equal(map[string]int{loreTwoID + " Spite": 1}, subtracted(out.Result.Calculation))
	})
}
