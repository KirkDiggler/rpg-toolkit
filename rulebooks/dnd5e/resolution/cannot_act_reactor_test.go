// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// withAsleep is the step's game with the site's asleep compiled in
// ([asleepSiteStatus]): its holder cannot act.
func (s *MoveStatusTestSuite) withAsleep() {
	compiled, err := status.CompileStatus(&status.CompileInput{ID: "asleep", Status: json.RawMessage(asleepSiteStatus)})
	s.Require().NoError(err)
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: compiled.Site})
	s.Require().NoError(err)
	s.game = game
}

// TestAReactorWhoCannotActIsPassedOver: the ally is asleep with its
// reaction left, and the hero leaves its reach. The opportunity is an
// offer it cannot pay, as one with no reaction left is
// ([TestNoReactionLeftMeansNoOffer]): driven, it does not swing and the
// step lands; played, it is not asked and the step does not pause. The
// legacy path passed over a driven reactor who could not pay; here the
// step used to fail with ErrCannotAct at the reaction's door.
func (s *MoveStatusTestSuite) TestAReactorWhoCannotActIsPassedOver() {
	s.withAsleep()
	asleep := func() []Participant {
		cast := s.cast()
		cast[1] = s.fighting(allyID, 1, status.Data{ID: "asleep"})
		return cast
	}

	swings := &everyoneSwings{}
	out, err := s.run(s.step(swings), asleep()...)
	s.Require().NoError(err, "a driven reactor who cannot act does not fail the step")
	moved := s.moved(out)
	s.Empty(swings.asked, "the offer is put to nobody")
	s.Empty(moved.Reactions)
	s.Equal(-1, reactionsOf(out, allyID), "the ally's sheet was not touched")

	out, err = s.run(s.step(askEveryone{}), asleep()...)
	s.Require().NoError(err)
	s.Nil(out.Posed, "a player who cannot act is not asked")
	s.Empty(s.moved(out).Reactions)

	out, err = s.run(s.step(&everyoneSwings{}), s.cast()...)
	s.Require().NoError(err)
	s.Len(s.moved(out).Reactions, 1, "awake, the ally swings")
}
