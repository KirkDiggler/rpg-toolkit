// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// EntitiesTestSuite covers loading a character through the host's repository:
// the first wave in which this package holds a domain entity at all, even for
// the length of one call.
type EntitiesTestSuite struct {
	suite.Suite

	sessions   *fakeSessions
	encounters *fakeEncounters
	characters *fakeCharacters
	mgr        *session.Manager
}

func (s *EntitiesTestSuite) SetupTest() {
	s.sessions = newFakeSessions()
	s.encounters = newFakeEncounters()
	s.characters = testCharacters()
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr

	launchScene(s.T(), mgr, hexWorld())
	lookAgainOnStatuses(s.T(), mgr, s.characters, s.sessions, "sess")
	s.Require().True(heldOf(s.T(), mgr, "sess", "alice").Statuses, "precondition: alice is read from her statuses")
}

func (s *EntitiesTestSuite) SetupSubTest() { s.SetupTest() }

func (s *EntitiesTestSuite) joinBob() (*session.JoinOutput, error) {
	return s.mgr.Join(context.Background(), &session.JoinInput{
		Session: "sess", Member: "bob",
		Position: hexCell(2, 2),
	})
}

// TestJoiningAPlayerLoadsTheirCharacter is the wave's headline, and the
// assertion is chosen so it cannot pass without a real load.
//
// SPEED IS NOT A FIELD OF character.Data. There is nothing to echo. A dwarf's
// 25 exists only because the stored bytes were reconstituted into a character
// and asked, so this single number distinguishes "the repository returned
// something" from "a character actually loaded".
//
// ARMOUR CLASS now carries the same weight for a different reason. It IS a
// field of character.Data — the fixture stores 16 — but projectCharacter folds
// it through the AC chain instead of reading that scalar, and the fold produces
// 12 from DEX 14. The fixture's stored value and its derived value disagree
// deliberately, so echoing the sheet fails this test.
func (s *EntitiesTestSuite) TestJoiningAPlayerLoadsTheirCharacter() {
	out, err := s.joinBob()
	s.Require().NoError(err)

	s.Require().NotNil(out.Character, "a player join must report the loaded character")
	s.Equal("bob", out.Character.ID)
	s.Equal(25, out.Character.Speed, "a dwarf's speed is derived from race, not stored")
	s.Equal(28, out.Character.HitPoints,
		"a first admission projects the character after its normal long rest")
	s.Equal(28, out.Character.MaxHitPoints)
	s.Equal(12, out.Character.ArmorClass,
		"AC is FOLDED (10 + DEX +2), not echoed: the sheet stores 16 and the two "+
			"disagree on purpose, so this cannot pass by reading the scalar")
	s.Equal(3, out.Character.Level)
}

// TestSpeedIsDerivedRatherThanDefaulted is the discriminating control for the
// assertion above.
//
// GetSpeed falls back to 30 when it cannot find race data, and 30 is also a
// human's speed. So "25" proving derivation depends on the fallback not being
// 25 — this pins that two characters differing ONLY in race report different
// speeds, which a default could not produce.
func (s *EntitiesTestSuite) TestSpeedIsDerivedRatherThanDefaulted() {
	human := dwarfCharacter("human-one")
	human.RaceID = races.Human
	s.characters.byID[human.ID] = human

	dwarf, err := s.joinBob()
	s.Require().NoError(err)

	humanOut, err := s.mgr.Join(context.Background(), &session.JoinInput{
		Session: "sess", Member: "human-one",
		Position: hexCell(3, 2),
	})
	s.Require().NoError(err)

	s.Equal(25, dwarf.Character.Speed)
	s.Equal(30, humanOut.Character.Speed)
	s.NotEqual(dwarf.Character.Speed, humanOut.Character.Speed,
		"characters differing only in race must differ in derived speed")
}

// TestJoiningAPlayerWithNoCharacterIsRejected is why the load happens at join
// rather than at first use.
func (s *EntitiesTestSuite) TestJoiningAPlayerWithNoCharacterIsRejected() {
	_, err := s.mgr.Join(context.Background(), &session.JoinInput{
		Session: "sess", Member: "nobody",
		Position: hexCell(2, 2),
	})
	s.Require().Error(err)
	s.ErrorIs(err, session.ErrNoCharacter)
	s.NotErrorIs(err, session.ErrNoMember, "absent sheet is not an absent roster entry")
}

// TestARejectedJoinPlacesNobody pins that a failed load ABORTS the join.
//
// Worth being precise about what makes this true, because the obvious answer is
// wrong. It is NOT the ordering: mutating the load to run after the placement
// leaves this test passing, because load-act-save (S4) already discards the
// in-memory encounter when a verb returns before commit. Nothing was going to
// persist either way.
//
// What it does guard is the error actually stopping the verb. Swallow the load
// failure and carry on, and the join commits a member whose sheet does not
// exist — which is precisely the state loading at join time is meant to
// prevent.
//
// The ordering is still chosen deliberately, just not for correctness: there is
// no reason to touch the world when the call is already doomed.
func (s *EntitiesTestSuite) TestARejectedJoinPlacesNobody() {
	_, err := s.mgr.Join(context.Background(), &session.JoinInput{
		Session: "sess", Member: "nobody",
		Position: hexCell(2, 2),
	})
	s.Require().Error(err)

	// No read verb lists members yet (toolkit#933), so the placement is
	// observed through the verb that requires one: exiting someone who was
	// never placed must fail as an absent member.
	_, err = s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime,
		Session: "sess", Member: "nobody",
	})
	s.Require().Error(err)
	s.ErrorIs(err, session.ErrNoMember, "a rejected join must not leave a member placed")
}

// TestSpawnedContentIsNeverLookedUpAsACharacter is the over-tightening defense.
//
// The rejection above proves the character check refuses. Only this proves it
// does not over-reach: content that lives in code has no sheet to look up, and
// a load that fired for every arriving member would break every spawn while
// passing every rejection row.
//
// It also pins the seam's real claim. A monster no longer JOINS — Join is
// players only — so the two paths cannot share a lookup by accident.
//
// # Why this is no longer a count
//
// It used to assert the repository was not touched AT ALL, and that assertion
// stopped being true for a reason worth reading rather than worth suppressing.
// Every sight refresh now consults the standing capability, and that capability
// reads the PLAYERS' sheets to answer — so a spawn does touch the store, on
// behalf of everybody already in the room (rpg-toolkit#1079). The monster is
// placed by the launch now, which reads the party's sheets to seat them too.
//
// The claim this test was always making survives the change intact, and is now
// stated as itself: the spawned ID is never looked up. The second assertion is
// the new cost, pinned rather than merely tolerated — if it ever goes back to
// zero, something has started answering the standing question without reading
// a sheet, which is the cache this design refuses.
func (s *EntitiesTestSuite) TestSpawnedContentIsNeverLookedUpAsACharacter() {
	// A run of its own, launched with the monster on its board: the suite's
	// run already seats alice, and a character sits in one run at a time.
	characters := testCharacters()
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: newFakeSessions(), Encounters: newFakeEncounters(), Characters: characters,
	})
	s.Require().NoError(err)
	s.characters = characters
	before := s.characters.loads

	sc := hexWorld()
	sc.Monsters = []dungeonspec.MonsterPlacement{monsterAt("ogre-7", refs.Monsters.Skeleton().String(), 3, 2)}
	out, err := mgr.Launch(context.Background(), sceneInput(sc))
	s.Require().NoError(err, "content that lives in code needs no stored sheet")
	var ogre *session.Member
	for i := range out.Members {
		if out.Members[i].ID == "ogre-7" {
			ogre = &out.Members[i]
		}
	}
	s.Require().NotNil(ogre)
	s.Equal("Skeleton", ogre.Name, "and it was really built, not echoed")

	s.Zero(s.characters.asked["ogre-7"],
		"content that lives in code is never looked up as a character")
	s.Greater(s.characters.loads, before,
		"while the players' sheets are read, because the world now asks who is standing")
}

// TestAMonsterCannotJoin pins that the split is enforced, not merely offered.
//
// Join is players only. Handing it a monster's ID reaches the character
// repository, finds nothing, and is rejected — which is the honest outcome:
// there is no character by that name, and the caller wanted Spawn.
func (s *EntitiesTestSuite) TestAMonsterCannotJoin() {
	_, err := s.mgr.Join(context.Background(), &session.JoinInput{
		Session: "sess", Member: "ogre-7",
		Position: hexCell(3, 2),
	})
	s.ErrorIs(err, session.ErrNoCharacter)
}

// TestEveryPlayerJoinConsultsTheRepository pins that the load is per member
// rather than done once for the session.
//
// Deliberately NOT claiming to pin "no caching between calls", which is what an
// earlier version of this test said. It cannot: only one verb loads a character
// today, and it joins a DIFFERENT member each time, so a per-ID cache would
// change nothing observable here. Mutation confirmed that — the caching mutant
// survived.
//
// The real per-call pin becomes writable when a second verb loads a character
// and the same member can be loaded twice. Until then this guards the weaker
// but still useful property, and says so rather than overclaiming.
func (s *EntitiesTestSuite) TestEveryPlayerJoinConsultsTheRepository() {
	_, err := s.joinBob()
	s.Require().NoError(err)
	first := s.characters.loads
	s.Positive(first, "joining a player must consult the repository")

	_, err = s.mgr.Join(context.Background(), &session.JoinInput{
		Session: "sess", Member: "carol",
		Position: hexCell(3, 2),
	})
	s.Require().NoError(err)
	s.Greater(s.characters.loads, first, "a second join must load again, not reuse")
}

// TestARepositoryReportingSuccessWithNoDataIsRejected covers the contract
// violation rather than the absence: a store that returns (nil, nil) is broken,
// and guessing in either direction is worse than saying so.
func (s *EntitiesTestSuite) TestARepositoryReportingSuccessWithNoDataIsRejected() {
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters,
		Characters: &nilDataCharacters{},
	})
	s.Require().NoError(err)

	_, err = mgr.Join(context.Background(), &session.JoinInput{
		Session: "sess", Member: "bob",
		Position: hexCell(2, 2),
	})
	s.Require().Error(err)
	s.ErrorIs(err, session.ErrBadRepository)
	s.NotErrorIs(err, session.ErrNoCharacter, "broken is not the same as absent")
}

// TestARejoinPastACorruptConditionIsRefused pins that a NON-FIRST Join is as
// strict as a first one.
//
// First admission is strict because it writes the rested sheet. A rejoin
// performs no rest and no character save, and it used to project leniently —
// dropping a condition it could not parse — on the premise that nothing wrote
// back. That premise is gone: Join copies the projected AC and facts onto the
// member, so the projection now refuses (rpg-toolkit#1968), and the record is
// left exactly as the host stored it.
func (s *EntitiesTestSuite) TestARejoinPastACorruptConditionIsRefused() {
	clean := dwarfCharacter("corrupt-one")
	s.characters.byID[clean.ID] = clean
	_, err := s.mgr.Join(context.Background(), &session.JoinInput{
		Session: "sess", Member: "corrupt-one", Position: hexCell(3, 2),
	})
	s.Require().NoError(err)
	_, err = s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime,
		Session: "sess", Member: "corrupt-one",
	})
	s.Require().NoError(err)

	corrupt := dwarfCharacter("corrupt-one")
	corrupt.Conditions = []json.RawMessage{json.RawMessage(`{"ref":"nonsense","x":`)}
	s.characters.byID[corrupt.ID] = corrupt
	beforeSaves := s.characters.saves

	out, err := s.mgr.Join(context.Background(), &session.JoinInput{
		Session: "sess", Member: "corrupt-one", Position: hexCell(3, 2),
	})

	s.Require().ErrorIs(err, session.ErrBadCharacter, "a rejoin refuses what a first Join refuses")
	s.Contains(err.Error(), `"ref":"nonsense"`, "and names the condition it could not read")
	s.Nil(out)
	s.Equal(beforeSaves, s.characters.saves, "a refused rejoin writes no sheet")
	// The blob is not valid JSON, so the record cannot be marshalled to
	// compare; the store still holding the very record seeded, with its bytes,
	// is the same claim.
	s.Same(corrupt, s.characters.byID[corrupt.ID], "the stored record is untouched")
	s.Equal(`{"ref":"nonsense","x":`, string(s.characters.byID[corrupt.ID].Conditions[0]))
}

// nilDataCharacters violates the repository contract by reporting success with
// no data.
type nilDataCharacters struct{}

func (n *nilDataCharacters) GetCharacter(_ context.Context, _ string) (*character.Data, error) {
	return nil, nil
}

func (n *nilDataCharacters) SaveCharacter(_ context.Context, _ *character.Data) error { return nil }

func TestEntitiesSuite(t *testing.T) { suite.Run(t, new(EntitiesTestSuite)) }

// benchManager builds a fresh, launched session for one benchmark iteration.
func benchManager(b *testing.B) *session.Manager {
	b.Helper()
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: newFakeSessions(), Encounters: newFakeEncounters(),
		Characters: testCharacters(),
	})
	if err != nil {
		b.Fatalf("manager: %v", err)
	}
	if _, err := mgr.Launch(context.Background(), sceneInput(hexWorld())); err != nil {
		b.Fatalf("launch: %v", err)
	}
	return mgr
}

// BenchmarkJoinPlayer measures the per-verb cost of reconstituting a sheet and
// attaching its features and conditions to the call's bus, on a join.
//
// That cost is the wave's stated risk — "stateless-per-call proves too slow once
// entities load on every verb" — and the reason to measure it rather than design
// a cache around a number nobody has seen.
func BenchmarkJoinPlayer(b *testing.B) {
	ctx := context.Background()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		mgr := benchManager(b)
		b.StartTimer()

		if _, err := mgr.Join(ctx, &session.JoinInput{
			Session: "sess", Member: "bob",
			Position: hexCell(2, 2),
		}); err != nil {
			b.Fatalf("join: %v", err)
		}
	}
}

// TestAMonksUnarmoredDefenseReachesTheJoinedAC is the bug this whole chain
// exists for, measured at the seam a player actually sees.
//
// In production three of six characters were carrying a base-only AC —
// monks missing WIS, barbarians missing CON — because character.Data.ArmorClass
// is written once at creation and refreshed only by rpg-api's equip patch.
// Nothing recomputed it, so a monk who never changed gear reported 10+DEX
// forever.
//
// The record carries no armour class at all now (rpg-project#538, R1), so the
// only number Join can report is the fold's: 15, where the wrong-but-plausible
// base-armour number this bug produced was 13.
func (s *EntitiesTestSuite) TestAMonksUnarmoredDefenseReachesTheJoinedAC() {
	monk := dwarfCharacter("bob")
	monk.RaceID = races.Human
	setClass(monk, classes.Monk)
	monk.AbilityScores = shared.AbilityScores{
		abilities.STR: 12,
		abilities.DEX: 16, // +3
		abilities.CON: 14,
		abilities.INT: 10,
		abilities.WIS: 14, // +2
		abilities.CHA: 8,
	}
	ud := conditions.NewUnarmoredDefenseCondition(conditions.UnarmoredDefenseInput{
		MemberID: "bob",
		Type:     conditions.UnarmoredDefenseMonk,
		Source:   "dnd5e:classes:monk",
	})
	raw, err := ud.ToJSON()
	s.Require().NoError(err)
	monk.Conditions = []json.RawMessage{raw}

	s.characters.byID["bob"] = monk

	out, joinErr := s.joinBob()
	s.Require().NoError(joinErr)
	s.Require().NotNil(out.Character)

	s.Equal(15, out.Character.ArmorClass,
		"10 base + 3 DEX + 2 WIS: Unarmored Defense must reach the joined AC")
}
