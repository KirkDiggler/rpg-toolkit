// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A second giving of a status that says `again: starts over` is a giving
// (rpg-project#1448, #1564): what the status does when given is done again, by
// the code a first giving uses, and nothing new is put on the member.

// restoredWords is a status that heals 5 when given and says a second giving
// starts over.
const restoredWords = `{"name":"Restored","changes":[{"advantage":"checks","when":{"ability":"charisma"}}],` +
	`"when_given":[{"heal":5}],"maintenance":[{"ends_on":"run"}],"again":"starts over"}`

// marchWords is a status whose when-given is all for the caller.
const marchWords = `{"name":"The march","changes":[{"advantage":"checks","when":{"ability":"charisma"}}],` +
	`"when_given":["fade_out",{"words":"You march through the night."},{"rounds":5},"fade_in"],` +
	`"maintenance":[{"ends_on":"run"}],"again":"starts over"}`

// giveAs gives a compiled status as the session does, carrying the status's
// own answer to a second giving.
func (s *GiveStatusTestSuite) giveAs(interaction *Input, compiled *status.CompileOutput, member string) (*GiveStatusOutput, error) {
	return GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: interaction, Member: member,
		Library: compiled.Library, StatusID: compiled.DefinitionID,
		SourceID: "cook", Source: cookRef(), ApplicationID: compiled.DefinitionID + ":" + member,
		WhenGiven: compiled.WhenGiven, Again: compiled.Again,
	})
}

// struck is the monster after the hero's blow, through the strike door with
// decided dice: the sheet the door handed back.
func (s *GiveStatusTestSuite) struck(fixtures *ContestDamageTestSuite, target *monster.Data) *monster.Data {
	interaction := s.interaction(fixtures,
		Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)}, Participant{Monster: target})
	interaction.Machine = NewStrike(&StrikeInput{
		AttackerID: heroID, TargetID: wolfID, Definition: validMeleeDefinition(),
		Roller: &sequenceRoller{singles: []int{18, 18}, pair: []int{6, 6}},
	})
	out, err := Resolve(s.ctx, interaction)
	s.Require().NoError(err)

	return s.monsterSheet(out, wolfID)
}
