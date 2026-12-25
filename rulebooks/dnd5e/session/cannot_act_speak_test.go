// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	asleepStatus         = `{"name":"Asleep","changes":[{"cannot":["act","speak"]}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`
	actOnlyStatus        = `{"name":"Asleep","changes":[{"cannot":["act"]}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`
	cannotActSentence    = "You are Asleep; you cannot act."
	cannotSpeakSentence  = "You are Asleep; you cannot speak."
	cannotAnswerSentence = "They are Asleep; they cannot answer."
)

type sleepScene struct {
	t          *testing.T
	mgr        *session.Manager
	chars      *fakeCharacters
	sessions   *fakeSessions
	encounters *fakeEncounters
}

// newSleepScene leaves each test beside the same cook, lock and fallen guard.
// The optional turn is authored like the duel fixture; the status itself can
// only be given by saying an authored line.
func newSleepScene(t *testing.T, actor *character.Data, fight bool) *sleepScene {
	t.Helper()
	return newSleepSceneWithDriver(t, actor, fight, session.Pass{})
}

func newSleepSceneWithDriver(t *testing.T, actor *character.Data, fight bool, driver session.TurnDriver) *sleepScene {
	t.Helper()
	return launchSleepScene(t, actor, fight, driver)
}

// launchSleepScene is [newSleepSceneWithDriver], statuses live
// ([session.Config.StatusesLive]) and every sheet on its statuses, the cook
// offering extra lines after its own.
func launchSleepScene(
	t *testing.T, actor *character.Data, fight bool, driver session.TurnDriver, extra ...encounter.Option,
) *sleepScene {
	t.Helper()
	ctx := context.Background()
	sessions, encounters := newFakeSessions(), newFakeEncounters()
	chars := newFakeCharacters(actor, castingCleric())
	mgr, err := session.NewManager(&session.Config{
		StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: driver, Sessions: sessions, Encounters: encounters, Characters: chars,
	})
	require.NoError(t, err)
	world := gatedWorld(tombLock())
	world.Party = append(world.Party, seatAt("cleric", 4, 1))
	cook := monsterAt("cook", refs.Monsters.BrownBear().String(), 4, 0)
	cook.Faction = "kitchen"
	sleepGuard := cookLineUntil("sleep-guard", "guard-asleep", asleepStatus, 2)
	sleepGuard.Grants[0].Consequence.ApplyStatus.To = "spoken_to"
	cook.Options = []encounter.Option{{ID: "chat", Say: "Lovely weather."}, cookLineUntil("sleep", "asleep", asleepStatus, 2),
		cookLine("still", "act-only", actOnlyStatus), sleepGuard,
		{ID: "checked", Say: "May I pass?", Check: []encounter.CheckApproach{{Ability: "cha", DC: 1}},
			Success: []encounter.Answer{{Weight: 1, Say: "Go ahead."}}},
	}
	cook.Options = append(cook.Options, extra...)
	body := monsterAt("body", refs.Monsters.Goblin().String(), 5, 2)
	body.Faction = "kitchen"
	world.Monsters = append(world.Monsters, cook, body)
	world.Field.Factions = []encounter.FactionInput{{ID: "kitchen"}}
	world.Field.Dispositions = []encounter.DispositionInput{{
		Between: [2]encounter.FactionID{"kitchen", encounter.FactionParty}, Stance: encounter.StanceNeutral,
	}}
	launchScene(t, mgr, world)
	for i := range sessions.byID["sess"].NPCs {
		body := &sessions.byID["sess"].NPCs[i]
		if body.ID == "body" {
			body.HitPoints = 0
		}
	}
	_, err = mgr.Recheck(ctx, &session.RecheckInput{Session: "sess", Members: []string{"body"}})
	require.NoError(t, err)
	_, err = mgr.PlaceNPC(ctx, &session.PlaceNPCInput{Session: "sess", Member: "vendor", NPC: merchantData(), Position: hexCell(4, 2)})
	require.NoError(t, err)
	lookAgainOnStatuses(t, mgr, chars, sessions, "sess")
	require.True(t, heldOf(t, mgr, "sess", actor.ID).Statuses, "precondition: %s is read from their statuses", actor.ID)
	if fight {
		authorTurnClock(t, encounters, "sess", []string{"alice", "cleric"}, 0)
	}
	return &sleepScene{t: t, mgr: mgr, chars: chars, sessions: sessions, encounters: encounters}
}

func (s *sleepScene) speak(id string) error {
	_, err := s.mgr.Speak(context.Background(), &session.SpeakInput{Session: "sess", Member: "alice", Target: "cook", OptionID: id})
	return err
}

func (s *sleepScene) panel() []session.Declaration {
	s.t.Helper()
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "alice"})
	require.NoError(s.t, err)
	return out.Declarations
}

func (s *sleepScene) offer(verb session.Verb, ref string) session.Declaration {
	s.t.Helper()
	for _, d := range s.panel() {
		if d.Verb == verb && (ref == "" || d.Ability != nil && d.Ability.Ref == ref || d.Spell != nil && d.Spell.Ref == ref) {
			return d
		}
	}
	s.t.Fatalf("no %s offer for %q", verb, ref)
	return session.Declaration{}
}

func (s *sleepScene) attack(id string) error {
	_, err := s.mgr.Attack(context.Background(), &session.AttackInput{Session: "sess", Attacker: "alice", Target: "cook", DeclarationID: id})
	return err
}

func (s *sleepScene) activate(id string) error {
	_, err := s.mgr.Activate(context.Background(), &session.ActivateInput{Session: "sess", Member: "alice", DeclarationID: id})
	return err
}

func (s *sleepScene) cast(id string) error {
	_, err := s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "alice", Targets: []string{"alice"}, DeclarationID: id})
	return err
}

func (s *sleepScene) unlock(member string) (*session.UnlockOutput, error) {
	return s.mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: member, Door: "gate"})
}

func (s *sleepScene) loot() error {
	_, err := s.mgr.Loot(context.Background(), &session.LootInput{Session: "sess", Member: "alice", Target: "body", Range: 10})
	return err
}

func (s *sleepScene) interact() error {
	_, err := s.mgr.Interact(context.Background(), &session.InteractInput{Session: "sess", Actor: "alice", Target: "vendor", Range: 15})
	return err
}

func (s *sleepScene) equip(slot character.InventorySlot, item string) error {
	_, err := s.mgr.Equip(context.Background(), &session.EquipInput{Character: "alice", Slot: string(slot), Item: item})
	return err
}

func (s *sleepScene) refusesWithoutWriting(check func(error), call func() error) {
	s.t.Helper()
	before, err := copyOf(s.chars.byID["alice"])
	require.NoError(s.t, err)
	sessionBefore, err := copyOf(s.sessions.byID["sess"])
	require.NoError(s.t, err)
	worldBefore, err := copyOf(s.encounters.byID[sessionBefore.Encounter])
	require.NoError(s.t, err)
	seq := lastSeq(storyBeats(s.t, s.mgr, "sess", "alice"))
	check(call())
	require.Equal(s.t, seq, lastSeq(storyBeats(s.t, s.mgr, "sess", "alice")), "no row written")
	after, err := copyOf(s.chars.byID["alice"])
	require.NoError(s.t, err)
	require.Equal(s.t, before, after, "nothing spent on the saved sheet")
	sessionAfter, err := copyOf(s.sessions.byID["sess"])
	require.NoError(s.t, err)
	require.Equal(s.t, sessionBefore, sessionAfter, "the guard and other saved session state are untouched")
	worldAfter, err := copyOf(s.encounters.byID[sessionBefore.Encounter])
	require.NoError(s.t, err)
	require.Equal(s.t, worldBefore, worldAfter, "no encounter state, clock or record changed")
}

func assertCannotAct(t *testing.T, err error) {
	t.Helper()
	var refusal *session.CannotActError
	require.ErrorAs(t, err, &refusal)
	require.ErrorIs(t, err, session.ErrCannotAct)
	require.NotErrorIs(t, err, encounter.ErrCannotAct)
	require.Equal(t, "alice", refusal.Member)
	require.Equal(t, []string{"Asleep"}, refusal.HeldBy)
	require.EqualError(t, refusal, cannotActSentence)
}

func assertHeldOffer(t *testing.T, d session.Declaration, sentence string) {
	t.Helper()
	require.False(t, d.Available)
	require.NotNil(t, d.Why)
	require.Equal(t, session.ShortfallHeld, d.Why.Reason)
	require.Equal(t, sentence, d.Why.Text)
}

func TestAsleepPlayerAlreadyRefusedPayingVerbs(t *testing.T) {
	for _, tc := range []struct {
		name    string
		verb    session.Verb
		ref     string
		attempt func(*sleepScene, string) error
	}{
		{"Attack", session.VerbAttack, "", (*sleepScene).attack},
		{"Cast", session.VerbCast, refs.Spells.CureWounds().String(), (*sleepScene).cast},
		{"Dodge", session.VerbActivate, refs.CombatAbilities.Dodge().String(), (*sleepScene).activate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			makeScene := func(t *testing.T) *sleepScene {
				actor := armedFighter("alice")
				if tc.verb == session.VerbCast {
					actor = healingCleric()
					actor.ID = "alice"
				}
				s := newSleepScene(t, actor, true)
				if tc.verb == session.VerbCast {
					s.chars.byID["alice"].HitPoints--
				}
				return s
			}
			positive := makeScene(t)
			row := positive.offer(tc.verb, tc.ref)
			require.True(t, row.Available, "%+v", row.Why)
			require.NoError(t, tc.attempt(positive, row.ID))
			s := makeScene(t)
			require.NoError(t, s.speak("sleep"))
			row = s.offer(tc.verb, tc.ref)
			t.Run("refusal", func(t *testing.T) {
				s.refusesWithoutWriting(func(err error) { assertCannotAct(t, err) }, func() error { return tc.attempt(s, row.ID) })
			})
			t.Run("offer", func(t *testing.T) { assertHeldOffer(t, row, cannotActSentence) })
		})
	}
}

func TestAsleepRolledLineCannotSpeakBeforeCannotAct(t *testing.T) {
	positive := newSleepScene(t, armedFighter("alice"), true)
	require.NoError(t, positive.speak("checked"))
	require.True(t, positive.offer(session.VerbSpeak, "").Available)
	s := newSleepScene(t, armedFighter("alice"), true)
	require.NoError(t, s.speak("sleep"))
	t.Run("refusal", func(t *testing.T) {
		s.refusesWithoutWriting(func(err error) {
			var refusal *session.CannotSpeakError
			require.ErrorAs(t, err, &refusal)
			require.ErrorIs(t, err, session.ErrCannotSpeak)
			require.NotErrorIs(t, err, encounter.ErrCannotSpeak)
			require.Equal(t, "alice", refusal.Member)
			require.Equal(t, []string{"Asleep"}, refusal.HeldBy)
			require.EqualError(t, refusal, cannotSpeakSentence)
		}, func() error { return s.speak("checked") })
	})
	t.Run("offers", func(t *testing.T) {
		for _, d := range s.panel() {
			if d.Verb == session.VerbSpeak {
				assertHeldOffer(t, d, cannotSpeakSentence)
			}
		}
		require.Equal(t, cannotSpeakSentence, s.offer(session.VerbSpeak, "").Why.Text)
	})
}

func TestCannotActOnlyStillSpeaksPlainButNotRolled(t *testing.T) {
	positive := newSleepScene(t, armedFighter("alice"), true)
	require.NoError(t, positive.speak("checked"))
	s := newSleepScene(t, armedFighter("alice"), true)
	require.NoError(t, s.speak("still"))
	require.NoError(t, s.speak("chat"))
	t.Run("refusal", func(t *testing.T) {
		s.refusesWithoutWriting(func(err error) { assertCannotAct(t, err) }, func() error { return s.speak("checked") })
	})
	t.Run("price", func(t *testing.T) {
		for _, d := range s.panel() {
			if d.Verb == session.VerbSpeak && d.Slot == session.SlotAction {
				assertHeldOffer(t, d, cannotActSentence)
				return
			}
		}
		t.Fatal("no action-priced Speak offer")
	})
}

func TestAsleepUnlockLootAndInteractionAreRefused(t *testing.T) {
	for _, fight := range []bool{true, false} {
		clock := "world"
		if fight {
			clock = "turn"
		}
		t.Run(clock, func(t *testing.T) {
			for _, tc := range []struct {
				name string
				call func(*sleepScene) error
			}{
				{"unlock", func(s *sleepScene) error { _, err := s.unlock("alice"); return err }},
				{"loot", (*sleepScene).loot},
				{"interact", (*sleepScene).interact},
			} {
				t.Run(tc.name, func(t *testing.T) {
					require.NoError(t, tc.call(newSleepScene(t, armedFighter("alice"), fight)))
					s := newSleepScene(t, armedFighter("alice"), fight)
					require.NoError(t, s.speak("sleep"))
					s.refusesWithoutWriting(func(err error) { assertCannotAct(t, err) }, func() error { return tc.call(s) })
				})
			}
		})
	}
}

func TestAsleepWorldAttackRefusedThenStatusEnds(t *testing.T) {
	ctx := context.Background()
	positive := newSleepScene(t, armedFighter("alice"), false)
	require.NoError(t, positive.speak("chat"))
	require.NoError(t, positive.attack(positive.offer(session.VerbAttack, "").ID))
	s := newSleepScene(t, armedFighter("alice"), false)
	require.NoError(t, s.speak("sleep"))
	s.refusesWithoutWriting(func(err error) { assertCannotAct(t, err) }, func() error { return s.attack(s.offer(session.VerbAttack, "").ID) })
	for range 2 {
		_, err := s.mgr.Wait(ctx, &session.WaitInput{Session: "sess", Member: "alice"})
		require.NoError(t, err)
	}
	require.NoError(t, s.speak("chat"))
	require.NoError(t, s.attack(s.offer(session.VerbAttack, "").ID))
}

func TestCannotActFreePayingVerbAlternativesControls(t *testing.T) {
	ctx := context.Background()
	for _, held := range []bool{false, true} {
		actor := levelTwoFighter(t)
		actor.EquipmentSlots = nil
		s := newSleepScene(t, actor, true)
		if held {
			require.NoError(t, s.speak("still"))
		}
		surge := s.offer(session.VerbActivate, surgeRef)
		require.True(t, surge.Available)
		require.NoError(t, s.activate(surge.ID), "free Action Surge")
		require.NoError(t, s.equip(character.SlotMainHand, string(weapons.Longsword)), "draw on object interaction")
		require.NoError(t, s.equip(character.SlotOffHand, string(weapons.Longsword)), "pass between hands")
		move := s.offer(session.VerbMove, "")
		require.True(t, move.Available)
		_, err := s.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "alice", Path: []spatial.Position{hexCell(5, 1)}, DeclarationID: move.ID})
		require.NoError(t, err)
		end := s.offer(session.VerbEndTurn, "")
		require.True(t, end.Available)
		_, err = s.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: "alice", DeclarationID: end.ID})
		require.NoError(t, err)
	}
}

func TestCannotActRewordsOnlyTheActionPricedStow(t *testing.T) {
	positive := newSleepScene(t, armedFighter("alice"), true)
	require.NoError(t, positive.equip(character.SlotMainHand, ""))
	spent := newSleepScene(t, armedFighter("alice"), true)
	require.NoError(t, spent.activate(spent.offer(session.VerbActivate, refs.CombatAbilities.Dodge().String()).ID))
	require.ErrorIs(t, spent.equip(character.SlotMainHand, ""), session.ErrCannotAfford, "control: ordinary spent action")
	s := newSleepScene(t, armedFighter("alice"), true)
	require.NoError(t, s.speak("still"))
	s.refusesWithoutWriting(func(err error) { assertCannotAct(t, err) }, func() error { return s.equip(character.SlotMainHand, "") })
}

func TestCannotActAbilityOfferTellsHoldOverRawSpentSlot(t *testing.T) {
	for _, ref := range []string{refs.CombatAbilities.Dodge().String(), refs.Features.SecondWind().String()} {
		t.Run(ref, func(t *testing.T) {
			newScene := func(t *testing.T) *sleepScene {
				t.Helper()
				s := newSleepScene(t, secondWindFighter(t, "alice", 12, 28), true)
				s.chars.byID["alice"].HitPoints = 12
				return s
			}
			for _, spent := range []bool{false, true} {
				s := newScene(t)
				ability := s.offer(session.VerbActivate, ref)
				require.True(t, ability.Available)
				if spent {
					require.NoError(t, s.activate(ability.ID))
					require.Equal(t, session.ShortfallNoBudget, s.offer(session.VerbActivate, ref).Why.Reason)
				}
				require.NoError(t, s.speak("still"))
				assertHeldOffer(t, s.offer(session.VerbActivate, ref), cannotActSentence)
			}
		})
	}
}

func TestAsleepGuardCannotAnswerAndIsNotOffered(t *testing.T) {
	s := newSleepScene(t, armedFighter("alice"), true)
	require.NoError(t, s.speak("chat"))
	canSpeakToCook := func() bool {
		for _, d := range s.panel() {
			if d.Verb == session.VerbSpeak {
				for _, c := range d.Candidates {
					if c.Member == "cook" {
						return true
					}
				}
			}
		}
		return false
	}
	require.True(t, canSpeakToCook())
	require.NoError(t, s.speak("sleep-guard"))
	t.Run("refusal", func(t *testing.T) {
		s.refusesWithoutWriting(func(err error) {
			var refusal *session.CannotAnswerError
			require.ErrorAs(t, err, &refusal)
			require.ErrorIs(t, err, session.ErrCannotAnswer)
			require.NotErrorIs(t, err, encounter.ErrCannotAnswer)
			require.Equal(t, "cook", refusal.Target)
			require.Equal(t, []string{"Asleep"}, refusal.HeldBy)
			require.EqualError(t, refusal, cannotAnswerSentence)
		}, func() error { return s.speak("chat") })
	})
	t.Run("offer", func(t *testing.T) { require.False(t, canSpeakToCook()) })
}

func TestAsleepGuidedUnlockDoesNotOpenAWindow(t *testing.T) {
	ctx := context.Background()
	setup := func(t *testing.T) *sleepScene {
		t.Helper()
		s := newSleepScene(t, armedFighter("alice"), false)
		panel, err := s.mgr.Afford(ctx, &session.AffordInput{Session: "sess", Member: "cleric"})
		require.NoError(t, err)
		var id string
		for _, row := range panel.Declarations {
			if row.Spell != nil && row.Spell.Ref == refs.Spells.Guidance().String() {
				id = row.ID
			}
		}
		require.NotEmpty(t, id)
		_, err = s.mgr.Cast(ctx, &session.CastInput{Session: "sess", Member: "cleric", DeclarationID: id, Targets: []string{"alice"}})
		require.NoError(t, err)
		return s
	}
	positive := setup(t)
	out, err := positive.unlock("alice")
	require.NoError(t, err)
	require.True(t, out.Paused, "Guidance opens a roll window on this lock")

	s := setup(t)
	require.NoError(t, s.speak("sleep"))
	s.refusesWithoutWriting(func(err error) { assertCannotAct(t, err) }, func() error {
		out, err := s.unlock("alice")
		require.Nil(t, out)
		return err
	})
	_, err = s.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "cleric", Path: []spatial.Position{hexCell(5, 1)}})
	require.NoError(t, err)
	out, err = s.unlock("cleric")
	require.NoError(t, err, "Alice left no open lock window that would block the cleric")
	require.NotNil(t, out)
}

// These are pins-only controls: the rules' ledger already hides a held
// monster's action and reaction. The session must not regress either path.
func TestAsleepGuardTurnAndReactionControls(t *testing.T) {
	ctx := context.Background()
	setup := func(t *testing.T, held bool) *sleepScene {
		t.Helper()
		s := newSleepSceneWithDriver(t, armedFighter("alice"), false, firstInReach{})
		if held {
			require.NoError(t, s.speak("sleep-guard"))
		}
		require.NoError(t, s.attack(s.offer(session.VerbAttack, "").ID)) // makes the guard hostile
		turn, err := s.mgr.Turn(ctx, &session.TurnInput{Session: "sess", Member: "alice"})
		require.NoError(t, err)
		require.Equal(t, session.ClockTurn, turn.Clock)
		require.Equal(t, "alice", turn.Active)
		return s
	}
	t.Run("turn and recovery", func(t *testing.T) {
		pass := func(s *sleepScene, round int) []witnessed {
			t.Helper()
			turn, err := s.mgr.Turn(ctx, &session.TurnInput{Session: "sess", Member: "alice"})
			require.NoError(t, err)
			require.Equal(t, round, turn.Round)
			before := len(storyBeats(t, s.mgr, "sess", "alice"))
			out, err := s.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: "alice", DeclarationID: currentEndTurnID(t, s.mgr, "sess", "alice")})
			require.NoError(t, err)
			if out.Next == "cleric" {
				out, err = s.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: "cleric", DeclarationID: currentEndTurnID(t, s.mgr, "sess", "cleric")})
				require.NoError(t, err)
			}
			require.Equal(t, "alice", out.Next, "the guard's turn ended without player input")
			return beatsNamed(storyBeats(t, s.mgr, "sess", "alice")[before:], string(encounter.OutcomeStruck), string(encounter.OutcomeMissed))
		}
		positive := setup(t, false)
		require.NotEmpty(t, pass(positive, 1), "the same guard attacks when awake")
		s := setup(t, true)
		require.Empty(t, pass(s, 1), "the held guard ends its first turn without attacking")
		require.Empty(t, pass(s, 2), "its second turn still passes")
		require.NotEmpty(t, pass(s, 3), "the guard attacks on round three, after the authored duration")
	})
	t.Run("reaction", func(t *testing.T) {
		walk := func(s *sleepScene) []witnessed {
			t.Helper()
			before := len(storyBeats(t, s.mgr, "sess", "alice"))
			out, err := s.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "alice", DeclarationID: currentMoveID(t, s.mgr, "sess", "alice"), Path: []spatial.Position{hexCell(5, 1)}})
			require.NoError(t, err)
			require.Len(t, out.Steps, 1)
			return beatsNamed(storyBeats(t, s.mgr, "sess", "alice")[before:], string(encounter.OutcomeStruck), string(encounter.OutcomeMissed))
		}
		require.Len(t, walk(setup(t, false)), 1, "the same walk provokes the awake guard")
		require.Empty(t, walk(setup(t, true)), "no reaction from the held guard")
	})
}
