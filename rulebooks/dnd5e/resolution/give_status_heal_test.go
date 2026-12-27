// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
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

// AN ACT THE ENGINE DOES NOT KNOW, or an amount outside 1 to 1000, never
// reaches a giving: a giving gives only a status the game holds, and the
// game holds only what compiled, so the act is refused where the status is
// compiled, in words naming the act. Catches: a malformed act slipping
// through and landing the status without its heal.
func (s *GiveStatusStatusesTestSuite) TestABadActIsRefusedBeforeAnythingIsGiven() {
	for name, tc := range map[string]struct{ words, said string }{
		"an unknown kind":     {`{"name":"Fed","when_given":[{"heal":1},{"teleport":2}]}`, "when_given[1].teleport: not something done when given"},
		"an amount of zero":   {`{"name":"Fed","when_given":[{"heal":1},{"heal":0}]}`, "when_given[1].heal: must be a whole number of one or more, at most 1000"},
		"a negative amount":   {`{"name":"Fed","when_given":[{"heal":1},{"heal":-2}]}`, "when_given[1].heal: must be a whole number of one or more, at most 1000"},
		"an amount over 1000": {`{"name":"Fed","when_given":[{"heal":1},{"heal":1001}]}`, "when_given[1].heal: must be a whole number of one or more, at most 1000"},
	} {
		s.Run(name, func() {
			err := compiledWords("fed", tc.words)
			s.Require().Error(err)
			s.Contains(err.Error(), tc.said)
		})
	}

	party := s.party(nil)
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "never-compiled", ApplicationID: "x-1"}, party...)
	s.Require().Error(err, "a status the game does not hold is not given")
	s.Contains(err.Error(), "never-compiled", "and the refusal names it")
	s.Nil(out)
	s.Empty(party[0].Character.Statuses, "nothing reached the hero's record")
}

// A DEFEATED MONSTER IS NOT REVIVED: ordinary healing refuses a monster at
// 0, so a status that heals is refused whole before anything is given — no
// status and no heal reach its sheet. Catches: a status heal that skips the
// rule ordinary healing applies.
func (s *GiveStatusStatusesTestSuite) TestADefeatedMonsterIsRefusedAndStaysDown() {
	fixtures := &ContestDamageTestSuite{}
	fixtures.SetT(s.T())
	down := fixtures.wolfData()
	down.HitPoints = 0
	out, err := s.give(GiveStatusInput{Member: wolfID, StatusID: "fed", ApplicationID: "fed-1"}, append(s.party(nil), Participant{Monster: down})...)
	s.Require().ErrorIs(err, ErrBadAction)
	s.Nil(out, "no output, so no dirty sheet for the caller to save")
	s.Equal(0, down.HitPoints)
	s.Empty(down.Statuses, "the record handed in is untouched")
}

// A DEAD CHARACTER IS REFUSED THE SAME WAY, up front: nothing reaches the
// record handed in and nothing comes back to save. Catches: refusing only
// when the heal lands, after the status is already on the sheet.
func (s *GiveStatusStatusesTestSuite) TestADeadCharacterIsRefusedBeforeAnythingIsGiven() {
	party := s.party(nil)
	dead := party[0].Character
	dead.HitPoints = 0
	dead.DeathSaveState = &saves.DeathSaveState{Failures: 3, Dead: true}
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1"}, party...)
	s.Require().ErrorIs(err, ErrBadAction)
	s.Nil(out, "no output, so no dirty sheet for the caller to save")
	s.Equal(0, dead.HitPoints)
	s.Empty(dead.Statuses, "the record handed in is untouched")
}

// compiledWords is the compiler's answer to words under id: nil when they
// compile, else its refusal.
func compiledWords(id, words string) error {
	_, err := status.CompileStatus(&status.CompileInput{ID: id, Status: []byte(words), AllowUnreleased: true})
	return err
}
