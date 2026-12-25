// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const silenceStatus = `{"name":"Asleep","changes":[{"cannot":["speak"]}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`

// speechOfferScene has a creature beside Alice and, optionally, a prop in
// reach or across the room. No other creature can offer her a line.
func speechOfferScene(t *testing.T, actor *character.Data, fight bool, prop *encounter.PropInput) *sleepScene {
	t.Helper()
	sessions, encounters := newFakeSessions(), newFakeEncounters()
	chars := newFakeCharacters(actor, armedFighter("bob"))
	mgr, err := session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: sessions, Encounters: encounters, Characters: chars,
	})
	require.NoError(t, err)
	cook := monsterAt("cook", refs.Monsters.BrownBear().String(), 0, 1)
	cook.Faction = "kitchen"
	cook.Options = []encounter.Option{
		{ID: "chat", Say: "Lovely weather."},
		cookLine("silence", "silence", silenceStatus), cookLine("sleep", "asleep", asleepStatus),
	}
	world := scene{
		Field: encounter.FieldInput{
			Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 9, 4)},
			Factions: []encounter.FactionInput{{ID: "kitchen"}},
			Dispositions: []encounter.DispositionInput{{
				Between: [2]encounter.FactionID{"kitchen", encounter.FactionParty}, Stance: encounter.StanceNeutral,
			}},
		},
		Party:    []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 8, 1)},
		Monsters: []dungeonspec.MonsterPlacement{cook},
	}
	if prop != nil {
		world.Field.Props = []encounter.PropInput{*prop}
	}
	launchScene(t, mgr, world)
	lookAgainLive(t, mgr, chars, sessions, "sess")
	if fight {
		authorTurnClock(t, encounters, "sess", []string{"alice", "bob"}, 0)
	}
	return &sleepScene{t: t, mgr: mgr, chars: chars, sessions: sessions, encounters: encounters}
}

func offerProp(col int, checked bool) *encounter.PropInput {
	open := false
	option := encounter.Option{ID: "read", Do: "You read the tablet."}
	if checked {
		option.Check = []encounter.CheckApproach{{Ability: "int", DC: 1}}
	}
	return &encounter.PropInput{ID: "tablet", Ref: "tablet", At: hexCell(col, 1),
		BlocksMovement: &open, BlocksLineOfSight: &open, Options: []encounter.Option{option}}
}

func readOfferProp(s *sleepScene) error {
	_, err := s.mgr.Interact(context.Background(), &session.InteractInput{
		Session: "sess", Actor: "alice", Prop: "tablet", OptionID: "read",
	})
	return err
}

func TestSilentSpeakerKeepsPlainPropAndOmitsCreature(t *testing.T) {
	s := speechOfferScene(t, armedFighter("alice"), true, offerProp(2, false))
	before := s.offer(session.VerbSpeak, "")
	require.NotEmpty(t, before.Candidates)
	require.Len(t, before.InteractOptions, 1)
	require.NoError(t, readOfferProp(s))
	require.NoError(t, s.speak("silence"))
	require.NoError(t, readOfferProp(s), "the prop door does not ask about speech")
	row := s.offer(session.VerbSpeak, "")
	require.True(t, row.Available, "the remaining prop is usable")
	require.Nil(t, row.Why)
	require.Empty(t, row.Candidates)
	require.Empty(t, row.SpeakOptions)
	require.Len(t, row.InteractOptions, 1)
	require.True(t, row.InteractOptions[0].Available)
}

func TestSilentSpeakerWithOnlyACreatureGetsEmptyHeldOffer(t *testing.T) {
	s := speechOfferScene(t, armedFighter("alice"), true, nil)
	require.NoError(t, s.speak("chat"))
	require.True(t, s.offer(session.VerbSpeak, "").Available)
	require.NoError(t, s.speak("silence"))
	row := s.offer(session.VerbSpeak, "")
	assertHeldOffer(t, row, cannotSpeakSentence)
	require.Empty(t, row.Candidates)
	require.Empty(t, row.SpeakOptions)
}

func TestAsleepCheckedPropOfferAndDoorSayCannotAct(t *testing.T) {
	for _, clock := range []session.ClockKind{session.ClockTurn, session.ClockWorld} {
		t.Run(string(clock), func(t *testing.T) {
			setup := func(held bool) *sleepScene {
				t.Helper()
				s := speechOfferScene(t, armedFighter("alice"), clock == session.ClockTurn, offerProp(5, true))
				if held {
					require.NoError(t, s.speak("sleep"))
				}
				var id string
				if clock == session.ClockTurn {
					id = currentMoveID(t, s.mgr, "sess", "alice")
				}
				_, err := s.mgr.Move(context.Background(), &session.MoveInput{Session: "sess", Member: "alice", DeclarationID: id,
					Path: []spatial.Position{hexCell(2, 1), hexCell(3, 1), hexCell(4, 1)}})
				require.NoError(t, err)
				return s
			}
			positive := setup(false)
			require.True(t, positive.offer(session.VerbSpeak, "").Available)
			require.NoError(t, readOfferProp(positive))
			s := setup(true)
			assertCannotAct(t, readOfferProp(s))
			row := s.offer(session.VerbSpeak, "")
			require.Empty(t, row.Candidates)
			require.Len(t, row.InteractOptions, 1)
			assertHeldOffer(t, row, cannotActSentence)
		})
	}
}

func TestAsleepWorldSpeakOfferExplainsSilence(t *testing.T) {
	s := speechOfferScene(t, armedFighter("alice"), false, nil)
	require.NoError(t, s.speak("chat"))
	require.True(t, s.offer(session.VerbSpeak, "").Available)
	require.NoError(t, s.speak("sleep"))
	row := s.offer(session.VerbSpeak, "")
	assertHeldOffer(t, row, cannotSpeakSentence)
	require.Equal(t, session.SlotNone, row.Slot)
	require.Empty(t, row.Candidates)
	require.Empty(t, row.SpeakOptions)
}

func TestAsleepWorldMixedPropOfferKeepsOnlyPlainOptionsUsable(t *testing.T) {
	prop := offerProp(2, false)
	check := []encounter.CheckApproach{{Ability: "int", DC: 1}}
	prop.Options = append(prop.Options,
		encounter.Option{ID: "checked-do", Do: "You decipher the tablet.", Check: check},
		encounter.Option{ID: "checked-say", Say: "I recite the tablet.", Check: check})
	s := speechOfferScene(t, armedFighter("alice"), false, prop)
	before := s.offer(session.VerbSpeak, "")
	require.True(t, before.Available)
	require.Len(t, before.InteractOptions, 2)
	require.True(t, before.InteractOptions[1].Available)
	require.NoError(t, s.speak("sleep"))
	row := s.offer(session.VerbSpeak, "")
	require.True(t, row.Available)
	require.Nil(t, row.Why)
	require.Empty(t, row.Candidates)
	require.Len(t, row.InteractOptions, 2)
	require.Equal(t, "read", row.InteractOptions[0].OptionID)
	require.True(t, row.InteractOptions[0].Available)
	require.Nil(t, row.InteractOptions[0].Why)
	require.Equal(t, "checked-do", row.InteractOptions[1].OptionID)
	require.False(t, row.InteractOptions[1].Available)
	require.Equal(t, &session.Shortfall{Reason: session.ShortfallHeld, Text: cannotActSentence}, row.InteractOptions[1].Why)
	require.Len(t, row.SpeakOptions, 1)
	require.Equal(t, "checked-say", row.SpeakOptions[0].OptionID)
	require.False(t, row.SpeakOptions[0].Available)
	require.Equal(t, row.InteractOptions[1].Why, row.SpeakOptions[0].Why)
	require.NoError(t, readOfferProp(s))
}

func TestAsleepWorldRageStillNeedsAFight(t *testing.T) {
	ref := refs.Features.Rage().String()
	inFight := speechOfferScene(t, ragingBarbarian("alice", 2), true, nil)
	require.NoError(t, inFight.activate(inFight.offer(session.VerbActivate, ref).ID))
	s := speechOfferScene(t, ragingBarbarian("alice", 2), false, nil)
	before := s.offer(session.VerbActivate, ref)
	require.Equal(t, onlyInAFight, before.Why.Text)
	require.NoError(t, s.speak("sleep"))
	row := s.offer(session.VerbActivate, ref)
	require.False(t, row.Available)
	require.Equal(t, &session.Shortfall{Reason: session.ShortfallUnavailable, Text: onlyInAFight}, row.Why)
	err := s.activate(row.ID)
	require.ErrorIs(t, err, session.ErrStaleDeclaration)
	require.NotErrorIs(t, err, session.ErrCannotAct, "the offer must not keep the hidden hold refusal")
}
