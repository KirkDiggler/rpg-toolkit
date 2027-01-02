// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/customization"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/npcs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

type participationCharacterStore struct {
	byID  map[string]*character.Data
	asked map[string]int
	err   error
}

func (s participationCharacterStore) GetCharacter(_ context.Context, id string) (*character.Data, error) {
	if s.asked != nil {
		s.asked[id]++
	}
	if s.err != nil {
		return nil, s.err
	}
	data, ok := s.byID[id]
	if !ok {
		return nil, ErrNotFound
	}
	copy := *data
	return &copy, nil
}

func (participationCharacterStore) SaveCharacter(context.Context, *character.Data) error { return nil }

func TestParticipationMapsProviderFactsWithoutThresholds(t *testing.T) {
	dying := dwarfCharacterRecord("dying", 0)
	dying.DeathSaveState = &saves.DeathSaveState{Successes: 1, Failures: 1}
	stabilized := dwarfCharacterRecord("stabilized", 0)
	stabilized.DeathSaveState = &saves.DeathSaveState{Successes: 3, Stabilized: true}
	dead := dwarfCharacterRecord("dead", 0)
	dead.DeathSaveState = &saves.DeathSaveState{Failures: 3, Dead: true}
	conscious := dwarfCharacterRecord("conscious", 1)
	monsterSheet, err := instantiate("defeated", "dnd5e:monsters:skeleton", nil, nil)
	require.NoError(t, err)
	monsterSheet.HitPoints = 0

	seam := standingSeam{
		ctx: context.Background(),
		sheets: storeOf(participationCharacterStore{byID: map[string]*character.Data{
			"dying": dying, "stabilized": stabilized, "dead": dead, "conscious": conscious,
		}}),
		data: &SessionData{NPCs: []monster.Data{*monsterSheet}},
		kinds: map[string]encounter.MemberKind{
			"dying": encounter.KindPlayer, "stabilized": encounter.KindPlayer,
			"dead": encounter.KindPlayer, "defeated": encounter.KindMonster,
			"conscious": encounter.KindPlayer,
		},
		facts: rulebookFacts(),
	}
	ids := []encounter.MemberID{"dying", "stabilized", "dead", "defeated", "conscious"}

	snapshot, err := seam.participation(ids)
	require.NoError(t, err)
	require.Equal(t, &encounter.ParticipationAssessment{
		Members: []encounter.MemberParticipation{
			{Member: "dying", Down: true, Turn: encounter.TurnParticipationWait},
			{Member: "stabilized", Down: true, Turn: encounter.TurnParticipationAutoPass},
			{Member: "dead", Down: true, Dead: true, Turn: encounter.TurnParticipationRemove},
			{Member: "defeated", Down: true, Dead: true, Turn: encounter.TurnParticipationRemove},
			{Member: "conscious", Contact: true, Conscious: true, Turn: encounter.TurnParticipationWait},
		},
		KeepTurnOrder: true,
	}, snapshot.assessment)

	require.Equal(t, LifeStateDying, snapshot.views["dying"].LifeState)
	require.Equal(t, &DeathSaveProgress{
		Successes: 1, Failures: 1, SuccessesNeeded: 2, FailuresRemaining: 2,
	}, snapshot.views["dying"].DeathSaves)
	require.Equal(t, LifeStateStabilized, snapshot.views["stabilized"].LifeState)
	require.Equal(t, &DeathSaveProgress{
		Successes: 3, Failures: 0, SuccessesNeeded: 0, FailuresRemaining: 3, Stabilized: true,
	}, snapshot.views["stabilized"].DeathSaves)
	require.Equal(t, LifeStateDead, snapshot.views["dead"].LifeState)
	require.Equal(t, LifeStateDefeated, snapshot.views["defeated"].LifeState)
	require.Nil(t, snapshot.views["defeated"].DeathSaves)
	require.Equal(t, LifeStateConscious, snapshot.views["conscious"].LifeState)
	require.Nil(t, snapshot.views["conscious"].DeathSaves)

	down, err := standingSet(seam, ids)
	require.NoError(t, err)
	require.Equal(t, map[string]bool{
		string(ids[0]): true, string(ids[1]): true, string(ids[2]): true, string(ids[3]): true,
	}, down, "the down lookup is read from the same rich answer")
}

func TestParticipationRoutesAuthoredSheetlessMonsterByRosterKind(t *testing.T) {
	dying := dwarfCharacterRecord("dying", 0)
	monsterCollision := dwarfCharacterRecord("authored-monster", 10)
	worldCollision := dwarfCharacterRecord("world-collision", 10)
	merchant, err := npcs.NewMerchant(nil)
	require.NoError(t, err)

	asked := map[string]int{}
	seam := standingSeam{
		ctx: context.Background(),
		sheets: storeOf(participationCharacterStore{
			byID: map[string]*character.Data{
				"dying": dying, "authored-monster": monsterCollision,
				"world-collision": worldCollision,
			},
			asked: asked,
		}),
		data: &SessionData{WorldNPCs: []PlacedWorldNPC{{
			MemberID: "world-collision", NPC: *merchant.NPC().ToData(),
		}}},
		kinds: map[string]encounter.MemberKind{
			"dying":            encounter.KindPlayer,
			"authored-monster": encounter.KindMonster,
			"world-collision":  encounter.KindWorld,
		},
		facts: rulebookFacts(),
	}

	ids := []encounter.MemberID{"dying", "authored-monster", "world-collision"}
	snapshot, err := seam.participation(ids)
	require.NoError(t, err)
	require.Equal(t, &encounter.ParticipationAssessment{
		Members: []encounter.MemberParticipation{
			{Member: "dying", Down: true, Turn: encounter.TurnParticipationWait},
			{Member: "authored-monster", Contact: true, Conscious: true, Turn: encounter.TurnParticipationWait},
			{Member: "world-collision", Turn: encounter.TurnParticipationRemove},
		},
		PartyDefeated: true,
	}, snapshot.assessment)
	require.False(t, snapshot.assessment.KeepTurnOrder,
		"only actual KindPlayer provider facts participate in group policy")
	answered := make([]encounter.MemberID, 0, len(snapshot.assessment.Members))
	for _, member := range snapshot.assessment.Members {
		answered = append(answered, member.Member)
	}
	require.Equal(t, ids, answered, "one answer per request, in requested order")

	require.Equal(t, 1, asked["dying"])
	require.Zero(t, asked["authored-monster"],
		"an authored KindMonster never falls through to the character repository")
	require.Zero(t, asked["world-collision"],
		"the KindWorld collision control still reaches neither combatant store")
	require.Equal(t, LifeStateConscious, snapshot.views["authored-monster"].LifeState)
	require.True(t, snapshot.views["authored-monster"].attackTarget,
		"the existing sheetless-monster combat fallback remains up and targetable")
	require.Equal(t, LifeStateUnknown, snapshot.views["world-collision"].LifeState)
	require.False(t, snapshot.views["world-collision"].attackTarget)
}

// A player the roster names and the host's store does not hold is one answer
// everywhere (rpg-project#542, "One sheet store per verb"): the standing
// consult refuses with ErrNoCharacter rather than answering a fallback
// "conscious", so no fight is scheduled, contacted or decided around a sheet
// nobody can read.
func TestParticipationRefusesAPlayerWithNoSheet(t *testing.T) {
	asked := map[string]int{}
	seam := standingSeam{
		ctx: context.Background(),
		sheets: storeOf(participationCharacterStore{
			byID:  map[string]*character.Data{"dying": dwarfCharacterRecord("dying", 0)},
			asked: asked,
		}),
		kinds: map[string]encounter.MemberKind{
			"dying": encounter.KindPlayer, "missing-player": encounter.KindPlayer,
		},
		facts: rulebookFacts(),
	}

	snapshot, err := seam.participation([]encounter.MemberID{"dying", "missing-player"})
	require.ErrorIs(t, err, ErrNoCharacter)
	require.ErrorContains(t, err, "missing-player")
	require.Nil(t, snapshot, "no partial policy is answered around a missing sheet")
	require.Equal(t, 1, asked["missing-player"])
}

func TestParticipationRefusesWrongPlayerRecordIDBeforeResolutionOrPolicy(t *testing.T) {
	asked := map[string]int{}
	seam := standingSeam{
		ctx: context.Background(),
		sheets: storeOf(participationCharacterStore{
			byID: map[string]*character.Data{
				"dying": dwarfCharacterRecord("dying", 0),
				"alice": dwarfCharacterRecord("different-player", 10),
			},
			asked: asked,
		}),
		kinds: map[string]encounter.MemberKind{
			"dying": encounter.KindPlayer, "alice": encounter.KindPlayer,
		},
		facts: rulebookFacts(),
	}

	snapshot, err := seam.participation([]encounter.MemberID{"dying", "alice"})
	require.Nil(t, snapshot, "a wrong-ID repository answer must not return a partially computed policy")
	require.ErrorIs(t, err, ErrBadRepository)
	require.Contains(t, err.Error(), `character "alice"`)
	require.Contains(t, err.Error(), `returned "different-player"`)
	require.Equal(t, 1, asked["dying"])
	require.Equal(t, 1, asked["alice"])
}

func TestParticipationWorldNPCIdentityWinsBeforeCombatantLookup(t *testing.T) {
	dying := dwarfCharacterRecord("dying", 0)
	characterCollision := dwarfCharacterRecord("character-collision", 10)
	monsterCollisionCharacter := dwarfCharacterRecord("monster-collision", 10)
	monsterCollision, err := instantiate("monster-collision", "dnd5e:monsters:skeleton", nil, nil)
	require.NoError(t, err)
	merchant, err := npcs.NewMerchant(nil)
	require.NoError(t, err)

	asked := map[string]int{}
	seam := standingSeam{
		ctx: context.Background(),
		sheets: storeOf(participationCharacterStore{
			byID: map[string]*character.Data{
				"dying": dying, "character-collision": characterCollision,
				"monster-collision": monsterCollisionCharacter,
			},
			asked: asked,
		}),
		data: &SessionData{
			NPCs: []monster.Data{*monsterCollision},
			WorldNPCs: []PlacedWorldNPC{
				{MemberID: "character-collision", NPC: *merchant.NPC().ToData()},
				{MemberID: "monster-collision", NPC: *merchant.NPC().ToData()},
			},
		},
		kinds: map[string]encounter.MemberKind{
			"dying":               encounter.KindPlayer,
			"character-collision": encounter.KindWorld,
			"monster-collision":   encounter.KindWorld,
		},
		facts: rulebookFacts(),
	}

	ids := []encounter.MemberID{"dying", "character-collision", "monster-collision"}
	snapshot, err := seam.participation(ids)
	require.NoError(t, err)
	require.Equal(t, &encounter.ParticipationAssessment{
		Members: []encounter.MemberParticipation{
			{Member: "dying", Down: true, Turn: encounter.TurnParticipationWait},
			{Member: "character-collision", Turn: encounter.TurnParticipationRemove},
			{Member: "monster-collision", Turn: encounter.TurnParticipationRemove},
		},
		PartyDefeated: true,
	}, snapshot.assessment)
	require.False(t, snapshot.assessment.KeepTurnOrder,
		"world NPC collisions cannot masquerade as conscious player allies")

	for _, id := range []string{"character-collision", "monster-collision"} {
		require.Zero(t, asked[id], "%s must be classified before character lookup", id)
		view := snapshot.views[id]
		require.Equal(t, LifeStateUnknown, view.LifeState)
		require.Nil(t, view.DeathSaves)
		require.False(t, view.attackTarget,
			"a KindWorld bystander cannot leak into Attack candidates")
	}
	require.Equal(t, 1, asked["dying"], "the actual player is still fetched once")
}

func TestParticipationPartyDefeatUsesOnlyRequestedPlayers(t *testing.T) {
	dying := dwarfCharacterRecord("dying", 0)
	monsterSheet, err := instantiate("upright-monster", "dnd5e:monsters:skeleton", nil, nil)
	require.NoError(t, err)

	seam := standingSeam{
		ctx:    context.Background(),
		sheets: storeOf(participationCharacterStore{byID: map[string]*character.Data{"dying": dying}}),
		data:   &SessionData{NPCs: []monster.Data{*monsterSheet}},
		kinds: map[string]encounter.MemberKind{
			"dying": encounter.KindPlayer, "upright-monster": encounter.KindMonster,
		},
		facts: rulebookFacts(),
	}
	assessment, err := seam.Assess([]encounter.MemberID{"dying", "upright-monster"})
	require.NoError(t, err)
	require.True(t, assessment.PartyDefeated,
		"a conscious monster does not keep a non-empty player party alive")
	require.False(t, assessment.KeepTurnOrder, "there is no conscious player ally")
}

func TestParticipationKeepsLifeStateWhenProgressIsAbsent(t *testing.T) {
	view := participantView{LifeState: LifeStateDying}
	require.Equal(t, LifeStateDying, view.LifeState)
	require.Nil(t, view.DeathSaves,
		"progress absence cannot be interpreted as a different provider state")
}

func TestParticipationResolutionFailuresUseSessionVocabulary(t *testing.T) {
	seam := standingSeam{
		ctx: context.Background(),
		sheets: storeOf(participationCharacterStore{byID: map[string]*character.Data{
			"broken": {
				ID: "broken",
				Appearance: &customization.Appearance{Hair: &customization.HairCustomization{
					Scalp: &customization.StyleSelection{Kind: "unknown"},
				}},
			},
		}}),
		kinds: map[string]encounter.MemberKind{"broken": encounter.KindPlayer},
		facts: rulebookFacts(),
	}
	assessment, err := seam.Assess([]encounter.MemberID{"broken"})
	require.Nil(t, assessment)
	require.ErrorIs(t, err, ErrBadCharacter)
}

func TestStandingForOwnsOneRosterKindSnapshot(t *testing.T) {
	asked := map[string]int{}
	store := participationCharacterStore{
		byID:  map[string]*character.Data{"alice": dwarfCharacterRecord("alice", 10)},
		asked: asked,
	}
	manager := &Manager{characters: store}
	authoritative := map[string]encounter.MemberKind{"alice": encounter.KindPlayer}
	seam := manager.standingFor(context.Background(), nil, authoritative)

	// A caller changing its map later cannot change the already-built seam's
	// answer or route one assessment through a second roster snapshot.
	authoritative["alice"] = encounter.KindMonster
	assessment, err := seam.Assess([]encounter.MemberID{"alice"})
	require.NoError(t, err)
	require.Equal(t, &encounter.ParticipationAssessment{Members: []encounter.MemberParticipation{{
		Member: "alice", Contact: true, Conscious: true, Turn: encounter.TurnParticipationWait,
	}}}, assessment)
	require.Equal(t, 1, asked["alice"], "the copied KindPlayer route remains authoritative")
}

func TestParticipationRefusesMissingOrUnknownRosterKindBeforeStorage(t *testing.T) {
	for _, tc := range []struct {
		name  string
		kinds map[string]encounter.MemberKind
	}{
		{name: "missing", kinds: map[string]encounter.MemberKind{}},
		{name: "unknown", kinds: map[string]encounter.MemberKind{"alice": "future-kind"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			asked := map[string]int{}
			seam := standingSeam{
				ctx: context.Background(),
				sheets: storeOf(participationCharacterStore{
					byID:  map[string]*character.Data{"alice": dwarfCharacterRecord("alice", 10)},
					asked: asked,
				}),
				kinds: tc.kinds,
				facts: rulebookFacts(),
			}
			assessment, err := seam.Assess([]encounter.MemberID{"alice"})
			require.Nil(t, assessment)
			require.ErrorIs(t, err, ErrInvalidSession)
			require.Zero(t, asked["alice"], "kind failure precedes storage guessing")
		})
	}
}

func TestParticipationContainsNoHitPointThreshold(t *testing.T) {
	raw, err := os.ReadFile("participation.go")
	require.NoError(t, err)
	require.NotContains(t, string(raw), "HitPoints")
	require.NotContains(t, string(raw), "MaxHitPoints")
}

func TestParticipationRepositoryErrorsRemainReachable(t *testing.T) {
	hostErr := errors.New("character store unavailable")
	seam := standingSeam{
		ctx: context.Background(), sheets: storeOf(participationCharacterStore{err: hostErr}),
		kinds: map[string]encounter.MemberKind{"alice": encounter.KindPlayer},
		facts: rulebookFacts(),
	}
	assessment, err := seam.Assess([]encounter.MemberID{"alice"})
	require.Nil(t, assessment)
	require.ErrorIs(t, err, hostErr)
}

func dwarfCharacterRecord(id string, hp int) *character.Data {
	return &character.Data{
		ID: id, PlayerID: "player-" + id, Name: id,
		Level: 1, ProficiencyBonus: 2, RaceID: races.Dwarf, ClassID: classes.Fighter,
		HitPoints: hp, MaxHitPoints: 10,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 12, abilities.DEX: 12, abilities.CON: 12,
			abilities.INT: 10, abilities.WIS: 10, abilities.CHA: 10,
		},
	}
}

// commandedStatus is what a landed Command leaves on a sheet: the commanded
// status, given by caster with its word and that word's compulsion data
// ([commandedWith]).
func commandedStatus(caster, word string) status.Data {
	with := commandedWith(word)
	with[status.GiverHole], with["turn_ends"] = caster, 1
	return status.Data{ID: refs.Statuses.Commanded().ID, With: with}
}

// commandedWith is what Command's option for word writes into the
// commanded status (the rulebook's spells/status_givings.go
// commandCompulsions, unexported there): the word, and its direction, pace
// and cornered, empty for grovel (an act, no walk). The rulebook refuses a
// commanded copy given without them (rpg-toolkit#3318).
func commandedWith(word string) map[string]any {
	with := map[string]any{"word": word, "direction": "", "pace": "", "cornered": ""}
	switch word {
	case "approach":
		with["direction"], with["pace"], with["cornered"] = string(status.CompelToward), string(status.PaceWalk), string(status.CorneredStand)
	case "flee":
		with["direction"], with["pace"], with["cornered"] = string(status.CompelAway), string(status.PaceDash), string(status.CorneredStand)
	}
	return with
}

// TestACommandedMemberIsDrivenWhoeverTheyAre is the seam's half of design
// §5.1. The compulsion is on a sheet, so this is the only layer that can see
// it, and the word it produces is the same for a player and for a monster:
// nobody is asked, the slot is kept, the driver answers.
func TestACommandedMemberIsDrivenWhoeverTheyAre(t *testing.T) {
	player := dwarfCharacterRecord("fighter", 10)
	player.Statuses = append(player.Statuses, commandedStatus("bard", "flee"))
	skeleton, err := instantiate("skeleton", "dnd5e:monsters:skeleton", nil, nil)
	require.NoError(t, err)
	skeleton.Statuses = append(skeleton.Statuses, commandedStatus("bard", "approach"))
	free := dwarfCharacterRecord("wizard", 10)

	seam := standingSeam{
		ctx: context.Background(),
		sheets: storeOf(participationCharacterStore{byID: map[string]*character.Data{
			"fighter": player, "wizard": free,
		}}),
		data: &SessionData{NPCs: []monster.Data{*skeleton}},
		kinds: map[string]encounter.MemberKind{
			"fighter": encounter.KindPlayer, "skeleton": encounter.KindMonster,
			"wizard": encounter.KindPlayer,
		},
		facts: rulebookFacts(),
	}

	snapshot, err := seam.participation(
		[]encounter.MemberID{"fighter", "skeleton", "wizard"})
	require.NoError(t, err)
	require.Equal(t, []encounter.MemberParticipation{
		{Member: "fighter", Contact: true, Conscious: true, Turn: encounter.TurnParticipationDriven},
		{Member: "skeleton", Contact: true, Conscious: true, Turn: encounter.TurnParticipationDriven},
		{Member: "wizard", Contact: true, Conscious: true, Turn: encounter.TurnParticipationWait},
	}, snapshot.assessment.Members)

	require.Equal(t, LifeStateConscious, snapshot.views["fighter"].LifeState,
		"a compelled member is not a hurt one: the life state is untouched")
	require.True(t, snapshot.views["fighter"].attackTarget)
}

// TestAMemberWhoIsNotUpIsNeverDriven is the ordering ruling made real, and the
// DYING row is the one the design did not see coming.
//
// AutoPass and Remove outrank a compulsion, which the design said. A dying
// player is neither: they WAIT, because their turn is the death save they have
// to roll, so the Wait narrowing alone would have marched a body across the
// room and skipped the save. The gate is whether the member can act at all.
func TestAMemberWhoIsNotUpIsNeverDriven(t *testing.T) {
	dying := dwarfCharacterRecord("dying", 0)
	dying.DeathSaveState = &saves.DeathSaveState{Successes: 1, Failures: 1}
	dying.Statuses = append(dying.Statuses, commandedStatus("bard", "approach"))
	stabilized := dwarfCharacterRecord("stabilized", 0)
	stabilized.DeathSaveState = &saves.DeathSaveState{Successes: 3, Stabilized: true}
	stabilized.Statuses = append(stabilized.Statuses, commandedStatus("bard", "grovel"))
	dead := dwarfCharacterRecord("dead", 0)
	dead.DeathSaveState = &saves.DeathSaveState{Failures: 3, Dead: true}
	dead.Statuses = append(dead.Statuses, commandedStatus("bard", "grovel"))

	seam := standingSeam{
		ctx: context.Background(),
		sheets: storeOf(participationCharacterStore{byID: map[string]*character.Data{
			"dying": dying, "stabilized": stabilized, "dead": dead,
		}}),
		kinds: map[string]encounter.MemberKind{
			"dying": encounter.KindPlayer, "stabilized": encounter.KindPlayer,
			"dead": encounter.KindPlayer,
		},
		facts: rulebookFacts(),
	}

	snapshot, err := seam.participation(
		[]encounter.MemberID{"dying", "stabilized", "dead"})
	require.NoError(t, err)
	require.Equal(t, []encounter.MemberParticipation{
		{Member: "dying", Down: true, Turn: encounter.TurnParticipationWait},
		{Member: "stabilized", Down: true, Turn: encounter.TurnParticipationAutoPass},
		{Member: "dead", Down: true, Dead: true, Turn: encounter.TurnParticipationRemove},
	}, snapshot.assessment.Members,
		"a member who cannot act normally is never compelled to")
}

// TestAnUnreadableConditionIsNotACompulsion pins the ruling this module
// already made twice, against the plan, which asked for an error here.
//
// A status the game does not know loads inert (the operator's ruling): it is
// on the sheet and changes nothing, so it compels nobody, and this function
// must not be stricter about the record than the loader. A real compulsion
// beside it is still found, which is why both are asserted here.
func TestAnUnreadableConditionIsNotACompulsion(t *testing.T) {
	broken := dwarfCharacterRecord("broken", 10)
	broken.Statuses = []status.Data{{ID: "no-such-status"}}
	commanded := dwarfCharacterRecord("commanded", 10)
	commanded.Statuses = []status.Data{{ID: "no-such-status"}, commandedStatus("bard", "flee")}

	seam := standingSeam{
		ctx: context.Background(),
		sheets: storeOf(participationCharacterStore{byID: map[string]*character.Data{
			"broken": broken, "commanded": commanded,
		}}),
		kinds: map[string]encounter.MemberKind{
			"broken": encounter.KindPlayer, "commanded": encounter.KindPlayer,
		},
		facts: rulebookFacts(),
	}

	snapshot, err := seam.participation([]encounter.MemberID{"broken", "commanded"})
	require.NoError(t, err, "a status the game does not know does not stop a fight")
	require.Equal(t, []encounter.MemberParticipation{
		{Member: "broken", Contact: true, Conscious: true, Turn: encounter.TurnParticipationWait},
		{Member: "commanded", Contact: true, Conscious: true, Turn: encounter.TurnParticipationDriven},
	}, snapshot.assessment.Members,
		"and a real compulsion beside it is still found")
}

// TestAnUncommandedSheetIsUntouched is the control the three above need: the
// new lookup runs on every waiting member, so a member holding some OTHER
// condition must still be waited for — the lookup matches one ref and not
// "has conditions at all".
func TestAnUncommandedSheetIsUntouched(t *testing.T) {
	raging := dwarfCharacterRecord("fighter", 10)
	raging.Statuses = append(raging.Statuses, status.Data{ID: refs.Statuses.Dodging().ID})

	seam := standingSeam{
		ctx: context.Background(),
		sheets: storeOf(participationCharacterStore{byID: map[string]*character.Data{
			"fighter": raging,
		}}),
		kinds: map[string]encounter.MemberKind{"fighter": encounter.KindPlayer},
		facts: rulebookFacts(),
	}

	snapshot, err := seam.participation([]encounter.MemberID{"fighter"})
	require.NoError(t, err)
	require.Equal(t, encounter.TurnParticipationWait, snapshot.assessment.Members[0].Turn)
}
