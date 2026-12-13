// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"context"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

func lockActionWindow(door encounter.DoorID) *encounter.RollWindowInput {
	return &encounter.RollWindowInput{
		Audience: alice, Offer: encounter.ReactionIdentity{Ref: "test:feature:offer", Name: "Offer"}, Roll: 15, Total: 15,
		For: &encounter.RollFor{Door: door},
	}
}

func (s *CannotActSuite) TestHeldActorCannotOpenLockWindowOrBlockTeammate() {
	r := s.room(actionRoomInput{clock: encounter.ClockWorld, teammate: true})
	in := lockActionWindow(actFirstLock)
	opened, err := r.enc.RecordRollWindow(in)
	s.Require().NoError(err)
	s.Require().NotZero(opened.Seq)
	_, worked, err := r.enc.LockWorkedBy(bob, actFirstLock)
	s.Require().NoError(err)
	s.Require().True(worked, "an admitted window holds the lock against the teammate")
	_, err = r.enc.CloseRollWindow(&encounter.RollWindowClosedInput{Window: opened.Seq, End: encounter.RollWindowDeclined})
	s.Require().NoError(err)

	r.asleep()
	s.refused(r, func() error { _, err := r.enc.RecordRollWindow(in); return err })
	s.Empty(r.enc.WorldView().RollWindows, "the refused window was never recorded")
	attempt := actionUnlock(actFirstLock)
	attempt.Actor = bob
	out, err := r.enc.Unlock(attempt)
	s.Require().NoError(err)
	s.Equal(encounter.DoorOpen, out.State, "the teammate is free to work the lock")
}

func (s *CannotActSuite) TestHeldActorCannotContinueLockWindow() {
	r := s.room(actionRoomInput{clock: encounter.ClockWorld})
	in := lockActionWindow(actFirstLock)
	opened, err := r.enc.RecordRollWindow(in)
	s.Require().NoError(err)
	in.Continues = opened.Seq
	continued, err := r.enc.RecordRollWindow(in)
	s.Require().NoError(err)
	s.Require().NotEqual(opened.Seq, continued.Seq)

	r.asleep()
	in.Continues = continued.Seq
	s.refused(r, func() error { _, err := r.enc.RecordRollWindow(in); return err })
}

func (s *CannotActSuite) TestLockWindowBecomesUnlandableWhenActorCannotAct() {
	for _, tc := range []struct {
		name string
		move bool
	}{{"StillBeside", false}, {"OutOfReach", true}} {
		s.Run(tc.name, func() {
			r := s.room(actionRoomInput{clock: encounter.ClockWorld})
			opened, err := r.enc.RecordRollWindow(lockActionWindow(actFirstLock))
			s.Require().NoError(err)
			in := &encounter.RollWindowCheckInput{Window: opened.Seq}
			standing, err := r.enc.CheckRollWindow(in)
			s.Require().NoError(err)
			s.Require().True(standing.Lands)
			s.Require().Equal(encounter.RollWindowStands, standing.Fate)
			if tc.move {
				_, err = r.enc.Relocate(&encounter.RelocateInput{
					Moves: []encounter.Relocation{{Member: alice, To: cellAt(8, 4)}}, Cause: relCause,
				})
				s.Require().NoError(err)
				kept, err := r.enc.CheckRollWindow(in)
				s.Require().NoError(err)
				s.Require().True(kept.Lands)
				s.Require().Equal(encounter.RollWindowKept, kept.Fate)
				s.Require().ErrorIs(kept.Lost, encounter.ErrOutOfRange)
			}

			r.asleep()
			before := r.enc.WorldView()
			unlandable, err := r.enc.CheckRollWindow(in)
			s.Require().NoError(err)
			s.Require().Equal(encounter.RollWindowUnlandable, unlandable.Fate)
			s.False(unlandable.Lands)
			s.refusal(unlandable.Refusal, asleep, "You are Asleep; you cannot act.")
			s.Equal(before, r.enc.WorldView(), "checking liveness never writes or closes the window")
		})
	}
}

func (s *CannotActSuite) TestControlLandedUnlockStillRefusesActionHold() {
	r := s.room(actionRoomInput{clock: encounter.ClockWorld})
	opened, err := r.enc.RecordRollWindow(lockActionWindow(actFirstLock))
	s.Require().NoError(err)
	prev := actionUnlock(actFirstLock)
	prev.RollWindow, prev.Beaten, prev.Total = opened.Seq, false, 5
	out, err := r.enc.Unlock(prev)
	s.Require().NoError(err)
	s.Require().NotZero(out.Seq, "an able member's miss still lands")
	s.Require().Equal(encounter.DoorLocked, out.State)

	r.asleep()
	in := actionUnlock(actFirstLock)
	in.RollWindow = opened.Seq
	s.refused(r, func() error { _, err := r.enc.Unlock(in); return err })
}

func (s *CannotActSuite) TestControlConcealedDoorProbeStillWins() {
	r := s.room(actionRoomInput{clock: encounter.ClockWorld, concealLock: true})
	s.Require().True(slices.ContainsFunc(r.enc.Doors(), func(d encounter.Door) bool { return d.ID == actFirstLock }),
		"the concealed door is real")
	r.asleep()
	const missing = "never-authored-lock"
	for _, tc := range []struct {
		name string
		ask  func(encounter.DoorID) error
	}{
		{"RecordRollWindow", func(id encounter.DoorID) error { _, err := r.enc.RecordRollWindow(lockActionWindow(id)); return err }},
		{"Unlock", func(id encounter.DoorID) error { _, err := r.enc.Unlock(actionUnlock(id)); return err }},
	} {
		s.Run(tc.name, func() {
			ghost := tc.ask(missing)
			s.Require().ErrorIs(ghost, encounter.ErrNoDoor)
			hidden := tc.ask(actFirstLock)
			s.Require().ErrorIs(hidden, encounter.ErrNoDoor)
			s.Equal(strings.ReplaceAll(ghost.Error(), missing, string(actFirstLock)), hidden.Error())
		})
	}
}

func (s *CannotActSuite) TestControlSpeechHoldWinsOverActionHoldOnRolledLine() {
	r := s.room(actionRoomInput{clock: encounter.ClockWorld})
	in := actionSpeak(actChecked, 0)
	out, err := r.enc.Speak(context.Background(), in)
	s.Require().NoError(err)
	s.Require().NotZero(out.Seq)

	r.sheets[alice] = encounter.SheetFacts{CannotSpeak: asleep, CannotAct: asleep}
	before := r.enc.WorldView()
	_, err = r.enc.Speak(context.Background(), in)
	s.Require().ErrorIs(err, encounter.ErrCannotSpeak)
	s.NotErrorIs(err, encounter.ErrCannotAct)
	s.Equal(before, r.enc.WorldView())
}

func (s *CannotActSuite) TestControlRefusedSpeakRestoresSneaking() {
	r := s.room(actionRoomInput{clock: encounter.ClockWorld})
	in := actionSpeak(actChecked, 0)
	sneak := &encounter.SetSneakingInput{Member: alice, Sneaking: true}
	_, err := r.enc.SetSneaking(sneak)
	s.Require().NoError(err)
	_, err = r.enc.Speak(context.Background(), in)
	s.Require().NoError(err)
	s.Require().False(r.enc.Sneaking(alice), "an admitted line ends sneak")
	_, err = r.enc.SetSneaking(sneak)
	s.Require().NoError(err)
	s.Require().True(r.enc.Sneaking(alice))

	r.asleep()
	s.refused(r, func() error { _, err := r.enc.Speak(context.Background(), in); return err })
	s.True(r.enc.Sneaking(alice), "refusing the checked line restores sneaking")
}
