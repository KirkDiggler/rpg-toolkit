// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// PassivePerceptionReadSuite pins review 6580734995 on rpg-toolkit#3306
// (rpg-project#1949): a monster's passive Perception that cannot be read is
// an error, never the zero that lets every Stealth beat it.
type PassivePerceptionReadSuite struct{ suite.Suite }

func TestPassivePerceptionReadSuite(t *testing.T) { suite.Run(t, new(PassivePerceptionReadSuite)) }

// A skeleton reads its stat block's passive Perception, the number the
// combatant interface's int says too.
func (s *PassivePerceptionReadSuite) TestAReadableMonsterReadsItsSenses() {
	skeleton := monsters.NewSkeleton("s-1")
	passive, err := skeleton.ReadPassivePerception()
	s.Require().NoError(err)
	s.Equal(skeleton.PassivePerception(), passive)
	s.Positive(passive)
}

// A held status the reading game does not have is an error; the int the
// combatant interface asks still says zero until its callers read the error.
func (s *PassivePerceptionReadSuite) TestAnUnreadableStatusIsAnError() {
	skeleton := monsters.NewSkeleton("s-1")
	skeleton.SetStatuses(append(skeleton.Statuses(), status.Data{ID: "no_such_status"}))
	_, err := skeleton.ReadPassivePerception()
	s.Require().ErrorIs(err, status.ErrNotInGame)
	s.Zero(skeleton.PassivePerception())
}
