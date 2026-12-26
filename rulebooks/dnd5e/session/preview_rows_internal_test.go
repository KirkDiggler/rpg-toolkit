// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// PreviewRowsSuite is session-plan P5: with statuses live
// and nobody holding a condition, Afford's attack
// preview comes back on the statuses path and session carries its status rows
// onto the wire. Its first tests are the statuses-path twins of the five
// legacy tests an Afford on that path used to fail with "resolution gave no
// held answer for this target" ([heldRowsOf]); the legacy tests themselves
// run with the switch off and are unchanged.
type PreviewRowsSuite struct {
	suite.Suite
	ctx        context.Context
	sessions   *strikeSessions
	encounters *strikeEncounters
	characters *strikeCharacters
	dice       *scriptedDice
	mgr        *Manager
}

func TestPreviewRowsSuite(t *testing.T) { suite.Run(t, new(PreviewRowsSuite)) }

func (s *PreviewRowsSuite) SetupTest() {
	s.ctx = context.Background()
	s.sessions = &strikeSessions{byID: map[string]*SessionData{}}
	s.encounters = &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	s.characters = &strikeCharacters{byID: map[string]*character.Data{
		"alice": strikeFixtureFighter("alice"), "bob": strikeFixtureFighter("bob"),
	}}
	s.dice = &scriptedDice{rolls: []int{17, 4}}
	mgr, err := newTestManager(&Config{Record: DiscardRecord{}, Acts: Told(DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: s.dice, TurnDriver: Pass{}, Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
}

func (s *PreviewRowsSuite) SetupSubTest() { s.SetupTest() }

// launch launches alice and bob, fighters holding no condition, side by side
// in a hall, with alice's turn up.
func (s *PreviewRowsSuite) launch() {
	launchScene(s.T(), s.mgr, scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 4, 4)}},
		Party: []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 2, 1)},
	})
	authorTurnClock(s.T(), s.encounters.byID["sess"], []string{"alice", "bob"}, 0)
}

// afford is alice's Afford.
func (s *PreviewRowsSuite) afford() *AffordOutput {
	out, err := s.mgr.Afford(s.ctx, &AffordInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err)
	return out
}

// declarations is every declaration of verb in out.
func previewDeclarationsOf(out *AffordOutput, verb Verb) []Declaration {
	var found []Declaration
	for _, declaration := range out.Declarations {
		if declaration.Verb == verb {
			found = append(found, declaration)
		}
	}
	return found
}

// TestMoveRegenerationSkipsAttackTargetPreflightOnStatuses is
// TestMoveRegenerationSkipsAttackTargetPreflight on the statuses path.
func (s *PreviewRowsSuite) TestMoveRegenerationSkipsAttackTargetPreflightOnStatuses() {
	s.launch()
	moves := previewDeclarationsOf(s.afford(), VerbMove)
	s.Require().NotEmpty(moves)
	move := moves[0]
	s.Require().True(move.Available)

	calls := 0
	s.mgr.targetPreflight = func(
		_ *encounter.Encounter, _ map[string]spatial.Position, _ []perception.Holding, _ string, _ int,
	) ([]targetPreflight, error) {
		calls++
		return nil, errors.New("injected Attack target preflight failure")
	}
	moved, err := s.mgr.Move(s.ctx, &MoveInput{
		Session: "sess", Member: "alice", DeclarationID: move.ID, Path: []spatial.Position{{X: 1, Y: 2}},
	})
	s.Require().NoError(err)
	s.Require().NotEmpty(moved.Steps)
	s.Zero(calls, "Move regeneration must not read Attack target dependencies")
}

// TestInjectedTargetPreflightRefusalChangesAffordAndAttackOnStatuses is
// TestInjectedTargetPreflightRefusalChangesAffordAndAttack on the statuses
// path.
func (s *PreviewRowsSuite) TestInjectedTargetPreflightRefusalChangesAffordAndAttackOnStatuses() {
	s.launch()
	injected := Shortfall{Reason: ShortfallTargetOutOfReach, Text: "injected target refusal"}
	calls := 0
	s.mgr.targetPreflight = func(
		_ *encounter.Encounter, _ map[string]spatial.Position, _ []perception.Holding, member string, _ int,
	) ([]targetPreflight, error) {
		calls++
		s.Equal("alice", member)
		why := injected
		return []targetPreflight{{member: "bob", available: false, why: &why}}, nil
	}

	attacks := previewDeclarationsOf(s.afford(), VerbAttack)
	s.Require().NotEmpty(attacks)
	attack := attacks[0]
	s.False(attack.Available)
	s.Require().NotEmpty(attack.Candidates)
	s.Equal(injected, *attack.Candidates[0].Why)

	s.sessions.saves, s.encounters.saves, s.encounters.records, s.characters.saves = 0, 0, 0, 0
	stateOf := func() string {
		stored := s.encounters.byID["sess"]
		raw, err := json.Marshal(struct{ Clock, Bubbles, Members any }{stored.Clock, stored.Bubbles, stored.Members})
		s.Require().NoError(err)
		return string(raw)
	}
	before := stateOf()
	out, err := s.mgr.Attack(s.ctx, &AttackInput{Session: "sess", Attacker: "alice", Target: "bob", DeclarationID: attack.ID})
	s.Require().ErrorIs(err, ErrStaleDeclaration)
	s.Nil(out)
	s.Equal(2, calls, "Afford and regenerated Attack each use the shared seam")
	s.Zero(s.dice.next, "the injected refusal precedes every attack roll")
	s.Zero(s.characters.saves)
	s.Zero(s.sessions.saves)
	s.Zero(s.encounters.saves)
	s.Zero(s.encounters.records)
	s.JSONEq(before, stateOf(), "target preflight refusal changes no position or clock")
}

// TestAttackVariantsShareOneTargetPreflightOnStatuses is
// TestAttackVariantsShareOneTargetPreflight on the statuses path.
func (s *PreviewRowsSuite) TestAttackVariantsShareOneTargetPreflightOnStatuses() {
	alice := strikeFixtureFighter("alice")
	alice.Inventory = []character.InventoryItemData{
		{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Shortsword), Quantity: 1},
		{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Scimitar), Quantity: 1},
	}
	alice.EquipmentSlots = character.EquipmentSlots{
		character.SlotMainHand: string(weapons.Shortsword),
		character.SlotOffHand:  string(weapons.Scimitar),
	}
	alice.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 0, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
		Granted: map[character.GrantedActionKey]int{character.GrantedOffHandStrikes: 1},
	}
	s.characters.byID["alice"] = alice
	s.launch()
	s.characters.byID["alice"] = alice

	calls := 0
	s.mgr.targetPreflight = func(
		_ *encounter.Encounter, _ map[string]spatial.Position, _ []perception.Holding, _ string, _ int,
	) ([]targetPreflight, error) {
		calls++
		return []targetPreflight{{member: "bob", available: true}}, nil
	}
	attacks := previewDeclarationsOf(s.afford(), VerbAttack)
	s.Require().Len(attacks, 2, "the off-hand variant and the main-hand one")
	s.Equal(1, calls, "all Attack variants share one target preflight snapshot")
	s.Equal(attacks[0].Candidates, attacks[1].Candidates)
}

// TestExecutionPathsNeverAttachInformationOnStatuses is
// TestExecutionPathsNeverAttachInformation's readable case on the statuses
// path: Afford describes, execution's compiled offers carry nothing.
func (s *PreviewRowsSuite) TestExecutionPathsNeverAttachInformationOnStatuses() {
	s.launch()
	described := 0
	for _, declaration := range s.afford().Declarations {
		if declaration.Information != nil {
			described++
		}
	}
	s.NotZero(described, "precondition: Afford describes this member's panel")

	data, err := s.mgr.loadSessionData(s.ctx, "sess")
	s.Require().NoError(err)
	enc, err := s.mgr.loadWorld(s.ctx, data)
	s.Require().NoError(err)
	clock, err := enc.ClockOf(&encounter.ClockOfInput{Member: "alice"})
	s.Require().NoError(err)
	offers, err := s.mgr.compileOffersFor(s.ctx, enc, data, "sess", "alice", clock, s.mgr.loadActorSheet(s.ctx, "alice", mustStatusesGame(s.T(), s.mgr, data)),
		VerbAttack, VerbMove, VerbActivate, VerbCast, VerbSpeak, VerbDeathSave, VerbEndTurn,
	)
	s.Require().NoError(err)
	s.Require().NotEmpty(offers)
	for _, offer := range offers {
		s.Nil(offer.declaration.Information, "%s compiled for execution carries information", offer.declaration.Verb)
		s.Nil(offer.declaration.StatusRows, "%s compiled for execution carries status rows", offer.declaration.Verb)
	}
}

// TestAffordFailsClosedOnInformationOnStatuses is
// TestAffordFailsClosedOnInformation on the statuses path.
func (s *PreviewRowsSuite) TestAffordFailsClosedOnInformationOnStatuses() {
	uncatalogued := core.Ref{Module: "dnd5e", Type: "conditions", ID: "nowhere"}
	for _, tc := range []struct {
		name     string
		describe func(*combatActions.DescribeInput) (*combatActions.DescribeOutput, error)
		want     error
	}{
		{
			name: "the rulebook refuses to describe",
			describe: func(*combatActions.DescribeInput) (*combatActions.DescribeOutput, error) {
				return nil, errors.New("injected describe refusal")
			},
			want: ErrBadInformation,
		},
		{
			name: "an applied condition has no display entry",
			describe: func(*combatActions.DescribeInput) (*combatActions.DescribeOutput, error) {
				return &combatActions.DescribeOutput{Facts: combatActions.BaseFacts{Cast: &combatActions.CastFacts{
					Targets: combatActions.TargetsFact{Rule: combatActions.CastTargetOneCreature, Min: 1, Max: 1},
					Effects: []combatActions.EffectFact{{Ref: uncatalogued, Recipient: combatActions.CastRecipientTarget}},
				}}}, nil
			},
			want: ErrUnknownContent,
		},
	} {
		s.Run(tc.name, func() {
			s.launch()
			s.afford()

			original := describeAction
			describeAction = tc.describe
			defer func() { describeAction = original }()

			out, err := s.mgr.Afford(s.ctx, &AffordInput{Session: "sess", Member: "alice"})
			s.Require().ErrorIs(err, tc.want)
			s.Nil(out, "a refused Afford hands back no panel")
		})
	}
}

// TestThePreviewShowsTheActorsStatusRows: alice holds bless and the archery
// style; her attack's preview carries both as status rows, under the
// declaration and against bob, refs and titles from the rulebook and "does
// not apply" as [EffectDoesNotApply]. The legacy effect rows stay empty.
func (s *PreviewRowsSuite) TestThePreviewShowsTheActorsStatusRows() {
	s.launch()
	s.characters.byID["alice"].Statuses = []status.Data{
		{ID: "blessed", Link: "bless-1"}, {ID: "fighting_style_archery"},
	}

	attacks := previewDeclarationsOf(s.afford(), VerbAttack)
	s.Require().NotEmpty(attacks)
	attack := attacks[0]

	blessed := previewRowOf(s.T(), attack.StatusRows, "dnd5e:statuses:blessed")
	s.Equal("alice", blessed.Holder)
	s.Equal(EffectApplies, blessed.State)
	s.NotEmpty(blessed.Does)
	s.NotEmpty(blessed.Title)
	archery := previewRowOf(s.T(), attack.StatusRows, "dnd5e:statuses:fighting_style_archery")
	s.Equal(EffectDoesNotApply, archery.State, "a longsword is no ranged attack")
	s.NotEmpty(archery.Why)

	s.Require().NotEmpty(attack.Candidates)
	bob := attack.Candidates[0]
	s.Equal("bob", bob.Member)
	s.Empty(bob.StatusRows, "against bob every row reads as declared, so none is repeated")
}

// TestThePreviewShowsWhatATargetHolds: what the actor saw a candidate holding
// goes onto that candidate's HeldStatusRows, its holder, ref and origin
// intact (from_kind and from_id, by the operator's ruling that every held
// status records where it came from), and nowhere else. Session does not yet
// sight statuses (session-plan P4), so the
// courier's answer is built here.
func (s *PreviewRowsSuite) TestThePreviewShowsWhatATargetHolds() {
	declaration := Declaration{Candidates: []TargetCandidate{{Member: "bob"}}}
	s.Require().NoError(attachStatusRows(&declaration, &resolution.InformAttackOutput{
		StatusRowsByTarget: map[string][]status.Row{"bob": nil},
		StatusRowsHeldByTarget: map[string][]status.Row{"bob": {{
			ID: "bob:fireproof#0:ward", Who: "bob", Status: "fireproof", Title: "Fireproof", Detail: "Fire does not burn you.",
			State: generic.Depends, Does: "immunity", To: "damage", Takes: status.TakesNow,
			Why: "type is missing", From: status.Origin{Kind: status.OriginRef, ID: "dnd5e:spells:protection-from-fire"},
			Giver: "carol",
		}, {
			ID: "bob:fireproof#0:calm", Who: "bob", Status: "fireproof", Title: "Fireproof", Detail: "Fire does not burn you.",
			State: status.NotBearing, Does: "advantage", To: "saving throws", Takes: status.TakesNow,
		}}},
	}))
	s.Empty(declaration.StatusRows)
	s.Require().Len(declaration.Candidates, 1)
	s.Equal([]StatusPreviewRow{{
		ID: "bob:fireproof#0:ward", Holder: "bob", Ref: "dnd5e:statuses:fireproof", Title: "Fireproof",
		Detail: "Fire does not burn you.", State: EffectDepends, Does: "immunity", To: "damage",
		Participation: ContributesNow, Why: "type is missing",
		FromKind: "ref", FromID: "dnd5e:spells:protection-from-fire", Giver: "carol",
	}, {
		ID: "bob:fireproof#0:calm", Holder: "bob", Ref: "dnd5e:statuses:fireproof", Title: "Fireproof",
		Detail: "Fire does not burn you.", State: EffectNotBearing, Does: "advantage", To: "saving throws",
		Participation: ContributesNow,
	}}, declaration.Candidates[0].HeldStatusRows, "each row field for field, what the status came from, who gave it, and a not-bearing row included")
	s.Empty(declaration.Candidates[0].StatusRows)
	s.Empty(declaration.Candidates[0].OthersStatusRows)
}

// TestThePreviewShowsABystandersProtection: a protector's row, seen on a
// third creature, goes onto the candidate's OthersStatusRows with the
// protector as its holder.
func (s *PreviewRowsSuite) TestThePreviewShowsABystandersProtection() {
	declaration := Declaration{Candidates: []TargetCandidate{{Member: "bob"}}}
	s.Require().NoError(attachStatusRows(&declaration, &resolution.InformAttackOutput{
		StatusRowsByTarget: map[string][]status.Row{"bob": nil},
		StatusRowsOthersByTarget: map[string][]status.Row{"bob": {{
			ID: "carol:fighting_style_protection#0:protect", Who: "carol", Status: "fighting_style_protection",
			Title: "Protection", State: generic.Applies, Does: "offer protection", Takes: status.TakesChoice,
		}}},
	}))
	s.Equal([]StatusPreviewRow{{
		ID: "carol:fighting_style_protection#0:protect", Holder: "carol", Ref: "dnd5e:statuses:fighting_style_protection",
		Title: "Protection", State: EffectApplies, Does: "offer protection", Participation: LaterChoice,
	}}, declaration.Candidates[0].OthersStatusRows)
}

// TestAStatusAnswerMissingATargetOrStateFailsClosed: a candidate the courier
// did not answer, or a state or a when this seam has no word for, refuses
// the read.
func (s *PreviewRowsSuite) TestAStatusAnswerMissingATargetOrStateFailsClosed() {
	declaration := Declaration{Candidates: []TargetCandidate{{Member: "bob"}}}
	err := attachStatusRows(&declaration, &resolution.InformAttackOutput{StatusRowsByTarget: map[string][]status.Row{}})
	s.Require().ErrorIs(err, ErrBadAttack)

	_, err = statusPreviewRowsOf([]status.Row{{Who: "alice", Status: "blessed", State: "maybe", Takes: status.TakesNow}})
	s.Require().ErrorIs(err, ErrInvalidWorld)

	_, err = statusPreviewRowsOf([]status.Row{{Who: "alice", Status: "blessed", State: generic.Applies, Takes: "later"}})
	s.Require().ErrorIs(err, ErrInvalidWorld, "a when this seam has no word for")

	_, err = statusPreviewRowsOf([]status.Row{{Who: "alice", Status: "blessed", State: generic.Applies, Takes: ""}})
	s.Require().ErrorIs(err, ErrInvalidWorld, "no when at all is no word either")
}

// TestAnUnreadStatusRowSaysItsParticipationIsUnknown: the root's row for a
// held copy that cannot be read (status.UnreadRow: its ID, state Depends,
// Takes unknown) reaches the preview with its own participation word,
// claiming neither that it adds now nor that it is offered later.
func (s *PreviewRowsSuite) TestAnUnreadStatusRowSaysItsParticipationIsUnknown() {
	unread := status.UnreadRow(&status.UnreadInput{Who: "cook", Status: "held-kept", Link: "kept-1", Why: "its giving is not known"})
	s.Require().NotEmpty(unread.ID, "positive first: the root names the unread row")

	rows, err := statusPreviewRowsOf([]status.Row{unread})
	s.Require().NoError(err)
	s.Require().Len(rows, 1)
	s.Equal(unread.ID, rows[0].ID)
	s.Equal("cook", rows[0].Holder)
	s.Equal(EffectDepends, rows[0].State)
	s.Equal(ParticipationUnknown, rows[0].Participation)
	s.Equal("its giving is not known", rows[0].Why)
}

// TestACandidateCarriesOnlyTheRowsThatReadDifferently: the actor's rows
// against a candidate that read as the declaration's are not repeated on it;
// one that reads differently rides the candidate under the row's own ID.
func (s *PreviewRowsSuite) TestACandidateCarriesOnlyTheRowsThatReadDifferently() {
	bless := status.Row{ID: "alice:blessed@b:bless", Who: "alice", Status: "blessed", State: generic.Applies, Does: "+1d4", Takes: status.TakesNow}
	sneak := status.Row{ID: "alice:sneak_attack#1:sneak", Who: "alice", Status: "sneak_attack", State: generic.Depends, Does: "+1d6", Why: "needs a flank", Takes: status.TakesNow}
	flanked := sneak
	flanked.State, flanked.Why = generic.Applies, ""
	declaration := Declaration{Candidates: []TargetCandidate{{Member: "gob-1"}, {Member: "gob-2"}}}
	s.Require().NoError(attachStatusRows(&declaration, &resolution.InformAttackOutput{
		StatusRows:         []status.Row{bless, sneak},
		StatusRowsByTarget: map[string][]status.Row{"gob-1": {bless, flanked}, "gob-2": {bless, sneak}},
	}))
	s.Len(declaration.StatusRows, 2, "the declaration keeps every row")
	s.Require().Len(declaration.Candidates[0].StatusRows, 1, "gob-1 carries only the row that changed")
	s.Equal(sneak.ID, declaration.Candidates[0].StatusRows[0].ID, "under the declaration row's own ID")
	s.Equal(EffectApplies, declaration.Candidates[0].StatusRows[0].State)
	s.Nil(declaration.Candidates[1].StatusRows, "gob-2 reads as declared and carries nothing")
}

// previewRowOf is the row of ref in rows, failing the test without one.
func previewRowOf(t *testing.T, rows []StatusPreviewRow, ref string) StatusPreviewRow {
	t.Helper()
	for _, row := range rows {
		if row.Ref == ref {
			return row
		}
	}
	t.Fatalf("no %s row in %+v", ref, rows)
	return StatusPreviewRow{}
}
