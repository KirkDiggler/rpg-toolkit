// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

// table_sight_internal_test.go is rpg-project#1544 through real movement: a
// public table step is told to the table's seats and to those who can see one
// of them at the moment it is recorded, and a table a member cannot see is not
// in their list. The run is one hall with a wall of pillars across it and a
// gap in the wall, so a member really does walk into sight and out of it.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// flatDice rolls the same face every time, so a hand can be dealt and played.
type flatDice struct{ face int }

func (d flatDice) Roll(_ context.Context, size int) (int, error) { return min(d.face, size), nil }

// guardAt is a goblin of the garrison, a neutral faction, so no fight forms.
func guardAt(id string, col, row int) dungeonspec.MonsterPlacement {
	placement := monsterAt(id, refs.Monsters.Goblin().String(), col, row)
	placement.Faction = "garrison"

	return placement
}

// sightHall is a run on the small hall: a wall of pillars down column 3 with a
// gap at row 3, a table of two guards on the left (rows 2 and 3, column 1), alice and
// bob beside them, and carol in the top right corner, out of sight of the guards.
type sightHall struct {
	t    *testing.T
	mgr  *Manager
	encs *strikeEncounters
	sess *strikeSessions
}

func newSightHall(t *testing.T) *sightHall {
	t.Helper()
	sessions := &strikeSessions{byID: map[string]*SessionData{}}
	encounters := &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	sheets := map[string]*character.Data{}
	for _, id := range []string{"alice", "bob", "carol"} {
		sheet := strikeFixtureFighter(id)
		sheet.Wallet = currency.FromCopper(100)
		sheets[id] = sheet
	}
	mgr, err := NewManager(&Config{Record: DiscardRecord{}, Acts: &stabilizationStream{}, Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: flatDice{face: 3}, TurnDriver: Pass{},
		Sessions: sessions, Encounters: encounters, Characters: &strikeCharacters{byID: sheets},
	})
	require.NoError(t, err)

	blocks, passes := true, false
	var pillars []encounter.PropInput
	for row := 0; row < 8; row++ {
		if row == 3 {
			continue // the gap
		}
		pillars = append(pillars, encounter.PropInput{
			Ref: "pillar", At: spatial.Position{X: 3, Y: float64(row)},
			BlocksMovement: &passes, BlocksLineOfSight: &blocks,
		})
	}
	compiled := &dungeonspec.Compiled{
		Field: encounter.FieldInput{
			Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}, Props: pillars,
			Factions: []encounter.FactionInput{{ID: "garrison"}},
			Dispositions: []encounter.DispositionInput{{
				Between: [2]encounter.FactionID{"garrison", encounter.FactionParty}, Stance: encounter.StanceNeutral,
			}},
		},
		PartyStart: []dungeonspec.Seat{
			{At: spatial.Position{X: 0, Y: 2}}, {At: spatial.Position{X: 0, Y: 3}}, {At: spatial.Position{X: 6, Y: 0}},
		},
		Monsters: []dungeonspec.MonsterPlacement{
			guardAt("guard-1", 1, 2),
			guardAt("guard-2", 1, 3),
		},
		GameTables: []dungeonspec.CompiledGameTable{{
			ID: "hall-table", Name: "The hall table", Pay: "pot", Stake: "2 sp",
			Game: dungeonspec.CompiledGame{
				ID: "ladys-favor", Name: "Lady's Favor", Dice: 5, Sides: 6, KeepAtLeast: 1,
				FaceScores: []int{1, 2, 0, 4, 5, 6}, Wins: "low",
			},
			Seats: []dungeonspec.CompiledTableSeat{{Member: "guard-1", Purse: "3 gp"}, {Member: "guard-2", Purse: "3 gp"}},
		}},
	}
	_, err = mgr.Launch(context.Background(), &LaunchInput{
		Session: "sess", Dungeon: compiled, Party: []string{"alice", "bob", "carol"},
	})
	require.NoError(t, err)

	return &sightHall{t: t, mgr: mgr, encs: encounters, sess: sessions}
}

func (h *sightHall) move(member string, kind TableMoveKind) {
	h.t.Helper()
	_, err := h.mgr.TableMove(context.Background(), &TableMoveInput{
		Session: "sess", Member: member, Table: "hall-table", Kind: kind,
	})
	require.NoError(h.t, err, "%s %s", member, kind)
}

// kinds is the table step kinds a member holds, in order.
func (h *sightHall) kinds(member string) []tableplay.StepKind {
	h.t.Helper()
	out, err := h.mgr.Acts(context.Background(), &ActsInput{Session: "sess", Member: member})
	require.NoError(h.t, err)
	var kinds []tableplay.StepKind
	for _, act := range out.Acts {
		if body, ok := act.Body.(TableStepAct); ok {
			kinds = append(kinds, body.Step.Kind)
		}
	}

	return kinds
}

func (h *sightHall) listed(member string) bool {
	h.t.Helper()
	out, err := h.mgr.Tables(context.Background(), &TablesInput{Session: "sess", Member: member})
	require.NoError(h.t, err)

	return len(out.Tables) == 1
}

// walk takes a member one step at a time along authored cells, through the
// session's own Move.
func (h *sightHall) walk(member string, cells ...[2]int) {
	h.t.Helper()
	for _, c := range cells {
		_, err := h.mgr.Move(context.Background(), &MoveInput{
			Session: "sess", Member: member,
			Path: []spatial.Position{encounter.HexCellAt(encounter.HexesArePointyTop(), c[0], c[1])},
		})
		require.NoError(h.t, err, "%s walks to %v", member, c)
	}
}

// steps is the (kind, seat) of every table step a member holds, in order.
func (h *sightHall) steps(member string) [][2]string {
	h.t.Helper()
	out, err := h.mgr.Acts(context.Background(), &ActsInput{Session: "sess", Member: member})
	require.NoError(h.t, err)
	var steps [][2]string
	for _, act := range out.Acts {
		if body, ok := act.Body.(TableStepAct); ok {
			steps = append(steps, [2]string{string(body.Step.Kind), body.Step.Seat})
		}
	}

	return steps
}

// carol starts in the far corner, (6,0), behind the pillars. (6,3) is on the
// row of the gap, so from there she sees the table; walking back up the column
// to (6,0) takes her out of sight again.
func (h *sightHall) carolToTheGap() {
	h.t.Helper()
	h.walk("carol", [2]int{6, 1}, [2]int{6, 2}, [2]int{6, 3})
}

func (h *sightHall) carolToTheCorner() {
	h.t.Helper()
	h.walk("carol", [2]int{6, 2}, [2]int{6, 1}, [2]int{6, 0})
}

func TestAMemberOutOfSightIsNotToldATablesPublicSteps(t *testing.T) {
	h := newSightHall(t)
	h.move("alice", TableMoveSit)

	require.Contains(t, h.kinds("alice"), tableplay.StepSat, "the seated are told")
	require.Contains(t, h.kinds("bob"), tableplay.StepSat, "a member in sight of the guards is told")
	require.Empty(t, h.kinds("carol"), "a member in the far corner, behind the pillars, is told nothing")
}

func TestATableOutOfSightIsNotListed(t *testing.T) {
	h := newSightHall(t)
	require.True(t, h.listed("bob"), "a table whose seats a member sees is listed")
	require.True(t, h.listed("alice"))
	require.False(t, h.listed("carol"), "a table she cannot see is not in her list, with no placeholder")
}

func TestAFriendOutOfSightIsNotShownTheTableThroughAFriendWhoSeesIt(t *testing.T) {
	// The three are one party at the default dial: friends.
	h := newSightHall(t)
	h.move("alice", TableMoveSit)
	require.Contains(t, h.kinds("bob"), tableplay.StepSat, "the friend who sees the table holds the step")
	require.Empty(t, h.kinds("carol"), "the friend out of sight is not shown it through her")
}

func TestAMemberWhoWalksIntoSightIsToldFromTheNextStep(t *testing.T) {
	h := newSightHall(t)
	h.move("alice", TableMoveSit)
	require.Empty(t, h.steps("carol"), "no step before she can see")

	h.carolToTheGap()
	require.True(t, h.listed("carol"), "the table is in her list once she sees it")
	h.move("bob", TableMoveSit)
	require.Equal(t, [][2]string{{string(tableplay.StepSat), "bob"}}, h.steps("carol"),
		"the next step is hers, and alice's earlier one is not: a late arriver gets nothing of the past")
}

func TestAMemberWhoWalksOutStopsBeingTold(t *testing.T) {
	h := newSightHall(t)
	h.carolToTheGap()
	h.move("alice", TableMoveSit)
	require.Equal(t, [][2]string{{string(tableplay.StepSat), "alice"}}, h.steps("carol"), "in sight, she is told")

	h.carolToTheCorner()
	require.False(t, h.listed("carol"), "out of sight the table leaves her list")
	h.move("bob", TableMoveSit)
	require.Equal(t, [][2]string{{string(tableplay.StepSat), "alice"}}, h.steps("carol"), "and she hears no more")
}

func TestASeatedMemberIsTold(t *testing.T) {
	h := newSightHall(t)
	// Carol walks to the guards and sits, then walks back behind the pillars:
	// she is at the table and can see none of its seats.
	h.carolToTheGap()
	h.walk("carol", [2]int{5, 3}, [2]int{4, 3}, [2]int{3, 3}, [2]int{2, 3})
	h.move("carol", TableMoveSit)
	h.walk("carol", [2]int{3, 3}, [2]int{4, 3}, [2]int{5, 3}, [2]int{6, 3})
	h.carolToTheCorner()
	enc, err := h.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(t, err)
	seen, err := enc.Witnesses("guard-1")
	require.NoError(t, err)
	require.NotContains(t, seen, encounter.MemberID("carol"), "precondition: she cannot see a seat")

	before := len(h.steps("carol"))
	h.move("alice", TableMoveSit)
	require.Len(t, h.steps("carol"), before+1, "seated, she is told even with no sight of the table")
	require.True(t, h.listed("carol"), "and a seated member always reads her own table")
}

func TestTheRecordShowsTheNarrowerAudience(t *testing.T) {
	h := newSightHall(t)
	h.move("alice", TableMoveSit)
	enc, err := h.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(t, err)
	all, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	require.NoError(t, err)
	found := false
	for _, entry := range all.Entries {
		var beat struct {
			Beat string `json:"beat"`
			Step string `json:"step"`
		}
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		if beat.Beat != encounter.BeatTableStep || beat.Step != string(tableplay.StepSat) {
			continue
		}
		found = true
		audience := make([]string, 0, len(entry.Audience))
		for _, id := range entry.Audience {
			audience = append(audience, string(id))
		}
		require.ElementsMatch(t, []string{"alice", "bob", "guard-1", "guard-2"}, audience,
			"the seats and those who see them, and never the member in the far corner")
	}
	require.True(t, found, "the record holds the step")
}
