// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ward_failed_statuses_test.go: a Sanctuary save that FAILS stops the act it
// gated. The act is not refused: it is told once as warded, the failed save
// riding that beat alone (no saved beat of its own), and nothing lands on
// the warded creature. A Resistance die the actor holds is asked first,
// pausing; taken it is spent (and still fails here), declined or absent it
// is kept.

// wardDie is one row of the failed-ward tables: whether the actor holds a
// Resistance die and, if so, whether they take it.
type wardDie struct {
	name        string
	holds, take bool
}

// wardDies is no die, a die taken and a die declined.
var wardDies = []wardDie{{"no die", false, false}, {"die taken", true, true}, {"die declined", true, false}}

// answerWardDie answers member's die window when they hold one, and
// requires there is none when they do not.
func (s *CastSuite) answerWardDie(member string, d wardDie) {
	s.T().Helper()
	rows, err := s.mgr.ReactRowsForTest(context.Background(), "sess", member)
	s.Require().NoError(err)
	if !d.holds {
		s.Empty(rows, "nothing to pause for")
		return
	}
	s.Require().Len(rows, 1, "the ward's save pauses for the die")
	answer := session.Decline()
	if d.take {
		answer = session.Take("")
	}
	_, err = s.mgr.React(context.Background(), &session.ReactInput{Session: "sess", Member: member,
		DeclarationID: rows[0].ID, Answer: answer})
	s.Require().NoError(err)
	s.requireNoWindow(member)
}

// requireWardedOnce requires one beat of kind, the failed save riding it
// (saver, Wisdom, failed, with its calculation), no saved beat from the
// ward, and the die spent exactly when taken.
func (s *CastSuite) requireWardedOnce(told []witnessed, kind, saver string, d wardDie) witnessed {
	s.T().Helper()
	warded := func(b witnessed) bool { return b.Beat == kind }
	s.Require().Equal(1, countBeats(told, warded), "the stopped act is told once, as warded")
	s.Zero(countBeats(told, savedFrom("sanctuary")), "its save rides the warded beat alone")
	beat := told[slices.IndexFunc(told, warded)]
	s.Equal(map[bool]int{true: 1, false: 0}[d.take], countBeats(told, activatedBy("resistance")), "the die's take, once or not at all")
	held := slices.ContainsFunc(s.characters.byID[saver].Statuses, func(x status.Data) bool { return x.ID == "resistance" })
	s.Equal(d.holds && !d.take, held, "the die is spent only when taken")
	return beat
}

// TestAFailedWardStopsTheSwingOnStatuses: aaron swings at the cleric warded
// by Sanctuary and fails its Wisdom save (a 2). The attack is not refused:
// one warded beat carries the failed save, no swing is rolled or told, and
// the cleric's hit points stand.
func (s *CastSuite) TestAFailedWardStopsTheSwingOnStatuses() {
	for _, d := range wardDies {
		s.Run(d.name, func() {
			s.sceneWithAllies(armedFighter("aaron"), []*character.Data{s.tempestSheet()}, 6, 2, 3, 15, 3, 3, 3)
			s.onStatuses()
			cleric := s.characters.byID["cleric"]
			cleric.Statuses = slices.DeleteFunc(cleric.Statuses, func(x status.Data) bool { return x.ID == "wrath_of_the_storm" })
			cleric.Statuses = append(cleric.Statuses, status.Data{ID: "sanctuary",
				With: map[string]any{status.GiverHole: "cleric", status.NumberCasterSaveDC: 13}})
			if d.holds {
				s.characters.byID["aaron"].Statuses = append(s.characters.byID["aaron"].Statuses, status.Data{ID: "resistance"})
			}
			hp := cleric.HitPoints

			_, err := s.mgr.Attack(context.Background(), &session.AttackInput{Session: "sess", Attacker: "aaron", Target: "cleric",
				DeclarationID: s.attackRow("aaron").ID})
			s.Require().NoError(err, "a warded swing is not refused")
			s.answerWardDie("aaron", d)

			told := s.toldAll("cleric", "aaron")
			beat := s.requireWardedOnce(told, string(encounter.OutcomeWarded), "aaron", d)
			ward, _ := beat.Fields["warded"].(map[string]any)
			s.Equal("cleric", ward["source"])
			save, _ := ward["save"].(map[string]any)
			s.Equal("aaron", save["saver"])
			s.Equal(false, save["succeeded"])
			s.NotNil(save["calculation"], "the failed save carries its dice")
			s.Zero(countBeats(told, func(b witnessed) bool {
				return b.Beat == string(encounter.OutcomeStruck) || b.Beat == string(encounter.OutcomeMissed)
			}), "no swing is told")
			s.Equal(hp, s.characters.byID["cleric"].HitPoints, "nothing lands on the warded cleric")
		})
	}
}

// TestAFailedWardStopsTheCastOnStatuses: the bard casts Bane at the
// skeleton warded by Sanctuary and fails its Wisdom save (a 2). The cast is
// not refused: the cast beat, then one cast_warded beat carrying the failed
// save; Bane lands on nobody. The slot is spent: the spell is lost, not
// unmade.
func (s *CastSuite) TestAFailedWardStopsTheCastOnStatuses() {
	for _, d := range wardDies {
		s.Run(d.name, func() {
			s.scene(castingBardWithSpells("bard", spells.Bane), 2, 2, 3, 3, 3, 3, 3)
			s.onStatuses()
			ctx := context.Background()
			data, err := s.sessions.GetSession(ctx, "sess")
			s.Require().NoError(err)
			for i := range data.NPCs {
				data.NPCs[i].Statuses = append(data.NPCs[i].Statuses, status.Data{ID: "sanctuary",
					With: map[string]any{status.GiverHole: "skeleton", status.NumberCasterSaveDC: 13}})
			}
			s.Require().NoError(s.sessions.SaveSession(ctx, data))
			if d.holds {
				s.characters.byID["bard"].Statuses = append(s.characters.byID["bard"].Statuses, status.Data{ID: "resistance"})
			}
			slot := s.characters.byID["bard"].Resources[resources.SpellSlotLevel1].Current

			_, err = s.mgr.Cast(ctx, &session.CastInput{Session: "sess", Member: "bard",
				DeclarationID: s.castRow(spells.Bane).ID, Targets: []string{"skeleton"}})
			s.Require().NoError(err, "a warded cast is not refused")
			s.answerWardDie("bard", d)

			told := s.toldAll("bard", "skeleton")
			beat := s.requireWardedOnce(told, encounter.BeatCastWarded, "bard", d)
			s.Equal("skeleton", beat.Fields["target"])
			s.Equal("wis", beat.Fields["ability"])
			s.Less(beat.Fields["total"].(float64), beat.Fields["dc"].(float64), "the save failed")
			s.NotNil(beat.Fields["calculation"], "the failed save carries its dice")
			s.Less(slices.IndexFunc(told, func(b witnessed) bool { return b.Beat == encounter.BeatCast }),
				slices.IndexFunc(told, func(b witnessed) bool { return b.Beat == encounter.BeatCastWarded }))
			s.Zero(countBeats(told, resultKind("condition-applied")), "Bane lands on nobody")
			s.False(s.holdsStatus("bard", status.ConcentratingID), "nothing is held up for a spell that reached nobody")
			s.Equal(slot-1, s.characters.byID["bard"].Resources[resources.SpellSlotLevel1].Current, "the lost spell's slot is spent")
		})
	}
}
