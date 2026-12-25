// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// worked_lock_test.go is rpg-project#989's rule that while a roll waits on an
// Unlock, no other member is offered that lock: the door view says it is being
// worked and by whom, and trying it is refused. On the gate scene, with a
// second locked door beside it.

import (
	"context"
	"errors"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// twoGatesWorld is the gate scene with a second locked door three rows down
// the same seam.
func twoGatesWorld() scene {
	world := gatedWorld(tombLock())
	world.Field.Walls = append(hexSeamWallsFrom(6, 0, 3, 0), hexSeamWallsFrom(6, 3, 3, 3)...)
	world.Field.Doors = append(world.Field.Doors, encounter.DoorInput{
		ID:    "side",
		Edges: []encounter.DoorEdge{{From: hexCell(5, 3), To: hexCell(6, 3)}},
		State: tombLock(),
	})
	world.Party = append(world.Party, seatAt("bob", 4, 1))

	return world
}

// aliceWorksTheGate opens the two-gate scene and leaves alice's Unlock of the
// gate waiting on her Guidance die.
func (s *waitingCheckBase) aliceWorksTheGate() {
	s.characters = newFakeCharacters(deftCharacter("alice", 10), deftCharacter("bob", 10))
	s.dice = &sequenceDice{rolls: []int{10, 10, 10, 10, 10, 10}}
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: s.dice, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	launchScene(s.T(), mgr, twoGatesWorld())
	s.onStatuses()
	s.guide("alice")
	out, err := mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: "alice", Door: "gate"})
	s.Require().NoError(err)
	s.Require().True(out.Paused, "precondition: alice's Unlock waits on her die")
}

// doorOf is a member's view of one door.
func (s *waitingCheckBase) doorOf(member, door string) session.Door {
	out, err := s.mgr.Doors(context.Background(), &session.DoorsInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	for _, d := range out.Doors {
		if d.ID == door {
			return d
		}
	}
	s.Require().FailNow("the member is shown no such door", "%s sees no %s in %v", member, door, out.Doors)

	return session.Door{}
}

// 3. The door view says the lock is being worked, and by whom.
func (s *WeighedLineSuite) TestAnotherMembersDoorViewSaysTheLockIsBeingWorked() {
	s.aliceWorksTheGate()

	s.Equal("alice", s.doorOf("bob", "gate").WorkedBy, "bob is told who is at the lock")
	s.Empty(s.doorOf("bob", "side").WorkedBy, "a different locked door is not worked")
	s.Empty(s.doorOf("alice", "gate").WorkedBy, "alice's own lock is not worked by someone else")
}

// 4. Trying the lock is refused with the sentence, rolls nothing and opens no
// second question.
func (s *WeighedLineSuite) TestTryingALockBeingWorkedIsRefusedBeforeAnyRoll() {
	s.aliceWorksTheGate()
	before, rolled := lastSeq(storyBeats(s.T(), s.mgr, "sess", "bob")), s.dice.next

	out, err := s.mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: "bob", Door: "gate"})

	s.Require().ErrorIs(err, session.ErrLockWorked)
	s.Nil(out)
	s.False(errors.Is(err, session.ErrLineWeighed), "not the other refusal")
	s.Contains(err.Error(), "that lock is being worked")
	s.Contains(err.Error(), "is at it")
	s.Equal(rolled, s.dice.next, "no die was rolled")
	s.Equal(before, lastSeq(storyBeats(s.T(), s.mgr, "sess", "bob")), "nothing was written")
	s.Empty(s.rowsOf("bob")[session.VerbReact].ID, "no second question opened")
	s.Equal("Guidance", s.asked("alice"), "alice's question stands")
}

// 5. The first member answers: the lock is no longer shown as worked.
func (s *WeighedLineSuite) TestTheLockIsNoLongerWorkedOnceTheFirstMemberAnswers() {
	s.aliceWorksTheGate()
	s.Require().Equal("alice", s.doorOf("bob", "gate").WorkedBy, "precondition: it is worked")

	s.answerAs("alice", session.Decline())

	s.Empty(s.doorOf("bob", "gate").WorkedBy)
}
