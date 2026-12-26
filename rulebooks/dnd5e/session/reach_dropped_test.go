// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"bytes"
	"context"
	"log/slog"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A seated monster whose stat block the session no longer holds is the one
// holder a door passes over (the store refuses an absent player when the
// write verb opens). Four doors name it to the courier as not handed in,
// so a reach through it is let go of and told to the host's log rather
// than refusing the door: depart (End,
// TestAnEndPastASheetlessReachedMonsterDropsTheReachAndLogsIt), a short
// rest, the boundary (a death's dissolve runs it), and a check with its
// resume (TestACheckAnswerSpendingASheetlessMonstersDieDropsTheReachAndLogsIt,
// called on the verb's scope: Afford and Speak refuse the sheetless monster
// at sight before a check runs). Every other door names nobody: nothing at
// a table roll, the death save, equip or Join's rest can end a reach
// through it.
//
// FINDING, A SEPARATE BUG (a write before a refusal; rpg-project#1934,
// not blocking this story): Rest and the
// death-save verb run their door, then fail at their own record step,
// whose sight refresh asks the sheetless monster how far it sees
// (ErrNoSheet). By then the verb has already saved the character sheet
// (the rest's or the death's changes, the ended concentration included),
// and the run's own state is not saved: the SaveError reports Written
// [character:alice] and Failed [encounter:sess], so the record's beats, the
// clock and every other change to the run are not written. The tests below
// pin that split, not endorse it.

// requireSheetWrittenRunNot asserts err is the SaveError of a verb that
// wrote alice's sheet and failed to write the run.
func requireSheetWrittenRunNot(t *testing.T, err error) {
	t.Helper()
	var saved *session.SaveError
	require.ErrorAs(t, err, &saved, "the verb reports what it wrote")
	require.Equal(t, []string{"character:alice"}, saved.Report.Written, "the sheet is already written")
	require.Equal(t, []string{"encounter:sess"}, saved.Report.Failed, "the run is not")
}

// concentratingOnBlessReaching gives holder the concentration and the spell
// record that keep a Bless up under link, its reach naming reached.
func concentratingOnBlessReaching(t *testing.T, holder *character.Data, link string, reached ...string) {
	t.Helper()
	var marks map[string]bool
	for _, id := range reached {
		var err error
		marks, err = status.AddReach(marks, status.OriginOfMember(id))
		require.NoError(t, err)
	}
	holder.Statuses = append(holder.Statuses,
		status.Data{ID: status.ConcentratingID, Link: link, Marks: slices.Sorted(maps.Keys(marks)), With: map[string]any{
			status.LinkHole: link, "ability": "con",
			status.ConcentratingSpellRef: refs.Spells.Bless().String(), status.ConcentratingSpellName: "Bless",
		}},
		status.Data{ID: status.SpellLastingID, Link: link, With: map[string]any{status.LinkHole: link, status.NumberRounds: 10}},
	)
}

// concentratingOnTrueStrikeReaching gives holder the concentration and the
// True Strike status that keep a True Strike against target up under link,
// its reach naming target. True Strike ends at a fight's end (a minute's
// spell, such as Bless, outlasts the fight on the world clock).
func concentratingOnTrueStrikeReaching(t *testing.T, holder *character.Data, link, target string) {
	t.Helper()
	marks, err := status.AddReach(nil, status.OriginOfMember(target))
	require.NoError(t, err)
	strike := session.GivenStatusesForTest(classes.StatusRef{ID: "true_strike", With: map[string]any{
		status.GiverHole: holder.ID, status.LinkHole: link, spells.TrueStrikeTargetHole: target,
		status.NumberTurnEnds: spells.TrueStrikeTurnEnds,
	}})[0]
	strike.Link = link
	holder.Statuses = append(holder.Statuses,
		status.Data{ID: status.ConcentratingID, Link: link, Marks: slices.Sorted(maps.Keys(marks)), With: map[string]any{
			status.LinkHole: link, "ability": "con",
			status.ConcentratingSpellRef: refs.Spells.TrueStrike().String(), status.ConcentratingSpellName: "True Strike",
		}},
		strike,
	)
}

// requireOneDrop asserts the host's log was told exactly one reach dropped,
// at seam, from giver's link to the sheetless holder.
func requireOneDrop(t *testing.T, logged *bytes.Buffer, seam, holder, giver, link string) {
	t.Helper()
	drops := reachDropLines(t, logged)
	require.Len(t, drops, 1, "the dropped reach is told to the host's log: %s", logged.String())
	require.Equal(t, seam, drops[0]["seam"])
	require.Equal(t, holder, drops[0]["holder"])
	require.Equal(t, giver, drops[0]["giver"])
	require.Equal(t, link, drops[0]["link"])
	require.Equal(t, "no_sheet", drops[0]["reason"])
}

// requireNoConcentration asserts the stored sheet no longer concentrates.
func requireNoConcentration(t *testing.T, sheet *character.Data, why string) {
	t.Helper()
	for _, held := range sheet.Statuses {
		require.NotEqual(t, status.ConcentratingID, held.ID, why)
	}
}

// TestAShortRestPastASheetlessReachedMonsterDropsTheReachAndLogsIt: alice
// rests concentrating on a Bless whose reach names the ogre, seated with no
// stat block. The hour ends the Bless; the rest names the ogre to the
// courier, which lets the reach go, and the host's log is told. The rest's
// own record step then refuses the sheetless ogre at sight, with alice's
// rested sheet already written: the refusal is the sight's, never the
// courier's missing holder.
func TestAShortRestPastASheetlessReachedMonsterDropsTheReachAndLogsIt(t *testing.T) {
	var logged bytes.Buffer
	chars := newFakeCharacters(fighter("alice", 40))
	sessions := newFakeSessions()
	mgr, err := session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: sessions, Encounters: newFakeEncounters(), Characters: chars,
		Logger: slog.New(slog.NewJSONHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug})),
	})
	require.NoError(t, err)
	sc := hexWorld()
	sc.Monsters = []dungeonspec.MonsterPlacement{monsterAt("ogre", refs.Monsters.Goblin().String(), 3, 2)}
	launchScene(t, mgr, sc)
	concentratingOnBlessReaching(t, chars.byID["alice"], "bless-1", "ogre")
	sessions.byID["sess"].NPCs = nil // the stat block goes; the roster row stays
	logged.Reset()

	_, err = mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "alice"}},
	})

	require.ErrorIs(t, err, session.ErrNoSheet, "the rest's record step asks the sheetless ogre how far it sees")
	require.NotContains(t, err.Error(), "holders not handed in", "the rest itself was not refused for the ogre")
	requireSheetWrittenRunNot(t, err)
	requireNoConcentration(t, chars.byID["alice"], "the hour ended alice's Bless, and the rested sheet was written")
	requireOneDrop(t, &logged, "rest", "ogre", "alice", "bless-1")
}

// TestADeathsBoundaryPastASheetlessReachedMonsterDropsTheReachAndLogsIt:
// alice, dying, concentrates on a True Strike against the skeleton, which is
// seated with no stat block, and fails her third save. Her death dissolves
// her participation, and the boundary that announces it ends the True
// Strike, which a fight's end ends: the boundary names the skeleton to the
// courier, which lets the reach go, and the host's log is told at the
// boundary (the death save itself ends nothing). The save's record step then
// refuses the sheetless skeleton at sight, with alice's sheet already
// written: the refusal is the sight's, never the courier's missing holder.
//
// It held a Bless until spells ran on rounds (rpg-project#1932): a fight's
// end no longer ends a minute's spell, so the boundary ends no Bless.
func TestADeathsBoundaryPastASheetlessReachedMonsterDropsTheReachAndLogsIt(t *testing.T) {
	var logged bytes.Buffer
	f := newDeathSaveFixture(t, 9)
	mgr, err := session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(f.stream),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		Dice: literalDeathSaveDice{face: 9, calls: &f.rolls}, TurnDriver: session.Pass{},
		PresentationIDs: testPresentationIDs{value: f.token, calls: &f.ids},
		Sessions:        f.sessions, Encounters: f.encounters, Characters: f.characters,
		Logger: slog.New(slog.NewJSONHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug})),
	})
	require.NoError(t, err)
	f.mgr = mgr
	f.makeDying(0, 2)
	concentratingOnTrueStrikeReaching(t, f.characters.byID["alice"], "ts-1", "skeleton")
	declaration := f.declaration()
	f.sessions.byID["sess"].NPCs = nil // the stat block goes; the roster row stays
	logged.Reset()

	_, err = f.execute(declaration.ID)

	require.ErrorIs(t, err, session.ErrNoSheet, "the save's record step asks the sheetless skeleton how far it sees")
	require.NotContains(t, err.Error(), "holders not handed in", "the boundary was not refused for the skeleton")
	requireSheetWrittenRunNot(t, err)
	requireNoConcentration(t, f.characters.byID["alice"], "her death ended alice's True Strike, and her sheet was written")
	requireOneDrop(t, &logged, "boundary", "skeleton", "alice", "ts-1")
}
