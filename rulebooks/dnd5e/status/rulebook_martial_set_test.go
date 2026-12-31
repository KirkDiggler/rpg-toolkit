// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The martial family's ids: the bare ids of the old conditions' refs.
var (
	martialRagingID           = refs.Statuses.Raging().ID
	martialFrenziedID         = refs.Statuses.Frenzied().ID
	martialBrutalCriticalID   = refs.Statuses.BrutalCritical().ID
	martialRecklessAttackID   = refs.Statuses.RecklessAttack().ID
	martialUnarmoredDefenseID = refs.Statuses.UnarmoredDefense().ID
	martialUnarmoredMoveID    = refs.Statuses.UnarmoredMovement().ID
	martialImprovedCriticalID = refs.Statuses.ImprovedCritical().ID
	martialMartialArtsID      = refs.Statuses.MartialArts().ID
	martialSneakAttackID      = refs.Statuses.SneakAttack().ID
	martialOpenHandID         = refs.Statuses.OpenHandTechnique().ID
	martialAssassinateID      = refs.Statuses.Assassinate().ID
	martialAssassinProfsID    = refs.Statuses.AssassinBonusProficiencies().ID
)

// martialGame is a game whose statuses are the martial family and the
// exhaustion it gives (frenzied's "spent").
func martialGame(t *testing.T) *status.Game {
	t.Helper()
	g, err := status.NewGame(&status.GameInput{Rulebook: append(rulebookFamily(t, rulebookMartial),
		rulebookFamily(t, rulebookExhaustion)...)})
	require.NoError(t, err)
	return g
}

// martialTake is what a creature holding nothing holds once id is given to
// it with with: given through Held.Take, as the courier gives it, so an
// ending's grace is set.
func martialTake(t *testing.T, id string, with map[string]any) status.Held {
	t.Helper()
	_, held, gone := took(t, status.Held{}, given(t, martialGame(t), id, with))
	require.Empty(t, gone)
	return held
}

// martialHear is held hearing subject with f, what it does, what it holds
// afterwards and what ended.
func martialHear(held status.Held, subject effects.Subject, f facts) ([]status.Do, status.Held, []effects.Gone) {
	return held.Hear(event(subject, f))
}

// martialFilled is the dos held answers to subject with f, filled from
// numbers.
func martialFilled(t *testing.T, held status.Held, subject effects.Subject, f facts, numbers map[string]int) []status.Do {
	t.Helper()
	out, err := status.Fill(asked(held, event(subject, f)), numbers)
	require.NoError(t, err)
	return out
}

// martialStates is each answer's effect name and state, in order.
func martialStates(answers []status.Answer) map[string]effects.State {
	out := map[string]effects.State{}
	for _, a := range answers {
		out[a.Effect] = a.State
	}
	return out
}

// MartialSetSuite checks the martial family as a rulebook set: it builds,
// checks whole, and each status is the old ref with the old display.
type MartialSetSuite struct{ suite.Suite }

func TestMartialSetSuite(t *testing.T) { suite.Run(t, new(MartialSetSuite)) }

func (s *MartialSetSuite) TestTheSetIsSound() {
	s.Empty(martialGame(s.T()).Check())
}

// Each ported status is named by its old ref and shows its old display
// name; each with an old detail shows it (unarmored defense had none).
// Danger Sense, written from the rulebook, has its own name, title and
// detail. Every one ignores a second giving.
func (s *MartialSetSuite) TestEachIsNamedTitledAndIgnoresASecondGiving() {
	titles := map[string]string{}
	for _, st := range rulebookFamily(s.T(), rulebookMartial) {
		s.Require().NoError(st.Check(), st.Name)
		s.Equal(effects.Ignore, st.Again, st.Name)
		titles[st.Name] = st.Title
		if st.Name != martialUnarmoredDefenseID {
			s.NotEmpty(st.Detail, st.Name)
		}
	}
	s.Equal(map[string]string{
		martialRagingID:           "Raging",
		martialFrenziedID:         "Frenzied",
		martialBrutalCriticalID:   "Brutal Critical",
		martialRecklessAttackID:   "Reckless Attack",
		martialDangerSenseID:      "Danger Sense",
		martialUnarmoredDefenseID: "Unarmored Defense",
		martialUnarmoredMoveID:    "Unarmored Movement",
		martialImprovedCriticalID: "Improved Critical",
		martialMartialArtsID:      "Martial Arts",
		martialSneakAttackID:      "Sneak Attack",
		martialOpenHandID:         "Open Hand Technique",
		martialAssassinateID:      "Assassinate",
		martialAssassinProfsID:    "Bonus Proficiencies",
	}, titles)
}

// Every status but four is given with nothing: unarmored defense needs
// both of its holes, raging its damage_bonus, frenzied its damage_bonus and
// link, and improved critical its crit_from (numbers only a giving
// supplies).
func (s *MartialSetSuite) TestGivenWithNothingButUnarmoredDefense() {
	g := martialGame(s.T())
	needs := map[string]bool{martialUnarmoredDefenseID: true, martialRagingID: true, martialFrenziedID: true, martialImprovedCriticalID: true}
	for _, st := range rulebookFamily(s.T(), rulebookMartial) {
		_, err := g.Give(&status.GiveInput{ID: st.Name})
		if needs[st.Name] {
			s.Error(err, st.Name)
			continue
		}
		s.NoError(err, st.Name)
	}
}

// martialFilledFor is the dos held answers to subject with f, filled from
// the numbers held[0] was given with and numbers, as the courier fills
// them ([status.FillFor]).
func martialFilledFor(t *testing.T, held status.Held, subject effects.Subject, f facts, numbers map[string]int) []status.Do {
	t.Helper()
	out, err := status.FillFor(held[0], asked(held, event(subject, f)), numbers)
	require.NoError(t, err)
	return out
}
