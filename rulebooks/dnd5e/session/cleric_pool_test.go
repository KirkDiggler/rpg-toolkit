// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// cleric_pool_test.go: the cleric's uses are the sheet's pool, end to end
// through session's verbs (rpg-project#2007). A Light or Tempest cleric made
// through the real draft (testdata/drafted_clerics.md) holds its reaction
// status with no count and the pool of the same name on its sheet; the
// window's price line reads a reaction and one use of the pool, a take
// writes the sheet back one lower, and session states the count nowhere but
// the sheet it writes back. Nothing here sizes, fills or prices the pool:
// the rulebook and resolution do.

// The two drafted clerics' paths.
const (
	draftedLightCleric     = "testdata/drafted_light_cleric.json"
	draftedLightClericWis8 = "testdata/drafted_light_cleric_wis_8.json"
	draftedTempestClericAt = "testdata/drafted_tempest_cleric.json"
)

// reactionAndOneUse is the price line a cleric's reaction window shows: one
// reaction and one charge of the pool, named as the rulebook names it.
func reactionAndOneUse(pool string) []session.CostComponent {
	return []session.CostComponent{
		{Currency: session.CurrencyReaction, Needed: 1},
		{Currency: session.CurrencyCharges, Needed: 1, Label: pool},
	}
}

// skeletonSwingsAtTheDraftedLightCleric is the drafted Light cleric at path
// beside the skeleton, whose own turn swings at her: she ends her turn and
// the swing stops before its roll to ask whether she flares. rolls are the
// dice after initiative.
func (s *CastSuite) skeletonSwingsAtTheDraftedLightCleric(path string, rolls ...int) {
	s.T().Helper()
	sheet := s.draftedCleric(classes.LightDomain, path)
	sheet.ActionEconomy = nil
	s.scene(sheet, 1, rolls...)
	s.onStatusesDriven(reachlessAttacker{})
	_, err := s.mgr.EndTurn(context.Background(), &session.EndTurnInput{Session: "sess", Member: "cleric",
		DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", "cleric")})
	s.Require().NoError(err)
}

// keptAt is the rule the swing's d20 was kept by ("disadvantage",
// "advantage", or "" for a single die), as its beat's calculation tells it.
func keptAt(t testing.TB, swing witnessed) string {
	t.Helper()
	var body struct {
		Calculation struct {
			Components []struct {
				Dice *struct {
					Keep *struct {
						Rule string `json:"rule"`
					} `json:"keep"`
				} `json:"dice"`
			} `json:"components"`
		} `json:"calculation"`
	}
	swing.decode(t, &body)
	for _, component := range body.Calculation.Components {
		if component.Dice != nil && component.Dice.Keep != nil {
			return component.Dice.Keep.Rule
		}
	}
	return ""
}

// requireNoCountOnTheStatus requires the stored member's held status id to
// carry no count: the uses are the sheet's pool.
func (s *CastSuite) requireNoCountOnTheStatus(member, id string) {
	s.T().Helper()
	held, ok := status.Find(s.characters.byID[member].Statuses, id)
	s.Require().True(ok, "%s holds %s", member, id)
	s.Empty(held.Have, "the status holds no count")
	s.NotContains(held.With, "uses", "and was given none")
}

// TestADraftedLightClericIsOfferedWardingFlareAtAReactionAndAUse: a Light
// cleric made through the draft, swung at by the skeleton she can see, is
// asked about Warding Flare; the row's price line reads a reaction and one
// Warding Flare use, a take writes her sheet back with warding_flare one
// lower, and the swing is rolled at disadvantage.
func (s *CastSuite) TestADraftedLightClericIsOfferedWardingFlareAtAReactionAndAUse() {
	// The swing's two d20s (15, 2), kept low: a miss.
	s.skeletonSwingsAtTheDraftedLightCleric(draftedLightCleric, 15, 2, 4, 5)
	s.Equal(3, s.usesLeft("cleric", "warding_flare"), "the draft's pool, full: asking spends nothing")

	row := s.statusReactRow("cleric", "warding_flare")
	s.Equal(session.SlotReaction, row.Slot)
	s.Equal(reactionAndOneUse("Warding Flare"), row.Cost, "the price line: a reaction and one use")
	_, err := s.mgr.React(context.Background(), &session.ReactInput{Session: "sess", Member: "cleric",
		DeclarationID: row.ID, Answer: session.Take("")})
	s.Require().NoError(err)

	s.Equal(2, s.usesLeft("cleric", "warding_flare"), "the sheet is written back one lower")
	s.requireNoCountOnTheStatus("cleric", "warding_flare")
	s.requireTakenBy("warding_flare", "Warding Flare")
	swing := s.flareBeats(swung...)
	s.Require().Len(swing, 1)
	s.Equal("disadvantage", keptAt(s.T(), swing[0]), "the flared swing is rolled at disadvantage")
}

// TestADraftedLightClericWithNoUseLeftIsNotOffered: a Light cleric drafted
// with Wisdom 8 holds one use. She flares the skeleton's first swing; on its
// next turn, her reaction back, she is not asked: the pool is empty, and the
// swing is rolled on one die.
func (s *CastSuite) TestADraftedLightClericWithNoUseLeftIsNotOffered() {
	// The first swing's two d20s (15, 2), kept low: a miss. The second
	// swing's d20 (15) and its damage (2).
	s.skeletonSwingsAtTheDraftedLightCleric(draftedLightClericWis8, 15, 2, 15, 2, 1, 1, 1, 1)
	s.Equal(1, s.usesLeft("cleric", "warding_flare"), "Wisdom 8: the draft gives one use")
	row := s.statusReactRow("cleric", "warding_flare")
	ctx := context.Background()
	_, err := s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Take("")})
	s.Require().NoError(err)
	s.Zero(s.usesLeft("cleric", "warding_flare"), "the one use is spent")

	turn, err := s.mgr.Turn(ctx, &session.TurnInput{Session: "sess", Member: "cleric"})
	s.Require().NoError(err)
	s.Require().Equal("cleric", turn.Active, "the turn comes back to her")
	s.Equal(1, s.characters.byID["cleric"].ActionEconomy.ReactionsRemaining, "her reaction is back")
	hp := s.characters.byID["cleric"].HitPoints
	_, err = s.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: "cleric",
		DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", "cleric")})
	s.Require().NoError(err)

	offered, err := s.mgr.Afford(ctx, &session.AffordInput{Session: "sess", Member: "cleric"})
	s.Require().NoError(err)
	for _, declared := range offered.Declarations {
		s.NotEqual(session.VerbReact, declared.Verb, "with no use left nothing is asked")
	}
	swings := s.flareBeats(swung...)
	s.Require().Len(swings, 2, "the second swing goes on unasked")
	s.Empty(keptAt(s.T(), swings[1]), "and is rolled on one die")
	s.Less(s.characters.byID["cleric"].HitPoints, hp, "it lands")
	s.Zero(s.usesLeft("cleric", "warding_flare"))
}

// TestADraftedTempestClericIsAskedOnceWithTwoChoices: a Tempest cleric made
// through the draft, hit by aaron, is asked one question with two choices,
// priced at a reaction and one Wrath of the Storm use; taking thunder writes
// her sheet back with wrath_of_the_storm one lower.
func (s *CastSuite) TestADraftedTempestClericIsAskedOnceWithTwoChoices() {
	// The attack's 15 hits and its damage die (3); the storm's save (1) and
	// 2d8 (4, 5).
	s.sceneWithAllies(armedFighter("aaron"), []*character.Data{s.draftedCleric(classes.TempestDomain, draftedTempestClericAt)}, 6, 15, 3, 1, 4, 5)
	s.onStatuses()
	ctx := context.Background()
	offered, err := s.mgr.Afford(ctx, &session.AffordInput{Session: "sess", Member: "aaron"})
	s.Require().NoError(err)
	var attack session.Declaration
	for _, row := range offered.Declarations {
		if row.Verb == session.VerbAttack && row.Available {
			attack = row
			break
		}
	}
	s.Require().NotEmpty(attack.ID)
	out, err := s.mgr.Attack(ctx, &session.AttackInput{Session: "sess", Attacker: "aaron", Target: "cleric", DeclarationID: attack.ID})
	s.Require().NoError(err)
	s.Require().True(out.Paused)

	asked, err := s.mgr.Afford(ctx, &session.AffordInput{Session: "sess", Member: "cleric"})
	s.Require().NoError(err)
	var windows []session.Declaration
	for _, row := range asked.Declarations {
		if row.Verb == session.VerbReact {
			windows = append(windows, row)
		}
	}
	s.Require().Len(windows, 1, "one window")
	s.Equal([]string{wrathLightning, wrathThunder}, reactOptionIDs(windows[0]), "two choices")
	s.Equal(reactionAndOneUse("Wrath of the Storm"), windows[0].Cost)
	s.Equal(3, s.usesLeft("cleric", "wrath_of_the_storm"))

	_, err = s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: windows[0].ID, Answer: session.Take(wrathThunder)})
	s.Require().NoError(err)
	s.Equal(2, s.usesLeft("cleric", "wrath_of_the_storm"), "one take spends one use")
	s.requireNoCountOnTheStatus("cleric", "wrath_of_the_storm")
	s.requireTakenBy("wrath_of_the_storm", "Wrath of the Storm")
}

// TestAReloadInThePauseChargesTheSamePrice: the Light cleric's window, read
// again after every store is reloaded in the middle of the pause, states the
// same price, and a take after the reload spends one use, once.
func (s *CastSuite) TestAReloadInThePauseChargesTheSamePrice() {
	s.skeletonSwingsAtTheDraftedLightCleric(draftedLightCleric, 15, 2, 4, 5)
	before := s.statusReactRow("cleric", "warding_flare")

	s.reloadOnStatuses(reachlessAttacker{})
	after := s.statusReactRow("cleric", "warding_flare")
	s.Equal(before.Cost, after.Cost, "the reloaded window states the same price")
	s.Equal(reactionAndOneUse("Warding Flare"), after.Cost)
	_, err := s.mgr.React(context.Background(), &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: after.ID, Answer: session.Take("")})
	s.Require().NoError(err)
	s.Equal(2, s.usesLeft("cleric", "warding_flare"), "the price is paid once")
}

// TestALongRestOnAdmissionFillsThePoolAndTheRowStatesNoCount: the Light
// cleric spends a use in one run, so her stored sheet holds warding_flare 2
// of 3; joining another run takes her long rest (the first-admission rest,
// the one long rest session takes), which fills it, and the join's character
// view shows Warding Flare's row with no count. Session states the count
// nowhere: it is the sheet's pool.
func (s *CastSuite) TestALongRestOnAdmissionFillsThePoolAndTheRowStatesNoCount() {
	s.skeletonSwingsAtTheDraftedLightCleric(draftedLightCleric, 15, 2, 4, 5)
	row := s.statusReactRow("cleric", "warding_flare")
	ctx := context.Background()
	_, err := s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Take("")})
	s.Require().NoError(err)
	s.Require().Equal(2, s.usesLeft("cleric", "warding_flare"), "spent through the verbs")

	s.characters.byID["aaron"] = castingBardWithSpells("aaron")
	sessions, encounters := newFakeSessions(), newFakeEncounters()
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(&fakeStream{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: s.dice, TurnDriver: session.Pass{},
		Sessions: sessions, Encounters: encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	launchScene(s.T(), mgr, scene{
		Session: "elsewhere",
		Field:   encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party:   []sceneSeat{seatAt("aaron", 1, 1)},
	})
	joined, err := mgr.Join(ctx, &session.JoinInput{Session: "elsewhere", Member: "cleric", Position: spatial.Position{X: 3, Y: 1}})
	s.Require().NoError(err)

	s.Equal(3, s.usesLeft("cleric", "warding_flare"), "the long rest fills the pool")
	var flare *session.StatusRow
	for i := range joined.Character.Statuses {
		if joined.Character.Statuses[i].Ref == status.RefOf("warding_flare").String() {
			flare = &joined.Character.Statuses[i]
		}
	}
	s.Require().NotNil(flare, "the view names Warding Flare")
	s.Empty(flare.Have, "with no count: the count is the sheet's pool")
	s.requireNoCountOnTheStatus("cleric", "warding_flare")
}

// TestAShortRestLeavesTheClericsPoolSpent: a drafted Light cleric whose
// warding_flare is spent to 1 of 3 short-rests through session's rest verb;
// the rulebook gives the pool no short-rest line, so it stays at 1. The spend
// is laid on the stored sheet after the launch (whose long rest would fill
// it), as the suite lays every sheet: a reaction cannot be spent out of a
// fight, and a rest cannot be taken in one.
func (s *RestSuite) TestAShortRestLeavesTheClericsPoolSpent() {
	cleric := draftedSheet(s.T(), draftedLightCleric)
	cleric.ID, cleric.PlayerID = "alice", "player-alice"
	pool := cleric.Resources[resources.WardingFlare]
	s.Require().Equal(3, pool.Maximum, "the draft's pool")
	pool.Current = 1
	cleric.Resources[resources.WardingFlare] = pool
	s.start(freeRoamDuelWorld(), cleric, armedFighter("bob"))

	_, err := s.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "alice"}},
	})
	s.Require().NoError(err)
	s.Equal(character.RecoverableResourceData{Current: 1, Maximum: 3}, s.stored("alice").Resources[resources.WardingFlare],
		"a short rest leaves the pool spent")
}
