// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/gamectx"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// ProjectionTestSuite proves the entry that lets a caller obey "folds live in
// resolution" without being handed a cast.
//
// The case it exists for is the one that was broken: a barbarian with Unarmored
// Defense whose AC is a DERIVED number. Read off the sheet it is 10; folded
// with its condition attached it is 15. Every assertion below states the number
// rather than comparing two runs of the same code, because a projection and a
// fold that are both wrong the same way agree perfectly.
type ProjectionTestSuite struct {
	suite.Suite

	ctx context.Context
}

func TestProjectionSuite(t *testing.T) {
	suite.Run(t, new(ProjectionTestSuite))
}

func (s *ProjectionTestSuite) SetupTest() {
	s.ctx = context.Background()
}

// projectedHeroID is this suite's own, so a fixture change here cannot move a
// number in somebody else's suite.
const projectedHeroID = "projected-hero"

// barbarian is unarmoured, with DEX +2 and CON +3 — DELIBERATELY DIFFERENT, so
// a formula that reached for the wrong ability produces a different total
// instead of the same one by luck. Unarmored Defense makes the answer
// 10 + 2 + 3 = 15.
//
// The sheet stores no armour class (rpg-project#538): the fold below is the
// only place the number exists.
func (s *ProjectionTestSuite) barbarian(conds ...json.RawMessage) *character.Data {
	return &character.Data{
		ID:       projectedHeroID,
		PlayerID: "player-1",
		Name:     "Standre",
		Level:    1,
		ClassID:  classes.Barbarian,
		RaceID:   races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16,
			abilities.DEX: 14,
			abilities.CON: 16,
			abilities.INT: 10,
			abilities.WIS: 12,
			abilities.CHA: 8,
		},
		HitPoints:        14,
		MaxHitPoints:     14,
		ProficiencyBonus: 2,
		Conditions:       conds,
	}
}

func (s *ProjectionTestSuite) unarmoredDefense() json.RawMessage {
	raw, err := (&conditions.UnarmoredDefenseCondition{
		MemberID: projectedHeroID,
		Type:     conditions.UnarmoredDefenseBarbarian,
	}).ToJSON()
	s.Require().NoError(err)

	return raw
}

// TestTheProjectionFoldsTheConditionIn is the base-AC-barbarian case, stated as
// a value.
//
// 15, not "whatever the sheet said" and not "whatever another call returned":
// 10 base + 2 DEX + 3 CON, each of which appears as its own component. A
// projection that lost the condition would answer 12 and still look like a
// working fold, which is exactly how the original bug read.
//
// THE NUMBER NOW DEPENDS ON THE DOOR, and this comment used to say the
// opposite. It recorded an honest limit — Unarmored Defense read its own sheet
// through the owner handle character.Attach wired, so deleting the installTruth
// call left this whole suite green, and the door was held on this path only
// structurally by TestOnlyTheDoorInstallsGameContext.
//
// The reader migration that limit was waiting for has landed. Unarmored Defense
// reads itself out of the CAST, the cast is installed by the door, and so the
// 15 below is now downstream of installTruth: delete that call and the fold
// refuses with gamectx.ErrNotInCast. Measured, not assumed — TestTheDoorIsWhatMakesTheNumberRight pins
// exactly that, and it is the pin this comment promised would become possible.
func (s *ProjectionTestSuite) TestTheProjectionFoldsTheConditionIn() {
	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(),
		Character: s.barbarian(s.unarmoredDefense()),
	})
	s.Require().NoError(err)
	s.Require().NotNil(out.ArmorClass)

	s.Require().Equal(15, out.ArmorClass.Total,
		"10 base + 2 DEX + 3 CON: the condition reached the fold")

	var fromFeature int
	for _, component := range out.ArmorClass.Components {
		if component.Type == combat.ACSourceFeature {
			fromFeature += component.Value
		}
	}
	s.Require().Equal(3, fromFeature,
		"and the +3 arrived as a feature component, not as a bigger base")
}

// TestTheProjectionBeatsAnAttachedFold was the parity half, and its baseline
// moved on purpose — twice.
//
// It used to assert that both paths answered 15 for the same record — the
// projection, and the old load-attach-fold written out in full because it was
// the thing being replaced. Then the old path answered 12: with no CAST,
// Unarmored Defense could not find itself and left the chain alone, and the
// fold returned 10 + 2 DEX as though that were the barbarian's AC.
//
// Now the old path answers nothing. Unarmored Defense refuses to fold when it
// cannot read its holder (rpg-toolkit#1965), so the attached sheet on a bare
// context returns [gamectx.ErrNotInCast] instead of a number that looks fine
// and is wrong. That is R6 made loud — a chain folded outside resolution is
// the bug rather than a mode — and the projection is the only one of the two
// that answers at all.
func (s *ProjectionTestSuite) TestTheProjectionBeatsAnAttachedFold() {
	direct, err := character.Load(s.ctx, s.barbarian(s.unarmoredDefense()))
	s.Require().NoError(err)
	s.Require().NoError(character.Attach(s.ctx, direct, events.NewEventBus()))

	outside, err := direct.EffectiveAC(s.ctx)
	s.Require().ErrorIs(err, gamectx.ErrNotInCast,
		"a fold with no cast is refused: Unarmored Defense cannot read its holder")
	s.Require().Nil(outside, "and a refusal carries no number to misread")

	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(),
		Character: s.barbarian(s.unarmoredDefense()),
	})
	s.Require().NoError(err)

	s.Require().Equal(15, out.ArmorClass.Total,
		"the entry installs the truth, so the condition can read itself: +3 CON")
}

// TestTheDoorIsWhatMakesTheNumberRight is the pin the honest-limit note on
// TestTheProjectionFoldsTheConditionIn promised would become possible.
//
// Before the reader migration, deleting installTruth from this entry changed no
// number anywhere — the fold depended on the ATTACH, and the door was held
// structurally or not at all. Now the cast IS the read channel, so the door is
// load-bearing for the value, and that is asserted here rather than described.
//
// It works by contrast rather than by reaching inside: the same record folded
// through the entry (door called) answers 15, and through an attached sheet on
// a bare context (no door) is refused with [gamectx.ErrNotInCast]. The door is
// the difference between a number and no number at all.
func (s *ProjectionTestSuite) TestTheDoorIsWhatMakesTheNumberRight() {
	record := s.barbarian(s.unarmoredDefense())

	withDoor, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(), Character: record})
	s.Require().NoError(err)
	s.Require().Equal(15, withDoor.ArmorClass.Total,
		"with the truth installed, Unarmored Defense's +3 CON reaches the fold")

	direct, err := character.Load(s.ctx, s.barbarian(s.unarmoredDefense()))
	s.Require().NoError(err)
	s.Require().NoError(character.Attach(s.ctx, direct, events.NewEventBus()))
	_, err = direct.EffectiveAC(s.ctx)
	s.Require().ErrorIs(err, gamectx.ErrNotInCast,
		"without the door the same record cannot be folded, and says why")
}

// monk is unarmoured with DEX +3 and WIS +2, wearing nothing, holding
// Unarmored Defense (monk): 10 + 3 + 2 = 15. The sheet stores no armour class
// (rpg-project#538), so the fold is the only answer a view can give.
func (s *ProjectionTestSuite) monk() *character.Data {
	raw, err := (&conditions.UnarmoredDefenseCondition{
		MemberID: projectedHeroID,
		Type:     conditions.UnarmoredDefenseMonk,
	}).ToJSON()
	s.Require().NoError(err)

	record := s.barbarian(raw)
	record.Name = "Kirin"
	record.ClassID = classes.Monk
	record.AbilityScores = shared.AbilityScores{
		abilities.STR: 10, abilities.DEX: 16, abilities.CON: 12,
		abilities.INT: 10, abilities.WIS: 14, abilities.CHA: 8,
	}

	return record
}

// TestAMonksEquipmentViewCarriesTheFoldedAC is the EquipmentView gap: the view
// folds the AC, so on a host's bare context it refuses for an unarmoured monk.
// Through the door it comes back with the WIS-inclusive total, the same number
// ArmorClass carries, because it is folded on the same installed truth.
func (s *ProjectionTestSuite) TestAMonksEquipmentViewCarriesTheFoldedAC() {
	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(), Character: s.monk()})
	s.Require().NoError(err)
	s.Require().NotNil(out.ArmorClass)
	s.Require().Equal(15, out.ArmorClass.Total, "10 base + 3 DEX + 2 WIS")

	s.Require().NotNil(out.Equipment, "the projection carries the equipment view")
	s.Equal(15, out.Equipment.ACTotal, "the view's AC is the folded one, WIS included")
	s.Equal(out.ArmorClass.Total, out.Equipment.ACTotal, "and it agrees with ArmorClass")

	direct, err := character.Load(s.ctx, s.monk())
	s.Require().NoError(err)
	s.Require().NoError(character.Attach(s.ctx, direct, events.NewEventBus()))
	_, err = direct.EquipmentView(s.ctx)
	s.Require().ErrorIs(err, gamectx.ErrNotInCast,
		"the same record's view on a bare context refuses, which is why the door carries it")
}

// TestTheProjectionInstallsNoWorld is the M4 pin, and the answer to "how did
// you enter the door without a room".
//
// A join is not an encounter, so there is no world to install and none is
// invented. The door is still called unconditionally; what it installs is an
// ABSENT room, and absence is a value that states what the author meant:
// Room answers not-ok, RequireRoom answers ErrNoRoom, and a reader that needs
// the world fails closed with the reason readable where it failed.
//
// The alternative — an empty room, to keep the shape tidy — would answer "you
// are somewhere, and there is nothing there", which is false and unfalsifiable
// at the point a predicate reads it.
func (s *ProjectionTestSuite) TestTheProjectionInstallsNoWorld() {
	ctx := installTruth(s.ctx, nil, &Participants{
		characters: map[string]*character.Character{},
		monsters:   map[string]*monster.Monster{},
		order:      []string{},
	}, nil)

	room, ok := gamectx.Room(ctx)
	s.Require().False(ok, "no world was installed, and the read says so")
	s.Require().Nil(room)

	_, err := gamectx.RequireRoom(ctx)
	s.Require().ErrorIs(err, gamectx.ErrNoRoom,
		"and a reader that requires one fails closed, naming what is missing")

	// The other two tenants are present on the same context — absence is the
	// room's honest answer, not a projection that installs nothing.
	_, castOK := gamectx.CastOf(ctx)
	s.Require().True(castOK, "the cast is installed even when the world is not")
}

// TestTheProjectionLeavesNothingOnTheBus holds the teardown half.
//
// Asserted on the bus rather than on the teardown call, the same shape
// TestARefusedPaymentLeavesNothingOnTheBus uses: the pin survives a change to
// which mechanism does the work. Unarmored Defense joins the AC chain on the
// way in, and after the projection returns that chain answers nobody — a
// projection that leaked would keep folding a sheet its caller has forgotten.
func (s *ProjectionTestSuite) TestTheProjectionLeavesNothingOnTheBus() {
	inner := events.NewEventBus()

	out, err := projectCharacterOn(s.ctx, &ProjectCharacterInput{Game: rulebookGame(),
		Character: s.barbarian(s.unarmoredDefense()),
	}, newSurface(inner))
	s.Require().NoError(err)
	s.Require().Equal(15, out.ArmorClass.Total, "it folded before it tore down")

	event := &combat.ACChainEvent{
		CharacterID: projectedHeroID,
		Breakdown:   &combat.ACBreakdown{Total: 0, Components: []combat.ACComponent{}},
	}
	chain := events.NewStagedChain[*combat.ACChainEvent](combat.ModifierStages)

	modified, err := combat.ACChain.On(inner).PublishWithChain(s.ctx, event, chain)
	s.Require().NoError(err)

	folded, err := modified.Execute(s.ctx, event)
	s.Require().NoError(err)

	s.Require().Empty(folded.Breakdown.Components,
		"Unarmored Defense attached during the projection and does not answer this chain")
}

// TestTheProjectionRefusesARecordItCannotName covers the validation the entry
// borrows rather than reinvents: a sheet with no ID cannot be read back out of
// the cast it was just put into, so it is refused on the way in.
func (s *ProjectionTestSuite) TestTheProjectionRefusesARecordItCannotName() {
	s.Run("nil input", func() {
		_, err := ProjectCharacter(s.ctx, nil)
		s.Require().ErrorIs(err, ErrNilInput)
	})

	s.Run("no character", func() {
		_, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame()})
		s.Require().ErrorIs(err, ErrBadParticipant)
	})

	s.Run("no id", func() {
		nameless := s.barbarian()
		nameless.ID = ""

		_, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(), Character: nameless})
		s.Require().ErrorIs(err, ErrBadParticipant)
	})
}

// world is a one-cell-apart hex field with this suite's hero on it, built only
// so the contrast below can run a real interaction through Resolve.
func (s *ProjectionTestSuite) world() encounter.EncounterData {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  hexCanvas(),
			Regions: []encounter.RegionInput{rectRegion("room-1", 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: projectedHeroID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 5, Y: 5}},
		},
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Actors: encounter.Actors{
				Striker:   noAttacksExpected{},
				Mover:     encounter.RefusingMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	return enc.ToData()
}

// TestTheProjectionRefusesWhatResolveRefuses was the D10 contrast, and the
// contrast is gone on purpose.
//
// ONE RECORD, carrying one condition that parses and one blob that does not.
// The projection used to fold what parsed and warn about the rest, because it
// "only read". Its callers now hand what it folds out as the character's own
// answer — rpg-api fills every armour class it returns from it and stores none
// (rpg-project#538) — so a dropped condition there is a wrong number reported
// as the whole one (rpg-api#1078 review).
// Both entries now refuse the same record, and both name the blob.
func (s *ProjectionTestSuite) TestTheProjectionRefusesWhatResolveRefuses() {
	unreadable := json.RawMessage(`{"ref":"nonsense","x":`)

	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(),
		Character: s.barbarian(s.unarmoredDefense(), unreadable),
	})
	s.Require().Error(err, "a projection whose answer is written back refuses what it cannot read")
	s.Require().Nil(out)
	s.Require().Contains(err.Error(), "nonsense", "and names the blob it could not read")

	_, err = Resolve(s.ctx, &Input{Game: rulebookGame(),
		World:        s.world(),
		Participants: []Participant{{Character: s.barbarian(s.unarmoredDefense(), unreadable)}},
		Machine:      &captureMachine{},
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Roller:        dice.NewRoller(),
			Actors:        Actors,
		},
	})
	s.Require().Error(err,
		"a write entry refuses rather than handing back a sheet with a condition deleted")
	s.Require().Contains(err.Error(), "nonsense",
		"and names the blob it could not read")
}

// TestAConditionThatFailsToApplyRefusesTheProjection is the rpg-api#1078
// probe. An Inspired die with no granting bard parses — strict Load accepts
// it — and then refuses to Apply. The lenient projection dropped it with a
// warning and folded the rest; the strict one refuses and names the ref.
func (s *ProjectionTestSuite) TestAConditionThatFailsToApplyRefusesTheProjection() {
	inspired, err := (&conditions.InspiredCondition{MemberID: projectedHeroID}).ToJSON()
	s.Require().NoError(err)
	record := s.barbarian(s.unarmoredDefense(), inspired)

	_, err = character.Load(s.ctx, s.barbarian(s.unarmoredDefense(), inspired))
	s.Require().NoError(err, "the condition parses: this is an Apply refusal, not a parse one")

	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(), Character: record})
	s.Require().Error(err, "a condition that will not apply is not folded around")
	s.Require().Nil(out)
	s.Require().Contains(err.Error(), refs.Conditions.Inspired().String(),
		"and the refusal names the condition that would not apply")
}

// TestTheDefaultAttachRefuses pins the shape Kirk asked for on #1289: the
// policy is a field whose ZERO VALUE is the answer that cannot destroy
// anything.
//
// It reaches past the entries on purpose. Resolve and the projection refusing
// are pinned above, and those pass whichever way round the default sits — each
// entry says what it wants. What no
// behavioural test covers is the entry NOT WRITTEN YET: somebody adds a third
// caller, does not read the field's comment, and gets whatever the zero value
// happens to mean. This asserts that what they get is the refusal.
func (s *ProjectionTestSuite) TestTheDefaultAttachRefuses() {
	surf := newSurface(events.NewEventBus())

	cast, err := attachAll(s.ctx, surf, &attachAllInput{Game: rulebookGame(),
		Participants: []Participant{{
			Character: s.barbarian(s.unarmoredDefense(), json.RawMessage(`{"ref":"nonsense","x":`)),
		}},
		Roller: refusingRoller{},
		// DropUnreadable deliberately unset — this is the whole test.
	})

	s.Require().Error(err,
		"an attach that was asked for nothing gets the policy that cannot delete a condition")
	s.Require().Nil(cast)
	s.Require().Contains(err.Error(), "nonsense", "and names the blob it refused")

	s.Require().NoError(surf.teardown(s.ctx))
}
