// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// resumeBoundary resumes out's pause with answer and roller over cast.
func (s *BoundaryStatusesTestSuite) resumeBoundary(out *Output, answer Answer, roller *sequenceRoller, cast ...Participant) *Output {
	s.Require().NotNil(out.Posed)
	m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: answer, Roller: roller})
	s.Require().NoError(err)
	resumed, err := s.scenes.resolve(m, cast...)
	s.Require().NoError(err)
	return resumed
}

// announced is out's boundary outcome's count of crossings published.
func (s *BoundaryStatusesTestSuite) announced(out *Output) int {
	b, ok := out.Outcome.(BoundaryOutcome)
	s.Require().True(ok, "a boundary's outcome, paused or done: %T", out.Outcome)
	return b.Announced
}

// TestAnOfferAtATurnEndPausesAndResumes: the hero holds arrived and
// otherwatch, the ally turnoffer and arrived. The hero is relocated, the
// ally ends its turn, and the ally's fight starts; nobody chooses. The
// boundary pauses at the turn end's offer: the relocation was heard
// ("arrived"), the hero (after the ally in cast order) has not yet heard
// the turn end, and the two crossings up to the pause are told, nothing
// passed over. Resumed over the paused output's sheets, the relocation is
// not heard again; the hero hears the ally's turn end ("watched") and the
// ally its fight start ("fight"), the one crossing the resume publishes.
func (s *BoundaryStatusesTestSuite) TestAnOfferAtATurnEndPausesAndResumes() {
	hero := []status.Data{{ID: "arrived"}, {ID: "otherwatch"}}
	ally := []status.Data{{ID: "turnoffer"}, {ID: "arrived"}}
	cast := func(hero, ally []status.Data) []Participant {
		return []Participant{s.scenes.member(heroID, hero...), s.scenes.member(allyID, ally...)}
	}
	crossed := []encounter.Boundary{turn(relocated, heroID), turn(encounter.TurnEnded, allyID), turn(combatStarted, allyID)}
	out, err := s.cross(&BoundaryInput{Crossed: crossed}, cast(hero, ally)...)
	s.Require().NoError(err, "the turn end is not refused")
	s.Require().NotNil(out.Posed, "the turn end paused at the offer")
	s.Equal(PauseStatusOffer, out.Posed.Kind)
	s.Equal(allyID, out.Posed.Ask.Audience)
	s.Equal(*status.RefOf("turnoffer"), out.Posed.Ask.Offer.Ref)
	s.Empty(out.Passed, "nothing is passed over")
	s.Equal([]string{"arrived"}, words(out))
	s.Equal(2, s.announced(out))

	for _, answer := range []Answer{Take(""), Decline()} {
		resumed := s.resumeBoundary(out, answer, &sequenceRoller{}, cast(heldOr(out, heroID, hero), heldOr(out, allyID, ally))...)
		s.Require().Nil(resumed.Posed, "the boundary completes")
		s.Empty(resumed.Passed)
		s.Equal([]string{"watched", "fight"}, words(resumed), "the rest is heard, the relocation not again")
		s.Equal(1, s.announced(resumed))
	}
}

// TestAResistedTurnEndSavePausesAndResumes: the hero holds failsaver (a
// Constitution save at her turn end, ending it on a failure) and a
// Resistance die; nobody chooses. The save rolls a 1 and pauses at
// Resistance's offer, the ask showing the die; nothing has ended. Taken,
// the d4 joins (still short of 10) and is spent; declined, it is kept;
// either way the save fails and failsaver ends, told on the resume.
func (s *BoundaryStatusesTestSuite) TestAResistedTurnEndSavePausesAndResumes() {
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, heroID)},
		Roller: &sequenceRoller{singles: []int{1}}},
		s.scenes.member(heroID, status.Data{ID: "failsaver"}, status.Data{ID: "resistance"}))
	s.Require().NoError(err, "a turn end is never refused because two statuses meet")
	s.Require().NotNil(out.Posed)
	s.Equal(*status.RefOf("resistance"), out.Posed.Ask.Offer.Ref)
	s.Equal(1, out.Posed.Ask.Roll, "the ask shows the save's die")
	s.Empty(out.Passed)
	s.Empty(boundaryEnded(out), "nothing ends before the answer")

	for _, tc := range []struct {
		answer Answer
		d4     []int
		kept   bool
	}{{Take(""), []int{3}, false}, {Decline(), nil, true}} {
		roller := &sequenceRoller{pair: tc.d4}
		resumed := s.resumeBoundary(out, tc.answer, roller, s.scenes.member(heroID, heldOr(out, heroID, nil)...))
		s.Require().Nil(resumed.Posed)
		s.Empty(roller.pair, "the d4 is rolled only when taken")
		ended := [][3]string{{heroID, ref("failsaver"), "rule"}}
		if tc.kept {
			s.Contains(held(resumed, heroID), "resistance", "declined, the die is kept")
		} else {
			s.NotContains(held(resumed, heroID), "resistance", "taken, the die is spent")
			ended = append([][3]string{{heroID, ref("resistance"), "emptied"}}, ended...)
		}
		s.Equal(ended, boundaryEnded(resumed), "the save fails")
	}
}

// TestAnOfferOnALapsePausesAndResumes: the hero holds lapseoffer and
// lapsing under one link; its "spell" count lapses and nobody chooses.
// lapseoffer hears first and pauses the boundary: lapsing has not heard
// and still holds. Resumed, lapsing hears the lapse and ends, expired;
// lapseoffer does not hear it again.
func (s *BoundaryStatusesTestSuite) TestAnOfferOnALapsePausesAndResumes() {
	held := []status.Data{{ID: "lapseoffer", Link: "spell-1"}, {ID: "lapsing", Link: "spell-1"}}
	out, err := s.cross(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "spell-1", CountName: "spell"}}},
		s.scenes.member(heroID, held...))
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the lapse paused at the offer")
	s.Equal(*status.RefOf("lapseoffer"), out.Posed.Ask.Offer.Ref)
	s.Empty(boundaryEnded(out))
	s.Equal(0, s.announced(out))

	resumed := s.resumeBoundary(out, Decline(), &sequenceRoller{}, s.scenes.member(heroID, heldOr(out, heroID, held)...))
	s.Require().Nil(resumed.Posed, "lapseoffer is not asked again")
	s.Equal([][3]string{{heroID, ref("lapsing"), "expired"}}, boundaryEnded(resumed))
}

// TestAFrozenBoundaryNamingNoPartIsRefused: a frozen boundary whose place
// names a part its crossing does not raise, or a crossing it does not
// have, is refused on resume.
func (s *BoundaryStatusesTestSuite) TestAFrozenBoundaryNamingNoPartIsRefused() {
	for _, at := range []boundaryAt{
		{Crossing: 0, Part: partOccupant},
		{Crossing: 0, Part: partLapse},
		{Crossing: 1, Part: partTurn},
		{Crossing: 2, Part: partLapse},
		{Crossing: -1, Part: partTurn},
	} {
		raw, err := writeFrozen(machineBoundaryStatus, PauseStatusOffer, frozenBoundary{
			Crossed: []encounter.Boundary{turn(encounter.TurnEnded, heroID)}, At: at, Courier: &frozenCourier{},
			Lapses: []Lapse{{Member: heroID, ApplicationID: "spell-1"}},
		})
		s.Require().NoError(err)
		_, err = Resume(&ResumeInput{Pause: Pause{Kind: PauseStatusOffer, Frozen: raw}, Answer: Decline(), Roller: &sequenceRoller{}})
		s.ErrorIs(err, ErrBadFrozen, "%+v", at)
	}
	raw, err := writeFrozen(machineBoundaryStatus, PauseStatusOffer, frozenBoundary{
		Crossed: []encounter.Boundary{turn(encounter.TurnEnded, heroID)}, At: boundaryAt{Part: partTurn},
	})
	s.Require().NoError(err)
	_, err = Resume(&ResumeInput{Pause: Pause{Kind: PauseStatusOffer, Frozen: raw}, Answer: Decline(), Roller: &sequenceRoller{}})
	s.ErrorIs(err, ErrBadFrozen, "no courier")
}

// heldOr is what out wrote back for id, or before when it wrote nothing:
// its statuses as they stand at the pause, which the host lands before it
// resumes.
func heldOr(out *Output, id string, before []status.Data) []status.Data {
	for _, ch := range out.DirtyCharacters {
		if ch.ID == id {
			return ch.Statuses
		}
	}
	return before
}

// TestAnOfferOnACastsDamagePausesAndResumes: Toll the Dead's damage lands
// on the hero, who holds flinch (an offer on hurt); nobody chooses. The
// cast pauses at the offer, the damage landed on her sheet and nothing
// passed over. Resumed over the paused output's sheets, the cast finishes
// with the damage it dealt told once, and her hit points do not move again.
func (s *CastStatusTestSuite) TestAnOfferOnACastsDamagePausesAndResumes() {
	s.scenes.game = s.scenes.gameOf(strings.Replace(castStatusSite, `"marker":`,
		`"flinch": {"again": "replace", "effects": [{"on": ["hurt"], "do": [{"kind": "offer", "to": "holder", "for": "flinch"}]}]},
  "marker":`, 1))
	party := s.party(nil)
	party[0] = s.scenes.member(heroID, status.Data{ID: "flinch"})
	roller := facedRoller{d20: 2, other: 3}
	out, err := s.castIn(spells.TollTheDead, "", []string{heroID}, "", roller, party...)
	s.Require().NoError(err, "a cast is never refused because an offer met its damage")
	s.Require().NotNil(out.Posed, "the hurt's offer pauses the cast")
	s.Equal(PausePostHit, out.Posed.Kind)
	s.Equal(heroID, out.Posed.Ask.Audience)
	s.Equal(*status.RefOf("flinch"), out.Posed.Ask.Offer.Ref)
	s.Empty(out.Passed)
	before := s.scenes.member(heroID).Character.HitPoints
	hurt := hitPointsOf(out, heroID)
	s.Less(hurt, before, "the damage landed before the pause")
	h, err := readFrozen(out.Posed.Frozen)
	s.Require().NoError(err)
	var f frozenCastStatus
	s.Require().NoError(decodeState(h, &f))
	s.Equal(castPhaseHurt, f.Phase)
	for _, tamper := range []func(*frozenCastStatus){
		func(f *frozenCastStatus) { f.Hurt = nil },
		func(f *frozenCastStatus) { f.Hurt.TargetID = allyID },
	} {
		bad := f
		hurtCopy := *f.Hurt
		bad.Hurt = &hurtCopy
		tamper(&bad)
		raw, err := writeFrozen(machineCastStatus, PauseStatusOffer, bad)
		s.Require().NoError(err)
		posed := *out.Posed
		posed.Frozen = raw
		_, err = Resume(&ResumeInput{Pause: posed, Answer: Decline(), Roller: roller})
		s.ErrorIs(err, ErrBadFrozen, "a hurt frozen with no outcome, or another target's, is refused")
	}

	m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Decline(), Roller: roller})
	s.Require().NoError(err)
	resumed := s.party(out)
	resumed[0].Character.HitPoints = hurt
	done, err := s.scenes.resolveWith(m, roller, resumed...)
	s.Require().NoError(err)
	s.Require().Nil(done.Posed)
	s.Empty(done.Passed)
	outcome, ok := done.Outcome.(CastOutcome)
	s.Require().True(ok)
	s.Require().Len(outcome.Targets, 1)
	s.Require().NotEmpty(outcome.Targets[0].Applied)
	dealt := outcome.Targets[0].Applied[0]
	s.Equal(ImposedDamage, dealt.Kind)
	s.Equal(before-hurt, dealt.Amount, "the damage is told once, as it landed")
	if hp := hitPointsOf(done, heroID); hp >= 0 {
		s.Equal(hurt, hp, "her hit points do not move again")
	}
}

// TestAConcentrationSaveOnACastsDamagePausesAndResumes: the cleric keeps
// Bless up and holds a Resistance die; the hero's Toll the Dead targets him
// and nobody chooses. His Wisdom save against the spell pauses first, at
// Resistance's offer; declined, the spell's damage hurts him and his
// concentration save, asked on the hurt, pauses the cast again, frozen at
// the hurt, the damage landed. Taken, the die is spent; declined, it is
// kept; the save fails either way (2, and 3 more with the die, against 10)
// and Bless ends on the resume.
func (s *CastStatusTestSuite) TestAConcentrationSaveOnACastsDamagePausesAndResumes() {
	bless, err := s.castIn(spells.Bless, "bless-1", []string{heroID}, "", facedRoller{d20: 2, other: 1}, s.party(nil)...)
	s.Require().NoError(err)
	s.Require().Contains(links(statusesOf(bless, courierClericID)), status.ConcentratingID)
	cleric := append(statusesOf(bless, courierClericID), status.Data{ID: "resistance"})
	party := func(out *Output) []Participant {
		p := s.party(bless)
		p[0] = caster(p[0]) // the hero casts Toll the Dead, in its turn
		p[2] = caster(s.scenes.member(courierClericID, cleric...))
		if out != nil {
			p[2] = caster(s.scenes.member(courierClericID, heldOr(out, courierClericID, cleric)...))
			if hp := hitPointsOf(out, courierClericID); hp >= 0 {
				p[2].Character.HitPoints = hp
			}
		}
		return p
	}
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.TollTheDead, SpellSaveDC: castStatusDC})
	roller := facedRoller{d20: 2, other: 3}
	machine, err := NewAction(&ActionInput{Definition: *d, AttackerID: heroID, TargetIDs: []string{courierClericID}, Roller: roller})
	s.Require().NoError(err)
	saving, err := s.scenes.resolveWith(machine, roller, party(nil)...)
	s.Require().NoError(err)
	s.Require().NotNil(saving.Posed, "the spell's save pauses first")
	before := s.scenes.member(courierClericID).Character.HitPoints

	m, err := Resume(&ResumeInput{Pause: *saving.Posed, Answer: Decline(), Roller: roller})
	s.Require().NoError(err)
	out, err := s.scenes.resolveWith(m, roller, party(saving)...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the concentration save's offer pauses the cast")
	s.Equal(courierClericID, out.Posed.Ask.Audience)
	s.Equal(*status.RefOf("resistance"), out.Posed.Ask.Offer.Ref)
	s.Equal(2, out.Posed.Ask.Roll, "the ask shows the save's die")
	s.Empty(out.Passed)
	s.Less(hitPointsOf(out, courierClericID), before, "the damage landed before the pause")
	s.Contains(links(heldOr(out, courierClericID, cleric)), status.ConcentratingID, "nothing ends before the answer")
	h, err := readFrozen(out.Posed.Frozen)
	s.Require().NoError(err)
	var f frozenCastStatus
	s.Require().NoError(decodeState(h, &f))
	s.Equal(castPhaseHurt, f.Phase)

	for _, tc := range []struct {
		answer Answer
		kept   bool
	}{{Take(""), false}, {Decline(), true}} {
		m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: tc.answer, Roller: roller})
		s.Require().NoError(err)
		done, err := s.scenes.resolveWith(m, roller, party(out)...)
		s.Require().NoError(err)
		s.Require().Nil(done.Posed)
		held := links(heldOr(done, courierClericID, nil))
		s.NotContains(held, status.ConcentratingID, "the save fails and Bless ends")
		if tc.kept {
			s.Contains(held, "resistance", "declined, the die is kept")
		} else {
			s.NotContains(held, "resistance", "taken, the die is spent")
		}
	}
}

// TestATurnEndOfferThatCostsAReactionIsPaidOnTheResume: the hero, her
// reaction unspent, holds reactoffer; her turn end pauses at its offer,
// priced at her reaction and nothing paid. Taken on the resume, the
// reaction is paid at the door; declined, it is kept.
func (s *BoundaryStatusesTestSuite) TestATurnEndOfferThatCostsAReactionIsPaidOnTheResume() {
	hero := func(held []status.Data) Participant {
		p := s.scenes.member(heroID, held...)
		p.Character.ActionEconomy = &character.ActionEconomyData{TurnNumber: 1, ReactionsRemaining: 1}
		return p
	}
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, heroID)}},
		hero([]status.Data{{ID: "reactoffer"}}))
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed)
	s.Require().NotNil(out.Posed.Cost, "the offer is priced at the turn")
	s.Equal(heroID, out.Posed.Cost.PayerID)

	for _, tc := range []struct {
		answer Answer
		left   int
	}{{Take(""), 0}, {Decline(), 1}} {
		resumed := s.resumeBoundary(out, tc.answer, &sequenceRoller{}, hero(heldOr(out, heroID, []status.Data{{ID: "reactoffer"}})))
		s.Require().Nil(resumed.Posed)
		left := 1
		for _, ch := range resumed.DirtyCharacters {
			if ch.ID == heroID && ch.ActionEconomy != nil {
				left = ch.ActionEconomy.ReactionsRemaining
			}
		}
		s.Equal(tc.left, left)
	}
}

// TestAnOfferOnAHalvedDamagePausesAndLandsNothingMore: Thunderwave's
// damage, halved by the hero's made save, hurts her, and she holds flinch;
// nobody chooses. The cast pauses at the hurt; resumed, the made save
// still lands only the half damage, never the push a failed save lands.
func (s *CastStatusTestSuite) TestAnOfferOnAHalvedDamagePausesAndLandsNothingMore() {
	s.scenes.game = s.scenes.gameOf(strings.Replace(castStatusSite, `"marker":`,
		`"flinch": {"again": "replace", "effects": [{"on": ["hurt"], "do": [{"kind": "offer", "to": "holder", "for": "flinch"}]}]},
  "marker":`, 1))
	party := s.party(nil)
	party[0] = s.scenes.member(heroID, status.Data{ID: "flinch"})
	roller := facedRoller{d20: 20, other: 3}
	out, err := s.area(spells.Thunderwave, []string{heroID}, roller, party...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the hurt's offer pauses the cast")

	m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Decline(), Roller: roller})
	s.Require().NoError(err)
	resumed := s.party(out)
	resumed[0] = s.scenes.member(heroID, heldOr(out, heroID, []status.Data{{ID: "flinch"}})...)
	done, err := s.scenes.resolveWith(m, roller, resumed...)
	s.Require().NoError(err)
	s.Require().Nil(done.Posed)
	made := s.castOf(done).Targets[0]
	s.True(made.Save.Succeeded)
	s.Equal([]ImposedEffectKind{ImposedDamage}, kinds(made.Applied), "half the damage and no push")
	s.Equal(3, made.Applied[0].Amount)
}

// TestAFortitudeSaveOnACastsDamagePausesAndResumes: the hero, on 3 hit
// points, holds undead fortitude and a Resistance die; Toll the Dead (her
// Wisdom save on 2 fails; its 3 drops her) reaches her and nobody chooses.
// Her die is offered first on the Wisdom save and declined there; then the
// fortitude save (DC 8) rolls 2 (6) inside the dropped-to-zero hearing:
// the cast pauses on the die with the blow pending, nothing of it landed
// and nothing passed over. Taken, the die's 3 makes the save and she is
// left at 1; declined, she drops to 0. Either way the cast's damage is told
// once.
func (s *CastStatusTestSuite) TestAFortitudeSaveOnACastsDamagePausesAndResumes() {
	party := func() []Participant {
		p := s.party(nil)
		p[0] = s.scenes.member(heroID, status.Data{ID: "undead_fortitude"}, status.Data{ID: "resistance"})
		p[0].Character.HitPoints = 3
		return p
	}
	roller := facedRoller{d20: 2, other: 3}
	for _, tc := range []struct {
		name   string
		answer Answer
		hp     int
	}{
		{"taken, left at 1", Take(""), 1},
		{"declined, dropped", Decline(), 0},
	} {
		s.Run(tc.name, func() {
			out, err := s.castIn(spells.TollTheDead, "", []string{heroID}, "", roller, party()...)
			s.Require().NoError(err)
			s.Require().NotNil(out.Posed, "the Wisdom save pauses on her die")
			m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Decline(), Roller: roller})
			s.Require().NoError(err)
			out, err = s.scenes.resolveWith(m, roller, afterThePause(party(), out)...)
			s.Require().NoError(err)
			s.Require().NotNil(out.Posed, "the fortitude save pauses on her die")
			s.Equal(heroID, out.Posed.Ask.Audience)
			s.Equal(*status.RefOf("resistance"), out.Posed.Ask.Offer.Ref)
			s.Equal(6, out.Posed.Ask.Total)
			s.Empty(out.Passed)
			s.Contains([]int{-1, 3}, hitPointsOf(out, heroID), "nothing of the blow has landed")
			h, err := readFrozen(out.Posed.Frozen)
			s.Require().NoError(err)
			var f frozenCastStatus
			s.Require().NoError(decodeState(h, &f))
			s.Equal(castPhaseDropped, f.Phase)
			bad := f
			bad.Landing = nil
			raw, err := writeFrozen(machineCastStatus, PauseStatusOffer, bad)
			s.Require().NoError(err)
			posed := *out.Posed
			posed.Frozen = raw
			_, err = Resume(&ResumeInput{Pause: posed, Answer: Decline(), Roller: roller})
			s.ErrorIs(err, ErrBadFrozen, "a dropped_to_zero frozen with no blow is refused")

			m, err = Resume(&ResumeInput{Pause: *out.Posed, Answer: tc.answer, Roller: roller})
			s.Require().NoError(err)
			done, err := s.scenes.resolveWith(m, roller, afterThePause(party(), out)...)
			s.Require().NoError(err)
			s.Require().Nil(done.Posed)
			s.Empty(done.Passed)
			s.Equal(tc.hp, hitPointsOf(done, heroID))
			cast := s.castOf(done)
			s.Require().Len(cast.Targets, 1)
			var damage int
			for _, a := range cast.Targets[0].Applied {
				if a.Kind == ImposedDamage {
					damage++
				}
			}
			s.Equal(1, damage, "the cast's damage is told once")
		})
	}
}
