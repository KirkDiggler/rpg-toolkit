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
// is refused, loudly: no ending is told with an id or with no words.
func (s *ContestDamageTestSuite) TestARemovalWithAReasonNoOneCanWordIsRefused() {
	saver := s.saver(14)
	saver.Statuses = []status.Data{{ID: "dodging"}}

	_, err := s.resolve(saver, removing("dodging", "frightened_off", straightRoll), nil, nil)
	s.Require().Error(err)
	s.Contains(err.Error(), "frightened_off")

	saver.Statuses = []status.Data{{ID: "dodging"}}
	out, err := s.resolve(saver, removing("dodging", string(status.ReasonDamaged), straightRoll), nil, nil)
	s.Require().NoError(err, "a rulebook reason is worded")
	s.Equal([]string{heroID + " Dodging: its holder took damage"}, endingWords(out.Ended))
}
