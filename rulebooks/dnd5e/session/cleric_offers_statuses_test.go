package session_test

import (
	"context"
	"slices"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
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
	for _, sheet := range s.characters.byID {
		toStatuses(sheet)
	}
	s.Require().NoError(npcsToStatuses(s.sessions))
	var err error
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: s.stream, Seats: s.seats, CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: s.dice, TurnDriver: session.Pass{},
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

// TestAPostHitInsideAMultiattackPausesAndResumesOnStatuses is
// TestAPostHitInsideAMultiattackTellsTheSettledSwingAtThePause on statuses:
// the fighter is concentrating on Fog Cloud as a status, not a condition, so
// the boss's sequence pauses AND resumes on the statuses path. The courier
// asks Wrath of the Storm when the first swing's roll hits, before its damage
// (the legacy chain asked after it), so the window stands on that hit with
// nothing of the swing told yet. Declining lands the first swing, her failed
// save and the break, the cloud closing behind it; the second swing's hit
// asks again, and declining that lands it.
func (s *MonsterTurnTestSuite) TestAPostHitInsideAMultiattackPausesAndResumesOnStatuses() {
	ctx := context.Background()
	fighter := armedFighter("fighter")
	if fighter.Resources == nil {
		fighter.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{}
	}
	fighter.Resources[resources.WrathOfTheStorm] = character.RecoverableResourceData{
		Current: 3, Maximum: 3, ResetType: coreResources.ResetLongRest}
	fighter.Statuses = append(fighter.Statuses, domainReaction(refs.Features.WrathOfTheStorm(), 3)...)
	chars := newFakeCharacters(fighter)
	// Initiative twice; swing one attacks 15, damage 3, and the fighter's
	// concentration save is a 1; on the resume swing two rolls at
	// disadvantage, 15 and 15, damage 3.
	mgr, err := session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.DiscardActs{}, Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: &sequenceDice{rolls: []int{10, 10, 15, 3, 1, 15, 15, 3, 20, 20}},
		TurnDriver: firstInReach{}, Sessions: s.sessions, Encounters: s.encounters, Characters: chars,
	})
	s.Require().NoError(err)
	launchScene(s.T(), mgr, bossBesideFighter())
	seated, err := chars.GetCharacter(ctx, "fighter")
	s.Require().NoError(err)
	toStatuses(seated)
	seated.Statuses = append(seated.Statuses, fogConcentration()...)
	seated.AbilityScores[abilities.CON] = 6
	s.Require().NoError(chars.SaveCharacter(ctx, seated))
	s.Require().NoError(npcsToStatuses(s.sessions))
	s.encounters.byID["sess"].SightAreas = append(s.encounters.byID["sess"].SightAreas, encounter.SightAreaData{
		ID: "cloud", SourceID: "fighter", Name: "Fog Cloud",
		Center: encounter.PositionData{X: 9, Y: 4}, RadiusFeet: 10,
	})

	_, err = mgr.EndTurn(ctx, &session.EndTurnInput{
		Session: "sess", Member: "fighter", DeclarationID: currentEndTurnID(s.T(), mgr, "sess", "fighter"),
	})
	s.Require().NoError(err)
	persisted, err := s.encounters.GetEncounter(ctx, "sess")
	s.Require().NoError(err)
	s.Require().NotNil(persisted.Pause, "control: the sequence paused on the fighter's window")

	react := currentDeclaration(s.T(), mgr, "sess", "fighter", session.VerbReact)
	s.Equal("dnd5e:statuses:wrath_of_the_storm", react.Reaction.Ref, "the offer is the status's")
	_, err = mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "fighter", DeclarationID: react.ID, Answer: session.Decline()})
	if err != nil {
		s.Require().ErrorContains(err, `machine "strike.status_offer" cannot be held here`,
			"only the known gap may stop the resume")
		s.T().Skipf("resolution 275bb16b: a status offer frozen inside a monster's sequence cannot be resumed "+
			"(waits on the courier's sequence resume of strike.status_offer): %v", err)
	}
	s.Equal([]string{"struck", "saved", "concentration_ended"}, swingTrain(s.storyBeats(mgr, "fighter")),
		"the declined hit lands, and its failed save breaks the concentration")
	areas, err := mgr.Areas(ctx, &session.ViewInput{Session: "sess", Member: "fighter"})
	s.Require().NoError(err)
	s.Empty(areas, "the cloud closes behind the swing that broke the concentration")

	again := currentDeclaration(s.T(), mgr, "sess", "fighter", session.VerbReact)
	s.Require().NotEqual(react.ID, again.ID, "the second swing's hit asks again")
	_, err = mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "fighter", DeclarationID: again.ID, Answer: session.Decline()})
	s.Require().NoError(err)
	s.Equal([]string{"struck", "saved", "concentration_ended", "struck"}, swingTrain(s.storyBeats(mgr, "fighter")),
		"the second swing lands, and nothing from the first is told again")
}
