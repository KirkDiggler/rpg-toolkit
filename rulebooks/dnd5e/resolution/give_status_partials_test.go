// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The statuses the partial claims of the giving gap list give, in the
// author's words.
const (
	// mendWords heals 2 as it is taken, is kept by its giver and starts
	// over at a second giving.
	mendWords = `{"name":"Mend","kept_by":"giver","changes":[{"advantage":"saves"}],` +
		`"when_given":[{"heal":2}],"maintenance":[{"ends_on":"rest"}],"again":"starts over"}`
	// marchWords is a starts-over status whose giving fades the screen,
	// shows words, passes rounds and brings the screen back.
	marchWords = `{"name":"March","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],` +
		`"when_given":["fade_out",{"words":"You march through the night."},{"rounds":5},"fade_in"],"again":"starts over"}`
	// keptCoffeeWords is coffee its giver keeps.
	keptCoffeeWords = `{"name":"Coffee","kept_by":"giver","changes":[{"advantage":"saves"}],` +
		`"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	// drunkHalvedWords is drunk whose rounds halve when coffee is given.
	drunkHalvedWords = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],` +
		`"maintenance":[{"ends_on":"rest"},{"rounds_halve_when_given":"coffee"}],"again":"refused"}`
)

// withPartials is the suite's site with every status the partial claims
// give compiled in: fed, kept-blessing, mend, a starts-over fed (refed),
// march, snack, vigil, kept coffee, and drunk given for 8 rounds.
func (s *GiveStatusStatusesTestSuite) withPartials() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	for id, words := range map[string]string{
		"fed": fedWords, "kept-blessing": keptWords, "mend": mendWords, "march": marchWords,
		"snack": emptyWords, "vigil": vigilWords, "coffee": keptCoffeeWords,
		"refed": `{"name":"Refed","changes":[{"advantage":"saves"}],"when_given":[{"heal":2}],"maintenance":[{"ends_on":"rest"}],"again":"starts over"}`,
	} {
		maps.Copy(site, s.compiled(id, words))
	}
	drunk, err := status.CompileStatus(&status.CompileInput{ID: "drunk", Status: json.RawMessage(drunkHalvedWords), Until: &status.Until{Rounds: 8}})
	s.Require().NoError(err)
	maps.Copy(site, drunk.Statuses)
	game, err := shapesGame(site, nil)
	s.Require().NoError(err)
	s.scenes.game = game
}

// count is how many records of id member holds after out over cast.
func count(cast []Participant, out *Output, member, id string) int {
	n := 0
	for _, d := range heldOn(cast, out, member) {
		if d.ID == id {
			n++
		}
	}
	return n
}

// Gap 12: a kept healing status that starts over, given again to the same
// receiver at 8 of her 10, answers StartedOver, heals her back to full,
// and leaves her one holding under the same link.
func (s *GiveStatusStatusesTestSuite) TestAKeptHealingStatusGivenAgainStartsOverAndHeals() {
	s.withPartials()
	party := s.party(nil)
	first, err := s.give(GiveStatusInput{Member: heroID, StatusID: "mend", ApplicationID: "mend-1"}, party...)
	s.Require().NoError(err)

	again := s.partyAfter(first.Resolved)
	hero := again[0].Character
	hero.HitPoints = hero.MaxHitPoints - 2
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "mend", ApplicationID: "mend-1"}, again...)
	s.Require().NoError(err)
	s.True(out.StartedOver)
	s.True(out.AlreadyHeld, "a start over is said with AlreadyHeld")
	s.Require().Len(out.WhenGiven, 1)
	s.Equal(2, out.WhenGiven[0].Applied)
	s.Equal(hero.MaxHitPoints-2, out.WhenGiven[0].HitPointsBefore)
	s.Equal(hero.MaxHitPoints, out.WhenGiven[0].HitPointsAfter)
	s.Equal(1, count(again, out.Resolved, heroID, "mend"), "one holding")
	s.Equal("mend-1", links(heldOn(again, out.Resolved, heroID))["mend"], "under the same link")
}

// Gap 13: a starts-over status given again to its holder lists the
// caller's acts again, in the order written, each the caller's to carry
// out.
func (s *GiveStatusStatusesTestSuite) TestAStartedOverGivingListsTheCallersActsAgainInOrder() {
	s.withPartials()
	first, err := s.give(GiveStatusInput{Member: heroID, StatusID: "march", ApplicationID: "march-1"}, s.party(nil)...)
	s.Require().NoError(err)
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "march", ApplicationID: "march-1"}, s.partyAfter(first.Resolved)...)
	s.Require().NoError(err)
	s.True(out.StartedOver)
	kinds := make([]status.WhenGivenKind, 0, len(out.WhenGiven))
	for _, done := range out.WhenGiven {
		kinds = append(kinds, done.Kind)
		s.True(done.ForCaller, "%s is the caller's", done.Kind)
	}
	s.Equal([]status.WhenGivenKind{status.WhenGivenFadeOut, status.WhenGivenWords, status.WhenGivenRounds, status.WhenGivenFadeIn}, kinds)
	s.Equal("You march through the night.", out.WhenGiven[1].Text)
	s.Equal(5, out.WhenGiven[2].Amount)
}

// Gap 14: a starts-over healing status given again to a holder who has
// since died is refused whole, with the sentence a first giving gets.
func (s *GiveStatusStatusesTestSuite) TestAStartedOverHealingStatusIsRefusedForADeadHolder() {
	s.withPartials()
	first, err := s.give(GiveStatusInput{Member: heroID, StatusID: "refed", ApplicationID: "refed-1"}, s.party(nil)...)
	s.Require().NoError(err)
	party := s.partyAfter(first.Resolved)
	party[0].Character.HitPoints = 0
	party[0].Character.DeathSaveState = &saves.DeathSaveState{Dead: true, Failures: 3}
	before := slices.Clone(party[0].Character.Statuses)
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "refed", ApplicationID: "refed-1"}, party...)
	s.Require().ErrorIs(err, ErrBadAction)
	s.ErrorContains(err, `give status "refed" to "hero": resolution: invalid action definition: target cannot receive healing`)
	s.Nil(out)
	s.Equal(before, party[0].Character.Statuses, "she still holds the first giving")
}

// Gap 15: a healing status heals as ordinary healing does — a dying
// character is brought to 2 with her death-save failures cleared, a
// monster gains 2, and the heal stops at the maximum.
func (s *GiveStatusStatusesTestSuite) TestAHealingStatusHealsAsOrdinaryHealingDoes() {
	s.withPartials()
	party := s.party(nil)
	party[0].Character.HitPoints = 0
	party[0].Character.DeathSaveState = &saves.DeathSaveState{Failures: 1}
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1"}, party...)
	s.Require().NoError(err)
	s.Require().Len(out.WhenGiven, 1)
	s.Equal(2, out.WhenGiven[0].Applied)
	hero := dirty(out.Resolved, heroID)
	s.Require().NotNil(hero)
	s.Equal(2, hero.HitPoints)
	if hero.DeathSaveState != nil {
		s.Zero(hero.DeathSaveState.Failures, "healing clears the failures")
	}

	fixtures := &ContestDamageTestSuite{}
	fixtures.SetT(s.T())
	for name, tc := range map[string]struct{ below, applied int }{
		"wounded": {5, 2}, "one short": {1, 1}, "at full": {0, 0},
	} {
		s.Run(name, func() {
			wolf := fixtures.wolfData()
			wolf.HitPoints = wolf.MaxHitPoints - tc.below
			want := wolf.HitPoints + tc.applied
			out, err := s.give(GiveStatusInput{Member: wolfID, StatusID: "fed", ApplicationID: "fed-w"}, append(s.party(nil), Participant{Monster: wolf})...)
			s.Require().NoError(err)
			s.Require().Len(out.WhenGiven, 1)
			s.Equal(tc.applied, out.WhenGiven[0].Applied)
			s.Equal(want, out.WhenGiven[0].HitPointsAfter)
			for _, m := range out.Resolved.DirtyMonsters {
				if m.ID == wolfID {
					s.Equal(want, m.HitPoints)
				}
			}
		})
	}
}

// Gap 16: a kept giving from a giver with no sheet is refused in both
// receiver forms with ErrNoStatusKeeperSheet; a duplicate receiver or an
// unhealable receiver is a bad action, not a missing keeper.
func (s *GiveStatusStatusesTestSuite) TestTheKeptGivingRefusalsAreTold() {
	s.withPartials()
	_, err := s.give(GiveStatusInput{Members: []string{heroID, allyID}, StatusID: "kept-blessing", ApplicationID: "kb-1", SourceID: "nobody"}, s.party(nil)...)
	s.Require().ErrorIs(err, ErrNoStatusKeeperSheet)
	s.Require().ErrorIs(err, ErrBadAction)

	_, err = s.give(GiveStatusInput{Members: []string{heroID, heroID}, StatusID: "kept-blessing", ApplicationID: "kb-1"}, s.party(nil)...)
	s.Require().ErrorIs(err, ErrBadAction)
	s.NotErrorIs(err, ErrNoStatusKeeperSheet)

	party := s.party(nil)
	party[0].Character.HitPoints = 0
	party[0].Character.DeathSaveState = &saves.DeathSaveState{Dead: true, Failures: 3}
	_, err = s.give(GiveStatusInput{Member: heroID, StatusID: "mend", ApplicationID: "mend-1"}, party...)
	s.Require().ErrorIs(err, ErrBadAction)
	s.NotErrorIs(err, ErrNoStatusKeeperSheet)
}

// Gap 17: the cleric keeps vigil on the hero and the ally by
// concentrating; a blow that breaks her concentration ends both
// receivers' vigil, each told once, and her own record is never told.
func (s *GiveStatusStatusesTestSuite) TestABrokenKeepersConcentrationEndsEachReceiverOnce() {
	s.withPartials()
	given, err := s.give(GiveStatusInput{Members: []string{heroID, allyID}, StatusID: "vigil", ApplicationID: "vigil-1"}, s.party(nil)...)
	s.Require().NoError(err)

	roller := &facesRoller{faces: []int{18, 1, 3, 1, 1, 1}}
	out, err := s.scenes.resolveWith(NewStrike(&StrikeInput{
		AttackerID: heroID, TargetID: courierClericID, Definition: dagger(), Chooser: takeEveryOffer{}, Roller: roller,
	}), roller, s.party(given.Resolved)...)
	s.Require().NoError(err)
	s.Require().Len(out.ConcentrationBreaks, 1)
	s.Equal(encounter.MemberID(courierClericID), out.ConcentrationBreaks[0].Caster)

	vigil := status.RefOf("vigil").String()
	told := map[string]int{}
	for _, e := range out.Ended {
		s.NotEqual(status.RefOf("vigil"+status.KeptSuffix).String(), e.Address.ConditionRef, "the record is bookkeeping")
		if e.Address.ConditionRef == vigil {
			told[string(e.Address.MemberID)]++
		}
	}
	for _, e := range out.ConcentrationBreaks[0].Removed {
		s.NotEqual(status.RefOf("vigil"+status.KeptSuffix).String(), e.Address.ConditionRef, "the record is bookkeeping")
		if e.Address.ConditionRef == vigil {
			told[string(e.Address.MemberID)]++
		}
	}
	s.Equal(map[string]int{heroID: 1, allyID: 1}, told, "each receiver told once, across the break and Ended")
	s.NotContains(links(statusesOf(out, heroID)), "vigil")
	s.NotContains(links(statusesOf(out, allyID)), "vigil")
}

// Gap 18: with a kept vigil standing on the hero and the ally, a giving
// naming the hero twice is refused and nothing moves; a kept healing
// status given to the hero and a downed wolf is refused whole.
func (s *GiveStatusStatusesTestSuite) TestAGroupGivingWithABadReceiverMovesNothing() {
	s.withPartials()
	given, err := s.give(GiveStatusInput{Members: []string{heroID, allyID}, StatusID: "vigil", ApplicationID: "vigil-1"}, s.party(nil)...)
	s.Require().NoError(err)
	party := s.partyAfter(given.Resolved)
	before := make([][]status.Data, len(party))
	for i, p := range party {
		before[i] = slices.Clone(p.Character.Statuses)
	}
	out, err := s.give(GiveStatusInput{Members: []string{heroID, heroID}, StatusID: "vigil", ApplicationID: "vigil-1"}, party...)
	s.Require().ErrorIs(err, ErrBadAction)
	s.Nil(out)
	for i, p := range party {
		s.Equal(before[i], p.Character.Statuses, "%s is unchanged", p.Character.ID)
	}

	fixtures := &ContestDamageTestSuite{}
	fixtures.SetT(s.T())
	down := fixtures.wolfData()
	down.HitPoints = 0
	cast := append(s.party(nil), Participant{Monster: down})
	out, err = s.give(GiveStatusInput{Members: []string{heroID, wolfID}, StatusID: "mend", ApplicationID: "mend-1"}, cast...)
	s.Require().ErrorIs(err, ErrBadAction)
	s.Nil(out)
	s.Empty(cast[0].Character.Statuses, "nothing written for the hero")
	s.Empty(down.Statuses)
}

// Gap 19: the cleric giving her kept blessing to herself holds the
// blessing and its record under the giving's link; a repeat is already
// held and makes no second record.
func (s *GiveStatusStatusesTestSuite) TestAKeeperGivingToHerselfHoldsBothRecordsOnce() {
	s.withPartials()
	party := s.party(nil)
	out, err := s.give(GiveStatusInput{Member: courierClericID, StatusID: "kept-blessing", ApplicationID: "kb-1"}, party...)
	s.Require().NoError(err)
	held := links(heldOn(party, out.Resolved, courierClericID))
	s.Equal("kb-1", held["kept-blessing"])
	s.Equal("kb-1", held["kept-blessing"+status.KeptSuffix])

	again := s.partyAfter(out.Resolved)
	repeat, err := s.give(GiveStatusInput{Member: courierClericID, StatusID: "kept-blessing", ApplicationID: "kb-1"}, again...)
	s.Require().NoError(err)
	s.True(repeat.AlreadyHeld)
	s.Equal(1, count(again, repeat.Resolved, courierClericID, "kept-blessing"))
	s.Equal(1, count(again, repeat.Resolved, courierClericID, "kept-blessing"+status.KeptSuffix), "no second record")
}

// Gap 21: drunk halves its rounds when coffee is given. A kept coffee
// given to the hero and the ally halves each one's count once, and the
// cleric's record of the giving halves nothing; given again while it
// stands, it halves nothing more.
func (s *GiveStatusStatusesTestSuite) TestAKeptCoffeeHalvesEachReceiversCountOnce() {
	s.withPartials()
	hero, err := s.give(GiveStatusInput{Member: heroID, StatusID: "drunk", ApplicationID: "drunk-h"}, s.party(nil)...)
	s.Require().NoError(err)
	ally, err := s.give(GiveStatusInput{Member: allyID, StatusID: "drunk", ApplicationID: "drunk-a"}, s.partyAfter(hero.Resolved)...)
	s.Require().NoError(err)
	party := s.partyAfter(hero.Resolved, ally.Resolved)

	cup, err := s.give(GiveStatusInput{Members: []string{heroID, allyID}, StatusID: "coffee", ApplicationID: "cup-1"}, party...)
	s.Require().NoError(err)
	halved := map[string]int{}
	for _, change := range cup.Resolved.StatusRoundCountChanges {
		s.NotEqual(courierClericID, change.Member, "the record halves nothing: %+v", change)
		if change.Numerator == 1 && change.Denominator == 2 {
			halved[change.Member]++
		}
	}
	s.Equal(map[string]int{heroID: 1, allyID: 1}, halved, "%+v", cup.Resolved.StatusRoundCountChanges)

	again, err := s.give(GiveStatusInput{Members: []string{heroID, allyID}, StatusID: "coffee", ApplicationID: "cup-1"}, s.partyAfter(hero.Resolved, ally.Resolved, cup.Resolved)...)
	s.Require().NoError(err)
	s.Require().Len(again.Receivers, 2)
	for _, answer := range again.Receivers {
		s.True(answer.AlreadyHeld, "%s already holds it", answer.Member)
	}
	s.Empty(again.Resolved.StatusRoundCountChanges, "a standing coffee halves nothing more")
}

// Gap 24: fed given again under its link to its holder is already held:
// it imposes nothing, writes nothing back for her, and she holds it once.
func (s *GiveStatusStatusesTestSuite) TestAnIgnoredRepeatWritesNothing() {
	s.withPartials()
	first, err := s.give(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1"}, s.party(nil)...)
	s.Require().NoError(err)
	party := s.partyAfter(first.Resolved)
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1"}, party...)
	s.Require().NoError(err)
	s.True(out.AlreadyHeld)
	s.Empty(out.Effects)
	s.Nil(dirty(out.Resolved, heroID), "nothing written back for her")
	s.Equal(1, count(party, out.Resolved, heroID, "fed"))
}

// Gap 26: a status that holds nothing and heals 2 is given afresh each
// time — never already held — healing 2 each time, and refused for a dead
// hero.
func (s *GiveStatusStatusesTestSuite) TestAStatusThatHoldsNothingHealsEachTime() {
	s.withPartials()
	party := s.party(nil)
	party[0].Character.HitPoints = 10
	party[0].Character.MaxHitPoints = 20
	first, err := s.give(GiveStatusInput{Member: heroID, StatusID: "snack", ApplicationID: "snack-1"}, party...)
	s.Require().NoError(err)
	s.False(first.AlreadyHeld)
	s.Require().Len(first.WhenGiven, 1)
	s.Equal([3]int{2, 10, 12}, [3]int{first.WhenGiven[0].Applied, first.WhenGiven[0].HitPointsBefore, first.WhenGiven[0].HitPointsAfter})

	second, err := s.give(GiveStatusInput{Member: heroID, StatusID: "snack", ApplicationID: "snack-1"}, s.partyAfter(first.Resolved)...)
	s.Require().NoError(err)
	s.False(second.AlreadyHeld)
	s.Require().Len(second.WhenGiven, 1)
	s.Equal([3]int{2, 12, 14}, [3]int{second.WhenGiven[0].Applied, second.WhenGiven[0].HitPointsBefore, second.WhenGiven[0].HitPointsAfter})

	dead := s.party(nil)
	dead[0].Character.HitPoints = 0
	dead[0].Character.DeathSaveState = &saves.DeathSaveState{Dead: true, Failures: 3}
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "snack", ApplicationID: "snack-1"}, dead...)
	s.Require().ErrorIs(err, ErrBadAction)
	s.Nil(out)
}
