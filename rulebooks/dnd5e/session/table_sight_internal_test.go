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
	"os"
	"testing"
	"time"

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
	// chars is the players' sheets as the store holds them.
	chars *strikeCharacters
}

func newSightHall(t *testing.T) *sightHall { return newSightHallAt(t, 1) }

// newSightHallAt puts the table's guards in the given column. At column 2 the
// table stands against the wall, so a member can be within reach of a guard
// and behind a pillar, out of sight of it.
func newSightHallAt(t *testing.T, guardCol int) *sightHall { return newSightHallWith(t, guardCol) }

// newSightHallWith is newSightHallAt with more creatures placed in the hall,
// beside the table's two guards.
func newSightHallWith(t *testing.T, guardCol int, extra ...dungeonspec.MonsterPlacement) *sightHall {
	t.Helper()
	sessions := &strikeSessions{byID: map[string]*SessionData{}}
	encounters := &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	sheets := map[string]*character.Data{}
	for _, id := range []string{"alice", "bob", "carol"} {
		sheet := strikeFixtureFighter(id)
		sheet.Wallet = currency.FromCopper(100)
		sheets[id] = sheet
	}
	chars := &strikeCharacters{byID: sheets}
	mgr, err := NewManager(&Config{StatusesLive: true, Record: DiscardRecord{}, Acts: Told(&stabilizationStream{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: flatDice{face: 3}, TurnDriver: Pass{},
		Sessions: sessions, Encounters: encounters, Characters: chars,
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
			Factions: []encounter.FactionInput{{ID: "garrison"}, {ID: "drifters"}},
			Dispositions: []encounter.DispositionInput{{
				Between: [2]encounter.FactionID{"garrison", encounter.FactionParty}, Stance: encounter.StanceNeutral,
			}, {
				Between: [2]encounter.FactionID{"drifters", encounter.FactionParty}, Stance: encounter.StanceNeutral,
			}},
		},
		PartyStart: []dungeonspec.Seat{
			{At: spatial.Position{X: 0, Y: 2}}, {At: spatial.Position{X: 0, Y: 3}}, {At: spatial.Position{X: 6, Y: 0}},
		},
		Monsters: []dungeonspec.MonsterPlacement{
			guardAt("guard-1", guardCol, 2),
			guardAt("guard-2", guardCol, 3),
		},
		GameTables: []dungeonspec.CompiledGameTable{{
			ID: "hall-table", Name: "The hall table", Payout: "pot", Stake: "2 sp",
			Game:  dungeonspec.CompiledGame{ID: "ladys-favor", Name: "Lady's Favor", Written: ladysFavorWritten(t)},
			Seats: []dungeonspec.CompiledTableSeat{{Member: "guard-1", Purse: "3 gp"}, {Member: "guard-2", Purse: "3 gp"}},
		}},
	}
	compiled.Monsters = append(compiled.Monsters, extra...)
	_, err = mgr.Launch(context.Background(), &LaunchInput{
		Session: "sess", Dungeon: compiled, Party: []string{"alice", "bob", "carol"},
	})
	require.NoError(t, err)
	lookAgainLiveInternal(t, mgr, chars, sessions, "sess")

	return &sightHall{t: t, mgr: mgr, encs: encounters, sess: sessions, chars: chars}
}

func (h *sightHall) move(member string, kind TableMoveKind) {
	h.t.Helper()
	_, err := h.mgr.TableMove(context.Background(), &TableMoveInput{
		Session: "sess", Member: member, Table: "hall-table", Kind: kind,
		At: time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC),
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

// ask is a move by a member at a table, with whatever the kind needs.
func (h *sightHall) ask(member, table string, kind TableMoveKind) (*TableMoveOutput, error) {
	in := &TableMoveInput{Session: "sess", Member: member, Table: table, Kind: kind, At: time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)}
	if kind == TableMoveKeep {
		in.Picks = []int{0}
	}

	return h.mgr.TableMove(context.Background(), in)
}

// carolAtTheWall walks carol, at the table placed against the wall, to (5,0),
// which she sees from but is too far from, or on to (4,0), which is within
// reach of a guard and behind a pillar.
func (h *sightHall) carolInSightOutOfReach() { h.walk("carol", [2]int{5, 0}) }
func (h *sightHall) carolInReachOutOfSight() { h.walk("carol", [2]int{4, 0}) }

// TestSitNeedsSightOfASeatAndReach: positive first. In sight and in reach, a
// member sits; in sight and out of reach she is told she is too far; out of
// sight and in reach she is told there is no such table, and she is handed
// nothing of it. The lead's call under ruling 16 (rpg-project#1544): a member
// cannot sit through a wall.
func TestSitNeedsSightOfASeatAndReach(t *testing.T) {
	h := newSightHallAt(t, 2)
	_, err := h.ask("alice", "hall-table", TableMoveSit)
	require.NoError(t, err, "in sight and in reach, she sits")

	h.carolInSightOutOfReach()
	_, err = h.ask("carol", "hall-table", TableMoveSit)
	require.ErrorIs(t, err, ErrOutOfRange, "in sight and out of reach, she is told she is too far")
	require.Contains(t, err.Error(), "You are too far from the table's guards to sit down.")

	h.carolInReachOutOfSight()
	before, err := json.Marshal(h.sess.byID["sess"].Tables)
	require.NoError(t, err)
	out, err := h.ask("carol", "hall-table", TableMoveSit)
	require.ErrorIs(t, err, ErrNoTable, "out of sight, the table is not there for her, though a guard is in reach")
	require.Nil(t, out, "and nothing of the table is returned")
	after, err := json.Marshal(h.sess.byID["sess"].Tables)
	require.NoError(t, err)
	require.JSONEq(t, string(before), string(after), "she took no seat")
}

// TestEveryMoveAtAnUnseenTableAnswersAsAnUnknownIdDoes: the refusal at a table
// a member cannot see is the refusal at an id that names none, byte for byte, for
// every kind of move. Positive first: the same member's move at the table she
// can see goes through.
func TestEveryMoveAtAnUnseenTableAnswersAsAnUnknownIdDoes(t *testing.T) {
	h := newSightHallAt(t, 2)
	_, err := h.ask("alice", "hall-table", TableMoveSit)
	require.NoError(t, err, "a member who sees the table moves at it")

	h.carolInSightOutOfReach()
	h.carolInReachOutOfSight()
	kinds := []TableMoveKind{
		TableMoveSit, TableMoveLeave, TableMoveSitOut, TableMoveSitIn, TableMoveDeal,
		TableMoveRoll, TableMoveKeep, TableMoveShow, TableMoveWatch, TableMoveTurn,
	}
	for _, kind := range kinds {
		_, unseen := h.ask("carol", "hall-table", kind)
		_, unknown := h.ask("carol", "no-such-table", kind)
		require.Error(t, unseen, kind)
		require.Error(t, unknown, kind)
		require.Equal(t, unknown.Error(), unseen.Error(), "%s: the unseen table answers as an unknown id does", kind)
		require.ErrorIs(t, unseen, ErrNoTable, kind)
	}
}

// TestALeaverIsToldHerOwnLeftStepOutOfSight: a member who sits, walks out of
// sight of every seat and leaves is told her own left step, though the view
// after it no longer lists her. Positive first: a member who sees the table is
// told it too.
func TestALeaverIsToldHerOwnLeftStepOutOfSight(t *testing.T) {
	h := newSightHall(t)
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

	h.move("carol", TableMoveSitOut) // a seated member with no sight plays on
	h.move("carol", TableMoveLeave)
	require.Contains(t, h.kinds("bob"), tableplay.StepLeft, "a member who sees the table is told she left")
	require.Contains(t, h.kinds("carol"), tableplay.StepLeft, "and so is she, though she sees no seat")
}

// TestAnEmptyTableTellsTheWholeRun pins TODAY'S behaviour as a known gap: a
// public step with no seats names none, and the encounter then falls back to
// telling every member of the run. It is reachable only through an Unseat of
// every seat, which nothing calls yet. The gap's fix (pass no step, or tell no
// one) is the lead's to choose; this only pins what happens.
func TestAnEmptyTableTellsTheWholeRun(t *testing.T) {
	require.Empty(t, seatsOf(tableplay.Step{Kind: tableplay.StepDealt}),
		"no seats named: the encounter's default audience, the whole run, applies")
}

// ladysFavorWritten is Lady's Favor as the table-games site writes it, compiled.
func ladysFavorWritten(t *testing.T) *dungeonspec.CompiledWrittenGame {
	t.Helper()
	raw, err := os.ReadFile("testdata/table-games-site.yaml")
	require.NoError(t, err)
	site, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: raw, SendersFor: SendersFor})
	require.NoError(t, err)

	return site.GameTables[0].Game.Written
}
