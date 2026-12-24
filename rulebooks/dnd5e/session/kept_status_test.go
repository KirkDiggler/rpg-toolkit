// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	keptDamaged       = `{"name":"Held","kept_by":"giver","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"damaged"}],"again":"ignored"}`
	keptConcentration = `{"name":"Held","kept_by":"giver","changes":[{"cannot":["move"]}],"maintenance":[{"concentration":"constitution"}],"again":"ignored"}`
)

type keptRun struct {
	mgr        *session.Manager
	characters *fakeCharacters
	encounters *fakeEncounters
	sessions   *fakeSessions
}

// On a d20, a six plus Alice's attack bonus hits the bear's AC, but a
// six plus the bear's Constitution modifier fails the concentration save.
type keptDice struct{}

func (keptDice) Roll(_ context.Context, sides int) (int, error) { return min(6, sides), nil }

// launchKeptRun borrows the party kitchen's wall so Alice and Bob see the
// cook and Carol does not. Remove the hound: only two receivers are in sight.
func launchKeptRun(t *testing.T, definition, receiver string, rounds int, edits ...func(*scene)) keptRun {
	t.Helper()
	return launchKeptRunWithDriver(t, session.Pass{}, definition, receiver, rounds, edits...)
}

func launchKeptRunWithDriver(t *testing.T, driver session.TurnDriver, definition, receiver string, rounds int, edits ...func(*scene)) keptRun {
	t.Helper()
	return launchKeptRunWith(t, false, driver, definition, receiver, rounds, edits...)
}

// launchKeptRunWith is [launchKeptRunWithDriver] with statuses live or not
// ([session.Config.StatusesLive]).
func launchKeptRunWith(t *testing.T, live bool, driver session.TurnDriver, definition, receiver string, rounds int, edits ...func(*scene)) keptRun {
	t.Helper()
	sc := partyKitchen()
	sc.Field.Sharing = encounter.SharingOwn
	sc.Monsters = sc.Monsters[:1]
	line := receiverLine("hold", receiver)
	grant := line.Grants[0].Consequence.ApplyStatus
	grant.Status = json.RawMessage(definition)
	if rounds > 0 {
		grant.Until = &encounter.StatusUntil{Rounds: rounds}
	}
	sc.Monsters[0].Options = []encounter.Option{line}
	for _, edit := range edits {
		edit(&sc)
	}
	characters := newFakeCharacters(armedFighter("alice"), armedFighter("bob"), armedFighter("carol"))
	encounters, sessions := newFakeEncounters(), newFakeSessions()
	mgr, err := session.NewManager(&session.Config{
		StatusesLive: live, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: keptDice{}, TurnDriver: driver, Sessions: sessions, Encounters: encounters, Characters: characters,
	})
	require.NoError(t, err)
	out := launchScene(t, mgr, sc)
	require.Empty(t, out.Formed)
	return keptRun{mgr: mgr, characters: characters, encounters: encounters, sessions: sessions}
}

func (s keptRun) speak() error { return s.speakTo("cook") }

func (s keptRun) speakTo(target string) error {
	_, err := s.mgr.Speak(context.Background(), &session.SpeakInput{Session: "sess", Member: "alice", Target: target, OptionID: "hold"})
	return err
}

func (s keptRun) wait() error {
	_, err := s.mgr.Wait(context.Background(), &session.WaitInput{Session: "sess", Member: "alice"})
	return err
}

func (s keptRun) given(t *testing.T, reader string) []string {
	t.Helper()
	var members []string
	for _, beat := range beatsNamed(storyBeats(t, s.mgr, "sess", reader), encounter.BeatActivationResult) {
		var payload struct {
			Actor  string
			Result struct{ Name, Kind, Detail string }
		}
		beat.decode(t, &payload)
		if payload.Result.Name == "Held" && payload.Result.Kind == string(encounter.ResultConditionApplied) {
			row := payload.Actor
			if payload.Result.Detail != "" {
				row += ": " + payload.Result.Detail
			}
			members = append(members, row)
		}
	}
	return members
}

func (s keptRun) held(t *testing.T, who string) int {
	t.Helper()
	return heldRowsOf(t, s.mgr, "sess", s.characters, who)
}

func TestKeptGivingR1TellsAtTheReceiversRecord(t *testing.T) {
	t.Run("ordinary control", func(t *testing.T) {
		s := launchKeptRun(t, heldStatus, "speaker", 0)
		require.NoError(t, s.speak())
		require.Equal(t, 1, s.held(t, "alice"))
	})
	s := launchKeptRun(t, keptDamaged, "speaker", 0)
	require.NoError(t, s.speak(), "a kept giving must tell its recipient record and land the line")
	require.Equal(t, 1, s.held(t, "alice"))
	s.readers(t, []string{"alice"}, []string{"alice"}, nil)
	// A six hits Alice's unarmoured AC 12 with this attack modifier.
	s.characters.byID["bob"].AbilityScores[abilities.STR] = 18
	s.strike(t, "bob", "alice")
	require.Equal(t, 1, s.held(t, "alice"), "damage to the receiver does not end the giver's status")
	require.Empty(t, s.ended(t, "alice"))
	s.strike(t, "alice", "cook")
	require.Zero(t, s.held(t, "alice"), "damage to the giver ends the status")
	for _, who := range []string{"alice", "bob"} {
		require.ElementsMatch(t, []string{"alice", "cook"}, s.ended(t, who), who)
	}
	require.Empty(t, s.ended(t, "carol"))
}

func (s keptRun) strike(t *testing.T, attacker, target string) {
	t.Helper()
	out, err := s.mgr.Attack(context.Background(), &session.AttackInput{Session: "sess", Attacker: attacker, Target: target,
		DeclarationID: currentAttackID(t, s.mgr, "sess", attacker)})
	require.NoError(t, err)
	require.Positive(t, out.Damage)
}

func TestKeptGivingR2CountEndsTheGiving(t *testing.T) {
	t.Run("ordinary control", func(t *testing.T) {
		s := launchKeptRun(t, heldStatus, "speaker", 2)
		require.NoError(t, s.speak())
		require.NoError(t, s.wait())
		require.Equal(t, 1, s.held(t, "alice"))
		require.NoError(t, s.wait())
		require.Zero(t, s.held(t, "alice"))
	})
	s := launchKeptRun(t, keptDamaged, "speaker", 2)
	require.NoError(t, s.speak(), "the timed giving must land before its count can run")
	s.readers(t, []string{"alice"}, []string{"alice"}, nil)
	require.NoError(t, s.wait())
	require.Equal(t, 1, s.held(t, "alice"))
	s.endedReaders(t, nil, nil, nil)
	require.NoError(t, s.wait())
	require.Zero(t, s.held(t, "alice"), "the giver's lapse ends the receiver's status")
	s.endedReaders(t, []string{"alice", "cook"}, []string{"alice", "cook"}, nil)
}

func TestKeptGivingR3ConcentrationHoldsBothReceivers(t *testing.T) {
	t.Run("ordinary control", func(t *testing.T) {
		s := launchKeptRun(t, heldStatus, "party_in_sight", 0)
		require.NoError(t, s.speak())
		require.Equal(t, 1, s.held(t, "alice"))
		require.Equal(t, 1, s.held(t, "bob"))
		require.Zero(t, s.held(t, "carol"))
	})
	s := launchKeptRun(t, keptConcentration, "party_in_sight", 0)
	require.NoError(t, s.speak(), "the party giving must land before either benefit can be inspected")
	s.readers(t, []string{"alice", "bob"}, []string{"alice", "bob"}, nil)
	s.endedReaders(t, nil, nil, nil)
	// Already true on the telling-only commit: both sheets show the benefit.
	require.Equal(t, 1, s.held(t, "alice"))
	require.Equal(t, 1, s.held(t, "bob"))
	require.Zero(t, s.held(t, "carol"))
	t.Run("keeper links", func(t *testing.T) {
		apps := s.keeperLinks(t, "cook")
		require.Len(t, apps, 1, "the keeper concentrates on one giving")
		require.ElementsMatch(t, []string{"alice", "bob"}, apps[0].children, "both benefits belong to the same application")
	})
	t.Run("next public verb", func(t *testing.T) {
		require.NoError(t, s.wait(), "the keeper's cast must still load")
	})
	t.Run("concentration breaks", func(t *testing.T) {
		ctx := context.Background()
		out, err := s.mgr.Attack(ctx, &session.AttackInput{Session: "sess", Attacker: "alice", Target: "cook",
			DeclarationID: currentAttackID(t, s.mgr, "sess", "alice")})
		require.NoError(t, err)
		require.Positive(t, out.Damage, "the cook took damage")
		require.Zero(t, s.held(t, "alice"))
		require.Zero(t, s.held(t, "bob"))
		for _, reader := range []struct {
			who  string
			want []string
		}{{"alice", []string{"alice", "bob"}}, {"bob", []string{"alice", "bob"}}, {"carol", []string{"alice", "bob"}}} {
			require.ElementsMatch(t, reader.want, s.ended(t, reader.who), reader.who)
		}
	})
}

type keptLinks struct {
	id       string
	children []string
}

// membersForTest is every member of the run with a stored sheet: the
// session's monsters and the character store's players, in id order.
func (s keptRun) membersForTest() []string {
	var members []string
	for _, npc := range s.sessions.byID["sess"].NPCs {
		members = append(members, npc.ID)
	}
	for id := range s.characters.byID {
		members = append(members, id)
	}
	slices.Sort(members)
	return slices.Compact(members)
}

func (s keptRun) keeperLinks(t *testing.T, keeper string) []keptLinks {
	t.Helper()
	// Read from statuses, the keeper's record of a giving is its <id>-kept
	// status ([status.KeptSuffix]), and the giving's pieces are every other
	// member's status of the same id saved under the same link (the
	// keeper's own concentration shares the link and is not a piece).
	if held := heldOf(t, s.mgr, "sess", keeper); held.Statuses {
		var apps []keptLinks
		for _, record := range held.Saved {
			if !strings.HasSuffix(record.ID, status.KeptSuffix) {
				continue
			}
			app := keptLinks{id: record.Link}
			given := strings.TrimSuffix(record.ID, status.KeptSuffix)
			for _, member := range s.membersForTest() {
				for _, piece := range heldOf(t, s.mgr, "sess", member).Saved {
					if piece.Link == record.Link && piece.ID == given {
						app.children = append(app.children, member)
					}
				}
			}
			apps = append(apps, app)
		}
		return apps
	}
	var apps []keptLinks
	for _, npc := range s.sessions.byID["sess"].NPCs {
		if npc.ID != keeper {
			continue
		}
		for _, blob := range npc.Conditions {
			held, err := conditions.LoadJSON(blob)
			require.NoError(t, err)
			linked, ok := held.(*conditions.LinkedCondition)
			if !ok {
				continue
			}
			info := linked.LinkedApplicationInfo()
			if info.Role != conditions.LinkedCoordinator {
				continue
			}
			app := keptLinks{id: info.ID}
			for _, child := range info.Members {
				app.children = append(app.children, child.Address.MemberID)
			}
			apps = append(apps, app)
		}
		return apps
	}
	t.Fatalf("missing saved keeper %s", keeper)
	return nil
}

// repeatHall has the three readers in two rooms. Through the open door the
// cook sees Bob in the doorway's row, never Carol two rows off it.
func repeatHall(sc *scene) {
	sc.Field.Props = nil
	sc.Endings = nil
	sc.Field.Regions = []encounter.RegionInput{rectRegion("west", 0, 0, 4, 6), rectRegion("east", 4, 0, 4, 6)}
	sc.Field.Walls = hexSeamWallsFrom(4, 0, 6, 1)
	sc.Field.Doors = []encounter.DoorInput{{ID: "door", State: encounter.DoorIsOpen(), Edges: []encounter.DoorEdge{
		{From: hexCell(3, 1), To: hexCell(4, 1)},
	}}}
	sc.Party = []sceneSeat{seatAt("alice", 2, 1), seatAt("bob", 6, 1), seatAt("carol", 6, 4)}
	sc.Monsters[0].At = spatial.Position{X: 1, Y: 1}
}

func (s keptRun) move(t *testing.T, member string, path ...spatial.Position) {
	t.Helper()
	out, err := s.mgr.Move(context.Background(), &session.MoveInput{Session: "sess", Member: member, Path: path})
	require.NoError(t, err)
	require.Len(t, out.Steps, len(path))
}

func (s keptRun) readers(t *testing.T, alice, bob, carol []string) {
	t.Helper()
	for _, r := range []struct {
		who  string
		want []string
	}{{"alice", alice}, {"bob", bob}, {"carol", carol}} {
		require.ElementsMatch(t, r.want, s.given(t, r.who), r.who)
	}
}

func TestKeptGivingAgainJudgesTheGivingNotTheRequestedSet(t *testing.T) {
	for _, again := range []string{"ignored", "starts over"} {
		for _, changed := range []string{"both", "speaker only", "newcomer"} {
			t.Run(again+"/"+changed, func(t *testing.T) {
				definition := strings.Replace(keptDamaged, `"cannot":["move"]`, `"advantage":"saves"`, 1)
				definition = strings.Replace(definition, "ignored", again, 1)
				s := launchKeptRun(t, definition, "party_in_sight", 0, repeatHall)
				require.NoError(t, s.speak())
				require.Equal(t, 1, s.held(t, "alice"))
				require.Equal(t, 1, s.held(t, "bob"))
				require.Zero(t, s.held(t, "carol"))
				initial := []string{"alice", "bob"}
				s.readers(t, initial, initial, []string{"bob"})
				if changed != "both" {
					s.move(t, "bob", hexCell(6, 2), hexCell(6, 3))
				}
				if changed == "newcomer" {
					s.move(t, "carol", hexCell(5, 3), hexCell(5, 2), hexCell(5, 1))
				}
				before := lastSeq(storyBeats(t, s.mgr, "sess", "alice"))
				require.NoError(t, s.speak())
				require.NotEmpty(t, beatsNamed(storyBeatsAfter(t, s.mgr, "sess", "alice", before), encounter.BeatSpeech), "the repeated line still lands")
				if again == "ignored" {
					require.Equal(t, 1, s.held(t, "alice"))
					require.Equal(t, 1, s.held(t, "bob"))
					require.Zero(t, s.held(t, "carol"))
					s.readers(t, initial, initial, []string{"bob"})
					for _, who := range []string{"alice", "bob", "carol"} {
						require.Empty(t, s.ended(t, who), who)
					}
					return
				}
				require.Equal(t, 1, s.held(t, "alice"))
				switch changed {
				case "both":
					require.Equal(t, 1, s.held(t, "bob"))
					want := []string{"alice", "bob", "alice: starts over", "bob: starts over"}
					s.readers(t, want, want, []string{"bob", "bob: starts over"})
					s.endedReaders(t, nil, nil, nil)
				case "speaker only":
					require.Zero(t, s.held(t, "bob"))
					s.readers(t, []string{"alice", "bob", "alice: starts over"}, initial, []string{"bob"})
					s.endedReaders(t, nil, []string{"bob"}, []string{"bob"})
				case "newcomer":
					require.Zero(t, s.held(t, "bob"))
					require.Equal(t, 1, s.held(t, "carol"))
					s.readers(t, []string{"alice", "bob", "alice: starts over", "carol"}, []string{"alice", "bob", "carol"}, []string{"bob", "alice: starts over", "carol"})
					require.Empty(t, s.ended(t, "alice"))
					require.Equal(t, []string{"bob"}, s.ended(t, "bob"))
					require.Equal(t, []string{"bob"}, s.ended(t, "carol"))
				}
			})
		}
	}
}

func TestKeptGivingPartyCountArmsOnTheGiverAndCanRestart(t *testing.T) {
	for _, repeat := range []string{"none", "ignored", "starts over"} {
		t.Run(repeat, func(t *testing.T) {
			definition := keptDamaged
			if repeat == "starts over" {
				definition = strings.Replace(definition, "ignored", repeat, 1)
			}
			s := launchKeptRun(t, definition, "party_in_sight", 2)
			require.NoError(t, s.speak())
			initial := []string{"alice", "bob"}
			s.readers(t, initial, initial, nil)
			timers := s.encounters.byID["sess"].Lapses
			require.Len(t, timers, 1, "one giving has one count")
			require.Equal(t, encounter.MemberID("cook"), timers[0].Member)
			require.Equal(t, s.keeperLinks(t, "cook")[0].id, timers[0].Application)
			require.NoError(t, s.wait())
			require.Equal(t, 1, s.held(t, "alice"))
			require.Equal(t, 1, s.held(t, "bob"))
			if repeat != "none" {
				require.NoError(t, s.speak())
			}
			want := initial
			if repeat == "starts over" {
				want = []string{"alice", "bob", "alice: starts over", "bob: starts over"}
			}
			s.readers(t, want, want, nil)
			s.endedReaders(t, nil, nil, nil)
			require.NoError(t, s.wait())
			if repeat == "starts over" {
				require.Equal(t, 1, s.held(t, "alice"))
				require.Equal(t, 1, s.held(t, "bob"))
				require.NoError(t, s.wait())
			}
			require.Zero(t, s.held(t, "alice"))
			require.Zero(t, s.held(t, "bob"))
			require.Empty(t, s.encounters.byID["sess"].Lapses)
			for _, who := range []string{"alice", "bob"} {
				require.ElementsMatch(t, []string{"alice", "bob", "cook"}, s.ended(t, who), who)
			}
			require.Empty(t, s.ended(t, "carol"))
		})
	}
}

func TestKeptGivingCarriesOutHealsAndWordsForBoth(t *testing.T) {
	definition := strings.Replace(keptDamaged, `"again":"ignored"`, `"when_given":[{"heal":2},"fade_out",{"words":"Take heart."},"fade_in"],"again":"ignored"`, 1)
	s := launchKeptRun(t, definition, "party_in_sight", 0)
	// Leave enough space below the cap to distinguish one heal from two.
	for _, id := range []string{"alice", "bob", "carol"} {
		s.characters.byID[id].HitPoints = 12
	}
	require.NoError(t, s.speak())
	s.readers(t, []string{"alice", "bob"}, []string{"alice", "bob"}, nil)
	s.endedReaders(t, nil, nil, nil)
	// Alice and Bob get their private words; Carol sees neither word nor heal.
	for _, reader := range []struct {
		who   string
		heals int
		words []string
	}{{"alice", 14, []string{"Take heart."}}, {"bob", 14, []string{"Take heart."}}, {"carol", 12, nil}} {
		sheet, err := s.characters.GetCharacter(context.Background(), reader.who)
		require.NoError(t, err)
		require.Equal(t, reader.heals, sheet.HitPoints, reader.who)
		var words []string
		for _, b := range beatsNamed(storyBeats(t, s.mgr, "sess", reader.who), encounter.BeatShown) {
			if text, ok := b.Fields["words"].(string); ok && text != "" {
				words = append(words, text)
			}
		}
		require.Equal(t, reader.words, words, reader.who)
	}
	require.ElementsMatch(t, []string{"alice", "bob"}, s.keeperLinks(t, "cook")[0].children, "pieces belong to one giving")
}

func TestKeptGivingFromAPropRefusesWithTheGiverReason(t *testing.T) {
	play := func(definition string) (keptRun, error) {
		s := launchKeptRun(t, heldStatus, "speaker", 0, func(sc *scene) {
			prop := offerProp(2, false)
			line := sc.Monsters[0].Options[0]
			line.ID, line.Do, line.Say = "read", "You read the tablet.", ""
			prop.Options = []encounter.Option{line}
			sc.Field.Props = append(sc.Field.Props, *prop)
		})
		// Introduce the bad giving after launch to model a site that changes under a running session.
		if definition != heldStatus {
			ctx := context.Background()
			saved, err := s.encounters.GetEncounter(ctx, "sess")
			require.NoError(t, err)
			sites := encounter.DefaultSites()
			original, err := sites.Site(ctx, &encounter.SiteInput{Hash: saved.SiteHash})
			require.NoError(t, err)
			piece := original.Site.Data()
			i := slices.IndexFunc(piece.Field.Props, func(prop encounter.PropData) bool { return prop.ID == "tablet" })
			require.NotEqual(t, -1, i)
			piece.Field.Props[i].Options[0].Grants[0].Consequence.ApplyStatus.Status = json.RawMessage(definition)
			changed, err := sites.Site(ctx, &encounter.SiteInput{Data: &piece})
			require.NoError(t, err)
			require.NotEqual(t, saved.SiteHash, changed.Site.Hash())
			saved.SiteHash = changed.Site.Hash()
			require.NoError(t, s.encounters.SaveEncounter(ctx, "sess", saved))
		}
		_, err := s.mgr.Interact(context.Background(), &session.InteractInput{Session: "sess", Actor: "alice", Prop: "tablet", OptionID: "read"})
		return s, err
	}
	control, err := play(heldStatus)
	require.NoError(t, err)
	require.Equal(t, 1, control.held(t, "alice"))
	s, err := play(keptDamaged)
	require.ErrorIs(t, err, session.ErrNoSheet)
	require.ErrorContains(t, err, `is kept up by its giver "tablet", who has no sheet to keep it on`)
	require.Zero(t, s.held(t, "alice"))
}

func TestKeptGivingFromATableRecordsTheGiverReason(t *testing.T) {
	s := contestScene(t, contestSite("tipsy", tipsyBlock))
	// Introduce the bad giving after launch to model a site that changes under a running session.
	ctx := context.Background()
	saved, err := s.encs.GetEncounter(ctx, "sess")
	require.NoError(t, err)
	require.Len(t, saved.GameStatuses, 1)
	require.Equal(t, "tipsy", saved.GameStatuses[0].ID)
	saved.GameStatuses[0].Status = json.RawMessage(strings.Replace(keptDamaged, `"Held"`, `"Tipsy"`, 1))
	require.NoError(t, s.encs.SaveEncounter(ctx, "sess", saved))
	_, err = s.play("alice", contestMove, 1)
	require.NoError(t, err, "the game runs, and refuses only the giving")
	require.Zero(t, s.holdsStatus("alice", tipsyName))
	refusals := recordStepsOf(t, s, tableplay.StepStatusRefused)
	require.Len(t, refusals, 1)
	require.Equal(t, []string{"The table has no sheet to keep this status on."}, refusals[0].Detail)
}

func TestKeptGivingStateDoesNotSplitAPartyAcrossAnEarlierGrant(t *testing.T) {
	s := launchKeptRun(t, keptDamaged, "party_in_sight", 0, func(sc *scene) {
		cook := &sc.Monsters[0]
		partyGrant := *cook.Options[0].Grants[0].Consequence.ApplyStatus
		otherGrant := encounter.StatusGrant{ID: "ordinary", To: "the_one_named", Status: json.RawMessage(
			`{"name":"Ordinary","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"run"}],"again":"ignored"}`)}
		cook.Options[0].Grants[0].Consequence = encounter.Consequence{Recognize: &encounter.Recognition{
			Topic: "ready", Holder: encounter.RecognitionSpokenTo, About: encounter.RecognitionSpeaker,
		}}
		cook.Behaviors = ordinaryBehavior(fixtureCombatTable())
		cook.Behaviors.Instances[0].Instance.Recipe.States = map[string]machine.State{
			"ready":    {Transitions: []machine.Transition{{On: "topic:ready", To: "blessing"}}},
			"blessing": {},
		}
		cook.Outcomes = map[string][]encounter.Consequence{"blessing": {
			{ApplyStatus: &otherGrant}, {ApplyStatus: &partyGrant},
		}}
	})
	// Bob triggers the state and receives the first ordinary grant. The
	// following kept grant's Alice/Bob party overlaps at its second receiver.
	_, err := s.mgr.Speak(context.Background(), &session.SpeakInput{Session: "sess", Member: "bob", Target: "cook", OptionID: "hold"})
	require.NoError(t, err)
	links := s.keeperLinks(t, "cook")
	require.Len(t, links, 1)
	require.ElementsMatch(t, []string{"alice", "bob"}, links[0].children)
	require.Equal(t, 1, s.held(t, "alice"))
	require.Equal(t, 1, s.held(t, "bob"))
	require.Zero(t, s.held(t, "carol"))
	s.readers(t, []string{"alice", "bob"}, []string{"alice", "bob"}, nil)
}

// This is a find-out, not a new stacking rule. The same authored status
// appears under two different givers, each of whom can end only their own.
func TestKeptGivingTwoGiversExistingRule(t *testing.T) {
	definition := strings.Replace(keptDamaged, `"cannot":["move"]`, `"max_hit_points":5`, 1)
	s := launchKeptRun(t, definition, "speaker", 0, func(sc *scene) {
		other := sc.Monsters[0]
		other.ID, other.MemberID, other.At = "other-cook", "other-cook", spatial.Position{X: 2}
		sc.Monsters = append(sc.Monsters, other)
	})
	maxHP := func() int {
		t.Helper()
		sheet, err := s.characters.GetCharacter(context.Background(), "alice")
		require.NoError(t, err)
		loaded, err := character.Load(context.Background(), sheet)
		require.NoError(t, err)
		return loaded.GetMaxHitPoints()
	}
	initial := maxHP()
	require.NoError(t, s.speak())
	require.Equal(t, initial+5, maxHP())
	require.NoError(t, s.speakTo("other-cook"))
	require.Equal(t, 2, s.held(t, "alice"))
	require.Equal(t, initial+10, maxHP(), "each giving contributes its add")
	first := s.keeperLinks(t, "cook")
	second := s.keeperLinks(t, "other-cook")
	require.Len(t, first, 1)
	require.Len(t, second, 1)
	require.NotEqual(t, first[0].id, second[0].id)
	s.strike(t, "alice", "cook")
	require.Equal(t, 1, s.held(t, "alice"))
	require.Equal(t, initial+5, maxHP())
	_, err := s.mgr.Dissolve(context.Background(), &session.DissolveInput{Session: "sess", Member: "alice", Cause: session.ByDecision()})
	require.NoError(t, err)
	s.strike(t, "alice", "other-cook")
	require.Zero(t, s.held(t, "alice"))
	require.Equal(t, initial, maxHP())
}

func (s keptRun) endedReaders(t *testing.T, alice, bob, carol []string) {
	t.Helper()
	for _, r := range []struct {
		who  string
		want []string
	}{{"alice", alice}, {"bob", bob}, {"carol", carol}} {
		require.ElementsMatch(t, r.want, s.ended(t, r.who), r.who)
	}
}

func (s keptRun) ended(t *testing.T, reader string) []string {
	t.Helper()
	out, err := s.mgr.Acts(context.Background(), &session.ActsInput{Session: "sess", Member: reader})
	require.NoError(t, err)
	var members []string
	for _, act := range out.Acts {
		if state, ok := act.Body.(session.StateChange); ok && state.Condition != nil && state.Condition.Name == "Held" {
			members = append(members, state.Party.ID)
		}
	}
	return members
}
