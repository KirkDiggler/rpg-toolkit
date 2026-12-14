// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	actVendor    = encounter.MemberID("act-vendor")
	actBody      = encounter.MemberID("act-body")
	actFarBody   = encounter.MemberID("act-far-body")
	actFirstLock = encounter.DoorID("first-lock")
	actNextLock  = encounter.DoorID("next-lock")
	actFarLock   = encounter.DoorID("far-lock")
	actDoor      = encounter.DoorID("free-door")
	actLever     = encounter.PropID("act-lever")
	actToken     = encounter.PropID("act-token")
	actChecked   = "bargain"
	actPlain     = "greet"
	actCrank     = "crank"
	actFlip      = "flip"
)

var actPick = encounter.CheckApproach{Ability: "dexterity", DC: 10}

type CannotActSuite struct{ suite.Suite }

func TestCannotActSuite(t *testing.T) { suite.Run(t, new(CannotActSuite)) }

type actionRoom struct {
	enc    *encounter.Encounter
	sheets sheetFacts
}

type actionRoomInput struct {
	clock       encounter.ClockKind
	farVendor   bool
	blindVendor bool
	teammate    bool
	concealLock bool
}

func (s *CannotActSuite) room(in actionRoomInput) actionRoom {
	// Members and props take authored offsets; door edges and Step take
	// the absolute cells produced by cellAt.
	vendor := spatial.Position{X: 4, Y: 3}
	if in.farVendor {
		vendor = spatial.Position{X: 8, Y: 4}
	}
	members := []encounter.MemberInput{
		{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 4, Y: 4}},
		{ID: actVendor, Kind: encounter.KindWorld, Position: vendor, Options: []encounter.Option{
			{ID: actChecked, Say: "Can you do better?", Check: []encounter.CheckApproach{{Ability: "persuasion", DC: 10}},
				Success: []encounter.Answer{{Weight: 1, Say: "All right.", Fact: "vendor-agreed"}}},
			{ID: actPlain, Say: "Hello."},
		}},
		{ID: actBody, Kind: encounter.KindMonster, Position: spatial.Position{X: 3, Y: 4}, Equipment: []encounter.ItemGrant{
			{ID: "brooch", Name: "Brooch", Item: json.RawMessage(`{"name":"Brooch"}`)},
			{ID: "ring", Name: "Ring", Item: json.RawMessage(`{"name":"Ring"}`)},
		}},
		{ID: actFarBody, Kind: encounter.KindMonster, Position: spatial.Position{X: 9, Y: 7}},
	}
	if in.clock == encounter.ClockTurn {
		members = append(members, encounter.MemberInput{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 4, Y: 5}})
	}
	if in.teammate {
		members = append(members, encounter.MemberInput{ID: bob, Kind: encounter.KindPlayer, Position: spatial.Position{X: 3, Y: 3}})
	}
	standing := &scriptedParticipation{members: map[encounter.MemberID]encounter.MemberParticipation{
		actBody:    {Down: true, Turn: encounter.TurnParticipationRemove},
		actFarBody: {Down: true, Turn: encounter.TurnParticipationRemove},
	}}
	setup := participationSetup(standing, members...)
	lock := encounter.DoorIsLocked(encounter.Lock{Approaches: []encounter.CheckApproach{actPick}})
	setup.Field.Doors = []encounter.DoorInput{
		actionDoor(actFirstLock, lock, cellAt(3, 3), cellAt(4, 3)),
		actionDoor(actNextLock, lock, cellAt(3, 5), cellAt(4, 5)),
		actionDoor(actFarLock, lock, cellAt(9, 8), cellAt(10, 8)),
		actionDoor(actDoor, encounter.DoorIsClosed(), cellAt(4, 3), cellAt(5, 3)),
	}
	setup.Field.Props = []encounter.PropInput{
		{ID: actLever, Ref: "test:props:lever", At: spatial.Position{X: 5, Y: 4}, BlocksMovement: no(), BlocksLineOfSight: no(),
			Options: []encounter.Option{
				{ID: actCrank, Do: "Crank the lever.", Check: []encounter.CheckApproach{{Ability: "athletics", DC: 10}},
					Success: []encounter.Answer{{Weight: 1, Say: "Gears turn.", Fact: "gears-turned"}}},
				{ID: actFlip, Do: "Flip the lever."},
			}},
		holdableProp(actToken, "test:props:token", spatial.Position{X: 3, Y: 5}),
	}
	setup.CheckResolver = findsNothing{}
	if in.concealLock {
		setup.Field.Concealments = []encounter.ConcealmentInput{{
			ID: "concealed-lock", Doors: []encounter.DoorID{actFirstLock},
			Checks: []encounter.CheckApproach{{Ability: "investigation", DC: 25}},
		}}
		setup.Witness = nobodyPerceives{}
	}
	if in.blindVendor {
		setup.Sight = &sightList{reach: map[encounter.MemberID]int{actVendor: 0}, fallback: 40}
	}
	sheets := sheetFacts{}
	for _, m := range members {
		sheets[m.ID] = encounter.SheetFacts{SpeedFeet: 30}
	}
	setup.Sheets = sheets
	enc, err := encounter.NewEncounter(setup)
	s.Require().NoError(err)
	clock := clockState(s.T(), enc, alice)
	s.Require().Equal(in.clock, clock.Kind)
	if in.clock == encounter.ClockTurn {
		s.Require().Equal(encounter.MemberID(alice), clock.Active, "the acting player is up in the fight")
	}
	return actionRoom{enc: enc, sheets: sheets}
}

func actionDoor(id encounter.DoorID, state encounter.DoorState, from, to spatial.Position) encounter.DoorInput {
	return encounter.DoorInput{ID: id, State: state, Edges: []encounter.DoorEdge{{From: from, To: to}}}
}

func (r actionRoom) asleep() {
	facts := r.sheets[alice]
	facts.CannotAct = asleep
	r.sheets[alice] = facts
}

func actionUnlock(door encounter.DoorID) *encounter.UnlockInput {
	return &encounter.UnlockInput{Actor: alice, Door: door, Applied: actPick, Beaten: true, Total: 15}
}

func actionSpeak(option string, reach int) *encounter.SpeakInput {
	in := &encounter.SpeakInput{Actor: alice, Target: actVendor, OptionID: option, Range: reach, Roller: rollsLowest{}}
	if option == actChecked {
		in.Skill, in.DC, in.Total, in.Beaten = "persuasion", 10, 15, true
	}
	return in
}

func actionProp(option string) *encounter.InteractInput {
	in := &encounter.InteractInput{Actor: alice, Prop: actLever, OptionID: option, Roller: rollsLowest{}}
	if option == actCrank {
		in.Skill, in.DC, in.Total, in.Beaten = "athletics", 10, 15, true
	}
	return in
}

func (s *CannotActSuite) refusal(err error, names []string, sentence string) {
	s.Require().ErrorIs(err, encounter.ErrCannotAct)
	var refusal *encounter.CannotActError
	s.Require().ErrorAs(err, &refusal)
	s.Equal(encounter.MemberID(alice), refusal.Member)
	s.Equal(names, refusal.HeldBy)
	s.Equal(sentence, refusal.Error())
}

// The full snapshot covers everyone’s beats, the targets' state, and the
// clock including per-member progress that need not raise the world round.
func (s *CannotActSuite) refused(r actionRoom, attempt func() error) {
	before := r.enc.WorldView()
	s.refusal(attempt(), asleep, "You are Asleep; you cannot act.")
	s.Equal(before, r.enc.WorldView(), "a refusal neither writes nor advances time")
}

func (s *CannotActSuite) TestActionDoorsOnEitherClock() {
	for _, clock := range []encounter.ClockKind{encounter.ClockWorld, encounter.ClockTurn} {
		s.Run(string(clock), func() {
			s.Run("Unlock", func() {
				r := s.room(actionRoomInput{clock: clock})
				out, err := r.enc.Unlock(actionUnlock(actFirstLock))
				s.Require().NoError(err)
				s.Require().Equal(encounter.DoorOpen, out.State)
				r.asleep()
				s.refused(r, func() error { _, err := r.enc.Unlock(actionUnlock(actNextLock)); return err })
			})
			s.Run("Loot", func() {
				r := s.room(actionRoomInput{clock: clock})
				out, err := r.enc.Loot(&encounter.LootInput{Member: alice, Target: actBody, Leave: []string{"ring"}})
				s.Require().NoError(err)
				s.Require().Len(out.Items, 1)
				s.Require().Equal("brooch", out.Items[0].Grant.ID)
				r.asleep()
				s.refused(r, func() error { _, err := r.enc.Loot(&encounter.LootInput{Member: alice, Target: actBody}); return err })
			})
			s.Run("WorldInteract", func() {
				r := s.room(actionRoomInput{clock: clock})
				in := &encounter.InteractInput{Actor: alice, Target: actVendor}
				out, err := r.enc.Interact(in)
				s.Require().NoError(err)
				s.Require().Equal(actVendor, out.Target)
				s.Require().NotZero(out.Seq)
				r.asleep()
				s.refused(r, func() error { _, err := r.enc.Interact(in); return err })
			})
			s.Run("RolledLine", func() {
				r := s.room(actionRoomInput{clock: clock})
				in := actionSpeak(actChecked, 0)
				out, err := r.enc.Speak(context.Background(), in)
				s.Require().NoError(err)
				s.Require().NotZero(out.Seq)
				s.Require().NotNil(out.Answered)
				r.asleep()
				s.refused(r, func() error { _, err := r.enc.Speak(context.Background(), in); return err })
			})
			s.Run("RolledProp", func() {
				r := s.room(actionRoomInput{clock: clock})
				in := actionProp(actCrank)
				out, err := r.enc.Interact(in)
				s.Require().NoError(err)
				s.Require().NotZero(out.Seq)
				s.Require().NotNil(out.Answered)
				r.asleep()
				s.refused(r, func() error { _, err := r.enc.Interact(in); return err })
			})
		})
	}
}

func (s *CannotActSuite) TestActionRefusalNamesTwoHolds() {
	r := s.room(actionRoomInput{clock: encounter.ClockWorld})
	in := &encounter.InteractInput{Actor: alice, Target: actVendor}
	_, err := r.enc.Interact(in)
	s.Require().NoError(err)
	names := []string{"Asleep", "Stunned"}
	r.sheets[alice] = encounter.SheetFacts{CannotAct: names}
	_, err = r.enc.Interact(in)
	s.refusal(err, names, "You are Asleep and Stunned; you cannot act.")
}

func (s *CannotActSuite) TestBlankActionHoldNameIsInvalid() {
	r := s.room(actionRoomInput{clock: encounter.ClockWorld})
	in := &encounter.InteractInput{Actor: alice, Target: actVendor}
	_, err := r.enc.Interact(in)
	s.Require().NoError(err)
	r.sheets[alice] = encounter.SheetFacts{CannotAct: []string{" \t"}}
	_, err = r.enc.Interact(in)
	s.Require().ErrorIs(err, encounter.ErrInvalidData)
}

func (s *CannotActSuite) TestActionRefusalDoesNotDiscloseTheWorld() {
	for _, tc := range []struct {
		name    string
		room    actionRoomInput
		without error
		try     func(*encounter.Encounter) error
	}{
		{"UnlockBeforeReach", actionRoomInput{clock: encounter.ClockWorld}, encounter.ErrOutOfRange,
			func(e *encounter.Encounter) error { _, err := e.Unlock(actionUnlock(actFarLock)); return err }},
		{"LootBeforeReach", actionRoomInput{clock: encounter.ClockWorld}, encounter.ErrOutOfRange,
			func(e *encounter.Encounter) error {
				_, err := e.Loot(&encounter.LootInput{Member: alice, Target: actFarBody})
				return err
			}},
		{"LootBeforeStanding", actionRoomInput{clock: encounter.ClockWorld}, encounter.ErrNotDown,
			func(e *encounter.Encounter) error {
				_, err := e.Loot(&encounter.LootInput{Member: alice, Target: actVendor})
				return err
			}},
		{"RolledLineBeforeReach", actionRoomInput{clock: encounter.ClockWorld, farVendor: true}, encounter.ErrOutOfRange,
			func(e *encounter.Encounter) error {
				_, err := e.Speak(context.Background(), actionSpeak(actChecked, 0))
				return err
			}},
		{"RolledLineBeforeWitness", actionRoomInput{clock: encounter.ClockWorld, blindVendor: true}, encounter.ErrUnwitnessed,
			func(e *encounter.Encounter) error {
				_, err := e.Speak(context.Background(), actionSpeak(actChecked, 0))
				return err
			}},
	} {
		s.Run(tc.name, func() {
			r := s.room(tc.room)
			s.Require().ErrorIs(tc.try(r.enc), tc.without, "precondition: this is the existing refusal")
			r.asleep()
			s.refused(r, func() error { return tc.try(r.enc) })
		})
	}
}

func (s *CannotActSuite) TestCheckedOptionReadersRefuseActionHold() {
	choice := &encounter.ChooseOptionInput{Actor: alice, Target: actVendor, OptionID: actChecked}
	for _, tc := range []struct {
		name string
		ask  func(*encounter.Encounter) error
	}{
		{"ChooseOption", func(e *encounter.Encounter) error { _, err := e.ChooseOption(choice); return err }},
		{"Reserve", func(e *encounter.Encounter) error { _, err := e.Reserve(choice); return err }},
	} {
		s.Run(tc.name, func() {
			r := s.room(actionRoomInput{clock: encounter.ClockWorld})
			s.Require().NoError(tc.ask(r.enc))
			r.asleep()
			s.refused(r, func() error { return tc.ask(r.enc) })
		})
	}
}

func actionRollWindow() *encounter.RollWindowInput {
	return &encounter.RollWindowInput{
		Audience: alice, Offer: encounter.ReactionIdentity{Ref: "test:feature:offer", Name: "Offer"}, Roll: 15, Total: 15,
		For: &encounter.RollFor{Target: actVendor, OptionID: actChecked},
	}
}

func (s *CannotActSuite) TestCheckedWindowCannotBeRecorded() {
	r := s.room(actionRoomInput{clock: encounter.ClockWorld})
	in := actionRollWindow()
	out, err := r.enc.RecordRollWindow(in)
	s.Require().NoError(err)
	_, err = r.enc.CloseRollWindow(&encounter.RollWindowClosedInput{Window: out.Seq, End: encounter.RollWindowDeclined})
	s.Require().NoError(err)
	r.asleep()
	s.refused(r, func() error { _, err := r.enc.RecordRollWindow(in); return err })
}

func (s *CannotActSuite) TestCheckedWindowCannotLandAfterActionHold() {
	r := s.room(actionRoomInput{clock: encounter.ClockWorld})
	out, err := r.enc.RecordRollWindow(actionRollWindow())
	s.Require().NoError(err)
	check := &encounter.RollWindowCheckInput{Window: out.Seq}
	fate, err := r.enc.CheckRollWindow(check)
	s.Require().NoError(err)
	s.Require().Equal(encounter.RollWindowStands, fate.Fate)
	r.asleep()
	in := actionSpeak(actChecked, 0)
	in.RollWindow = out.Seq
	s.refused(r, func() error { _, err := r.enc.Speak(context.Background(), in); return err })
}

func (s *CannotActSuite) TestCheckedWindowBecomesUnlandableAfterActionHold() {
	r := s.room(actionRoomInput{clock: encounter.ClockWorld})
	out, err := r.enc.RecordRollWindow(actionRollWindow())
	s.Require().NoError(err)
	check := &encounter.RollWindowCheckInput{Window: out.Seq}
	fate, err := r.enc.CheckRollWindow(check)
	s.Require().NoError(err)
	s.Require().Equal(encounter.RollWindowStands, fate.Fate)
	r.asleep()
	before := r.enc.WorldView()
	fate, err = r.enc.CheckRollWindow(check)
	s.Require().NoError(err)
	s.Require().Equal(encounter.RollWindowUnlandable, fate.Fate)
	s.refusal(fate.Refusal, asleep, "You are Asleep; you cannot act.")
	s.Equal(before, r.enc.WorldView())
}

func (s *CannotActSuite) TestControlsStillAllowedDuringActionHold() {
	for _, tc := range []struct {
		name string
		use  func(actionRoom)
	}{
		{"Wait", func(r actionRoom) {
			before := r.enc.WorldRound()
			_, err := r.enc.Wait(&encounter.WaitInput{Member: alice})
			s.Require().NoError(err)
			s.Equal(before+1, r.enc.WorldRound())
		}},
		{"PlainLine", func(r actionRoom) {
			out, err := r.enc.Speak(context.Background(), actionSpeak(actPlain, 0))
			s.Require().NoError(err)
			s.NotZero(out.Seq)
		}},
		{"PlainProp", func(r actionRoom) {
			out, err := r.enc.Interact(actionProp(actFlip))
			s.Require().NoError(err)
			s.NotZero(out.Seq)
		}},
		{"Step", func(r actionRoom) {
			to := cellAt(5, 4)
			_, err := r.enc.Step(&encounter.StepInput{Member: alice, To: to, EndWalk: true})
			s.Require().NoError(err)
			s.Equal(to, whereIs(s.T(), r.enc, alice))
		}},
		{"OpenDoor", func(r actionRoom) {
			out, err := r.enc.OpenDoor(&encounter.OpenDoorInput{Actor: alice, Door: actDoor})
			s.Require().NoError(err)
			s.Equal(encounter.DoorOpen, out.State)
		}},
		{"CloseDoor", func(r actionRoom) {
			_, err := r.enc.OpenDoor(&encounter.OpenDoorInput{Door: actDoor})
			s.Require().NoError(err)
			out, err := r.enc.CloseDoor(&encounter.CloseDoorInput{Actor: alice, Door: actDoor})
			s.Require().NoError(err)
			s.Equal(encounter.DoorClosed, out.State)
		}},
		{"Hold", func(r actionRoom) {
			_, err := r.enc.Hold(&encounter.HoldInput{Member: alice, Target: actToken})
			s.Require().NoError(err)
			props, err := r.enc.HeldProps(&encounter.ViewInput{Member: alice})
			s.Require().NoError(err)
			s.Contains(props, actToken)
		}},
		{"Sneak", func(r actionRoom) {
			out, err := r.enc.SetSneaking(&encounter.SetSneakingInput{Member: alice, Sneaking: true})
			s.Require().NoError(err)
			s.True(out.Sneaking)
		}},
		{"ActorlessUnlock", func(r actionRoom) {
			in := actionUnlock(actFirstLock)
			in.Actor = ""
			out, err := r.enc.Unlock(in)
			s.Require().NoError(err)
			s.Equal(encounter.DoorOpen, out.State)
		}},
		{"RolledOffers", func(r actionRoom) {
			lines, err := r.enc.OptionsForHaving(alice, actVendor, nil)
			s.Require().NoError(err)
			s.Contains(ids(lines), actChecked)
			props, err := r.enc.PropOptionsForHaving(alice, actLever, nil)
			s.Require().NoError(err)
			s.Contains(ids(props), actCrank)
		}},
	} {
		s.Run(tc.name, func() {
			r := s.room(actionRoomInput{clock: encounter.ClockWorld})
			r.asleep()
			tc.use(r)
		})
	}
}

func (s *CannotActSuite) TestControlSpeechHoldStillRefusesRolledLine() {
	r := s.room(actionRoomInput{clock: encounter.ClockWorld})
	r.sheets[alice] = encounter.SheetFacts{CannotSpeak: asleep}
	_, err := r.enc.Speak(context.Background(), actionSpeak(actChecked, 0))
	s.Require().ErrorIs(err, encounter.ErrCannotSpeak)
}

func (s *CannotActSuite) TestControlsProbeAndOfferRefusalsStillWin() {
	r := s.room(actionRoomInput{clock: encounter.ClockWorld})
	r.asleep()
	s.Run("MissingDoor", func() {
		_, err := r.enc.Unlock(actionUnlock("missing-door"))
		s.Require().ErrorIs(err, encounter.ErrNoDoor)
	})
	s.Run("MissingProp", func() {
		in := actionProp(actCrank)
		in.Prop = "missing-prop"
		_, err := r.enc.Interact(in)
		s.Require().ErrorIs(err, encounter.ErrNoProp)
	})
	s.Run("UnofferedLine", func() {
		_, err := r.enc.Speak(context.Background(), actionSpeak("missing-line", 0))
		s.Require().ErrorIs(err, encounter.ErrNoOption)
	})
}
