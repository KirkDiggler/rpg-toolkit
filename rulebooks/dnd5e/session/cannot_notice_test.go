// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const unnoticingStatus = `{"name":"Unnoticing","changes":[{"cannot":["notice"]}],"maintenance":[{"ends_on":"run"}],"again":"ignored"}`
const noticeFaction encounter.FactionID = "watch"

type noticeRun struct {
	t          *testing.T
	mgr        *session.Manager
	config     session.Config
	encounters *fakeEncounters
}

func launchNoticeRun(t *testing.T, sc scene, driver session.TurnDriver) *noticeRun {
	t.Helper()
	return launchNoticeRunWith(t, sc, driver, false)
}

// launchNoticeRunWith is [launchNoticeRun] with statuses live or not
// ([session.Config.StatusesLive]).
func launchNoticeRunWith(t *testing.T, sc scene, driver session.TurnDriver, live bool) *noticeRun {
	t.Helper()
	encounters := newFakeEncounters()
	cfg := session.Config{
		StatusesLive: live, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: driver, Sessions: newFakeSessions(), Encounters: encounters,
		Characters: newFakeCharacters(armedFighter("alice"), armedFighter("bob")),
	}
	mgr, err := session.NewManager(&cfg)
	require.NoError(t, err)
	launchScene(t, mgr, sc)
	return &noticeRun{t: t, mgr: mgr, config: cfg, encounters: encounters}
}

func noticeGuard(col, row int) dungeonspec.MonsterPlacement {
	g := monsterAt("guard", refs.Monsters.Goblin().String(), col, row)
	g.Faction = string(noticeFaction)
	g.Behaviors = nil
	dullGuard := cookLineUntil("dull-guard", "unnoticing", unnoticingStatus, 2)
	dullGuard.Grants[0].Consequence.ApplyStatus.To = "spoken_to"
	g.Options = []encounter.Option{
		dullGuard,
		cookLineUntil("dull-me", "unnoticing", unnoticingStatus, 2),
		{ID: "chat", Say: "News from the road."},
	}
	return g
}

func noticeHall() encounter.FieldInput {
	return encounter.FieldInput{
		Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 5)},
		Factions: []encounter.FactionInput{{ID: noticeFaction}},
		Dispositions: []encounter.DispositionInput{{
			Between: [2]encounter.FactionID{noticeFaction, encounter.FactionParty}, Stance: encounter.StanceNeutral,
		}},
	}
}

func (r *noticeRun) say(who, target, line string) error {
	_, err := r.mgr.Speak(context.Background(), &session.SpeakInput{Session: "sess", Member: who, Target: target, OptionID: line})
	return err
}

func (r *noticeRun) walk(who string, cells ...spatial.Position) *session.MoveOutput {
	r.t.Helper()
	out, err := r.mgr.Move(context.Background(), &session.MoveInput{Session: "sess", Member: who, Path: cells})
	require.NoError(r.t, err)
	return out
}

func (r *noticeRun) wait(who string) {
	r.t.Helper()
	_, err := r.mgr.Wait(context.Background(), &session.WaitInput{Session: "sess", Member: who})
	require.NoError(r.t, err)
}

func (r *noticeRun) view(who string) *session.ViewOutput {
	r.t.Helper()
	v, err := r.mgr.View(context.Background(), &session.ViewInput{Session: "sess", Member: who})
	require.NoError(r.t, err)
	return v
}

// Compare all fields against the full host, not just the visible cells.
func (r *noticeRun) compareCurrentViews() {
	r.t.Helper()
	cfg := r.config
	repo := &currentReadRepo{fakeEncounters: r.encounters}
	cfg.Encounters = repo
	reader, err := session.NewManager(&cfg)
	require.NoError(r.t, err)
	for _, member := range []string{"alice", "bob"} {
		got, err := reader.View(context.Background(), &session.ViewInput{Session: "sess", Member: member})
		require.NoError(r.t, err)
		require.Equal(r.t, r.view(member), got, member)
	}
	require.Zero(r.t, repo.fullReads)
}

func (r *noticeRun) mark(who string) uint64 {
	r.t.Helper()
	return lastSeq(storyBeats(r.t, r.mgr, "sess", who))
}

func (r *noticeRun) words(who string) []string {
	r.t.Helper()
	out, err := r.mgr.Acts(context.Background(), &session.ActsInput{Session: "sess", Member: who})
	require.NoError(r.t, err)
	var words []string
	for _, a := range out.Acts {
		if line, ok := a.Body.(session.SpeechAct); ok && line.Option == "chat" {
			// Include a voice-only version if it identifies this option.
			if line.Words != nil {
				words = append(words, *line.Words)
			} else {
				words = append(words, "voice only")
			}
		}
	}
	return words
}

func TestCannotNoticeGuardHailAndWitnessPinsControls(t *testing.T) {
	newHall := func(t *testing.T) *noticeRun {
		t.Helper()
		g := noticeGuard(4, 1)
		g.Behaviors = ordinaryBehavior(encounter.Table{"hail": {{Weight: 1, Say: "State your business."}}})
		g.Behaviors.Instances[0].Instance.Recipe.States["ready"] = machine.State{Transitions: []machine.Transition{{
			On: "approached", When: &machine.Guard{Scope: &machine.ScopeLeaf{Within: 2}}, Do: []machine.Act{{Pick: "hail"}},
		}}}
		return launchNoticeRun(t, scene{Field: noticeHall(), Party: []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 4, 2)},
			Monsters: []dungeonspec.MonsterPlacement{g}}, session.Driver())
	}
	awake := newHall(t)
	require.Equal(t, []string{"guard"}, awake.walk("alice", hexCell(2, 1)).Hailed)
	require.NoError(t, awake.say("bob", "guard", "chat"))
	s := newHall(t)
	require.NoError(t, s.say("bob", "guard", "dull-guard"))
	require.Empty(t, s.walk("alice", hexCell(2, 1)).Hailed)
	err := s.say("bob", "guard", "chat")
	require.ErrorIs(t, err, session.ErrUnwitnessed)
	require.EqualError(t, err, `speak: target "guard" cannot see the actor: target did not witness the actor`)
	s.walk("alice", hexCell(1, 1))
	s.wait("bob")
	s.wait("bob")
	require.Equal(t, []string{"guard"}, s.walk("alice", hexCell(2, 1)).Hailed, "hail comes back after lapse")
}

func TestCannotNoticeGuardDoesNotHearAForcedDoorOrFollowIt(t *testing.T) {
	setup := func(t *testing.T) *noticeRun {
		t.Helper()
		g := noticeGuard(8, 1)
		g.Ref = refs.Monsters.Bandit().String() // passive 10 carries a crash across one open door
		g.Behaviors = ordinaryBehavior(encounter.Table{encounter.AnswerTime: {{
			Weight: 1, When: []encounter.When{{Heard: &encounter.HeardWhen{
				Kind: behavior.Name{Literal: encounter.SoundCrash}, Within: 6,
			}}}, Toward: &encounter.Selector{Word: encounter.SelectorSound},
		}}})
		field := noticeHall()
		field.Regions = []encounter.RegionInput{rectRegion("hall", 0, 0, 6, 5), rectRegion("room", 6, 0, 5, 5)}
		field.Walls = slices.DeleteFunc(hexSeamWallsFrom(6, 0, 5, 1), func(w encounter.WallInput) bool {
			return w.From.Y == 2 && w.To.Y == 2
		})
		lock := encounter.DoorIsLocked(encounter.Lock{Approaches: []encounter.CheckApproach{{Ability: "str", DC: 1}}})
		field.Doors = []encounter.DoorInput{
			{ID: "north", Edges: []encounter.DoorEdge{{From: hexCell(5, 1), To: hexCell(6, 1)}}, State: lock},
			{ID: "south", Edges: []encounter.DoorEdge{{From: hexCell(5, 2), To: hexCell(6, 2)}}, State: lock},
		}
		return launchNoticeRun(t, scene{Field: field, Party: []sceneSeat{seatAt("alice", 5, 1), seatAt("bob", 8, 2)},
			Monsters: []dungeonspec.MonsterPlacement{g}}, session.Driver())
	}
	force := func(s *noticeRun, door string) []string {
		t.Helper()
		out, err := s.mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: "alice", Door: door})
		require.NoError(t, err)
		require.True(t, out.Beaten)
		// Only players get a narration row. A creature's heard fact is
		// retained on its sound channel, where its machine can read it.
		require.Empty(t, beatsNamed(storyBeats(t, s.mgr, "sess", "guard"), encounter.BeatHeard))
		var kinds []string
		for _, topics := range s.encounters.byID["sess"].Perception.Intel.Holdings["member|guard"] {
			h := topics[""]
			if h.Channel != "sounds" {
				continue
			}
			var payload struct{ Kind string }
			require.NoError(t, json.Unmarshal(h.Payload, &payload))
			if payload.Kind == encounter.SoundCrash {
				kinds = append(kinds, payload.Kind)
			}
		}
		return kinds
	}
	at := func(s *noticeRun) spatial.Position { return persistedMonsterPosition(t, s.encounters, "guard") }
	awake := setup(t)
	before := at(awake)
	require.Equal(t, []string{encounter.SoundCrash}, force(awake, "north"), "the guard holds the sound when he heard it")
	awake.wait("alice")
	require.NotEqual(t, before, at(awake), "the heard-conditioned row fired")
	s := setup(t)
	require.NoError(t, s.say("bob", "guard", "dull-guard"))
	before = at(s)
	t.Run("held sound", func(t *testing.T) { require.Empty(t, force(s, "north")) })
	s.wait("alice")
	t.Run("machine", func(t *testing.T) { require.Equal(t, before, at(s)) })
	s.wait("alice")
	s.wait("alice")
	s.walk("alice", hexCell(5, 2))
	require.Contains(t, force(s, "south"), encounter.SoundCrash, "he hears again after lapse")
}

func TestCannotNoticeGuardMissesAnOverheardLine(t *testing.T) {
	setup := func(t *testing.T) *noticeRun {
		t.Helper()
		g := noticeGuard(4, 1)
		cook := noticeGuard(3, 2)
		cook.ID, cook.MemberID = "cook", "cook"
		field := noticeHall()
		field.Sharing = encounter.SharingOwn
		return launchNoticeRun(t, scene{Field: field, Party: []sceneSeat{seatAt("alice", 3, 1), seatAt("bob", 4, 2)},
			Monsters: []dungeonspec.MonsterPlacement{g, cook}}, session.Pass{})
	}
	readers := func(s *noticeRun, guard []string) {
		t.Helper()
		// Alice speaks; the cook is addressed; Bob and the awake guard each
		// witness and hear the same utterance. SharingOwn borrows no rows.
		for _, rc := range []struct {
			member string
			want   []string
		}{
			{"alice", []string{"News from the road."}}, {"cook", []string{"News from the road."}},
			{"bob", []string{"News from the road."}}, {"guard", guard},
		} {
			require.Equal(t, rc.want, s.words(rc.member), rc.member)
		}
	}
	awake := setup(t)
	require.NoError(t, awake.say("alice", "cook", "chat"))
	readers(awake, []string{"News from the road."})
	s := setup(t)
	require.NoError(t, s.say("bob", "guard", "dull-guard"))
	before := s.mark("guard")
	require.NoError(t, s.say("alice", "cook", "chat"))
	readers(s, nil)
	require.Empty(t, beatsNamed(storyBeatsAfter(t, s.mgr, "sess", "guard", before), encounter.BeatSpeech), "not even an unidentified voice reached the guard")
}

func TestCannotNoticeGuardDoesNotJudgeSneakPinsControl(t *testing.T) {
	setup := func(t *testing.T, held bool) *noticeRun {
		t.Helper()
		g := noticeGuard(9, 1)
		west := 270.0
		g.FacingDegrees = &west
		field := noticeHall()
		field.Regions = []encounter.RegionInput{rectRegion("hall", 0, 0, 6, 5), rectRegion("room", 6, 0, 6, 5)}
		field.Walls = hexSeamWallsFrom(6, 0, 5, 1)
		field.Doors = []encounter.DoorInput{{ID: "door", Edges: []encounter.DoorEdge{{From: hexCell(5, 1), To: hexCell(6, 1)}}, State: encounter.DoorIsOpen()}}
		s := launchNoticeRun(t, scene{Field: field, Party: []sceneSeat{seatAt("alice", 2, 3), seatAt("bob", 9, 2)},
			Monsters: []dungeonspec.MonsterPlacement{g}}, session.Pass{})
		if held {
			require.NoError(t, s.say("bob", "guard", "dull-guard"))
		}
		_, err := s.mgr.SetSneaking(context.Background(), &session.SetSneakingInput{Session: "sess", Member: "alice", Sneaking: true})
		require.NoError(t, err)
		s.walk("alice", hexCell(2, 2), hexCell(2, 1))
		return s
	}
	awake := setup(t, false)
	require.NotEmpty(t, beatsNamed(storyBeats(t, awake.mgr, "sess", "alice"), encounter.BeatSnuck))
	require.Contains(t, awake.encounters.byID["sess"].SneakVerdicts["alice"], encounter.MemberID("guard"))
	s := setup(t, true)
	require.Empty(t, beatsNamed(storyBeats(t, s.mgr, "sess", "alice"), encounter.BeatSnuck))
	require.NotContains(t, s.encounters.byID["sess"].SneakVerdicts["alice"], encounter.MemberID("guard"))
}

func TestCannotNoticePlayerKeepsOnlyOwnSightAndReadsBySharing(t *testing.T) {
	for _, sharing := range []encounter.Sharing{encounter.SharingOwn, ""} {
		name := "default-shared-view"
		if sharing == encounter.SharingOwn {
			name = "own"
		}
		t.Run(name, func(t *testing.T) {
			setup := func(t *testing.T) *noticeRun {
				t.Helper()
				field := noticeHall()
				field.Sharing = sharing
				open := false
				field.Props = []encounter.PropInput{{ID: "tablet", Ref: "test:props:tablet", At: spatial.Position{X: 3}, Holdable: true, BlocksLineOfSight: &open, BlocksMovement: &open}}
				return launchNoticeRun(t, scene{Field: field, Party: []sceneSeat{seatAt("alice", 2, 1), seatAt("bob", 3, 1)},
					Monsters: []dungeonspec.MonsterPlacement{noticeGuard(2, 2)}}, session.Pass{})
			}
			awake := setup(t)
			awake.compareCurrentViews()
			view := awake.view("alice")
			require.Greater(t, len(view.VisibleCells), 1)
			require.True(t, slices.ContainsFunc(view.Sightings, func(s session.Sighting) bool { return s.Subject == "bob" && len(s.CurrentVia) > 0 }))
			require.True(t, slices.ContainsFunc(view.Props, func(s session.PropSighting) bool { return len(s.CurrentVia) > 0 }))
			require.NoError(t, awake.say("bob", "guard", "chat"))
			require.Equal(t, []string{"News from the road."}, awake.words("alice"))
			s := setup(t)
			require.NoError(t, s.say("alice", "guard", "dull-me"))
			s.compareCurrentViews()
			view = s.view("alice")
			require.Equal(t, []spatial.Position{hexCell(2, 1)}, view.VisibleCells, "map cells are never borrowed")
			for _, member := range view.Sightings {
				if member.Subject == "bob" || member.Subject == "guard" {
					require.Empty(t, member.CurrentVia, member.Subject)
				}
			}
			for _, prop := range view.Props {
				require.Empty(t, prop.CurrentVia, "prop memory is not a current sighting")
			}
			before := s.mark("alice")
			require.NoError(t, s.say("bob", "guard", "chat"))
			// Encounter audience: Bob (speaker) and guard (addressee) only;
			// party sharing: Alice reads Bob's words only at the default dial.
			t.Run("encounter audience", func(t *testing.T) {
				require.Empty(t, beatsNamed(storyBeatsAfter(t, s.mgr, "sess", "alice", before), encounter.BeatSpeech))
			})
			t.Run("party story", func(t *testing.T) {
				for _, who := range []string{"bob", "guard"} {
					require.Equal(t, []string{"News from the road."}, s.words(who), who)
				}
				if sharing == encounter.SharingOwn {
					require.Empty(t, s.words("alice"))
				} else {
					require.Equal(t, []string{"News from the road."}, s.words("alice"))
				}
			})
			s.wait("alice")
			s.wait("alice")
			require.Greater(t, len(s.view("alice").VisibleCells), 1, "sight returns after lapse")
			s.compareCurrentViews()
			acts, err := s.mgr.Acts(context.Background(), &session.ActsInput{Session: "sess", Member: "alice"})
			require.NoError(t, err)
			require.True(t, slices.ContainsFunc(acts.Acts, func(a session.Act) bool {
				state, ok := a.Body.(session.StateChange)
				return ok && state.Party.ID == "alice" && state.Condition != nil && state.Condition.Name == "Unnoticing"
			}), "Alice still reads her own status ending")
			before = s.mark("alice")
			require.NoError(t, s.say("bob", "guard", "chat"))
			require.NotEmpty(t, beatsNamed(storyBeatsAfter(t, s.mgr, "sess", "alice", before), encounter.BeatSpeech), "her own perception supplies the row again")
		})
	}
}

// On a neutral herald's news, the watch turns hostile. Teaching the news
// from behind a wall keeps Alice's walk the first possible contact.
func TestCannotNoticeHostileGuardFirstContactPinsControl(t *testing.T) {
	for _, held := range []bool{false, true} {
		name := "awake"
		if held {
			name = "held"
		}
		t.Run(name, func(t *testing.T) {
			g := noticeGuard(8, 1)
			west := 270.0
			g.FacingDegrees = &west
			g.Options[0].Grants[0].Consequence.ApplyStatus.Until.Rounds = 8
			field := noticeHall()
			field.Regions = []encounter.RegionInput{rectRegion("hall", 0, 0, 6, 5), rectRegion("room", 6, 0, 6, 5)}
			field.Walls = hexSeamWallsFrom(6, 0, 5, 1)
			field.Doors = []encounter.DoorInput{{ID: "door", Edges: []encounter.DoorEdge{{From: hexCell(5, 1), To: hexCell(6, 1)}},
				State: encounter.DoorIsOpen()}}
			herald := noticeHerald(&field, 2, 4)
			s := launchNoticeRun(t, scene{Field: field, Party: []sceneSeat{seatAt("alice", 2, 3), seatAt("bob", 9, 2)},
				Monsters: []dungeonspec.MonsterPlacement{g, herald}}, session.Pass{})
			if held {
				require.NoError(t, s.say("bob", "guard", "dull-guard"))
			}
			_, err := s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "bob"})
			require.NoError(t, err)
			require.NoError(t, s.say("alice", "herald", "alarm"))
			require.Empty(t, s.encounters.byID["sess"].Bubbles, "no contact yet")
			out := s.walk("alice", hexCell(2, 2), hexCell(2, 1))
			guardSight := func(s session.Sighting) bool {
				return s.Subject == "guard" && len(s.CurrentVia) > 0 && s.Stance == string(encounter.StanceHostile)
			}
			require.True(t, slices.ContainsFunc(s.view("alice").Sightings, guardSight), "Alice sees a hostile guard")
			guardSeesAlice := slices.ContainsFunc(s.view("guard").Sightings, func(s session.Sighting) bool {
				return s.Subject == "alice" && len(s.CurrentVia) > 0
			})
			if held {
				require.False(t, guardSeesAlice)
				require.Nil(t, out.Formed, "player-only sight gets the drop; it does not start a fight")
				require.Empty(t, s.encounters.byID["sess"].Bubbles)
			} else {
				require.True(t, guardSeesAlice)
				require.NotNil(t, out.Formed, "mutual sight forms a fight")
				require.Len(t, s.encounters.byID["sess"].Bubbles, 1)
			}
		})
	}
}

// noticeHerald supplies a public stance switch without changing sight or
// requiring Alice to attack. The neutral herald is its own faction's mind.
func noticeHerald(field *encounter.FieldInput, col, row int) dungeonspec.MonsterPlacement {
	const heralds = "heralds"
	const alarm = "alarm"
	herald := monsterAt("herald", refs.Monsters.Bandit().String(), col, row)
	herald.Faction, herald.Behaviors = heralds, nil
	herald.Options = []encounter.Option{{ID: alarm, Say: "Sound the alarm.", Success: []encounter.Answer{{Weight: 1, Fact: alarm}}}}
	field.Factions = append(field.Factions, encounter.FactionInput{ID: heralds, Mind: "herald"})
	pair := [2]encounter.FactionID{heralds, noticeFaction}
	field.Dispositions[0].Until = []encounter.UntilStep{{When: encounter.TriggerStance{Between: pair, Stance: encounter.StanceHostile}}}
	field.Dispositions = append(field.Dispositions,
		encounter.DispositionInput{Between: [2]encounter.FactionID{heralds, encounter.FactionParty}, Stance: encounter.StanceNeutral},
		encounter.DispositionInput{Between: pair, Stance: encounter.StanceNeutral,
			Until: []encounter.UntilStep{{When: encounter.TriggerFact{Fact: alarm}}}},
	)
	return herald
}

func TestCannotNoticePlayerStillReadsHitOnThemPinsControl(t *testing.T) {
	g := noticeGuard(2, 2)
	g.Options[1].Grants[0].Consequence.ApplyStatus.Until.Rounds = 8
	g.Behaviors = ordinaryBehavior(encounter.Table{encounter.AnswerTime: {{Weight: 1, Attack: &encounter.Selector{Word: encounter.SelectorEnemy}}}})
	field := noticeHall()
	field.Sharing = encounter.SharingOwn
	herald := noticeHerald(&field, 1, 1)
	s := launchNoticeRun(t, scene{Field: field, Party: []sceneSeat{seatAt("alice", 2, 1)},
		Monsters: []dungeonspec.MonsterPlacement{g, herald}}, session.Driver())
	require.NoError(t, s.say("alice", "guard", "dull-me"))
	require.NoError(t, s.say("alice", "herald", "alarm"))
	require.Len(t, s.encounters.byID["sess"].Bubbles, 1, "the guard spots Alice and starts the fight")
	_, err := s.mgr.EndTurn(context.Background(), &session.EndTurnInput{Session: "sess", Member: "alice",
		DeclarationID: currentEndTurnID(t, s.mgr, "sess", "alice")})
	require.NoError(t, err)
	require.Equal(t, []spatial.Position{hexCell(2, 1)}, s.view("alice").VisibleCells, "Alice was still held on the guard's turn")
	acts, err := s.mgr.Acts(context.Background(), &session.ActsInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	require.True(t, slices.ContainsFunc(acts.Acts, func(a session.Act) bool {
		hit, ok := a.Body.(session.AttackAct)
		return ok && hit.To.ID == "alice" && hit.Damage > 0
	}), "the target still reads the hit at sharing: own")
}

func TestCannotNoticeSheetFactsCarryNamesAndLivePassive(t *testing.T) {
	for _, member := range []string{"alice", "guard"} {
		t.Run(member, func(t *testing.T) {
			s := launchNoticeRun(t, scene{Field: noticeHall(), Party: []sceneSeat{seatAt("alice", 2, 1), seatAt("bob", 3, 1)},
				Monsters: []dungeonspec.MonsterPlacement{noticeGuard(2, 2)}}, session.Pass{})
			facts := func() encounter.SheetFacts {
				t.Helper()
				got, err := session.SheetFactsForTest(context.Background(), s.mgr, "sess", member)
				require.NoError(t, err)
				return got
			}
			require.Positive(t, facts().PassivePerception)
			require.Empty(t, facts().CannotNotice)
			if member == "alice" {
				require.NoError(t, s.say("alice", "guard", "dull-me"))
			} else {
				require.NoError(t, s.say("bob", "guard", "dull-guard"))
			}
			got := facts()
			t.Run("names", func(t *testing.T) { require.Equal(t, []string{"Unnoticing"}, got.CannotNotice) })
			t.Run("passive", func(t *testing.T) { require.Zero(t, got.PassivePerception) })
		})
	}
}
