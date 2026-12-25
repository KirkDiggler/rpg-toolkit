package session_test

import (
	"context"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// onStatuses plays the built cast scene on statuses: the host comes back
// with statuses live over the same repositories (seats included), and every
// participant is stripped to its statuses, so each call takes the statuses
// path. A character missing the free reactions as statuses is given them (a
// monster is minted holding them).
func (s *CastSuite) onStatuses() {
	s.T().Helper()
	s.onStatusesDriven(session.Pass{})
}

// onStatusesDriven is [CastSuite.onStatuses] with driver deciding the
// monsters' turns.
func (s *CastSuite) onStatusesDriven(driver session.TurnDriver) {
	s.T().Helper()
	for _, sheet := range s.characters.byID {
		toStatuses(sheet)
	}
	s.Require().NoError(npcsToStatuses(s.sessions))
	var err error
	s.mgr, err = session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(s.stream), Seats: s.seats, CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: s.dice, TurnDriver: driver,
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
}

// TestAFlareBeforeASpellAttackOpensNoRollWindow: a bard's spell attack at a
// seated cleric stops before its roll at her Warding Flare. Nothing is rolled
// yet, so there is no roll to show and no roll window is recorded (the
// strike's pre-roll rule); she is asked through her react row, and taking it
// pays the flare and lands the one cast.
func (s *CastSuite) TestAFlareBeforeASpellAttackOpensNoRollWindow() {
	s.sceneWithAllies(castingBardWithSpells("aaron", spells.InflictWounds), []*character.Data{s.flareSheet()}, 6, 15, 1, 1, 1, 1)
	s.onStatuses()
	rolls := s.dice.next
	row := s.castRow(spells.InflictWounds)

	out, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: "aaron", DeclarationID: row.ID, Targets: []string{"cleric"},
	})
	s.Require().NoError(err, "a pre-roll offer records no window, so encounter has no roll 0 to refuse")
	s.True(out.Posed)
	s.Equal(rolls, s.dice.next, "nothing is rolled before the answer")
	s.Empty(s.flareBeats(encounter.BeatCast), "the cast waits on the answer")

	react := s.flareReaction()
	s.Equal("Warding Flare", react.Reaction.Name)
	_, err = s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "cleric", DeclarationID: react.ID, Answer: session.Take(""),
	})
	s.Require().NoError(err)
	s.Equal(1, s.characters.byID["aaron"].Resources[resources.SpellSlotLevel1].Current, "the cast is paid once")
	s.Len(s.flareBeats(encounter.BeatCast), 1, "and told once")
	s.Empty(s.flareReactionRows(), "nothing is asked any more")
}

// flareReactionRows is every react row the cleric is shown.
func (s *CastSuite) flareReactionRows() []session.Declaration {
	offered, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "cleric"})
	s.Require().NoError(err)
	var rows []session.Declaration
	for _, row := range offered.Declarations {
		if row.Verb == session.VerbReact {
			rows = append(rows, row)
		}
	}
	return rows
}

// toStatuses strips a stored character to its statuses: no condition, and
// the free reactions as statuses when the sheet does not hold them yet.
func toStatuses(sheet *character.Data) {
	sheet.Conditions = nil
	for _, free := range status.FreeReactions() {
		if !slices.ContainsFunc(sheet.Statuses, func(held status.Data) bool { return held.ID == free.ID }) {
			sheet.Statuses = append(sheet.Statuses, free)
		}
	}
}

// npcsToStatuses strips every monster of the stored session "sess" to its
// statuses (a monster is minted holding the free reactions as statuses).
func npcsToStatuses(sessions *fakeSessions) error {
	ctx := context.Background()
	data, err := sessions.GetSession(ctx, "sess")
	if err != nil {
		return err
	}
	for i := range data.NPCs {
		data.NPCs[i].Conditions = nil
	}
	return sessions.SaveSession(ctx, data)
}

// fogConcentration is the fighter's concentration on Fog Cloud as the
// casting gives it, under the cast's link: concentrating, naming its spell,
// beside the cast's lasting.
func fogConcentration() []status.Data {
	return []status.Data{
		{ID: status.ConcentratingID, Link: "fog-1", With: map[string]any{
			status.LinkHole: "fog-1", "ability": "con",
			status.ConcentratingSpellRef: refs.Spells.FogCloud().String(), status.ConcentratingSpellName: "Fog Cloud",
		}},
		{ID: status.SpellLastingID, Link: "fog-1", With: map[string]any{status.LinkHole: "fog-1", "turn_ends": 600}},
	}
}
