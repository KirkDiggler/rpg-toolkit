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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/gamectx"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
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
func (s *ProjectionTestSuite) barbarian(held ...status.Data) *character.Data {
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
		Statuses:         held,
	}
}

// unarmoredDefense is the barbarian's: CON on top, shield or not.
func (s *ProjectionTestSuite) unarmoredDefense() status.Data { return barbarianUnarmored }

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

	s.Require().Equal(map[string]int{status.RefOf("unarmored_defense").String(): 3}, armorSources(out.ArmorClass),
		"and the +3 arrived as the status's component, not as a bigger base")
}

// monk is unarmoured with DEX +3 and WIS +2, wearing nothing, holding
// Unarmored Defense (monk): 10 + 3 + 2 = 15. The sheet stores no armour class
// (rpg-project#538), so the fold is the only answer a view can give.
func (s *ProjectionTestSuite) monk() *character.Data {
	record := s.barbarian(status.Data{ID: "unarmored_defense", With: map[string]any{"mod": "wis_mod", "with_shield": "no"}})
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
// Both entries now refuse the same record, as the root's strict load does
// ([character.ErrHoldsCondition]).
func (s *ProjectionTestSuite) TestTheProjectionRefusesWhatResolveRefuses() {
	unreadable := func() *character.Data {
		record := s.barbarian(s.unarmoredDefense())
		record.Conditions = []json.RawMessage{json.RawMessage(`{"ref":"nonsense","x":`)}
		return record
	}

	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(),
		Character: unreadable(),
	})
	s.Require().Error(err, "a projection whose answer is written back refuses what it cannot read")
	s.Require().Nil(out)
	s.Require().ErrorIs(err, character.ErrHoldsCondition, "a sheet holds statuses, not conditions")

	_, err = Resolve(s.ctx, &Input{Game: rulebookGame(),
		World:        s.world(),
		Participants: []Participant{{Character: unreadable()}},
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
	s.Require().ErrorIs(err, character.ErrHoldsCondition, "the same refusal")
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
			Character: unreadableBarbarian(s),
		}},
		Roller: refusingRoller{},
		// DropUnreadable deliberately unset — this is the whole test.
	})

	s.Require().Error(err,
		"an attach that was asked for nothing gets the policy that cannot delete a condition")
	s.Require().Nil(cast)
	s.Require().ErrorIs(err, character.ErrHoldsCondition, "a sheet holds statuses, not conditions")

	s.Require().NoError(surf.teardown(s.ctx))
}

// unreadableBarbarian is the barbarian holding a condition blob this build
// cannot parse.
func unreadableBarbarian(s *ProjectionTestSuite) *character.Data {
	record := s.barbarian(s.unarmoredDefense())
	record.Conditions = []json.RawMessage{json.RawMessage(`{"ref":"nonsense","x":`)}
	return record
}

// TestAProjectedAttackIsAsTheStatusesWieldIt: a monk's unarmed strike is
// shown with Dexterity and the Martial Arts die, as the strike swings it,
// not as the plain unarmed strike the sheet assembles.
func (s *ProjectionTestSuite) TestAProjectedAttackIsAsTheStatusesWieldIt() {
	monk := s.monk()
	plain, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(), Character: monk})
	s.Require().NoError(err)
	s.Require().NotEmpty(plain.Actions)
	s.Require().NotNil(plain.Actions[0].Attack.Ability)
	s.Equal(abilities.STR, plain.Actions[0].Attack.Ability.Ability, "with no status the unarmed strike swings with Strength")

	monk.Statuses = append(monk.Statuses, status.Data{ID: "martial_arts"})
	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(), Character: monk})
	s.Require().NoError(err)
	s.Require().NotEmpty(out.Actions)
	attack := out.Actions[0].Attack
	s.Require().NotNil(attack.Ability)
	s.Equal(abilities.DEX, attack.Ability.Ability, "Martial Arts swings it with Dexterity")
	s.Equal(3, attack.Ability.Modifier)
	s.Equal(plain.Actions[0].Attack.AttackBonus+3, attack.AttackBonus, "the bonus follows the modifier")
	s.Require().NotEmpty(attack.Damage)
	s.Equal("1d4", attack.Damage[0].Dice, "and deals the Martial Arts die")
}
