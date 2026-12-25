package session_test

import (
	"context"
	"encoding/json"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

func (s *CastSuite) flareSheet() *character.Data {
	sheet := s.finalizedSpareTheDyingCleric()
	sheet.ActionEconomy = &character.ActionEconomyData{ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1}
	raw, err := json.Marshal(features.WardingFlareData{Ref: refs.Features.WardingFlare(), ID: "warding_flare", Name: "Warding Flare", CharacterID: sheet.ID})
	s.Require().NoError(err)
	sheet.Features = append(sheet.Features, raw)
	sheet.Resources[resources.WardingFlare] = character.RecoverableResourceData{Current: 3, Maximum: 3, ResetType: coreResources.ResetLongRest}
	sheet.Statuses = append(sheet.Statuses, domainReaction(s.T(), classes.LightDomain, 16)...)
	return sheet
}

// swung is the beat words for one weapon swing's outcome.
var swung = []string{string(encounter.OutcomeStruck), string(encounter.OutcomeMissed)}

// flareBeats is the suite member's story beats named one of names.
func (s *CastSuite) flareBeats(names ...string) []witnessed {
	s.T().Helper()
	return beatsNamed(storyBeats(s.T(), s.mgr, "sess", s.member), names...)
}

func (s *CastSuite) flareReaction() session.Declaration {
	offered, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "cleric"})
	s.Require().NoError(err)
	for _, row := range offered.Declarations {
		if row.Verb == session.VerbReact {
			return row
		}
	}
	s.FailNow("missing Warding Flare reaction")
	return session.Declaration{}
}
func (s *CastSuite) TestFlareMonsterTurnReloadResumesWithoutRepeatingAttack() {
	for _, spend := range []bool{true, false} {
		s.Run(map[bool]string{true: "use", false: "decline"}[spend], func() {
			sheet := s.flareSheet()
			sheet.ActionEconomy = nil
			s.scene(sheet, 1, 15, 2, 1, 4, 5)
			ctx := context.Background()
			newManager := func() {
				var err error
				s.mgr, err = session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(s.stream), Seats: s.seats, CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice, TurnDriver: reachlessAttacker{}, Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters})
				s.Require().NoError(err)
			}
			newManager()
			rolls := s.dice.next
			hp := s.characters.byID["cleric"].HitPoints
			_, err := s.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: "cleric", DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", "cleric")})
			s.Require().NoError(err)
			s.Equal(rolls, s.dice.next, "no attack roll before answering")
			s.Equal(hp, s.characters.byID["cleric"].HitPoints)
			s.Empty(s.flareBeats(swung...))
			newManager()
			row := s.flareReaction()
			s.Require().Len(row.Options, 1)
			s.Equal("Warding Flare", row.Reaction.Name)
			in := &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Decline()}
			if spend {
				in.Answer = session.Take("use")
			}
			_, err = s.mgr.React(ctx, in)
			s.Require().NoError(err)
			expected := 3
			if spend {
				expected = 2
			}
			s.Equal(expected, s.characters.byID["cleric"].Resources[resources.WardingFlare].Current)
			s.Equal(2, s.characters.byID["cleric"].Resources[resources.SpellSlotLevel1].Current)
			live := s.flareBeats(swung...)
			s.Require().Len(live, 1)
			_, err = s.mgr.React(ctx, in)
			s.ErrorIs(err, session.ErrNoWindow)
			turn, err := s.mgr.Turn(ctx, &session.TurnInput{Session: "sess", Member: "cleric"})
			s.Require().NoError(err)
			s.Equal("cleric", turn.Active)
			newManager()
			s.Equal(live, s.flareBeats(swung...), "a reload tells the one swing, not a repeat")
		})
	}
}
func (s *CastSuite) TestFlareBeforeSpellAttackUsesSharedCastContinuation() {
	// LEGACY TWIN, on conditions until it is retired: TestFlareBeforeSpellAttackResumesAcrossAReloadOnStatuses runs
	// these claims live; this one stands until that is confirmed claim by claim.
	s.statusesLive = false
	s.sceneWithAllies(castingBardWithSpells("aaron", spells.InflictWounds), []*character.Data{s.flareSheet()}, 6, 15, 1, 1, 1, 1)
	rolls := s.dice.next
	row := s.castRow(spells.InflictWounds)
	out, err := s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "aaron", DeclarationID: row.ID, Targets: []string{"cleric"}})
	s.Require().NoError(err)
	s.True(out.Posed)
	s.Equal(rolls, s.dice.next)
	s.reloadHealingScene()
	react := s.flareReaction()
	_, err = s.mgr.React(context.Background(), &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: react.ID, Answer: session.Take("use")})
	s.Require().NoError(err)
	s.Equal(1, s.characters.byID["aaron"].Resources[resources.SpellSlotLevel1].Current)
	s.Equal(2, s.characters.byID["cleric"].Resources[resources.WardingFlare].Current)
	s.Len(s.flareBeats(encounter.BeatCast), 1)
}

func (s *CastSuite) TestFlareDuringOpportunityAttackResumesWithoutRepeatingStep() {
	// LEGACY TWIN, on conditions until it is retired: TestFlareDuringOpportunityAttackResumesWithoutRepeatingStepOnStatuses runs
	// these claims live; this one stands until that is confirmed claim by claim.
	s.statusesLive = false
	s.scene(s.flareSheet(), 1, 15, 2, 1)
	ctx := context.Background()
	before := s.dice.next
	movement := s.characters.byID["cleric"].ActionEconomy.MovementRemaining
	out, err := s.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "cleric", DeclarationID: currentMoveID(s.T(), s.mgr, "sess", "cleric"), Path: []spatial.Position{{X: 0, Y: 1}}})
	s.Require().NoError(err)
	s.Equal(session.MovementPaused, out.Status)
	s.Equal(before, s.dice.next)
	s.Equal(spatial.Position{X: 1, Y: 1}, s.cellOf("cleric"), "reaction pauses before leaving the cell")
	s.Equal(movement, s.characters.byID["cleric"].ActionEconomy.MovementRemaining, "paused before stepping: unused movement is not charged")
	s.reloadHealingScene()
	row := s.flareReaction()
	_, err = s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Take("use")})
	s.Require().NoError(err)
	s.Len(s.flareBeats(swung...), 1)
	s.Equal(2, s.characters.byID["cleric"].Resources[resources.WardingFlare].Current)
	s.Equal(spatial.Position{X: 0, Y: 1}, s.cellOf("cleric"))
	s.Equal(movement-5, s.characters.byID["cleric"].ActionEconomy.MovementRemaining, "resuming does not pay movement twice")
}

func (s *CastSuite) TestFlareLethalResumeCommitsDefeatAndClosesWindow() {
	for _, spend := range []bool{false, true} {
		s.Run(map[bool]string{false: "decline", true: "use"}[spend], func() {
			rolls := []int{20, 6, 6}
			if spend {
				rolls = []int{20, 20, 6, 6}
			}
			s.scene(s.flareSheet(), 1, rolls...)
			// Wounded after the launch: its first-admission rest would heal her.
			s.characters.byID["cleric"].HitPoints = 1
			ctx := context.Background()
			var err error
			s.mgr, err = session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(s.stream), Seats: s.seats, CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice, TurnDriver: reachlessAttacker{}, Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters})
			s.Require().NoError(err)
			_, err = s.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: "cleric", DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", "cleric")})
			s.Require().NoError(err)
			row := s.flareReaction()
			in := &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Decline()}
			if spend {
				in.Answer = session.Take("use")
			}
			_, err = s.mgr.React(ctx, in)
			s.Require().NoError(err, "a finishing attack must commit rather than resume a closed encounter")
			s.Zero(s.characters.byID["cleric"].HitPoints)
			s.Require().NotNil(s.encounters.byID["sess"].Outcome)
			s.Nil(s.encounters.byID["sess"].Pause)
			s.Len(s.flareBeats(string(encounter.OutcomeStruck)), 1)
			expected := 3
			if spend {
				expected = 2
			}
			s.Equal(expected, s.characters.byID["cleric"].Resources[resources.WardingFlare].Current)
			s.reloadHealingScene()
			_, err = s.mgr.LoadWorldForTest(ctx, "sess")
			s.Require().NoError(err, "closed world reloads")
		})
	}
}

// TestThePendingMovementResumeSavesEachSheetOnce: a resumed walk whose
// reaction damages the walker writes the walker's sheet once for the
// interaction, then once for the walk's own progress.
//
// The resume used to write the interaction's sheets twice: once on the
// resumed output, and again where the movement beats were recorded, which
// saved the same dirty sheets a second time (three writes in all). The
// landing writes them once. The second write here is a different edit — the
// remainder of the walk charging its movement — and is not the duplicate.
func (s *CastSuite) TestThePendingMovementResumeSavesEachSheetOnce() {
	s.scene(s.flareSheet(), 1, 15, 2, 1)
	ctx := context.Background()
	movement := s.characters.byID["cleric"].ActionEconomy.MovementRemaining
	out, err := s.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "cleric", DeclarationID: currentMoveID(s.T(), s.mgr, "sess", "cleric"), Path: []spatial.Position{{X: 0, Y: 1}}})
	s.Require().NoError(err)
	s.Require().Equal(session.MovementPaused, out.Status)
	s.reloadHealingScene()
	row := s.flareReaction()
	hp := s.characters.byID["cleric"].HitPoints
	before := s.characters.saves

	_, err = s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Decline()})
	s.Require().NoError(err)

	s.Less(s.characters.byID["cleric"].HitPoints, hp, "the reaction damaged the walker")
	s.Equal(movement-5, s.characters.byID["cleric"].ActionEconomy.MovementRemaining, "and the walk went on")
	s.Equal(2, s.characters.saves-before, "one write for the interaction, one for the walk's progress")
}

// TestFlareBeforeAPlayersSwingPosesTheWindowAndCommitsThePrice: a player's
// Attack on a target who holds Warding Flare stops before the roll. The
// landing adopts the world the swing produced, writes the attacker's charged
// sheet, poses the target's window and commits — with no die thrown and no
// strike told.
func (s *CastSuite) TestFlareBeforeAPlayersSwingPosesTheWindowAndCommitsThePrice() {
	s.sceneWithAllies(armedFighter("aaron"), []*character.Data{s.flareSheet()}, 1, 15, 2, 1, 4, 5)
	ctx := context.Background()
	rolls := s.dice.next
	actions := s.characters.byID["aaron"].ActionEconomy.ActionsRemaining

	out, err := s.mgr.Attack(ctx, &session.AttackInput{Session: "sess", Attacker: "aaron", Target: "cleric", DeclarationID: currentAttackID(s.T(), s.mgr, "sess", "aaron")})
	s.Require().NoError(err)

	s.True(out.Paused, "the swing stopped to ask before the roll")
	s.Equal(rolls, s.dice.next, "no die was thrown")
	s.Empty(s.flareBeats(swung...), "no strike is told before the answer")
	s.Equal(actions-1, s.characters.byID["aaron"].ActionEconomy.ActionsRemaining, "the price is written to the attacker's sheet")
	s.Contains(out.Saved.Written, "encounter:sess", "the adopted world is committed")
	s.Contains(out.Saved.Written, "session:sess", "and the session record with the window")
	row := s.flareReaction()
	s.Equal("Warding Flare", row.Reaction.Name, "the target is asked")
}

// TestASecondReactionInTheSameStepAsksAgainAfterTheFirstAnswer: the warding
// cleric walks out of two skeletons' reach in one step. The first swing stops
// before its roll to ask about Warding Flare; declining resumes the step, the
// first swing misses, and the second skeleton's swing stops to ask again — a
// resumed step poses its own next window. Declining that one finishes the
// step, telling each swing once.
func (s *CastSuite) TestASecondReactionInTheSameStepAsksAgainAfterTheFirstAnswer() {
	s.sceneWithSecondSkeleton(s.flareSheet(), 1, 1, 1, 1, 1, 1, 1, 1, 1)
	ctx := context.Background()

	out, err := s.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "cleric", DeclarationID: currentMoveID(s.T(), s.mgr, "sess", "cleric"), Path: []spatial.Position{{X: 0, Y: 1}}})
	s.Require().NoError(err)
	s.Require().Equal(session.MovementPaused, out.Status, "control: the first swing asks before its roll")
	s.Empty(s.flareBeats(swung...), "control: nothing has swung")

	first := s.flareReaction()
	_, err = s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: first.ID, Answer: session.Decline()})
	s.Require().NoError(err)
	s.Len(s.flareBeats(swung...), 1, "the first swing is told")
	second := s.flareReaction()
	s.NotEqual(first.ID, second.ID, "the resumed step asked again, on a window of its own")

	_, err = s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: second.ID, Answer: session.Decline()})
	s.Require().NoError(err)
	s.Len(s.flareBeats(swung...), 2, "the second swing is told, the first not again")
	s.Equal(spatial.Position{X: 0, Y: 1}, s.cellOf("cleric"), "and the walk finishes its step")
}
