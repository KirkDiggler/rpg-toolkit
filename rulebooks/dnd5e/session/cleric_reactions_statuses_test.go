package session_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"slices"
	"testing"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
	"github.com/stretchr/testify/require"
)

// The cleric's reactions on statuses: twins of the Warding Flare and Wrath of
// the Storm tests in warding_flare_test.go and tempest_test.go, whose legacy
// versions are retired. On statuses the reaction is the status's offer:
// Warding Flare is a lone offer with no choices (its row has no options and a
// bare take takes it); Wrath of the Storm is one ask whose choices are its
// offers' full For strings; Wrath is asked after the hit's damage; and
// a reaction's uses are the sheet's pool of the status's name, which its
// offer costs (rpg-project#1964); the status holds no count.

// The choice ids of Wrath of the Storm's one ask on statuses.
const (
	wrathLightning = "wrath of the storm: lightning"
	wrathThunder   = "wrath of the storm: thunder"
)

// reloadOnStatuses is [CastSuite.reloadHealingScene] on statuses: every
// store is copied, as a later request reads it, and the host comes back live
// with driver deciding the monsters' turns.
func (s *CastSuite) reloadOnStatuses(driver session.TurnDriver) {
	s.T().Helper()
	s.reloadHealingScene()
	s.onStatusesDriven(driver)
}

// usesLeft is the uses left of the reaction status id on the stored
// member's sheet: the sheet's pool of the same name, which the status's
// offer costs (rpg-project#1964); the status itself holds no count. It fails
// the test when the sheet holds no such pool.
func (s *CastSuite) usesLeft(member, id string) int {
	s.T().Helper()
	stored, err := s.characters.GetCharacter(context.Background(), member)
	s.Require().NoError(err)
	pool, ok := stored.Resources[coreResources.ResourceKey(id)]
	if !ok {
		s.FailNow("the member's sheet holds no " + id + " pool")
	}
	return pool.Current
}

// statusReactRow is the member's react row for the status id, which must be shown.
func (s *CastSuite) statusReactRow(member, id string) session.Declaration {
	s.T().Helper()
	offered, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	for _, row := range offered.Declarations {
		if row.Verb == session.VerbReact && row.Reaction != nil && row.Reaction.Ref == status.RefOf(id).String() {
			return row
		}
	}
	s.FailNow("no react row for " + id)
	return session.Declaration{}
}

// TestAWalkTriggeredFlareWaitsForASeatedClericAndIsTakenForAnUnseatedOne:
// the cleric's step out of the skeleton's reach provokes its swing, and her
// Warding Flare is offered by the step's hearing. Seated in the session, she
// is asked: the walk pauses before she leaves her cell, nothing is rolled
// and no movement is paid. With no seat (nobody to ask) the offer is taken:
// the flare is spent and the walk goes on.
func (s *CastSuite) TestAWalkTriggeredFlareWaitsForASeatedClericAndIsTakenForAnUnseatedOne() {
	ctx := context.Background()
	s.Run("seated", func() {
		s.scene(s.flareSheet(), 1, 15, 2, 1)
		s.onStatuses()
		before := s.dice.next
		out, err := s.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "cleric",
			DeclarationID: currentMoveID(s.T(), s.mgr, "sess", "cleric"), Path: []spatial.Position{{X: 0, Y: 1}}})
		s.Require().NoError(err)
		s.Equal(session.MovementPaused, out.Status, "a seated cleric is asked")
		s.Equal(before, s.dice.next, "nothing is rolled before her answer")
		s.Equal(spatial.Position{X: 1, Y: 1}, s.cellOf("cleric"))
		s.Equal(3, s.usesLeft("cleric", "warding_flare"))
		s.statusReactRow("cleric", "warding_flare")
		s.Empty(s.takenBeats("warding_flare"), "a pause takes nothing")
	})
	s.Run("unseated", func() {
		s.scene(s.flareSheet(), 1, 15, 2, 1)
		s.seats = newFakeSeats()
		s.onStatuses()
		out, err := s.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "cleric",
			DeclarationID: currentMoveID(s.T(), s.mgr, "sess", "cleric"), Path: []spatial.Position{{X: 0, Y: 1}}})
		s.Require().NoError(err)
		s.NotEqual(session.MovementPaused, out.Status, "with nobody to ask the offer is taken")
		s.Equal(2, s.usesLeft("cleric", "warding_flare"), "and the flare is spent")
		s.Equal(spatial.Position{X: 0, Y: 1}, s.cellOf("cleric"))
		s.Len(s.flareBeats(swung...), 1)
		taken := s.requireTakenBy("warding_flare", "Warding Flare")
		s.Less(taken.Seq, s.firstSeq(swung...), "the take is told ahead of the swing it hindered")
	})
}

// TestFlareDuringOpportunityAttackResumesWithoutRepeatingStepOnStatuses is
// TestFlareDuringOpportunityAttackResumesWithoutRepeatingStep on statuses:
// the walk pauses before the step, and a bare take after a reload spends one
// use of the sheet's pool, tells the one swing and finishes the step,
// paying its movement once.
func (s *CastSuite) TestFlareDuringOpportunityAttackResumesWithoutRepeatingStepOnStatuses() {
	s.scene(s.flareSheet(), 1, 15, 2, 1)
	s.onStatuses()
	ctx := context.Background()
	movement := s.characters.byID["cleric"].ActionEconomy.MovementRemaining
	out, err := s.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "cleric",
		DeclarationID: currentMoveID(s.T(), s.mgr, "sess", "cleric"), Path: []spatial.Position{{X: 0, Y: 1}}})
	s.Require().NoError(err)
	s.Require().Equal(session.MovementPaused, out.Status)
	s.Equal(movement, s.characters.byID["cleric"].ActionEconomy.MovementRemaining, "paused before stepping")

	s.reloadOnStatuses(session.Pass{})
	row := s.statusReactRow("cleric", "warding_flare")
	s.Empty(row.Options, "a lone offer has no choices")
	_, err = s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Take("")})
	s.Require().NoError(err)
	s.Len(s.flareBeats(swung...), 1)
	taken := s.requireTakenBy("warding_flare", "Warding Flare")
	s.Less(taken.Seq, s.firstSeq(swung...), "the take is told ahead of the swing it hindered")
	s.Equal(2, s.usesLeft("cleric", "warding_flare"))
	s.Equal(spatial.Position{X: 0, Y: 1}, s.cellOf("cleric"))
	s.Equal(movement-5, s.characters.byID["cleric"].ActionEconomy.MovementRemaining, "resuming does not pay movement twice")
}

// TestFlareBeforeSpellAttackResumesAcrossAReloadOnStatuses is
// TestFlareBeforeSpellAttackUsesSharedCastContinuation on statuses: the cast
// waits on the flare unrolled, and a bare take after a reload lands the one
// cast, paid once, with one use spent from the sheet's pool.
func (s *CastSuite) TestFlareBeforeSpellAttackResumesAcrossAReloadOnStatuses() {
	s.sceneWithAllies(castingBardWithSpells("aaron", spells.InflictWounds), []*character.Data{s.flareSheet()}, 6, 15, 1, 1, 1, 1)
	s.onStatuses()
	rolls := s.dice.next
	out, err := s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "aaron",
		DeclarationID: s.castRow(spells.InflictWounds).ID, Targets: []string{"cleric"}})
	s.Require().NoError(err)
	s.True(out.Posed)
	s.Equal(rolls, s.dice.next)

	s.reloadOnStatuses(session.Pass{})
	row := s.statusReactRow("cleric", "warding_flare")
	s.Empty(row.Options)
	_, err = s.mgr.React(context.Background(), &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Take("")})
	s.Require().NoError(err)
	s.Equal(1, s.characters.byID["aaron"].Resources[resources.SpellSlotLevel1].Current)
	s.Equal(2, s.usesLeft("cleric", "warding_flare"))
	s.Len(s.flareBeats(encounter.BeatCast), 1)
	taken := s.requireTakenBy("warding_flare", "Warding Flare")
	s.Less(taken.Seq, s.firstSeq(swung...), "taken before the roll, told ahead of the hit it hindered")
}

// TestFlareMonsterTurnReloadResumesWithoutRepeatingAttackOnStatuses is
// TestFlareMonsterTurnReloadResumesWithoutRepeatingAttack on statuses: the
// skeleton's swing waits on the flare unrolled; taken (bare) or declined
// after a reload, it is told once, the pool spends one use only when taken,
// a second answer finds no window, and the turn comes back to the cleric.
func (s *CastSuite) TestFlareMonsterTurnReloadResumesWithoutRepeatingAttackOnStatuses() {
	for _, take := range []bool{true, false} {
		s.Run(map[bool]string{true: "take", false: "decline"}[take], func() {
			sheet := s.flareSheet()
			sheet.ActionEconomy = nil
			s.scene(sheet, 1, 15, 2, 1, 4, 5)
			s.onStatusesDriven(reachlessAttacker{})
			ctx := context.Background()
			rolls := s.dice.next
			hp := s.characters.byID["cleric"].HitPoints
			_, err := s.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: "cleric",
				DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", "cleric")})
			s.Require().NoError(err)
			s.Equal(rolls, s.dice.next, "no attack roll before answering")
			s.Equal(hp, s.characters.byID["cleric"].HitPoints)
			s.Empty(s.flareBeats(swung...))

			s.reloadOnStatuses(reachlessAttacker{})
			row := s.statusReactRow("cleric", "warding_flare")
			s.Empty(row.Options, "a lone offer has no choices")
			in := &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Decline()}
			if take {
				in.Answer = session.Take("")
			}
			_, err = s.mgr.React(ctx, in)
			s.Require().NoError(err)
			uses := 3
			if take {
				uses = 2
			}
			s.Equal(uses, s.usesLeft("cleric", "warding_flare"))
			live := s.flareBeats(swung...)
			s.Require().Len(live, 1)
			if take {
				s.requireTakenBy("warding_flare", "Warding Flare")
			} else {
				s.Empty(s.takenBeats("warding_flare"), "a decline is silent")
			}
			_, err = s.mgr.React(ctx, in)
			s.ErrorIs(err, session.ErrNoWindow)
			turn, err := s.mgr.Turn(ctx, &session.TurnInput{Session: "sess", Member: "cleric"})
			s.Require().NoError(err)
			s.Equal("cleric", turn.Active)
			s.reloadOnStatuses(reachlessAttacker{})
			s.Equal(live, s.flareBeats(swung...), "a reload tells the one swing, not a repeat")
			if take {
				s.requireTakenBy("warding_flare", "Warding Flare")
			}
		})
	}
}

// TestFlareLethalResumeCommitsDefeatAndClosesWindowOnStatuses is
// TestFlareLethalResumeCommitsDefeatAndClosesWindow on statuses: a swing
// that drops the cleric, flared or not, commits the defeat and closes the
// fight instead of resuming it.
func (s *CastSuite) TestFlareLethalResumeCommitsDefeatAndClosesWindowOnStatuses() {
	for _, take := range []bool{false, true} {
		s.Run(map[bool]string{false: "decline", true: "take"}[take], func() {
			rolls := []int{20, 6, 6}
			if take {
				rolls = []int{20, 20, 6, 6}
			}
			s.scene(s.flareSheet(), 1, rolls...)
			s.characters.byID["cleric"].HitPoints = 1
			s.onStatusesDriven(reachlessAttacker{})
			ctx := context.Background()
			_, err := s.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: "cleric",
				DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", "cleric")})
			s.Require().NoError(err)
			row := s.statusReactRow("cleric", "warding_flare")
			in := &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Decline()}
			if take {
				in.Answer = session.Take("")
			}
			_, err = s.mgr.React(ctx, in)
			s.Require().NoError(err, "a finishing attack must commit rather than resume a closed encounter")
			s.Zero(s.characters.byID["cleric"].HitPoints)
			s.Require().NotNil(s.encounters.byID["sess"].Outcome)
			s.Nil(s.encounters.byID["sess"].Pause)
			s.Len(s.flareBeats(string(encounter.OutcomeStruck)), 1)
			uses := 3
			if take {
				uses = 2
			}
			s.Equal(uses, s.usesLeft("cleric", "warding_flare"))
			if take {
				s.requireTakenBy("warding_flare", "Warding Flare")
			} else {
				s.Empty(s.takenBeats("warding_flare"), "a decline is silent")
			}
			s.reloadOnStatuses(reachlessAttacker{})
			_, err = s.mgr.LoadWorldForTest(ctx, "sess")
			s.Require().NoError(err, "closed world reloads")
		})
	}
}

// TestWrathPublicAttackReactPersistsWithoutRepeatingHitOnStatuses is
// TestWrathPublicAttackReactPersistsWithoutRepeatingHit on statuses: the
// fighter's hit on the cleric is asked about after its damage, as one ask
// whose choices are the two offers' For strings. A choice not offered and a
// bare take (the ask has choices) are refused and change nothing; an answer
// after a reload lands the hit once and the chosen damage on the fighter
// (none when held), spending one use from the sheet's pool only when taken.
func (s *CastSuite) TestWrathPublicAttackReactPersistsWithoutRepeatingHitOnStatuses() {
	for _, choice := range []string{"thunder", "lightning", "thunder-save", "hold"} {
		s.Run(choice, func() {
			saveRoll := 1
			if choice == "thunder-save" {
				saveRoll = 20
			}
			// The attack's 15 hits and its damage die (3) is rolled; the storm
			// hears the hurt, so its save and 2d8 (4, 5) come after it.
			s.sceneWithAllies(armedFighter("aaron"), []*character.Data{s.tempestSheet()}, 6, 15, 3, saveRoll, 4, 5)
			s.onStatuses()
			ctx := context.Background()
			hp := s.characters.byID["cleric"].HitPoints
			attackerHP := s.characters.byID["aaron"].HitPoints
			var attack session.Declaration
			offered, err := s.mgr.Afford(ctx, &session.AffordInput{Session: "sess", Member: "aaron"})
			s.Require().NoError(err)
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
			struck := hp - s.characters.byID["cleric"].HitPoints
			s.Positive(struck, "asked after the hit's damage: the blow has landed at the pause")

			s.reloadOnStatuses(session.Pass{})
			row := s.statusReactRow("cleric", "wrath_of_the_storm")
			s.Equal([]string{wrathLightning, wrathThunder}, reactOptionIDs(row))
			rolls := s.dice.next
			for _, refused := range []string{"not-offered", "thunder", ""} {
				_, err = s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Take(refused)})
				s.ErrorIs(err, session.ErrNotOffered, "%q is not one of the ask's choices", refused)
			}
			s.Equal(rolls, s.dice.next)
			s.Equal(3, s.usesLeft("cleric", "wrath_of_the_storm"))
			s.Empty(s.takenBeats("wrath_of_the_storm"), "a refused answer takes nothing")

			in := &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Take(wrathThunder)}
			switch choice {
			case "lightning":
				in.Answer = session.Take(wrathLightning)
			case "hold":
				in.Answer = session.Decline()
			}
			_, err = s.mgr.React(ctx, in)
			s.Require().NoError(err)
			damage, uses := 9, 2
			switch choice {
			case "thunder-save":
				damage = 4
			case "hold":
				damage, uses = 0, 3
			}
			s.Equal(attackerHP-damage, s.characters.byID["aaron"].HitPoints)
			s.Equal(hp-struck, s.characters.byID["cleric"].HitPoints, "the answer lands no second blow")
			s.Equal(uses, s.usesLeft("cleric", "wrath_of_the_storm"))
			if choice == "hold" {
				s.Empty(s.takenBeats("wrath_of_the_storm"), "a decline is silent")
			} else {
				taken := s.requireTakenBy("wrath_of_the_storm", "Wrath of the Storm")
				s.Less(taken.Seq, s.firstSeq(encounter.BeatSaved), "the take is told ahead of the save it caused")
				damageType := map[string]string{"thunder": "thunder", "lightning": "lightning", "thunder-save": "thunder"}[choice]
				s.requireWrathRow(wrathRow{attacker: "aaron", damageType: damageType, saveMade: choice == "thunder-save", damage: damage})
			}
			_, err = s.mgr.React(ctx, in)
			s.ErrorIs(err, session.ErrNoWindow)
			s.Equal(hp-struck, s.characters.byID["cleric"].HitPoints, "the hit never repeats")
			s.Equal(uses, s.usesLeft("cleric", "wrath_of_the_storm"))
		})
	}
}

// TestWrathMonsterTurnReloadResumesWithoutSecondStrikeOnStatuses is
// TestWrathMonsterTurnReloadResumesWithoutSecondStrike on statuses: the
// skeleton's hit is asked about after its damage; thunder taken after a
// reload strikes nothing again, closes the pause and gives the turn back.
func (s *CastSuite) TestWrathMonsterTurnReloadResumesWithoutSecondStrikeOnStatuses() {
	// The swing's 15 hits and its damage die (5) is rolled before the
	// storm's save (2) and 2d8 (1, 4).
	s.scene(s.tempestSheet(), 1, 15, 5, 2, 1, 4)
	s.onStatusesDriven(reachlessAttacker{})
	ctx := context.Background()
	hp := s.characters.byID["cleric"].HitPoints
	_, err := s.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: "cleric",
		DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", "cleric")})
	s.Require().NoError(err)
	s.Require().NotNil(s.encounters.byID["sess"].Pause)
	struck := hp - s.characters.byID["cleric"].HitPoints
	s.Positive(struck, "asked after the hit's damage: the strike has landed at the pause")

	s.reloadOnStatuses(reachlessAttacker{})
	row := s.statusReactRow("cleric", "wrath_of_the_storm")
	s.Equal([]string{wrathLightning, wrathThunder}, reactOptionIDs(row))
	_, err = s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Take(wrathThunder)})
	s.Require().NoError(err)
	s.Equal(hp-struck, s.characters.byID["cleric"].HitPoints, "the answer lands no second strike")
	s.Len(s.flareBeats(string(encounter.OutcomeStruck)), 1, "once")
	s.Equal(2, s.usesLeft("cleric", "wrath_of_the_storm"))
	taken := s.requireTakenBy("wrath_of_the_storm", "Wrath of the Storm")
	s.Less(taken.Seq, s.firstSeq(encounter.BeatSaved), "the take is told ahead of the save it caused")
	s.requireTriggerTakeConsequence(taken, encounter.BeatSaved, string(encounter.OutcomeStruck))
	s.requireWrathRow(wrathRow{attacker: "skeleton", damageType: "thunder", damage: 5})
	s.Nil(s.encounters.byID["sess"].Pause)
	turn, err := s.mgr.Turn(ctx, &session.TurnInput{Session: "sess", Member: "cleric"})
	s.Require().NoError(err)
	s.Equal("cleric", turn.Active)
}

// TestWrathAfterSpellAttackRecordsOneCastAndReactionOnStatuses is
// TestWrathAfterSpellAttackRecordsOneCastAndReaction on statuses: Inflict
// Wounds' hit on the cleric is asked about after its damage; lightning taken
// after a reload records one cast, the reactor's one take of it and the
// save it caused, the slot paid once and
// one use spent from the sheet's pool.
func (s *CastSuite) TestWrathAfterSpellAttackRecordsOneCastAndReactionOnStatuses() {
	// The spell's 15 hits and its 3d10 (1, 1, 1) is rolled before the
	// storm's save (1) and 2d8 (1, 1).
	s.sceneWithAllies(castingBardWithSpells("aaron", spells.InflictWounds), []*character.Data{s.tempestSheet()}, 6, 15, 1, 1, 1, 1, 1, 1)
	s.onStatuses()
	hp := s.characters.byID["cleric"].HitPoints
	out, err := s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "aaron",
		DeclarationID: s.castRow(spells.InflictWounds).ID, Targets: []string{"cleric"}})
	s.Require().NoError(err)
	s.True(out.Posed)
	struck := hp - s.characters.byID["cleric"].HitPoints
	s.Positive(struck, "asked after the hit's damage: the spell's damage has landed at the pause")

	s.reloadOnStatuses(session.Pass{})
	row := s.statusReactRow("cleric", "wrath_of_the_storm")
	s.Equal([]string{wrathLightning, wrathThunder}, reactOptionIDs(row))
	_, err = s.mgr.React(context.Background(), &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Take(wrathLightning)})
	s.Require().NoError(err)
	s.Equal(hp-struck, s.characters.byID["cleric"].HitPoints, "the answer lands no second blow")
	s.Equal(1, s.characters.byID["aaron"].Resources[resources.SpellSlotLevel1].Current)
	s.Equal(2, s.usesLeft("cleric", "wrath_of_the_storm"))
	s.Len(s.beats(encounter.BeatCast), 1)
	s.Len(s.beats(encounter.BeatSaved), 1, "the one reaction's save is told once")
	taken := s.requireTakenBy("wrath_of_the_storm", "Wrath of the Storm")
	s.Less(taken.Seq, s.firstSeq(encounter.BeatSaved), "the take is told ahead of the save it caused")
	s.requireTriggerTakeConsequence(taken, encounter.BeatSaved, encounter.BeatCast)
	s.requireTriggerTakeConsequence(taken, encounter.BeatSaved, string(encounter.OutcomeStruck))
	s.requireWrathRow(wrathRow{attacker: "aaron", damageType: "lightning", damage: 2})
}

// TestAGuidingBoltWhoseHitPausesForWrathTellsOneCast: aaron's Guiding Bolt
// hits the Tempest cleric and is asked about Wrath of the Storm after its
// damage. The cast beat is told at the pause, once; on the answer the bolt's
// mark lands on the Continued half and is told as what it is, a status
// given to the cleric, after the cast beat it follows, and no second cast
// beat is told (one cast, one told unit: the lead's ruling).
func (s *CastSuite) TestAGuidingBoltWhoseHitPausesForWrathTellsOneCast() {
	// The bolt's 15 hits and its 4d6 (1, 1, 1, 1) is rolled before the
	// storm's save (1) and 2d8 (1, 1).
	s.sceneWithAllies(castingBardWithSpells("aaron", spells.GuidingBolt), []*character.Data{s.tempestSheet()}, 6, 15, 1, 1, 1, 1, 1, 1, 1)
	s.onStatuses()
	out, err := s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "aaron",
		DeclarationID: s.castRow(spells.GuidingBolt).ID, Targets: []string{"cleric"}})
	s.Require().NoError(err)
	s.Require().True(out.Posed, "the hit asks the cleric about Wrath")
	casts := s.beats(encounter.BeatCast)
	s.Require().Len(casts, 1, "the cast is told at the pause")
	s.False(s.holdsStatus("cleric", "guiding_bolt"), "the mark lands on the answer, not before")

	row := s.statusReactRow("cleric", "wrath_of_the_storm")
	_, err = s.mgr.React(context.Background(), &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Decline()})
	s.Require().NoError(err)

	s.Len(s.beats(encounter.BeatCast), 1, "the answer tells no second cast")
	s.True(s.holdsStatus("cleric", "guiding_bolt"), "the bolt's mark landed on the Continued half")
	given := 0
	for _, beat := range s.beats(encounter.BeatActivationResult) {
		result := resultOf(s.T(), beat)
		if result.Ref != status.RefOf("guiding_bolt").String() {
			continue
		}
		given++
		s.Equal(encounter.ResultStatusGiven, result.Kind, "told as a status given")
		s.Equal("cleric", result.Target)
		s.Equal("aaron", result.Actor)
		s.Greater(beat.Seq, casts[0].Seq, "after the cast beat it follows")
	}
	s.Equal(1, given, "the mark is told once")
}

// TestAWalkThatPausesOnItsSecondReactionTellsBothOnStatuses is
// TestAWalkThatPausesOnItsSecondReactionTellsBoth on statuses: the first
// skeleton's swing misses and the second's hits, which asks the walker about
// Wrath of the Storm after its damage. Both swings settled before the pause
// and both are told at it, each where it settled; the answer tells neither
// again.
func (s *CastSuite) TestAWalkThatPausesOnItsSecondReactionTellsBothOnStatuses() {
	s.sceneWithSecondSkeleton(s.tempestSheet(), 1, 1, 15, 3, 3, 3, 3, 3, 3, 3, 3)
	s.onStatuses()
	ctx := context.Background()
	out, err := s.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "cleric",
		DeclarationID: currentMoveID(s.T(), s.mgr, "sess", "cleric"), Path: []spatial.Position{{X: 0, Y: 1}}})
	s.Require().NoError(err)
	s.Require().Equal(session.MovementPaused, out.Status, "the second reaction asks the walker")
	struck, missed := string(encounter.OutcomeStruck), string(encounter.OutcomeMissed)
	told := s.beats(struck, missed)
	s.Require().Len(told, 2, "the miss and the hit, both settled, are told at the pause")
	s.Equal(missed, told[0].Beat)
	s.Equal(struck, told[1].Beat)

	row := s.statusReactRow("cleric", "wrath_of_the_storm")
	_, err = s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Decline()})
	s.Require().NoError(err)
	told = s.beats(struck, missed)
	s.Require().Len(told, 2, "the answer tells neither swing again")
	s.Equal(missed, told[0].Beat)
	s.Equal(struck, told[1].Beat)
	s.Empty(s.takenBeats("wrath_of_the_storm"), "a decline is silent")
}

// reactOptionIDs is the ids of a react row's choices, in order.
func reactOptionIDs(row session.Declaration) []string {
	ids := make([]string, 0, len(row.Options))
	for _, option := range row.Options {
		ids = append(ids, option.ID)
	}
	return ids
}

// TestWrathWindowCarriesProseAcrossReloadOnStatuses is
// TestCastOfferWindowCarriesProseAcrossReload on statuses: the spell
// attack's hit asks about the status's Wrath of the Storm, described, with
// its two choices each called and described in the offer's own words, and
// a reload shows the same row.
func (s *CastSuite) TestWrathWindowCarriesProseAcrossReloadOnStatuses() {
	s.sceneWithAllies(castingBardWithSpells("aaron", spells.InflictWounds), []*character.Data{s.tempestSheet()}, 6, 15, 1, 1, 1, 1, 4, 5)
	s.onStatuses()
	out, err := s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "aaron",
		DeclarationID: s.castRow(spells.InflictWounds).ID, Targets: []string{"cleric"}})
	s.Require().NoError(err)
	s.Require().True(out.Posed, "precondition: the cast stopped to ask")

	before := s.statusReactRow("cleric", "wrath_of_the_storm")
	s.Require().NotNil(before.Information)
	s.NotEmpty(before.Information.Description, "the offer is described")
	s.requireWrathChoicesInTheirOwnWords(before)

	s.reloadOnStatuses(session.Pass{})
	after := s.statusReactRow("cleric", "wrath_of_the_storm")
	s.Equal(before.ID, after.ID)
	s.Equal(before.Information, after.Information)
	s.Equal(before.Options, after.Options)
}

// TestPendingAttackWindowCarriesProseAcrossReloadOnStatuses is
// TestPendingAttackWindowCarriesProseAcrossReload on statuses: the second
// skeleton's hit during the cleric's walk asks about the status's Wrath of
// the Storm, described, with its two choices each called and described in
// the offer's own words, and a reload shows the same row.
func (s *CastSuite) TestPendingAttackWindowCarriesProseAcrossReloadOnStatuses() {
	s.sceneWithSecondSkeleton(s.tempestSheet(), 1, 1, 15, 3, 3, 3, 3, 3, 3, 3, 3)
	s.onStatuses()
	out, err := s.mgr.Move(context.Background(), &session.MoveInput{Session: "sess", Member: "cleric",
		DeclarationID: currentMoveID(s.T(), s.mgr, "sess", "cleric"), Path: []spatial.Position{{X: 0, Y: 1}}})
	s.Require().NoError(err)
	s.Require().Equal(session.MovementPaused, out.Status, "precondition: the walk stopped to ask")

	before := s.statusReactRow("cleric", "wrath_of_the_storm")
	s.Require().NotNil(before.Information)
	s.NotEmpty(before.Information.Description, "the offer is described")
	s.requireWrathChoicesInTheirOwnWords(before)

	s.reloadOnStatuses(session.Pass{})
	after := s.statusReactRow("cleric", "wrath_of_the_storm")
	s.Equal(before.ID, after.ID)
	s.Equal(before.Information, after.Information)
	s.Equal(before.Options, after.Options)
}

// TestAMonsterTurnWrathRowKeepsItsProseAcrossReloadOnStatuses is
// TestReactWindowKeepsOfferAndOptionProseAcrossReload on statuses, with the
// cleric seated in the shared seat store (the legacy test's own seat store
// leaves her unseated, and on statuses an unseated creature's offer is taken,
// not posed): the skeleton's hit asks her about the status's Wrath of the
// Storm, described with no details, with its two choices, and a reload shows
// the same row.
func (s *CastSuite) TestAMonsterTurnWrathRowKeepsItsProseAcrossReloadOnStatuses() {
	s.scene(s.tempestSheet(), 1, 15, 2, 1, 4, 5)
	s.onStatusesDriven(reachlessAttacker{})
	_, err := s.mgr.EndTurn(context.Background(), &session.EndTurnInput{Session: "sess", Member: "cleric",
		DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", "cleric")})
	s.Require().NoError(err)

	before := s.statusReactRow("cleric", "wrath_of_the_storm")
	s.Require().NotNil(before.Information)
	s.NotEmpty(before.Information.Description, "the status that offers the reaction authors its prose")
	s.Empty(before.Information.Details)
	s.requireWrathChoicesInTheirOwnWords(before)

	s.reloadOnStatuses(reachlessAttacker{})
	after := s.statusReactRow("cleric", "wrath_of_the_storm")
	s.Equal(before.ID, after.ID)
	s.Equal(before.Information, after.Information)
	s.Equal(before.Options, after.Options)
}

// statusesPostHitWindow is [realPostHitWindow] on statuses: the stored
// window a skeleton's driven hit poses for a seated Tempest cleric holding
// Wrath of the Storm as a status, stopped at the pause.
func statusesPostHitWindow(t *testing.T) map[string]any {
	t.Helper()
	wrath := &CastSuite{}
	wrath.SetT(t)
	wrath.scene(wrath.tempestSheet(), 1, 15, 2, 1, 4, 5)
	wrath.onStatusesDriven(reachlessAttacker{})
	_, err := wrath.mgr.EndTurn(context.Background(), &session.EndTurnInput{Session: "sess", Member: "cleric",
		DeclarationID: currentEndTurnID(t, wrath.mgr, "sess", "cleric")})
	require.NoError(t, err)
	for _, window := range wrath.sessions.byID["sess"].Windows.Windows {
		if string(window.Audience) != "cleric" {
			continue
		}
		var posed map[string]any
		require.NoError(t, json.Unmarshal(window.Payload, &posed))
		return posed
	}
	require.FailNow(t, "the Wrath scene posed no window to the cleric")
	return nil
}

// TestAPostHitAnswerDuringAHeldDirectiveResumesTheDirectiveOnStatuses is
// TestAPostHitAnswerDuringAHeldDirectiveResumesTheDirective on statuses: the
// whisper's flight is held on the fighter's opportunity attack, her window
// is swapped in the stored record for a statuses Wrath of the Storm window
// (minted by a seated cleric's real pose), and declining it resumes the held
// directive: the walk finishes its thirty feet and the table moves again.
func (s *CastPauseSuite) TestAPostHitAnswerDuringAHeldDirectiveResumesTheDirectiveOnStatuses() {
	s.oneFighterScene()
	for _, sheet := range s.characters.byID {
		toStatuses(sheet)
	}
	s.Require().NoError(npcsToStatuses(s.sessions))
	var err error
	s.mgr, err = newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: whisperDice{}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)

	out, err := s.whisper()
	s.Require().NoError(err)
	s.Require().True(out.Paused, "the flight is held on the fighter's question")

	// On statuses the frozen courier resumes over its participants, so the
	// minted window is re-addressed whole: every "cleric" it names becomes
	// the fighter (the skeleton is "skeleton" in both scenes).
	payload, err := json.Marshal(readdressed(statusesPostHitWindow(s.T()), "cleric", "fighter"))
	s.Require().NoError(err)
	stored := s.sessions.byID["sess"]
	swapped := false
	for i := range stored.Windows.Windows {
		if string(stored.Windows.Windows[i].Audience) == "fighter" {
			stored.Windows.Windows[i].Payload = payload
			swapped = true
		}
	}
	s.Require().True(swapped, "the fighter has an open window to swap")

	row := s.reactRow("fighter")
	s.Require().NotNil(row.Reaction)
	s.Equal(status.RefOf("wrath_of_the_storm").String(), row.Reaction.Ref, "and it is the post-hit offer now")
	_, err = s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "fighter", DeclarationID: row.ID, Answer: session.Decline(),
	})
	s.Require().NoError(err, "the last answer resumes the held directive, not a turn nobody paused")
	s.Equal(6, s.fledCells(), "the held walk finished its thirty feet")
	s.Empty(s.reactRow("fighter").ID, "nothing is being asked any more")
	s.Require().NoError(s.endBardsTurn(), "and the table moves again")
}

// readdressed is v with every string equal to from replaced by to, at any
// depth of maps and slices, and inside a pause's frozen machine (which the
// record carries as base64 JSON).
func readdressed(v any, from, to string) any {
	switch value := v.(type) {
	case string:
		if value == from {
			return to
		}
		return value
	case map[string]any:
		out := make(map[string]any, len(value))
		for key, inner := range value {
			out[key] = readdressed(inner, from, to)
		}
		if frozen, ok := value["frozen"].(string); ok {
			out["frozen"] = readdressedFrozen(frozen, from, to)
		}
		return out
	case []any:
		out := make([]any, len(value))
		for i, inner := range value {
			out[i] = readdressed(inner, from, to)
		}
		return out
	}
	return v
}

// readdressedFrozen is a frozen machine's base64 JSON readdressed by
// [readdressed]; a blob that is not base64 JSON is returned as it was.
func readdressedFrozen(frozen, from, to string) string {
	raw, err := base64.StdEncoding.DecodeString(frozen)
	if err != nil {
		return frozen
	}
	var state any
	if json.Unmarshal(raw, &state) != nil {
		return frozen
	}
	out, err := json.Marshal(readdressed(state, from, to))
	if err != nil {
		return frozen
	}
	return base64.StdEncoding.EncodeToString(out)
}

// takenBeats is every activated beat the cleric has witnessed that tells
// her taking the offer of the status id: the reactor's own beat.
func (s *CastSuite) takenBeats(id string) []witnessed {
	s.T().Helper()
	var out []witnessed
	for _, beat := range beatsNamed(storyBeats(s.T(), s.mgr, "sess", "cleric"), encounter.BeatActivated) {
		ability, _ := beat.Fields["ability"].(map[string]any)
		if ability["ref"] == status.RefOf(id).String() {
			out = append(out, beat)
		}
	}
	return out
}

// requireTakenBy requires the one beat telling the cleric took the status
// id's offer, as the reactor's own activation: her, the status's ref and
// title. It is returned.
func (s *CastSuite) requireTakenBy(id, name string) witnessed {
	s.T().Helper()
	taken := s.takenBeats(id)
	s.Require().Len(taken, 1, "the take is told once, as the reactor's own beat")
	s.Equal("cleric", taken[0].Fields["actor"])
	ability, _ := taken[0].Fields["ability"].(map[string]any)
	s.Equal(name, ability["name"])
	return taken[0]
}

// firstSeq is the sequence of the cleric's first witnessed beat named one
// of names; it fails the test when there is none.
func (s *CastSuite) firstSeq(names ...string) uint64 {
	s.T().Helper()
	told := beatsNamed(storyBeats(s.T(), s.mgr, "sess", "cleric"), names...)
	s.Require().NotEmpty(told, "a beat named %v", names)
	return told[0].Seq
}

// requireTriggerTakeConsequence requires the story order a take reads in:
// the last beat named one of triggers before the first beat named
// consequence (the beat the take answered), then the take, then that
// consequence (what it caused).
func (s *CastSuite) requireTriggerTakeConsequence(taken witnessed, consequence string, triggers ...string) {
	s.T().Helper()
	caused := beatsNamed(storyBeats(s.T(), s.mgr, "sess", "cleric"), consequence)
	s.Require().NotEmpty(caused, "a %s beat", consequence)
	var answered *witnessed
	for _, beat := range beatsNamed(storyBeats(s.T(), s.mgr, "sess", "cleric"), triggers...) {
		if beat.Seq < caused[0].Seq {
			answered = &beat
		}
	}
	s.Require().NotNil(answered, "a %v beat before the %s", triggers, consequence)
	s.Less(answered.Seq, taken.Seq, "the take reads after the %s it answers", answered.Beat)
	s.Less(taken.Seq, caused[0].Seq, "the take reads before the %s it caused", consequence)
}

// TestAWalkersWrathReadsAfterTheHitAndBeforeItsSaveOnStatuses: movement's
// order. The second skeleton's swing at the walker hits; her Wrath of the
// Storm, taken on the resume, reads after that hit and before the save it
// caused.
func (s *CastSuite) TestAWalkersWrathReadsAfterTheHitAndBeforeItsSaveOnStatuses() {
	s.sceneWithSecondSkeleton(s.tempestSheet(), 1, 1, 15, 3, 3, 3, 3, 3, 3, 3, 3)
	s.onStatuses()
	ctx := context.Background()
	out, err := s.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "cleric",
		DeclarationID: currentMoveID(s.T(), s.mgr, "sess", "cleric"), Path: []spatial.Position{{X: 0, Y: 1}}})
	s.Require().NoError(err)
	s.Require().Equal(session.MovementPaused, out.Status)
	row := s.statusReactRow("cleric", "wrath_of_the_storm")
	_, err = s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Take(wrathThunder)})
	s.Require().NoError(err)
	taken := s.requireTakenBy("wrath_of_the_storm", "Wrath of the Storm")
	s.requireTriggerTakeConsequence(taken, encounter.BeatSaved, string(encounter.OutcomeStruck))
	s.requireWrathRow(wrathRow{attacker: "skeleton2", damageType: "thunder", damage: 6})
}

// wrathRow is what one Wrath of the Storm is expected to have told: on
// whom, its damage type, whether the attacker's save was made, and the
// damage it applied.
type wrathRow struct {
	attacker, damageType string
	saveMade             bool
	damage               int
}

// requireWrathRow requires the cleric's one Wrath of the Storm told as the
// legacy path told it, beat after beat: activated (her, the status, on the
// attacker), the attacker's save (made or not), then the damage applied, in
// full: on the attacker, the status's ref and title, the damage type, the
// amount applied and asked, hit points before and after, and the dice that
// explain it.
func (s *CastSuite) requireWrathRow(want wrathRow) {
	s.T().Helper()
	taken := s.requireTakenBy("wrath_of_the_storm", "Wrath of the Storm")
	s.Equal(want.attacker, taken.Fields["target"], "the activation names whom it acts on")
	story := storyBeats(s.T(), s.mgr, "sess", "cleric")
	at := slices.IndexFunc(story, func(b witnessed) bool { return b.Seq == taken.Seq })
	s.Require().GreaterOrEqual(at, 0)
	s.Require().Greater(len(story), at+2, "the save and the damage follow the activation")

	saved := story[at+1]
	s.Require().Equal(encounter.BeatSaved, saved.Beat, "the save follows the activation")
	s.Equal(want.attacker, saved.Fields["saver"])
	s.Equal(want.saveMade, saved.Fields["succeeded"])
	source, _ := saved.Fields["source"].(map[string]any)
	s.Equal(status.RefOf("wrath_of_the_storm").String(), source["ref"])

	applied := story[at+2]
	s.Require().Equal(encounter.BeatActivationResult, applied.Beat, "the damage follows the save")
	s.Equal("cleric", applied.Fields["actor"])
	result, _ := applied.Fields["result"].(map[string]any)
	s.Require().NotNil(result)
	s.Equal(string(encounter.ResultDamageApplied), result["kind"])
	s.Equal(want.attacker, result["target"])
	s.Equal(status.RefOf("wrath_of_the_storm").String(), result["ref"])
	s.Equal("Wrath of the Storm", result["name"])
	s.Equal(want.damageType, result["damage_type"])
	s.EqualValues(want.damage, result["amount"])
	requested, _ := result["requested"].(float64)
	s.GreaterOrEqual(int(requested), want.damage, "asked at least what was applied")
	before, _ := result["before"].(float64)
	after, _ := result["after"].(float64)
	s.EqualValues(want.damage, before-after, "before and after differ by the damage")
	calculation, _ := result["calculation"].(map[string]any)
	s.Require().NotNil(calculation, "the dice that explain it")
	components, _ := calculation["components"].([]any)
	s.NotEmpty(components)
	s.Len(beatsNamed(story, encounter.BeatActivationResult), 1, "the damage is told once")
}

// TestAnUnseatedClericsWrathIsToldInFullOnStatuses: with no seat, the
// fighter's hit on the cleric takes her Wrath of the Storm at once (its
// first choice, lightning); the story tells it in full, save made or failed.
func (s *CastSuite) TestAnUnseatedClericsWrathIsToldInFullOnStatuses() {
	for _, made := range []bool{false, true} {
		s.Run(map[bool]string{false: "save failed", true: "save made"}[made], func() {
			saveRoll, damage := 1, 9
			if made {
				saveRoll, damage = 20, 4
			}
			// The hit's damage die (3) is rolled before the storm's save and
			// 2d8 (4, 5).
			s.sceneWithAllies(armedFighter("aaron"), []*character.Data{s.tempestSheet()}, 6, 15, 3, saveRoll, 4, 5)
			s.seats = newFakeSeats()
			s.onStatuses()
			attackerHP := s.characters.byID["aaron"].HitPoints
			_, err := s.mgr.Attack(context.Background(), &session.AttackInput{Session: "sess", Attacker: "aaron", Target: "cleric",
				DeclarationID: s.attackRow("aaron").ID})
			s.Require().NoError(err)
			s.Nil(s.encounters.byID["sess"].Pause, "nobody is asked")
			s.Equal(attackerHP-damage, s.characters.byID["aaron"].HitPoints)
			s.requireWrathRow(wrathRow{attacker: "aaron", damageType: "lightning", saveMade: made, damage: damage})
		})
	}
}

// attackRow is member's first available attack row.
func (s *CastSuite) attackRow(member string) session.Declaration {
	s.T().Helper()
	offered, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	for _, row := range offered.Declarations {
		if row.Verb == session.VerbAttack && row.Available {
			return row
		}
	}
	s.FailNow("no attack row", member)
	return session.Declaration{}
}

// TestAnUnseatedClericsWrathIsTakenAtOnceAndToldOnStatuses: with no seat
// (nobody to ask), the skeleton's hit on the cleric does not pause; her
// Wrath of the Storm is taken inside the call (its first choice), one use
// is spent from the sheet's pool, and the take is told once as her own
// beat, ahead of the save it caused.
func (s *CastSuite) TestAnUnseatedClericsWrathIsTakenAtOnceAndToldOnStatuses() {
	// The swing's damage die (5) is rolled before the storm's save (2) and
	// 2d8 (1, 4).
	s.scene(s.tempestSheet(), 1, 15, 5, 2, 1, 4)
	s.seats = newFakeSeats()
	s.onStatusesDriven(reachlessAttacker{})
	_, err := s.mgr.EndTurn(context.Background(), &session.EndTurnInput{Session: "sess", Member: "cleric",
		DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", "cleric")})
	s.Require().NoError(err)
	s.Nil(s.encounters.byID["sess"].Pause, "nobody is asked")
	s.Equal(2, s.usesLeft("cleric", "wrath_of_the_storm"))
	taken := s.requireTakenBy("wrath_of_the_storm", "Wrath of the Storm")
	s.Less(taken.Seq, s.firstSeq(encounter.BeatSaved), "the take is told ahead of the save it caused")
	s.requireTriggerTakeConsequence(taken, encounter.BeatSaved, string(encounter.OutcomeStruck))
	s.requireWrathRow(wrathRow{attacker: "skeleton", damageType: "lightning", damage: 5})
}

// requireWrathChoicesInTheirOwnWords requires a Wrath of the Storm row's two
// choices, by their full For ids, each with the label and the sentence the
// rules' offer words give it (session compiles none of them).
func (s *CastSuite) requireWrathChoicesInTheirOwnWords(row session.Declaration) {
	s.T().Helper()
	s.Require().Equal([]string{wrathLightning, wrathThunder}, reactOptionIDs(row))
	s.Equal("Lightning", row.Options[0].Label)
	s.Equal("Thunder", row.Options[1].Label)
	s.Equal("Deal 2d8 lightning damage to the attacker. It makes a Dexterity saving throw and takes half damage on a success.",
		row.Options[0].Description)
	s.Equal("Deal 2d8 thunder damage to the attacker. It makes a Dexterity saving throw and takes half damage on a success.",
		row.Options[1].Description)
}
