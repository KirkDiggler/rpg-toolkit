// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"errors"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

func (s *CannotSpeakSuite) TestOptionsForHavingDoesNotAskSheets() {
	setup := participationSetup(everyoneStanding{},
		encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
		encounter.MemberInput{ID: goblin, Kind: encounter.KindWorld, Position: spatial.Position{X: 3, Y: 2},
			Options: []encounter.Option{{ID: speechLine, Say: "Which way is the bridge?"}}},
	)
	setup.Sheets = failingSheets{err: errors.New("the host cannot read a member's sheet")}
	enc, err := encounter.NewEncounter(setup)
	s.Require().NoError(err)

	offered, err := enc.OptionsForHaving(alice, goblin, nil)
	s.Require().NoError(err)
	s.Equal([]string{speechLine}, ids(offered))
}
