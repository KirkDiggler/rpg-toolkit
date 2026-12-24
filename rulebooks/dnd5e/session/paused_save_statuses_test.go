// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// paused_save_statuses_test.go: a save a status asks of a seated attacker
// who holds a Resistance die pauses for that die, and the resume lands what
// the save decided. Across the two calls nothing is told twice but the
// activation the damage makes: the take was told when the first call paused,
// and the damage, with no take before it in the resuming call, is told as an
// activation of its own (the results-only tell is still to come).

// pausedCase is one row of the paused-save tables: whether the cleric is
// seated (asked) and whether the attacker takes the Resistance die.
type pausedCase struct {
	name         string
	clericSeated bool
	takesTheDie  bool
}

// pausedCases is every pairing of a seated or unseated cleric with a taken
// or declined die.
var pausedCases = []pausedCase{
	{"seated cleric, die taken", true, true},
	{"seated cleric, die declined", true, false},
	{"unseated cleric, die taken", false, true},
	{"unseated cleric, die declined", false, false},
}

// toldAll is every beat told to the members, each once, in record order.
func (s *CastSuite) toldAll(members ...string) []witnessed {
	s.T().Helper()
	seen := map[uint64]bool{}
	var all []witnessed
	for _, member := range members {
		for _, beat := range storyBeats(s.T(), s.mgr, "sess", member) {
			if !seen[beat.Seq] {
				seen[beat.Seq] = true
				all = append(all, beat)
			}
		}
	}
	slices.SortFunc(all, func(a, b witnessed) int { return int(a.Seq) - int(b.Seq) })
	return all
}

// abilityOf is an activated beat's ability ref.
func abilityOf(beat witnessed) string {
	ability, _ := beat.Fields["ability"].(map[string]any)
	ref, _ := ability["ref"].(string)
	return ref
}

// countBeats is how many beats match.
func countBeats(beats []witnessed, match func(witnessed) bool) int {
	n := 0
	for _, beat := range beats {
		if match(beat) {
			n++
		}
	}
	return n
}

// activatedBy matches an activated beat for the status id.
func activatedBy(id string) func(witnessed) bool {
	return func(b witnessed) bool {
		return b.Beat == encounter.BeatActivated && abilityOf(b) == status.RefOf(id).String()
	}
}

// savedFrom matches a saved beat whose source is the status id.
func savedFrom(id string) func(witnessed) bool {
	return func(b witnessed) bool {
		if b.Beat != "saved" {
			return false
		}
		calc, _ := b.Fields["calculation"].(map[string]any)
		comps, _ := calc["components"].([]any)
		for _, c := range comps {
			src, _ := c.(map[string]any)["source"].(map[string]any)
			if src["ref"] == status.RefOf(id).String() {
				return true
			}
		}
		return false
	}
}

// resultKind matches an activation-result beat of the kind.
func resultKind(kind string) func(witnessed) bool {
	return func(b witnessed) bool {
		result, _ := b.Fields["result"].(map[string]any)
		return b.Beat == "activation-result" && result["kind"] == kind
	}
}

// answerTheDie answers aaron's one open window for his Resistance die.
func (s *CastSuite) answerTheDie(take bool) {
	s.T().Helper()
	rows, err := s.mgr.ReactRowsForTest(context.Background(), "sess", "aaron")
	s.Require().NoError(err)
	s.Require().Len(rows, 1, "the save pauses: the attacker is asked for his die")
	s.Equal(status.RefOf("resistance").String(), rows[0].Reaction.Ref)
	answer := session.Decline()
	if take {
		answer = session.Take("")
	}
	_, err = s.mgr.React(context.Background(), &session.ReactInput{Session: "sess", Member: "aaron",
		DeclarationID: rows[0].ID, Answer: answer})
	s.Require().NoError(err)
}

// requireNoWindow requires member has no open window left.
func (s *CastSuite) requireNoWindow(member string) {
	s.T().Helper()
	rows, err := s.mgr.ReactRowsForTest(context.Background(), "sess", member)
	s.Require().NoError(err)
	s.Empty(rows, "the pause is over")
}

// requireDieSpent requires aaron's die spent exactly when he took it: one
// Resistance activation and its removal, or neither.
func (s *CastSuite) requireDieSpent(told []witnessed, taken bool) {
	s.T().Helper()
	want := map[bool]int{true: 1, false: 0}[taken]
	s.Equal(want, countBeats(told, activatedBy("resistance")), "the die's take is told once, or not at all")
	removed := countBeats(told, func(b witnessed) bool {
		result, _ := b.Fields["result"].(map[string]any)
		return resultKind("condition-removed")(b) && result["ref"] == status.RefOf("resistance").String()
	})
	s.Equal(want, removed, "the spent die is told gone once")
	held := slices.ContainsFunc(s.characters.byID["aaron"].Statuses, func(d status.Data) bool { return d.ID == "resistance" })
	s.Equal(!taken, held)
}

// TestAWrathSaveTheAttackerMayResistPausesForHisDieOnStatuses: aaron hits
// the Wrath cleric holding a Resistance die. Her Wrath (asked of her when
// seated, taken at once when not) asks aaron's Dexterity save, and the save
// pauses for his die. Answering lands the save and the lightning: the hit,
// the save, the damage and the die are each told once across the calls.
// Wrath's activation is told twice: once as her take, when the call that
// took it paused, and once for its damage, which the resuming call reports
// with no take before it. That second beat reads to a table as "the cleric
// activated Wrath of the Storm at aaron" again, carrying the save and the
// lightning.
func (s *CastSuite) TestAWrathSaveTheAttackerMayResistPausesForHisDieOnStatuses() {
	for _, c := range pausedCases {
		s.Run(c.name, func() {
			s.sceneWithAllies(armedFighter("aaron"), []*character.Data{s.tempestSheet()}, 6, 15, 1, 3, 4, 5, 3, 3)
			if !c.clericSeated {
				delete(s.seats.byID, "cleric")
			}
			s.onStatuses()
			s.characters.byID["aaron"].Statuses = append(s.characters.byID["aaron"].Statuses, status.Data{ID: "resistance"})
			hp := s.characters.byID["aaron"].HitPoints

			_, err := s.mgr.Attack(context.Background(), &session.AttackInput{Session: "sess", Attacker: "aaron", Target: "cleric",
				DeclarationID: s.attackRow("aaron").ID})
			s.Require().NoError(err)
			if c.clericSeated {
				_, err = s.mgr.React(context.Background(), &session.ReactInput{Session: "sess", Member: "cleric",
					DeclarationID: s.statusReactRow("cleric", "wrath_of_the_storm").ID, Answer: session.Take(wrathLightning)})
				s.Require().NoError(err)
			}
			before := s.toldAll("cleric", "aaron")
			s.Equal(1, countBeats(before, activatedBy("wrath_of_the_storm")), "the take is told when its call pauses")
			s.Zero(countBeats(before, savedFrom("wrath_of_the_storm")), "the save waits for the die")

			s.answerTheDie(c.takesTheDie)
			s.requireNoWindow("aaron")
			told := s.toldAll("cleric", "aaron")
			s.Equal(before, told[:len(before)], "nothing told before the pause is told again")
			s.Equal(1, countBeats(told, func(b witnessed) bool { return b.Beat == string(encounter.OutcomeStruck) }), "the hit is told once")
			s.Equal(1, countBeats(told, savedFrom("wrath_of_the_storm")), "the save is told once")
			s.Require().Equal(1, countBeats(told, resultKind("damage-applied")), "the lightning is told once")
			s.Equal(2, countBeats(told, activatedBy("wrath_of_the_storm")),
				"the take, and the damage's own activation in the resuming call (the open results-only tell)")
			damage := told[slices.IndexFunc(told, resultKind("damage-applied"))]
			result := damage.Fields["result"].(map[string]any)
			s.Equal("aaron", result["target"])
			s.Equal("lightning", result["damage_type"])
			s.Equal(hp-int(result["amount"].(float64)), s.characters.byID["aaron"].HitPoints)
			s.requireDieSpent(told, c.takesTheDie)
		})
	}
}

// requireWardBeforeSwing requires the ward's save and the swing it let
// through each told once, the save first: it gated the swing
// ([resolution.SaveToTell.Gates]).
func (s *CastSuite) requireWardBeforeSwing(told []witnessed) {
	s.T().Helper()
	swing := func(b witnessed) bool {
		return b.Beat == string(encounter.OutcomeStruck) || b.Beat == string(encounter.OutcomeMissed)
	}
	s.Require().Equal(1, countBeats(told, savedFrom("sanctuary")), "the ward's save is told once")
	s.Require().Equal(1, countBeats(told, swing), "the swing the save let through is told once")
	s.Less(slices.IndexFunc(told, savedFrom("sanctuary")), slices.IndexFunc(told, swing), "the ward's save reads before the swing it gated")
	save := told[slices.IndexFunc(told, savedFrom("sanctuary"))]
	s.Equal(true, save.Fields["succeeded"])
	s.Equal("aaron", save.Fields["saver"])
}

// TestASanctuarySaveIsToldBeforeTheSwingItGatedOnStatuses: aaron attacks a
// cleric warded by Sanctuary, with no die to pause for. His Wisdom save is
// made, and it reads before the swing it let through.
func (s *CastSuite) TestASanctuarySaveIsToldBeforeTheSwingItGatedOnStatuses() {
	s.sceneWithAllies(armedFighter("aaron"), []*character.Data{s.tempestSheet()}, 6, 15, 15, 3, 3, 3)
	s.onStatuses()
	cleric := s.characters.byID["cleric"]
	cleric.Statuses = slices.DeleteFunc(cleric.Statuses, func(d status.Data) bool { return d.ID == "wrath_of_the_storm" })
	cleric.Statuses = append(cleric.Statuses, status.Data{ID: "sanctuary",
		With: map[string]any{status.GiverHole: "cleric", status.NumberCasterSaveDC: 13}})
	_, err := s.mgr.Attack(context.Background(), &session.AttackInput{Session: "sess", Attacker: "aaron", Target: "cleric",
		DeclarationID: s.attackRow("aaron").ID})
	s.Require().NoError(err)
	s.requireNoWindow("aaron")
	s.requireWardBeforeSwing(s.toldAll("cleric", "aaron"))
}

// TestASanctuarySaveTheAttackerMayResistPausesForHisDieOnStatuses: aaron
// attacks a cleric warded by Sanctuary, holding a Resistance die. The ward's
// Wisdom save pauses for his die; answering lands the save and the swing,
// each told once, the save before the swing (and the die's take before the
// save), and the die is spent only when taken.
func (s *CastSuite) TestASanctuarySaveTheAttackerMayResistPausesForHisDieOnStatuses() {
	for _, take := range []bool{true, false} {
		s.Run(map[bool]string{true: "die taken", false: "die declined"}[take], func() {
			s.sceneWithAllies(armedFighter("aaron"), []*character.Data{s.tempestSheet()}, 6, 15, 1, 3, 4, 5, 3, 3, 3, 3)
			s.onStatuses()
			cleric := s.characters.byID["cleric"]
			cleric.Statuses = slices.DeleteFunc(cleric.Statuses, func(d status.Data) bool { return d.ID == "wrath_of_the_storm" })
			cleric.Statuses = append(cleric.Statuses, status.Data{ID: "sanctuary",
				With: map[string]any{status.GiverHole: "cleric", status.NumberCasterSaveDC: 13}})
			s.characters.byID["aaron"].Statuses = append(s.characters.byID["aaron"].Statuses, status.Data{ID: "resistance"})

			_, err := s.mgr.Attack(context.Background(), &session.AttackInput{Session: "sess", Attacker: "aaron", Target: "cleric",
				DeclarationID: s.attackRow("aaron").ID})
			s.Require().NoError(err)
			before := s.toldAll("cleric", "aaron")
			s.Zero(countBeats(before, savedFrom("sanctuary")), "the save waits for the die")

			s.answerTheDie(take)
			s.requireNoWindow("aaron")
			told := s.toldAll("cleric", "aaron")
			s.Equal(before, told[:len(before)], "nothing told before the pause is told again")
			s.requireWardBeforeSwing(told)
			if take {
				s.Less(slices.IndexFunc(told, activatedBy("resistance")), slices.IndexFunc(told, savedFrom("sanctuary")),
					"the die that helped the save reads before it")
			}
			s.requireDieSpent(told, take)
		})
	}
}

// blessConcentration is the cleric's concentration on Bless as the casting
// gives it, under the cast's link.
func blessConcentration() []status.Data {
	return []status.Data{
		{ID: status.ConcentratingID, Link: "bless-1", With: map[string]any{
			status.LinkHole: "bless-1", "ability": "con",
			status.ConcentratingSpellRef: refs.Spells.Bless().String(), status.ConcentratingSpellName: "Bless",
		}},
		{ID: status.SpellLastingID, Link: "bless-1", With: map[string]any{status.LinkHole: "bless-1", "turn_ends": 10}},
	}
}

// holdsStatus reads whether a character holds the status id.
func (s *CastSuite) holdsStatus(member, id string) bool {
	return slices.ContainsFunc(s.characters.byID[member].Statuses, func(d status.Data) bool { return d.ID == id })
}

// TestAConcentrationSaveFromAHitPausesForTheCasterDieOnStatuses: aaron's
// longsword hits the seated cleric, concentrating on Bless and holding a
// Resistance die. The blow lands and her concentration save pauses for the
// die. Taking it keeps Bless; declining lets the save fail and breaks it.
// The hit, the save and the die are each told once across the two calls,
// and her hit points drop by the hit once.
func (s *CastSuite) TestAConcentrationSaveFromAHitPausesForTheCasterDieOnStatuses() {
	for _, take := range []bool{true, false} {
		s.Run(map[bool]string{true: "die taken", false: "die declined"}[take], func() {
			s.sceneWithAllies(armedFighter("aaron"), []*character.Data{s.tempestSheet()}, 6, 15, 3, 6, 4, 3, 3, 3, 3)
			s.onStatuses()
			cleric := s.characters.byID["cleric"]
			cleric.Statuses = slices.DeleteFunc(cleric.Statuses, func(d status.Data) bool { return d.ID == "wrath_of_the_storm" })
			cleric.Statuses = append(cleric.Statuses, blessConcentration()...)
			cleric.Statuses = append(cleric.Statuses, status.Data{ID: "resistance"})
			hp := cleric.HitPoints

			_, err := s.mgr.Attack(context.Background(), &session.AttackInput{Session: "sess", Attacker: "aaron", Target: "cleric",
				DeclarationID: s.attackRow("aaron").ID})
			s.Require().NoError(err)
			rows, err := s.mgr.ReactRowsForTest(context.Background(), "sess", "cleric")
			s.Require().NoError(err)
			s.Require().Len(rows, 1, "the concentration save pauses: the cleric is asked for her die")
			s.Equal(status.RefOf("resistance").String(), rows[0].Reaction.Ref)
			before := s.toldAll("cleric", "aaron")
			s.Zero(countBeats(before, savedFrom(status.ConcentratingID)), "the save waits for the die")

			answer := session.Decline()
			if take {
				answer = session.Take("")
			}
			_, err = s.mgr.React(context.Background(), &session.ReactInput{Session: "sess", Member: "cleric",
				DeclarationID: rows[0].ID, Answer: answer})
			s.Require().NoError(err)
			s.requireNoWindow("cleric")
			told := s.toldAll("cleric", "aaron")
			s.Equal(before, told[:len(before)], "nothing told before the pause is told again")
			struck := func(b witnessed) bool { return b.Beat == string(encounter.OutcomeStruck) }
			s.Require().Equal(1, countBeats(told, struck), "the hit is told once")
			amount := int(told[slices.IndexFunc(told, struck)].Fields["amount"].(float64))
			s.Positive(amount)
			s.Equal(hp-amount, s.characters.byID["cleric"].HitPoints, "the hit lands once")
			s.Equal(1, countBeats(told, savedFrom(status.ConcentratingID)), "one concentration check")
			s.Equal(take, told[slices.IndexFunc(told, savedFrom(status.ConcentratingID))].Fields["succeeded"], "the die decides the save")
			ended := func(b witnessed) bool { return b.Beat == "concentration_ended" }
			s.Equal(map[bool]int{true: 0, false: 1}[take], countBeats(told, ended))
			s.Equal(take, s.holdsStatus("cleric", status.ConcentratingID), "the die keeps Bless; without it the save breaks it")
			s.Equal(!take, s.holdsStatus("cleric", "resistance"), "the die is spent only when taken")
			s.Equal(map[bool]int{true: 1, false: 0}[take], countBeats(told, activatedBy("resistance")))
		})
	}
}
