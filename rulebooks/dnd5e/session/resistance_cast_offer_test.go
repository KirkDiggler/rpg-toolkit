// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// resistance_cast_offer_test.go is Resistance's done-when for Cast
// (docs/ideas/cleric/plan.md): a target's own saving throw, mid-cast, stops
// to ask them whether to spend a Resistance die, and the answer finishes
// the SAME cast. Every scene drives the whole stack — Cast poses, resolution
// freezes the cast and its contest, the ledger persists, Afford offers the
// row, React resumes — [guidance_check_offer_test.go]'s own reason: proving
// any one of them in isolation would pass with the rest wired wrong.

import (
	"context"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// holdResistance puts a Resistance die on the member's stored sheet —
// [CastSuite.holdInspiration]'s pattern for a different condition.
func (s *CastSuite) holdResistance(member, casterID string) {
	s.T().Helper()
	ctx := context.Background()
	stored, err := s.characters.GetCharacter(ctx, member)
	s.Require().NoError(err)
	if s.statusesLive {
		// On statuses the die is the rulebook's resistance status, so the
		// scene stays on statuses ([CastSuite.statusesLive]).
		stored.Statuses = append(stored.Statuses, status.Data{ID: "resistance"})
		s.Require().NoError(s.characters.SaveCharacter(ctx, stored))
		return
	}
	condition, err := conditions.NewResistanceCondition(conditions.NewResistanceConditionInput{
		MemberID: member, SourceID: casterID, SourceRef: refs.Spells.Resistance(),
	})
	s.Require().NoError(err)
	raw, err := condition.ToJSON()
	s.Require().NoError(err)
	stored.Conditions = append(stored.Conditions, raw)
	s.Require().NoError(s.characters.SaveCharacter(ctx, stored))
}

// reactRow is every VerbReact declaration the member is currently offered,
// narrowed to the first row — this suite never opens two windows on the
// same member at once.
func (s *CastSuite) reactRow(member string) session.Declaration {
	s.T().Helper()
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	for _, declaration := range out.Declarations {
		if declaration.Verb == session.VerbReact {
			return declaration
		}
	}
	return session.Declaration{}
}

// TestBaneOnAResistantTargetStopsAndAsks is the pose, end to end.
func (s *CastSuite) TestBaneOnAResistantTargetStopsAndAsks() {
	fighter := armedFighter("fighter")
	s.sceneWithAllies(castingBardWithSpells("bard", spells.Bane), []*character.Data{fighter}, 4, 10)
	s.holdResistance("fighter", "cleric-1")

	out, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: "bard", DeclarationID: s.castRow(spells.Bane).ID,
		Targets: []string{"fighter"},
	})
	s.Require().NoError(err)

	s.True(out.Posed, "fighter holds a Resistance die against Bane's own save")
	s.Require().NotNil(out.Roll)
	s.Equal(10, *out.Roll)
	s.Require().NotNil(out.Total)
	s.Equal(10-1, *out.Total, "10 rolled, CHA -1, no proficiency")
	s.Equal(refs.Spells.Bane().String(), out.Spell.Ref)
	s.Empty(out.Saved, "no verdict yet")

	row := s.reactRow("fighter")
	s.Require().NotEmpty(row.ID)
	s.True(row.Available)
	s.Require().NotNil(row.Reaction)
	s.Equal(conditions.ResistanceName, row.Reaction.Name)
	s.Equal(status.RefOf(refs.Conditions.Resistance().ID).String(), row.Reaction.Ref, "offered by its status ref")
	s.Equal(session.TargetNone, row.TargetKind)
	s.Equal(session.SlotNone, row.Slot, "answering costs no reaction")

	stored := s.characters.byID["bard"]
	s.Equal(1, stored.Resources[resources.SpellSlotLevel1].Current,
		"the price is paid before the door yields its first step")
}

// TestAnUnresistedBaneIsUnchanged is the regression that matters most: the
// save-offer chain now folds on every save-gated cast, and a target holding
// nothing must resolve in one call exactly as it always did.
func (s *CastSuite) TestAnUnresistedBaneIsUnchanged() {
	fighter := armedFighter("fighter")
	s.sceneWithAllies(castingBardWithSpells("bard", spells.Bane), []*character.Data{fighter}, 4, 10)

	out, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: "bard", DeclarationID: s.castRow(spells.Bane).ID,
		Targets: []string{"fighter"},
	})

	s.Require().NoError(err)
	s.False(out.Posed, "nobody offered anything, so nothing was asked")
	s.Require().NotNil(out.Saved)
	s.Empty(s.reactRow("fighter").ID, "and no window is open")
}

// TestSpendingFinishesTheCastWithTheDieOnIt is the walk's spend branch: the
// die joins fighter's save, and the cast finishes on the far side of it.
func (s *CastSuite) TestSpendingFinishesTheCastWithTheDieOnIt() {
	fighter := armedFighter("fighter")
	s.sceneWithAllies(castingBardWithSpells("bard", spells.Bane), []*character.Data{fighter}, 4, 10, 4)
	s.holdResistance("fighter", "cleric-1")

	_, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: "bard", DeclarationID: s.castRow(spells.Bane).ID,
		Targets: []string{"fighter"},
	})
	s.Require().NoError(err)

	row := s.reactRow("fighter")
	s.Require().NotEmpty(row.ID)
	_, err = s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "fighter", DeclarationID: row.ID, Answer: session.Take(""),
	})
	s.Require().NoError(err)

	saves := s.beats(encounter.BeatSaved)
	s.Require().Len(saves, 1)
	saved := savedOf(s.T(), saves[0])
	s.Equal("fighter", saved.Saver)
	s.Equal(9+4, saved.Total, "10 - 1 CHA plus the offered d4's own face")
	s.True(saved.Succeeded, "13 beats Bane's own DC of 13")

	s.Empty(s.reactRow("fighter").ID, "the window is closed")

	stored, err := s.characters.GetCharacter(context.Background(), "fighter")
	s.Require().NoError(err)
	for _, raw := range stored.Conditions {
		s.NotContains(string(raw), refs.Conditions.Resistance().ID, "the die is spent when it is TAKEN")
	}
}

// TestAKeptOfferOnOneTargetLeavesTheNextTargetToRun is the two-`Request`-
// layer case: fighterA holds a die and poses, fighterA's answer resumes the
// SAME cast, and fighterB — the next target, also holding a die — gets to
// roll and pose in turn rather than being silently skipped.
func (s *CastSuite) TestAKeptOfferOnOneTargetLeavesTheNextTargetToRun() {
	fighterA := armedFighter("fighter-a")
	fighterB := armedFighter("fighter-b")
	s.sceneWithAllies(castingBardWithSpells("bard", spells.Bane),
		[]*character.Data{fighterA, fighterB}, 4, 10, 12, 3)
	s.holdResistance("fighter-a", "cleric-1")
	s.holdResistance("fighter-b", "cleric-1")

	out, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: "bard", DeclarationID: s.castRow(spells.Bane).ID,
		Targets: []string{"fighter-a", "fighter-b"},
	})
	s.Require().NoError(err)
	s.True(out.Posed, "fighter-a holds the die")
	s.Empty(s.beats(encounter.BeatSaved), "no verdict for anybody yet")

	rowA := s.reactRow("fighter-a")
	s.Require().NotEmpty(rowA.ID)
	_, err = s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "fighter-a", DeclarationID: rowA.ID, Answer: session.Decline(),
	})
	s.Require().NoError(err)

	// fighter-a's window is answered, and it did NOT finish the cast:
	// fighter-b's own save just ran and it ALSO holds a die.
	s.Empty(s.reactRow("fighter-a").ID, "fighter-a's window is closed")
	rowB := s.reactRow("fighter-b")
	s.Require().NotEmpty(rowB.ID, "fighter-b's own save posed in turn")
	s.Empty(s.beats(encounter.BeatSaved), "still no verdict — the cast has not finished")

	_, err = s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "fighter-b", DeclarationID: rowB.ID, Answer: session.Take(""),
	})
	s.Require().NoError(err)

	saves := s.beats(encounter.BeatSaved)
	s.Require().Len(saves, 2, "both targets' saves are now on the story, in caller order")
	first := savedOf(s.T(), saves[0])
	s.Equal("fighter-a", first.Saver)
	s.Equal(9, first.Total, "fighter-a kept the die")
	second := savedOf(s.T(), saves[1])
	s.Equal("fighter-b", second.Saver)
	s.Equal(11+3, second.Total, "fighter-b spent it: 12 - 1 CHA plus the offered d4")

	s.Empty(s.reactRow("fighter-b").ID, "fighter-b's window is closed too")
}

// TestKeepingFinishesTheCastWithoutIt is the other branch: the save stays
// whatever it already was, and the die is still in hand afterwards.
func (s *CastSuite) TestKeepingFinishesTheCastWithoutIt() {
	fighter := armedFighter("fighter")
	s.sceneWithAllies(castingBardWithSpells("bard", spells.Bane), []*character.Data{fighter}, 4, 10)
	s.holdResistance("fighter", "cleric-1")

	_, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: "bard", DeclarationID: s.castRow(spells.Bane).ID,
		Targets: []string{"fighter"},
	})
	s.Require().NoError(err)

	row := s.reactRow("fighter")
	_, err = s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "fighter", DeclarationID: row.ID, Answer: session.Decline(),
	})
	s.Require().NoError(err)

	saves := s.beats(encounter.BeatSaved)
	s.Require().Len(saves, 1)
	saved := savedOf(s.T(), saves[0])
	s.Equal(9, saved.Total, "no face joined it")
	s.False(saved.Succeeded, "9 misses Bane's own DC of 13")

	stored, err := s.characters.GetCharacter(context.Background(), "fighter")
	s.Require().NoError(err)
	found := slices.ContainsFunc(stored.Statuses, func(d status.Data) bool { return d.ID == refs.Conditions.Resistance().ID })
	s.True(found, "declining costs nothing")
}

// TestARecastThatStopsToAskTellsTheOldBreakThroughTellConcentration: the bard
// holds Fog Cloud and casts Bane, a second concentration spell, at a fighter
// holding a Resistance die. The price is paid before the door yields, and
// paying for a new concentration ends the old one; so the cloud has ended by
// the time the cast stops to ask. The break has no told unit to ride behind —
// the cast is told only when it ends — so it is told at the pause through the
// encounter's own verb, before any Bane beat, and the cloud closes then.
func (s *CastSuite) TestARecastThatStopsToAskTellsTheOldBreakThroughTellConcentration() {
	// NOT YET LIVE (a finding stopped at the lead): live, the paid recast
	// leaves the cloud standing and tells no concentration end at the pause.
	s.statusesLive = false
	s.sceneWithAllies(castingBardWithSpells("bard", spells.Bane, spells.FogCloud), []*character.Data{armedFighter("fighter")}, 4, 10)
	ctx := context.Background()
	_, err := s.mgr.Cast(ctx, &session.CastInput{Session: "sess", Member: "bard", DeclarationID: s.castRow(spells.FogCloud).ID, Cell: &spatial.Position{X: 20, Y: 1}})
	s.Require().NoError(err)
	for _, member := range []string{"bard", "fighter"} {
		_, err = s.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: member, DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", member)})
		s.Require().NoError(err)
	}
	areas, err := s.mgr.Areas(ctx, &session.ViewInput{Session: "sess", Member: "bard"})
	s.Require().NoError(err)
	s.Require().NotEmpty(areas, "control: the bard's cloud stands")
	s.holdResistance("fighter", "cleric-1")

	out, err := s.mgr.Cast(ctx, &session.CastInput{
		Session: "sess", Member: "bard", DeclarationID: s.castRow(spells.Bane).ID,
		Targets: []string{"fighter"},
	})
	s.Require().NoError(err)
	s.Require().True(out.Posed, "control: Bane stops to ask the fighter")
	areas, err = s.mgr.Areas(ctx, &session.ViewInput{Session: "sess", Member: "bard"})
	s.Require().NoError(err)
	s.Empty(areas, "the paid recast ended the cloud before the cast stopped to ask")

	told := s.beats(encounter.BeatCast, encounter.BeatConcentrationEnded)
	s.Require().NotEmpty(told)
	last := told[len(told)-1]
	s.Equal(encounter.BeatConcentrationEnded, last.Beat, "the old break is told at the pause")
	var ended struct {
		Spell session.SpellRef `json:"spell"`
	}
	last.decode(s.T(), &ended)
	s.Equal(refs.Spells.FogCloud().String(), ended.Spell.Ref, "and it is the cloud's")
	for _, beat := range told {
		if beat.Beat == encounter.BeatCast {
			s.NotEqual(refs.Spells.Bane().String(), castOf(s.T(), beat).Spell.Ref, "no Bane beat is told before the answer")
		}
	}

	_, err = s.mgr.React(ctx, &session.ReactInput{
		Session: "sess", Member: "fighter", DeclarationID: s.reactRow("fighter").ID, Answer: session.Decline(),
	})
	s.Require().NoError(err)
	after := s.beats(encounter.BeatCast, encounter.BeatConcentrationEnded)[len(told):]
	s.Require().Len(after, 1, "the resume tells the cast and nothing about the cloud again")
	s.Equal(encounter.BeatCast, after[0].Beat)
	s.Equal(refs.Spells.Bane().String(), castOf(s.T(), after[0]).Spell.Ref)
}

// TestASaveOfferInsideACastResumesAndTellsTheCastOnce: Bane at two allies, the
// first holding a Resistance die. The cast stops on the first save and tells
// nothing; taking the die resumes the SAME cast, the second target rolls, and
// the one cast beat names both targets — a cast is one told unit.
func (s *CastSuite) TestASaveOfferInsideACastResumesAndTellsTheCastOnce() {
	s.sceneWithAllies(castingBardWithSpells("bard", spells.Bane),
		[]*character.Data{armedFighter("fighter-a"), armedFighter("fighter-b")}, 4, 10, 4, 12)
	s.holdResistance("fighter-a", "cleric-1")

	out, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: "bard", DeclarationID: s.castRow(spells.Bane).ID,
		Targets: []string{"fighter-a", "fighter-b"},
	})
	s.Require().NoError(err)
	s.Require().True(out.Posed, "control: fighter-a is asked about the die")
	s.Empty(s.beats(encounter.BeatCast), "the cast is not told at its pause")

	_, err = s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "fighter-a", DeclarationID: s.reactRow("fighter-a").ID, Answer: session.Take(""),
	})
	s.Require().NoError(err)

	casts := s.beats(encounter.BeatCast)
	s.Require().Len(casts, 1, "one cast beat")
	s.Equal([]string{"fighter-a", "fighter-b"}, castOf(s.T(), casts[0]).Targets, "naming every target, the paused one included")
	s.Len(s.beats(encounter.BeatSaved), 2, "each save told once")
}
