package session_test

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestATurnedCreaturesWalkNamesTurnedNotCommand: the compelled driver takes
// the turn of any creature its statuses say is compelled, and its walk is
// narrated with what compelled it. A skeleton the bard turned runs from her
// on its turn; every cell of that walk names turned, the status it holds,
// never Command, which it does not.
func (s *CommandTurnSuite) TestATurnedCreaturesWalkNamesTurnedNotCommand() {
	s.duel()
	before := s.where("skeleton")
	npcs := s.sessions.byID["sess"].NPCs
	for i := range npcs {
		if npcs[i].ID == "skeleton" {
			npcs[i].Statuses = append(npcs[i].Statuses, status.Data{ID: "turned", With: map[string]any{status.GiverHole: "bard"}})
		}
	}

	s.Require().NoError(s.endTurn("bard"))

	s.Empty(s.viewsOf("skeleton"), "its brain is not asked: the word is")
	s.NotEqual(before, s.where("skeleton"), "it ran")
	walked := 0
	for _, beat := range s.story("bard") {
		if beat.Beat == "moved" && beat.Member == "skeleton" {
			walked++
			s.Equal(status.RefOf("turned").String(), beat.Cause, "the walk names what compelled it")
		}
	}
	s.Positive(walked)
}
