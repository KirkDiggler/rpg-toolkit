// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A giver can say `until: { save: { ability, dc } }`: the holder may throw
// the status off at the end of each of its own turns (rpg-project#1694).

const (
	// heldFastDoc is Held Fast: disadvantage on attacks; it ends at a rest.
	heldFastDoc = `{"name":"Held Fast","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
)

func (s *statusSuite) TestUntilSaveIsRefusedByItsSentence() {
	_, err := s.compileHeldFast(&status.Until{Save: &status.UntilSave{Ability: "constitution", DC: 13}})
	s.Require().NoError(err, "the same giving with an ability and a difficulty compiles")
	const bad = `status: not a status this engine can run: `
	for name, tc := range map[string]struct {
		save status.UntilSave
		says string
	}{
		"unknown ability": {status.UntilSave{Ability: "luck", DC: 13}, bad + `until.save.ability: "luck" is not one of: "strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"`},
		"no ability":      {status.UntilSave{DC: 13}, bad + `until.save.ability: "" is not one of: "strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"`},
		"difficulty 0":    {status.UntilSave{Ability: "constitution", DC: 0}, bad + `until.save.dc: must be a whole number from 1 to 30`},
		"difficulty 31":   {status.UntilSave{Ability: "constitution", DC: 31}, bad + `until.save.dc: must be a whole number from 1 to 30`},
	} {
		s.Run(name, func() {
			_, err := s.compileHeldFast(&status.Until{Save: &tc.save})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			s.Equal(tc.says, err.Error())
		})
	}
	for _, edge := range []int{1, 30} {
		_, err := s.compileHeldFast(&status.Until{Save: &status.UntilSave{Ability: "constitution", DC: edge}})
		s.Require().NoError(err, edge)
	}
}

// compileHeldFast compiles held fast, given for until.
func (s *statusSuite) compileHeldFast(until *status.Until) (*status.CompileStatusOutput, error) {
	return status.CompileStatus(&status.CompileInput{ID: "held-fast", Status: json.RawMessage(heldFastDoc), Until: until})
}
