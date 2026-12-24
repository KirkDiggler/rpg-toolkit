// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// waiting_check_test.go is rpg-project#989's rule: in free roam a check that
// waits on its member's roll holds only the member it asks. One behaviour per
// test, on the small speak hall (SpeakWorldSuite's) or the Unlock suite's
// gate, never the castle.

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// waitingCheckBase is what every waiting-check suite shares: the stores, the
// manager and the helpers that build a hall or a gate and read what a member
// holds. It has no test of its own, so each suite that embeds it runs only
// its own methods. THE SUITES ARE SEPARATE TOP-LEVEL TESTS ON PURPOSE: the CI
// test budget judges one top-level test as one number, and fifty small
// launches behind one name pass the line without any one of them being slow.
type waitingCheckBase struct {
	suite.Suite

	sessions   *fakeSessions
	encounters *fakeEncounters
	characters *fakeCharacters
	mgr        *session.Manager

	// dice is the sequence a scene that counts the rolls made hands the
	// manager; nil for the scenes that do not.
	dice *sequenceDice

	// run is the session the scene's manager plays; empty is "sess".
	run string

	// live puts the scene's manager on statuses ([session.Config.StatusesLive])
	// and seats alice and bob holding no stored condition, so each is read
	// through its statuses.
	live bool
}

// WaitingCheckSuite is the free-roam hold: a waiting check holds only the
// member it asks, on the speak hall and on the gate.
type WaitingCheckSuite struct{ waitingCheckBase }

func TestWaitingCheckSuite(t *testing.T) {
	suite.Run(t, new(WaitingCheckSuite))
}

// WaitingOffersSuite is a check asking about each offered die in turn.
type WaitingOffersSuite struct{ waitingCheckBase }

func TestWaitingOffersSuite(t *testing.T) {
	suite.Run(t, new(WaitingOffersSuite))
}

// CastKeptCheckSuite is a cast kept up on another sheet meeting a check, an
// equip and a rest.
type CastKeptCheckSuite struct{ waitingCheckBase }

func TestCastKeptCheckSuite(t *testing.T) {
	suite.Run(t, new(CastKeptCheckSuite))
}

// ClosedRunSuite is a run closing, or a member leaving, with a cast standing
// or a question open.
type ClosedRunSuite struct{ waitingCheckBase }

func TestClosedRunSuite(t *testing.T) {
	suite.Run(t, new(ClosedRunSuite))
}

// WeighedLineSuite is a line being weighed and a lock being worked, which
// another member is refused.
type WeighedLineSuite struct{ waitingCheckBase }

func TestWeighedLineSuite(t *testing.T) {
	suite.Run(t, new(WeighedLineSuite))
}

func (s *waitingCheckBase) SetupTest() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.run = ""
}

// guide hands a member a Guidance die on their stored sheet, so their check
// stops after the d20 and asks.
func (s *waitingCheckBase) guide(id string) {
	ctx := context.Background()
	stored, err := s.characters.GetCharacter(ctx, id)
	s.Require().NoError(err)
	condition, err := conditions.NewGuidedCondition(conditions.NewGuidedConditionInput{
		MemberID: id, SourceID: "cleric-1", SourceRef: refs.Spells.Guidance(),
	})
	s.Require().NoError(err)
	raw, err := condition.ToJSON()
	s.Require().NoError(err)
	stored.Conditions = append(stored.Conditions, raw)
	s.Require().NoError(s.characters.SaveCharacter(ctx, stored))
}

// hall opens the speak hall with alice and bob and a neutral goblin, free
// roam, over the given dice.
func (s *waitingCheckBase) hall(rolls []int) {
	s.characters = newFakeCharacters(talkingFighter("alice"), talkingFighter("bob"))
	mgr, err := session.NewManager(&session.Config{StatusesLive: s.live, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &sequenceDice{rolls: rolls}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr

	goblin := monsterAt("goblin", refs.Monsters.Goblin().String(), 5, 1)
	goblin.Faction = "goblins"
	goblin.Options = []encounter.Option{threatLine(), appealLine(), claimLine()}
	launchScene(s.T(), mgr, scene{
		Field: encounter.FieldInput{
			Canvas:   pointyCanvas(),
			Regions:  []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)},
			Factions: []encounter.FactionInput{{ID: "goblins"}},
			Dispositions: []encounter.DispositionInput{{
				Between: [2]encounter.FactionID{"goblins", encounter.FactionParty},
				Stance:  encounter.StanceNeutral,
			}},
		},
		Party:    []sceneSeat{seatAt("alice", 2, 1), seatAt("bob", 2, 2)},
		Monsters: []dungeonspec.MonsterPlacement{goblin},
	})
	if s.live {
		for _, id := range []string{"alice", "bob"} {
			stored, err := s.characters.GetCharacter(context.Background(), id)
			s.Require().NoError(err)
			stored.Conditions = nil
			s.Require().NoError(s.characters.SaveCharacter(context.Background(), stored))
		}
		s.Require().NoError(npcsToStatuses(s.sessions))
	}
}

func (s *waitingCheckBase) appeal(member string) (*session.SpeakOutput, error) {
	return s.mgr.Speak(context.Background(), &session.SpeakInput{
		Session: "sess", Member: member, Target: "goblin", OptionID: "appeal",
	})
}

// threaten is the goblin's other checked line, said by a member: the line a
// second member says while the first member's `appeal` waits.
func (s *waitingCheckBase) threaten(member string) (*session.SpeakOutput, error) {
	return s.mgr.Speak(context.Background(), &session.SpeakInput{
		Session: "sess", Member: member, Target: "goblin", OptionID: "threaten",
	})
}

func (s *waitingCheckBase) step(member string, col, row int) error {
	_, err := s.mgr.Move(context.Background(), &session.MoveInput{
		Session: "sess", Member: member, Path: []spatial.Position{hexCell(col, row)},
	})
	return err
}

func (s *waitingCheckBase) rowsOf(member string) map[session.Verb]session.Declaration {
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	return declarationsByVerb(out.Declarations)
}

// aliceWaits poses alice's checked line and leaves her roll waiting.
func (s *waitingCheckBase) aliceWaits() {
	out, err := s.appeal("alice")
	s.Require().NoError(err)
	s.Require().True(out.Paused, "alice holds a die and the machine stopped to ask")
}

// windowsOf is the audiences a refusal names.
func (s *waitingCheckBase) windowsOf(err error) []string {
	var open *session.WindowOpenError
	s.Require().True(errors.As(err, &open), "refused as a window open: %v", err)

	return open.Audiences
}

// claimLine is bob's false claim: it always misses, and the goblin who hears
// it notes the party it sees, which moves what he has noted about alice.
func claimLine() encounter.Option {
	return encounter.Option{
		ID: "claim", Say: "We are guests of the king.",
		Check:   []encounter.CheckApproach{{Ability: "persuasion", DC: 30}},
		Failure: []encounter.Answer{{Weight: 1, Say: "Nobody told me of guests."}},
		Grants: []encounter.RowGrant{{Row: 0, Failure: true, Consequence: encounter.Consequence{
			Recognize: &encounter.Recognition{
				Topic: "tried-claim", Holder: encounter.RecognitionSpokenTo,
				About: encounter.RecognitionPartyInSight, As: "tried",
			},
		}}},
	}
}

// closedBeats are the roll_window_closed beats a member witnessed.
func (s *waitingCheckBase) closedBeats(member string) []witnessed {
	return beatsNamed(storyBeats(s.T(), s.mgr, "sess", member), encounter.BeatRollWindowClosed)
}

// spokeBeats are the lines a member witnessed said.
func (s *waitingCheckBase) spokeBeats(member string) []witnessed {
	return beatsNamed(storyBeats(s.T(), s.mgr, "sess", member), encounter.BeatSpoke)
}

// holdsTheDie reads whether a member's stored sheet still carries Guidance.
func (s *waitingCheckBase) holdsTheDie(id string) bool {
	stored, err := s.characters.GetCharacter(context.Background(), id)
	s.Require().NoError(err)
	for _, raw := range stored.Conditions {
		var peek struct {
			Ref *core.Ref `json:"ref"`
		}
		if json.Unmarshal(raw, &peek) == nil && peek.Ref != nil && peek.Ref.ID == refs.Conditions.Guided().ID {
			return true
		}
	}
	return false
}

// 1. Another member plays on.
func (s *WaitingCheckSuite) TestAnotherMemberMovesAndSpeaksWhileTheAskedMembersRollWaits() {
	s.hall([]int{6, 15, 15, 15})
	s.guide("alice")
	s.aliceWaits()

	s.Require().NoError(s.step("bob", 3, 2), "bob walks")
	out, err := s.threaten("bob")
	s.Require().NoError(err, "bob speaks to the same creature, another line")
	s.False(out.Paused)

	row, ok := s.rowsOf("bob")[session.VerbSpeak]
	s.Require().True(ok)
	if row.Why != nil {
		s.NotEqual(session.ShortfallWindowOpen, row.Why.Reason, "bob's panel is whole")
	}
	_, held := s.rowsOf("alice")[session.VerbReact]
	s.True(held, "and alice's question still stands")
}

// 2. The asked member's second line is refused, naming their window.
func (s *WaitingCheckSuite) TestTheAskedMembersSecondCheckedLineIsRefusedNamingTheirWindow() {
	s.hall([]int{6, 15, 15})
	s.guide("alice")
	s.aliceWaits()

	_, err := s.appeal("alice")
	s.Require().ErrorIs(err, session.ErrWindowOpen)
	s.Equal([]string{"alice"}, s.windowsOf(err))
}

// 3. The asked member may walk.
func (s *WaitingCheckSuite) TestTheAskedMemberMayWalkWhileTheirRollWaits() {
	s.hall([]int{6, 15})
	s.guide("alice")
	s.aliceWaits()

	s.Require().NoError(s.step("alice", 1, 1))
}

// 7. A fight forming freezes the table again, and the roll is not released.
func (s *WaitingCheckSuite) TestAFightFormingUnderAWaitingRollFreezesTheTableAgain() {
	s.hall([]int{6, 15, 15})
	s.guide("alice")
	s.aliceWaits()
	s.Require().NoError(s.step("bob", 3, 2), "precondition: bob walks while the table is at peace")

	authorTurnClock(s.T(), s.encounters, "sess", []string{"alice", "goblin"}, 1)

	err := s.step("bob", 4, 2)
	s.Require().ErrorIs(err, session.ErrWindowOpen, "the fight freezes everyone")
	s.Equal([]string{"alice"}, s.windowsOf(err))
	_, held := s.rowsOf("alice")[session.VerbReact]
	s.True(held, "and alice's roll is still waiting, not released")
}

// 8. A check asked of a member on the turn clock freezes everyone.
func (s *WaitingCheckSuite) TestACheckOnTheTurnClockStillFreezesEveryone() {
	s.hall([]int{6, 15, 15})
	s.guide("alice")
	authorTurnClock(s.T(), s.encounters, "sess", []string{"alice", "goblin"}, 0)
	s.aliceWaits()

	err := s.step("bob", 3, 2)
	s.Require().ErrorIs(err, session.ErrWindowOpen)
	s.Equal([]string{"alice"}, s.windowsOf(err))
}

// 9. Two members each wait on their own roll, each held by their own.
func (s *WaitingCheckSuite) TestTwoMembersEachWaitOnTheirOwnRollAndAreHeldOnlyByIt() {
	s.hall([]int{6, 6, 15, 15})
	s.guide("alice")
	s.guide("bob")
	s.aliceWaits()
	s.Require().NoError(s.step("bob", 3, 2))
	out, err := s.threaten("bob")
	s.Require().NoError(err, "bob is not held by alice's window")
	s.Require().True(out.Paused)

	_, err = s.appeal("alice")
	s.Equal([]string{"alice"}, s.windowsOf(err), "alice is held by hers alone")
	_, err = s.threaten("bob")
	s.Equal([]string{"bob"}, s.windowsOf(err), "bob by his alone")
	s.Require().NoError(s.step("alice", 1, 1), "and each may still walk")
}

// 10. A rest waits on every waiting roll.
func (s *WaitingCheckSuite) TestARestWaitsOnEveryWaitingRoll() {
	s.hall([]int{6, 15})
	s.guide("alice")
	s.aliceWaits()

	_, err := s.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "bob"}},
	})
	s.Require().ErrorIs(err, session.ErrWindowOpen)
	s.Equal([]string{"alice"}, s.windowsOf(err))
}

// 11. An Unlock check in free roam follows the same rule.
func (s *WaitingCheckSuite) TestAnUnlockCheckInFreeRoamHoldsOnlyItsMember() {
	s.characters = newFakeCharacters(deftCharacter("alice", 10), deftCharacter("bob", 10))
	mgr, err := session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	world := gatedWorld(tombLock())
	world.Party = append(world.Party, seatAt("bob", 3, 2))
	launchScene(s.T(), mgr, world)
	s.guide("alice")

	out, err := mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: "alice", Door: "gate"})
	s.Require().NoError(err)
	s.Require().True(out.Paused)

	reader := actionReader(s.T(), s.sessions, s.encounters, s.characters)
	compareActions(s.T(), mgr, reader, "alice")
	compareActions(s.T(), mgr, reader, "bob")

	s.Require().NoError(s.step("bob", 2, 2), "bob plays on")
	_, err = mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: "alice", Door: "gate"})
	s.Equal([]string{"alice"}, s.windowsOf(err), "alice is held")
}

// 4. Walking out of reach keeps the roll: it settles without the die, in the
// same commit, and the close is recorded.
func (s *WaitingCheckSuite) TestWalkingOutOfReachKeepsTheRollAndSettlesWithoutTheDie() {
	s.hall([]int{6, 15, 15, 15})
	s.guide("alice")
	s.aliceWaits()
	s.Require().Empty(s.spokeBeats("alice"), "precondition: nothing has landed")

	s.Require().NoError(s.step("alice", 1, 1), "four cells from the goblin, past reach three")

	s.Empty(s.rowsOf("alice")[session.VerbReact].ID, "the question is closed")
	spoke := s.spokeBeats("alice")
	s.Require().Len(spoke, 1, "the verdict landed")
	s.Equal(false, spoke[0].Fields["beaten"], "the roll missed and nothing was added to it")
	s.True(s.holdsTheDie("alice"), "the die is not spent")
	closed := s.closedBeats("alice")
	s.Require().Len(closed, 1)
	s.Equal("declined", closed[0].Fields["answer"])
}

// 5. The target leaving closes the window with no verdict.
func (s *WaitingCheckSuite) TestTheTargetLeavingClosesTheWindowWithNoVerdict() {
	s.hall([]int{6, 15, 15, 15})
	s.guide("alice")
	s.aliceWaits()

	_, err := s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "goblin"})
	s.Require().NoError(err)

	s.Empty(s.rowsOf("alice")[session.VerbReact].ID, "the question is closed")
	s.Empty(s.spokeBeats("alice"), "no verdict landed")
	s.True(s.holdsTheDie("alice"), "the die is not spent")
	closed := s.closedBeats("alice")
	s.Require().Len(closed, 1)
	s.Equal("withdrawn", closed[0].Fields["answer"])
	s.NotEmpty(closed[0].Fields["reason"])
}

// 6. What the creature noted about the speaker moving closes the window with
// no verdict.
func (s *WaitingCheckSuite) TestWhatTheCreatureNotedMovingClosesTheWindowWithNoVerdict() {
	s.hall([]int{6, 5, 1, 1, 1})
	s.guide("alice")
	offered, err := offeredRevision(context.Background(), s.mgr, "sess", "alice", "goblin", "", "appeal")
	s.Require().NoError(err)
	s.Require().NotZero(offered)
	out, err := s.mgr.Speak(context.Background(), &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "goblin", OptionID: "appeal", Revision: offered,
	})
	s.Require().NoError(err)
	s.Require().True(out.Paused)
	s.Require().NoError(s.step("bob", 3, 2))

	_, err = s.mgr.Speak(context.Background(), &session.SpeakInput{
		Session: "sess", Member: "bob", Target: "goblin", OptionID: "claim",
	})
	s.Require().NoError(err, "bob's false claim")

	s.Empty(s.rowsOf("alice")[session.VerbReact].ID, "the question is closed")
	s.True(s.holdsTheDie("alice"), "the die is not spent")
	var withdrawn []witnessed
	for _, c := range s.closedBeats("alice") {
		if c.Fields["answer"] == "withdrawn" {
			withdrawn = append(withdrawn, c)
		}
	}
	s.Require().Len(withdrawn, 1, "alice's line was refused as stale: no verdict")
}

// unlockScene opens the gate scene with alice and bob, alice holding
// Guidance, and poses alice's Unlock.
func (s *waitingCheckBase) unlockScene(extra ...dungeonspec.MonsterPlacement) {
	s.characters = newFakeCharacters(deftCharacter("alice", 10), deftCharacter("bob", 10))
	mgr, err := session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	world := gatedWorld(tombLock())
	world.Party = append(world.Party, seatAt("bob", 3, 2))
	world.Monsters = append(world.Monsters, extra...)
	launchScene(s.T(), mgr, world)
	s.guide("alice")
	out, err := mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: "alice", Door: "gate"})
	s.Require().NoError(err)
	s.Require().True(out.Paused)
}

// 12. A held door closes a waiting Unlock with no verdict, and records it.
func (s *WaitingCheckSuite) TestAHeldDoorClosesAWaitingUnlockWithNoVerdict() {
	ref, err := core.ParseString("dnd5e:machines:vault-post")
	s.Require().NoError(err)
	skeleton := monsterAt("skel-1", refs.Monsters.Skeleton().String(), 9, 3)
	skeleton.Behaviors.Instances[0].Instance.Recipe = machine.Recipe{Ref: *ref, Initial: "idle", States: map[string]machine.State{"idle": {}, "posted": {}}}
	skeleton.Posts = map[string]encounter.Post{"posted": {Door: "gate", Cells: []spatial.Position{hexCell(9, 3)}}}
	s.unlockScene(skeleton)

	data := s.encounters.byID["sess"]
	for i := range data.Members {
		if data.Members[i].ID == "skel-1" {
			b := data.Members[i].Behaviors
			for j := range b.Progress.Instances {
				if b.Progress.Instances[j].ID == b.BodyInstance {
					b.Progress.Instances[j].Blob.State = "posted"
				}
			}
		}
	}

	s.Require().NoError(s.step("bob", 2, 2), "bob walks; the commit asks the door")

	s.Empty(s.rowsOf("alice")[session.VerbReact].ID, "the question is closed")
	s.True(s.holdsTheDie("alice"), "the die is not spent")
	closed := s.closedBeats("alice")
	s.Require().Len(closed, 1)
	s.Equal("withdrawn", closed[0].Fields["answer"])
	s.Contains(closed[0].Fields["reason"], "door")
}

// 13. A door somebody else unlocked meanwhile closes a waiting Unlock with no
// verdict.
func (s *WaitingCheckSuite) TestADoorUnlockedMeanwhileClosesAWaitingUnlockWithNoVerdict() {
	s.unlockScene()
	for i := range s.encounters.byID["sess"].Doors {
		if s.encounters.byID["sess"].Doors[i].ID == "gate" {
			s.encounters.byID["sess"].Doors[i].State = "closed"
			s.encounters.byID["sess"].Doors[i].Lock = nil
		}
	}

	s.Require().NoError(s.step("bob", 2, 2))

	s.Empty(s.rowsOf("alice")[session.VerbReact].ID, "the question is closed")
	s.True(s.holdsTheDie("alice"), "the die is not spent")
	closed := s.closedBeats("alice")
	s.Require().Len(closed, 1)
	s.Equal("withdrawn", closed[0].Fields["answer"])
}
