// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Every ending resolution tells carries the rulebook's words for it
// ([status.Game.EndedWords]) on its Description, beside the reason id. The
// berserker's doors table words a lapse, no combat activity, a fight's end,
// a drop to 0, each rest and a departure, and members_empty under a link
// (TestEveryEndingEndsFrenziedAndTellsOneExhaustion,
// TestALongRestWhileFrenziedEndsAtNoExhaustion); these word the rest.

// Door: Strike, a failed concentration save. The blessing that came off is
// told under the break in its words, the lets-go's, not the break's.
func (s *CastStatusTestSuite) TestABreaksRemovalsAreToldInTheirWords() {
	out := s.strikeTheCleric(s.blessed(), 18, 1, 3, 1)

	s.Require().Len(out.ConcentrationBreaks, 1)
	s.Equal([]string{heroID + " Blessed: the concentration keeping it up ended"},
		endingWords(out.ConcentrationBreaks[0].Removed))
}

// Door: GiveStatus. Poisoned ends when lifted is given; the ending names
// the giving in words, by the world author's name for it, so no reader
// builds words from "given_lifted".
func (s *GiveStatusStatusesTestSuite) TestAGivingsEndingNamesTheGivingInWords() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("site-poison", poisoned))
	maps.Copy(site, s.compiled("lifted", lifted))
	game, err := shapesGame(site, nil)
	s.Require().NoError(err)
	s.scenes.game = game

	party := s.party(nil)
	party[0].Character.Statuses = []status.Data{{ID: "site-poison", Link: "poison-1", With: map[string]any{status.GiverHole: allyID}}}
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "lifted", ApplicationID: "lift-1"}, party...)
	s.Require().NoError(err)
	s.Equal([]string{heroID + " Poisoned: Lifted was given to its holder"}, endingWords(out.Resolved.Ended))
}

// Door: Contest, a failed save's removal. A reason the rulebook cannot word
// is refused, loudly: no ending is told with an id or with no words. It is
// the caller's mistake, so it is refused up front as a bad action, before
// the save is rolled, never as a broken step at the end of the call.
func (s *ContestDamageTestSuite) TestARemovalWithAReasonNoOneCanWordIsRefused() {
	saver := s.saver(14)
	saver.Statuses = []status.Data{{ID: "dodging"}}

	_, err := s.resolve(saver, removing("dodging", "frightened_off", straightRoll), nil, nil)
	s.Require().ErrorIs(err, ErrBadAction)
	s.NotErrorIs(err, ErrBadStep)
	s.Contains(err.Error(), "frightened_off")

	saver.Statuses = []status.Data{{ID: "dodging"}}
	out, err := s.resolve(saver, removing("dodging", string(status.ReasonDamaged), straightRoll), nil, nil)
	s.Require().NoError(err, "a rulebook reason is worded")
	s.Equal([]string{heroID + " Dodging: its holder took damage"}, endingWords(out.Ended))
}

// Door: Contest, a removal whose owner is held inert. A world status whose
// entry left the list loads inert and keeps its link; a removal that ends
// it for a reason the rulebook words is not refused up front for naming a
// status the game no longer has: the up-front check asks as the ending
// will be told, inert (rpg-toolkit#3240's review).
func (s *ContestDamageTestSuite) TestARemovalOfAnInertOwnerIsAskedAsItWillBeTold() {
	saver := s.saver(14)
	saver.Statuses = []status.Data{{ID: "feasted", Link: "feast-1"}}
	contest := NewContest(&ContestInput{
		Gate: mockeryGate(), SaverID: heroID, Cause: mockedCause(), SourceName: mockeryName,
		Roller:  facedRoller{d20: straightRoll, other: psychicFace},
		Removal: &StatusEnding{Owner: status.Address{Holder: heroID, Status: "feasted", Link: "feast-1"}, Reason: string(status.ReasonDamaged)},
	})

	out, err := s.resolve(saver, contest, nil, nil)
	s.Require().NoError(err, "an inert owner's true ending is worded, not refused")
	s.Equal([]string{heroID + " feasted: its holder took damage"}, endingWords(out.Ended), "under the title the inert load gives it")
}

// Door: Depart, over a status held inert. A world status whose entry left
// the list loads inert and keeps its link; her departure still ends it,
// and it is told in the reason's words, under the title the inert load
// gives it (its id), never refused for being a status the game no longer
// has.
func (s *BerserkerDoorsTestSuite) TestAnInertStatusEndedByADepartureIsToldInWords() {
	hero := s.frenzied()
	hero.Statuses = append(hero.Statuses, status.Data{ID: "feasted", Link: "feast-1"})

	out, err := Depart(s.ctx, &DepartInput{Character: hero, Game: s.scenes.game})
	s.Require().NoError(err, "an inert status's true ending is told, not refused")
	s.Contains(endingWords(out), heroID+" feasted: the one holding or keeping it left the run")
}
