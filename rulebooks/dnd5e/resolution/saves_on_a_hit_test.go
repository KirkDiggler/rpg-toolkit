// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Any save a held status asks for on a hit is rolled and answered as it says,
// and only a concentration save is told as concentration (rpg-project#1713, on
// the rules half rpg-project#1712 and v0.302.0). The bard keeps what the hero
// receives; the wolf bites. The hit's difficulty is the floor, 10.

const (
	// hitDC is the difficulty of a concentration save against a small hit.
	hitDC = 10
	// A d20 that fails or passes every save below, with the bard's modifiers
	// (constitution +1, wisdom +0, charisma +3) and the hero's (wisdom +1).
	failsEverySave  = 5
	hitsAnyone      = 18
	passesEverySave = 15
	// songDC is the difficulty the song writes for itself.
	songDC = 12
)

// concentratesOn is a blessing its giver keeps up by concentrating on a save.
func concentratesOn(name, ability string) string {
	return `{"name":"` + name + `","kept_by":"giver","changes":[{"advantage":"saves"}],` +
		`"maintenance":[{"concentration":"` + ability + `"}],"again":"ignored"}`
}

// aSong is a song in the group "song" the keeper keeps up; a hit may break it
// (a Charisma save of 12, a failure ends it).
func aSong(name string) string {
	return `{"name":"` + name + `","kept_by":"giver","changes":[{"advantage":"saves"}],` +
		`"maintenance":[{"one_at_a_time":"song"},{"save_when":{"on":"damaged","ability":"charisma","dc":12,"ends_on":"failure"}}],"again":"ignored"}`
}

// aSongOnly is the same song with no save asked of a hit.
func aSongOnly(name string) string {
	return `{"name":"` + name + `","kept_by":"giver","changes":[{"advantage":"saves"}],` +
		`"maintenance":[{"one_at_a_time":"song"},{"ends_on":"rest"}],"again":"ignored"}`
}

// aFear is a fear its holder may throw off when it takes damage: a Wisdom save of 12, a
// success ends it.
const aFear = `{"name":"Fear","changes":[{"disadvantage":"attacks"}],` +
	`"maintenance":[{"save_when":{"on":"damaged","ability":"wisdom","dc":12,"ends_on":"success"}}],"again":"ignored"}`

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

// bites is what the wolf's bite on target hands back, with the d20s in the
// order they are rolled: the bite's, then each save the hit asks for, then the
// bite's own rider.
func (s *GiveStatusTestSuite) bites(fixtures *ContestDamageTestSuite, target string, hero, bard *character.Data, d20s ...int) *Output {
	out, err := s.bitesOn(fixtures, events.NewEventBus(), target, hero, bard, d20s...)
	s.Require().NoError(err)

	return out
}

func (s *GiveStatusTestSuite) bitesOn(
	fixtures *ContestDamageTestSuite, bus events.EventBus, target string, hero, bard *character.Data, d20s ...int,
) (*Output, error) {
	wolf := monsters.NewWolf(wolfID).ToData()

	return resolveOn(s.ctx, &Input{
		World:        fixtures.world(),
		Participants: []Participant{{Character: hero}, {Character: bard}, {Monster: wolf}},
		Machine: NewStrike(&StrikeInput{
			AttackerID: wolfID, TargetID: target, Definition: wolf.Actions[0],
			Roller: &sequenceRoller{singles: append(d20s, passesEverySave, passesEverySave), pair: []int{1, 1, passesEverySave, passesEverySave}},
		}),
		Capabilities: s.interaction(fixtures).Capabilities,
	}, newSurface(bus))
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

// aCheckIsTold strikes a bard who keeps a Constitution blessing that the roll
// keeps, and asserts the output tells it as a concentration check: the proof,
// for the test that calls it, that this output field holds one when one is made.
func (s *GiveStatusTestSuite) aCheckIsTold(fixtures *ContestDamageTestSuite) {
	held := s.bardKeeps(fixtures, [2]string{"proof", concentratesOn("Proof", "constitution")})
	out := s.bites(fixtures, bardID, held.hero, held.bard, hitsAnyone, passesEverySave, passesEverySave)
	s.Require().Len(out.ConcentrationChecks, 1, "a kept concentration is told as a check")
	s.Equal(encounter.MemberID(bardID), out.ConcentrationChecks[0].Save.Saver)
}

// aBreakIsTold strikes a bard whose Constitution blessing the roll breaks, and
// asserts the output tells it as a concentration break: the proof, for the test
// that calls it, that ConcentrationBreaks holds one when one is made.
func (s *GiveStatusTestSuite) aBreakIsTold(fixtures *ContestDamageTestSuite) {
	held := s.bardKeeps(fixtures, [2]string{"proof", concentratesOn("Proof", "constitution")})
	out := s.bites(fixtures, bardID, held.hero, held.bard, hitsAnyone, failsEverySave, passesEverySave)
	s.Require().Len(out.ConcentrationBreaks, 1, "a failed concentration is told as a break")
	s.Equal(encounter.MemberID(bardID), out.ConcentrationBreaks[0].Caster)
}

// TEST 1. Concentration on Wisdom: a Wisdom save against the hit's difficulty
// with the keeper's own Wisdom modifier, a failure removes it from both
// sheets, and it is told as a break exactly as a Constitution one is.
func (s *GiveStatusTestSuite) TestAWisdomConcentrationIsBrokenAndToldAsConcentrationIs() {
	for _, tc := range []struct {
		ability string
		want    abilities.Ability
		bonus   int
	}{{"constitution", abilities.CON, 1}, {"wisdom", abilities.WIS, 0}} {
		fixtures := s.fixtures()
		held := s.bardKeeps(fixtures, [2]string{"blessing", concentratesOn("Blessing", tc.ability)})
		s.Require().Equal([]string{"Blessing"}, s.namesOn(held.bard), "the keeper holds it before")
		s.Require().Equal([]string{"Blessing"}, s.namesOn(held.hero), "the receiver holds it before")

		out := s.bites(fixtures, bardID, held.hero, held.bard, hitsAnyone, failsEverySave, passesEverySave)
		rolls := s.struckBy(out).FollowUps
		s.Require().Len(rolls, 1, "one save was asked")
		s.rolled(rolls[0], bardID, tc.want, failsEverySave+tc.bonus, hitDC)
		s.False(rolls[0].Save.Result.Success)
		s.Require().Len(out.ConcentrationBreaks, 1, "the break is told as concentration is told")
		s.Equal("damage", out.ConcentrationBreaks[0].Reason)
		s.Equal("Blessing", out.ConcentrationBreaks[0].Spell.Name)
		s.Require().NotNil(out.ConcentrationBreaks[0].Save, "with the save that broke it")
		s.Equal(string(tc.want), out.ConcentrationBreaks[0].Save.Ability)
		s.Empty(s.namesOn(s.sheetOr(fixtures, out, bardID, held.bard)), "gone from the keeper")
		s.Empty(s.namesOn(s.sheetOr(fixtures, out, heroID, held.hero)), "and from the receiver")
	}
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

// TEST 3a. A song a hit may break, failed: it is gone from both sheets, the
// roll is Charisma, and no check or break is told for it.
func (s *GiveStatusTestSuite) TestAFailedSongSaveRemovesItAndIsNotToldAsConcentration() {
	fixtures := s.fixtures()
	s.aCheckIsTold(fixtures) // gives ConcentrationChecks its positive
	s.aBreakIsTold(fixtures) // gives ConcentrationBreaks its positive
	held := s.bardKeeps(fixtures, [2]string{"song", aSong("Song")})
	s.Require().Equal([]string{"Song"}, s.namesOn(held.bard))
	s.Require().Equal([]string{"Song"}, s.namesOn(held.hero))

	out := s.bites(fixtures, bardID, held.hero, held.bard, hitsAnyone, failsEverySave, passesEverySave)
	rolls := s.struckBy(out).FollowUps
	s.Require().Len(rolls, 1)
	s.rolled(rolls[0], bardID, abilities.CHA, failsEverySave+3, songDC)
	s.False(rolls[0].Save.Result.Success)
	s.Empty(s.namesOn(s.sheetOr(fixtures, out, bardID, held.bard)), "the song is gone from the keeper")
	s.Empty(s.namesOn(s.sheetOr(fixtures, out, heroID, held.hero)), "and from the receiver")
	s.Empty(out.ConcentrationChecks, "no check was told for a song")
	s.Empty(out.ConcentrationBreaks, "no break was told for a song")
}

// TEST 3b. A song a hit may break, passed: still held, no check told, the hit
// not refused.
func (s *GiveStatusTestSuite) TestAPassedSongSaveKeepsItAndIsNotToldAsConcentration() {
	fixtures := s.fixtures()
	s.aCheckIsTold(fixtures)
	held := s.bardKeeps(fixtures, [2]string{"song", aSong("Song")})
	keeperHolds, receiverHolds := s.recordsOn(held.bard), s.recordsOn(held.hero)
	s.Require().Len(keeperHolds, 1)
	s.Require().Len(receiverHolds, 1)

	out := s.bites(fixtures, bardID, held.hero, held.bard, hitsAnyone, passesEverySave, passesEverySave)
	rolls := s.struckBy(out).FollowUps
	s.Require().Len(rolls, 1)
	s.rolled(rolls[0], bardID, abilities.CHA, passesEverySave+3, songDC)
	s.True(rolls[0].Save.Result.Success)
	s.Equal(keeperHolds, s.recordsOn(s.sheetOr(fixtures, out, bardID, held.bard)), "the keeper still holds the exact record")
	s.Equal(receiverHolds, s.recordsOn(s.sheetOr(fixtures, out, heroID, held.hero)), "the receiver too")
	s.Empty(out.ConcentrationChecks, "a song's success is not a concentration check")
}

// TEST 4. She sings and concentrates: two rolls, each for its own status; the
// song's success is not told as a check on the blessing, the blessing's is.
func (s *GiveStatusTestSuite) TestASongAndABlessingAreEachRolledForTheirOwnStatus() {
	fixtures := s.fixtures()
	held := s.bardKeeps(fixtures,
		[2]string{"blessing", concentratesOn("Blessing", "constitution")}, [2]string{"song", aSong("Song")})
	s.Require().ElementsMatch([]string{"Blessing", "Song"}, s.namesOn(held.bard))

	out := s.bites(fixtures, bardID, held.hero, held.bard, hitsAnyone, passesEverySave, passesEverySave, passesEverySave)
	rolls := s.struckBy(out).FollowUps
	s.Require().Len(rolls, 2, "one roll for each status")
	var blessing, song *FollowUpOutcome
	for i := range rolls {
		switch rolls[i].Cause.Trigger {
		case dnd5eEvents.SaveTriggerConcentration:
			blessing = &rolls[i]
		case dnd5eEvents.SaveTriggerFeature:
			song = &rolls[i]
		}
	}
	s.Require().NotNil(blessing, "the blessing's roll")
	s.Require().NotNil(song, "the song's roll")
	s.rolled(*blessing, bardID, abilities.CON, passesEverySave+1, hitDC)
	s.rolled(*song, bardID, abilities.CHA, passesEverySave+3, songDC)

	s.Require().Len(out.ConcentrationChecks, 1, "only the blessing's roll is a concentration check")
	s.Equal("Blessing", out.ConcentrationChecks[0].Spell.Name)
	s.Equal(string(abilities.CON), out.ConcentrationChecks[0].Save.Ability)
	s.ElementsMatch([]string{"Blessing", "Song"}, s.namesOn(s.sheetOr(fixtures, out, bardID, held.bard)), "both are still kept")
}

// TEST 5a. A fear a hit may throw off, failed: still held, the hit not refused.
func (s *GiveStatusTestSuite) TestAFailedSaveAgainstAFearLeavesItHeld() {
	fixtures := s.fixtures()
	held := s.gives(fixtures, s.compiledAs("fear", aFear), bardID, fixtures.saver(14), fixtures.bard(1))
	holding := s.recordsOn(held.hero)
	s.Require().NotEmpty(holding)

	out := s.bites(fixtures, heroID, held.hero, held.bard, hitsAnyone, failsEverySave, passesEverySave)
	rolls := s.struckBy(out).FollowUps
	s.Require().Len(rolls, 1)
	s.rolled(rolls[0], heroID, abilities.WIS, failsEverySave+1, songDC)
	s.False(rolls[0].Save.Result.Success)
	s.Equal(holding, s.recordsOn(s.sheetOr(fixtures, out, heroID, held.hero)), "the fear is still held, exactly")
}

// TEST 5b. A fear a hit may throw off, passed: gone.
func (s *GiveStatusTestSuite) TestAPassedSaveAgainstAFearRemovesIt() {
	fixtures := s.fixtures()
	held := s.gives(fixtures, s.compiledAs("fear", aFear), bardID, fixtures.saver(14), fixtures.bard(1))
	s.Require().NotEmpty(s.recordsOn(held.hero))

	out := s.bites(fixtures, heroID, held.hero, held.bard, hitsAnyone, passesEverySave, passesEverySave)
	rolls := s.struckBy(out).FollowUps
	s.Require().Len(rolls, 1)
	s.rolled(rolls[0], heroID, abilities.WIS, passesEverySave+1, songDC)
	s.True(rolls[0].Save.Result.Success)
	s.Empty(s.recordsOn(s.sheetOr(fixtures, out, heroID, held.hero)), "the fear is gone")
}

func (s *GiveStatusTestSuite) TestFollowUpNamesSongEndedByFailedHitSave() {
	fixtures := s.fixtures()
	held := s.bardKeeps(fixtures, [2]string{"song", aSong("Song")})
	s.Require().Equal([]string{"Song"}, s.namesOn(held.bard))

	out := s.bites(fixtures, bardID, held.hero, held.bard, hitsAnyone, failsEverySave)
	rolls := s.struckBy(out).FollowUps
	s.Require().Len(rolls, 1)
	s.rolled(rolls[0], bardID, abilities.CHA, failsEverySave+3, songDC)
	s.Require().Less(rolls[0].Save.Result.Total, rolls[0].Save.Result.DC)
	s.Empty(s.namesOn(s.sheetOr(fixtures, out, bardID, held.bard)))
	s.Equal(encounter.SpellIdentity{Ref: "site:statuses:song", Name: "Song"}, rolls[0].Source)
}

func (s *GiveStatusTestSuite) TestFollowUpNamesSongKeptByPassedHitSave() {
	fixtures := s.fixtures()
	held := s.bardKeeps(fixtures, [2]string{"song", aSong("Song")})

	out := s.bites(fixtures, bardID, held.hero, held.bard, hitsAnyone, passesEverySave)
	rolls := s.struckBy(out).FollowUps
	s.Require().Len(rolls, 1)
	s.Require().True(rolls[0].Save.Result.Success)
	s.Equal([]string{"Song"}, s.namesOn(s.sheetOr(fixtures, out, bardID, held.bard)))
	s.Equal(encounter.SpellIdentity{Ref: "site:statuses:song", Name: "Song"}, rolls[0].Source)
}

func (s *GiveStatusTestSuite) TestFollowUpNamesTheSameHoldAsTheConcentrationCheck() {
	fixtures := s.fixtures()
	held := s.bardKeeps(fixtures, [2]string{"blessing", concentratesOn("Blessing", "constitution")})

	out := s.bites(fixtures, bardID, held.hero, held.bard, hitsAnyone, passesEverySave)
	rolls := s.struckBy(out).FollowUps
	s.Require().Len(rolls, 1)
	s.Require().Len(out.ConcentrationChecks, 1)
	s.Require().Equal(encounter.SpellIdentity{Ref: "site:statuses:blessing", Name: "Blessing"}, out.ConcentrationChecks[0].Spell)
	s.Equal(out.ConcentrationChecks[0].Spell, rolls[0].Source)
}

func (s *GiveStatusTestSuite) TestFollowUpNamesTheSameHoldAsTheConcentrationBreak() {
	fixtures := s.fixtures()
	held := s.bardKeeps(fixtures, [2]string{"blessing", concentratesOn("Blessing", "constitution")})

	out := s.bites(fixtures, bardID, held.hero, held.bard, hitsAnyone, failsEverySave)
	rolls := s.struckBy(out).FollowUps
	s.Require().Len(rolls, 1)
	s.Require().Len(out.ConcentrationBreaks, 1)
	s.Require().NotNil(out.ConcentrationBreaks[0].Save)
	s.Require().Equal(encounter.SpellIdentity{Ref: "site:statuses:blessing", Name: "Blessing"}, out.ConcentrationBreaks[0].Spell)
	s.Equal(out.ConcentrationBreaks[0].Spell, rolls[0].Source)
}

// TEST 6. A follow-up that names neither consequence is refused.
func (s *GiveStatusTestSuite) TestAHitsFollowUpWithNeitherConsequenceIsRefused() {
	fixtures := s.fixtures()
	bus := events.NewEventBus()
	source := cookRef()
	_, err := dnd5eEvents.DamageTakenTopic.On(bus).Subscribe(s.ctx,
		func(_ context.Context, event *dnd5eEvents.DamageTakenEvent) error {
			event.FollowUps = append(event.FollowUps, dnd5eEvents.FollowUp{
				SaverID: bardID, Ability: abilities.CHA, DC: songDC,
				Cause: dnd5eEvents.SaveCause{Trigger: dnd5eEvents.SaveTriggerFeature, EffectRef: &source},
			})
			return nil
		})
	s.Require().NoError(err)

	_, err = s.bitesOn(fixtures, bus, bardID, fixtures.saver(14), fixtures.bard(1), passesEverySave, passesEverySave)
	s.Require().ErrorIs(err, ErrBadAction)
	s.EqualError(err, `resolution: invalid action definition: a follow-up by "bard" names no owner for either answer to end`)
}
