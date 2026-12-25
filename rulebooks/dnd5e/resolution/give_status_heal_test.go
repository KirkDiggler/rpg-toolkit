// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/events"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A status in an author's words that heals 2 once, when given, and otherwise
// grants advantage on Charisma checks until the run ends.
const fedWords = `{"name":"Fed","changes":[{"advantage":"checks","when":{"ability":"charisma"}}],` +
	`"when_given":[{"heal":2}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`

// The same, and it also raises the holder's maximum hit points by 2.
const feastedWords = `{"name":"Feasted","changes":[{"max_hit_points":2}],` +
	`"when_given":[{"heal":2}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`

// compileStatus compiles a status the way the session does before giving it.
func (s *GiveStatusTestSuite) compileStatus(id, words string) *status.CompileOutput {
	compiled, err := status.Compile(&status.CompileInput{ID: id, Status: json.RawMessage(words)})
	s.Require().NoError(err)
	s.Require().NotEmpty(compiled.WhenGiven)

	return compiled
}

// giveCompiled gives a compiled status, with its when-given acts, to a member.
func (s *GiveStatusTestSuite) giveCompiled(interaction *Input, compiled *status.CompileOutput, member string) (*GiveStatusOutput, error) {
	return GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: interaction, Member: member,
		Library: compiled.Library, StatusID: compiled.DefinitionID,
		SourceID: "cook", Source: cookRef(), ApplicationID: compiled.DefinitionID + ":" + member,
		WhenGiven: compiled.WhenGiven,
	})
}

// healHero gives the hero a compiled status at the given hit points (of 14)
// and returns the answer and the reloaded sheet.
func (s *GiveStatusTestSuite) healHero(compiled *status.CompileOutput, hp int) (*GiveStatusOutput, *character.Character) {
	fixtures := s.fixtures()
	out, err := s.giveCompiled(s.interaction(fixtures,
		Participant{Character: fixtures.saver(hp)}, Participant{Character: fixtures.bard(1)}), compiled, heroID)
	s.Require().NoError(err)
	s.False(out.AlreadyHeld)
	loaded, err := character.Load(s.ctx, fixtures.sheet(out.Resolved, heroID))
	s.Require().NoError(err)

	return out, loaded
}

// AN ACT THE ENGINE DOES NOT KNOW, or an amount outside 1 to 1000, is refused
// before anything is given. Catches: a malformed act slipping through and
// landing the status without its heal.
func (s *GiveStatusTestSuite) TestABadActIsRefusedBeforeAnythingIsGiven() {
	compiled := s.compileStatus("fed", fedWords)
	fixtures := s.fixtures()
	for _, tc := range []struct {
		name string
		act  status.WhenGivenAct
	}{
		{"an unknown kind", status.WhenGivenAct{Kind: "teleport", Amount: 2}},
		{"an amount of zero", status.WhenGivenAct{Kind: status.WhenGivenHeal, Amount: 0}},
		{"a negative amount", status.WhenGivenAct{Kind: status.WhenGivenHeal, Amount: -2}},
		{"an amount over 1000", status.WhenGivenAct{Kind: status.WhenGivenHeal, Amount: 1001}},
	} {
		s.Run(tc.name, func() {
			out, err := GiveStatus(s.ctx, &GiveStatusInput{
				Interaction: s.interaction(fixtures,
					Participant{Character: fixtures.saver(10)}, Participant{Character: fixtures.bard(1)}),
				Member: heroID, Library: compiled.Library, StatusID: compiled.DefinitionID,
				SourceID: "cook", Source: cookRef(), ApplicationID: "fed:" + heroID,
				WhenGiven: []status.WhenGivenAct{{Kind: status.WhenGivenHeal, Amount: 1}, tc.act},
			})
			s.Require().ErrorIs(err, ErrBadAction)
			s.Nil(out)
		})
	}
}

// giveWatched gives a compiled status on a bus the test holds, and counts
// every condition and heal published on it — what reached the in-memory
// sheets, whether or not anything came back to be saved.
func (s *GiveStatusTestSuite) giveWatched(interaction *Input, compiled *status.CompileOutput, member string) (given, heals int, out *Output, err error) {
	machine, err := newGiveStatus(&GiveStatusInput{
		Interaction: interaction, Member: member,
		Library: compiled.Library, StatusID: compiled.DefinitionID,
		SourceID: "cook", Source: cookRef(), ApplicationID: compiled.DefinitionID + ":" + member,
		WhenGiven: compiled.WhenGiven,
	})
	s.Require().NoError(err)
	bus := events.NewEventBus()
	_, subErr := dnd5eEvents.ConditionAppliedTopic.On(bus).Subscribe(s.ctx, func(context.Context, dnd5eEvents.ConditionAppliedEvent) error {
		given++
		return nil
	})
	s.Require().NoError(subErr)
	_, subErr = dnd5eEvents.HealingReceivedTopic.On(bus).Subscribe(s.ctx, func(context.Context, dnd5eEvents.HealingReceivedEvent) error {
		heals++
		return nil
	})
	s.Require().NoError(subErr)
	interaction.Machine = machine
	out, err = resolveOn(s.ctx, interaction, newSurface(bus))

	return given, heals, out, err
}

// A DEFEATED MONSTER IS NOT REVIVED: ordinary healing refuses a monster at 0,
// so a status that heals is refused whole before anything is given — no
// condition and no heal reach its sheet. Catches: a status heal that skips the
// rule ordinary healing applies (the monster's own handler would heal it).
func (s *GiveStatusTestSuite) TestADefeatedMonsterIsRefusedAndStaysDown() {
	compiled := s.compileStatus("fed", fedWords)
	fixtures := s.fixtures()
	down := fixtures.wolfData()
	down.HitPoints = 0
	given, heals, out, err := s.giveWatched(s.interaction(fixtures,
		Participant{Character: fixtures.saver(14)}, Participant{Monster: down}), compiled, wolfID)
	s.Require().ErrorIs(err, ErrBadAction)
	s.Nil(out)
	s.Zero(given, "no part of the status reached the in-memory sheet")
	s.Zero(heals, "no heal was published")
	s.Equal(0, down.HitPoints)
	s.Empty(down.Conditions)
}

// A DEAD CHARACTER IS REFUSED THE SAME WAY, up front: nothing reaches the
// in-memory sheet and nothing comes back to save. Catches: refusing only when
// the heal lands, after the status is already on the sheet.
func (s *GiveStatusTestSuite) TestADeadCharacterIsRefusedBeforeAnythingIsGiven() {
	compiled := s.compileStatus("fed", fedWords)
	fixtures := s.fixtures()
	dead := fixtures.saver(0)
	dead.DeathSaveState = &saves.DeathSaveState{Failures: 3, Dead: true}
	given, heals, out, err := s.giveWatched(s.interaction(fixtures,
		Participant{Character: dead}, Participant{Character: fixtures.bard(1)}), compiled, heroID)
	s.Require().ErrorIs(err, ErrBadAction)
	s.Nil(out, "no output, so no dirty sheet for the caller to save")
	s.Zero(given, "no part of the status reached the in-memory sheet")
	s.Zero(heals)
	s.Empty(dead.Conditions, "the record handed in is untouched")
}
