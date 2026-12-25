// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// a_status_gives_disadvantage_test.go is rpg-project#1553 (story #1448): a
// status whose change is `disadvantage: ...`, given by a line, makes its
// holder's d20 rolls (or the rolls against them) at disadvantage through the
// session's own doors. Played on the small site
// testdata/a-status-gives-disadvantage-walk.yaml, never the castle.
//
// Each test builds its fixture (two sheets, the launched site, the text of the
// site it needs) BEFORE its first door. After the first door every change of
// state comes through a door: a line said (`Speak`) gives a status, a decided
// swing (`Attack`) starts the fight and hurts, a short rest (`Rest`) ends a
// status. No stored sheet is written by hand.
//
// The d20s are decided by a queue each test fills before the door it is about
// to use ([queueDice.next]); nothing else is scripted. The queue holds only
// d20s: a die of any other size is a 1, and an empty queue is a 10 that the
// test then sees in the told roll.

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

const (
	disadvantageSitePath = "testdata/a-status-gives-disadvantage-walk.yaml"
	// disadvantageDoor is the servants' door, locked with a strength check of
	// DC 15; alice and bob (STR 16, +3) start beside it.
	disadvantageDoor = "a-status-gives-disadvantage-walk/26369b41-e58f-475d-963a-95086d4cd868"
)

// queueDice decides the d20s: the faces given by [queueDice.next], in order.
type queueDice struct {
	mu    sync.Mutex
	faces []int
	drawn int // d20s drawn, scripted or not
}

func (d *queueDice) Roll(_ context.Context, size int) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if size != 20 {
		return 1, nil
	}
	d.drawn++
	if len(d.faces) == 0 {
		return 10, nil
	}
	face := d.faces[0]
	d.faces = d.faces[1:]
	return face, nil
}

// next decides the d20s the next door draws, in order.
func (d *queueDice) next(faces ...int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.faces = append([]int(nil), faces...)
}

// left is how many decided d20s no door has drawn yet.
func (d *queueDice) left() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.faces)
}

// disScene is the site launched for the sheets given.
type disScene struct {
	t     *testing.T
	mgr   *session.Manager
	chars *fakeCharacters
	acts  *actCapture
	dice  *queueDice
	run   string
}

// newDisScene launches the site for alice and bob. changes are pairs of text
// of the site and its replacement, made before the launch.
func newDisScene(t *testing.T, driver session.TurnDriver, changes ...string) *disScene {
	t.Helper()

	return newDisSceneConfigured(t, driver, nil, changes...)
}

// newDisSceneConfigured is [newDisScene] with a hook on the manager's config (a
// continuation runner, say).
func newDisSceneConfigured(t *testing.T, driver session.TurnDriver, hook func(*session.Config), changes ...string) *disScene {
	t.Helper()
	s := &disScene{t: t, acts: &actCapture{}, dice: &queueDice{}, run: "sess"}
	s.chars = newFakeCharacters(talkingFighter("alice"), talkingFighter("bob"))
	var err error
	sessions := newFakeSessions()
	cfg := &session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(s.acts), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice,
		TurnDriver: driver, Sessions: sessions, Encounters: newFakeEncounters(), Characters: s.chars,
	}
	if hook != nil {
		hook(cfg)
	}
	s.mgr, err = session.NewManager(cfg)
	require.NoError(t, err)
	raw, err := os.ReadFile(disadvantageSitePath)
	require.NoError(t, err)
	text := string(raw)
	for i := 0; i < len(changes); i += 2 {
		require.Contains(t, text, changes[i], "the site has the text being changed")
		text = strings.Replace(text, changes[i], changes[i+1], 1)
	}
	compiled, err := dungeonspec.Load([]byte(text))
	require.NoError(t, err, "the site loads")
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: s.run, DungeonKey: "disadvantage-site", Dungeon: &compiled, Party: []string{"alice", "bob"},
	})
	require.NoError(t, err)
	allOnStatuses(s.chars, sessions, s.run)
	require.True(t, heldOf(t, s.mgr, s.run, "alice").Statuses, "precondition: alice is read from her statuses")
	return s
}

// say is a line said to guard-1, which gives the speaker a status.
func (s *disScene) say(member, line string) {
	s.t.Helper()
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: s.run, Member: member, Target: "guard-1", OptionID: line,
	})
	require.NoError(s.t, err)
}

// holds counts the conditions named name on the member's saved sheet, as the
// host reads it: the sheet's status view.
func (s *disScene) holds(member, name string) int {
	s.t.Helper()
	if held := heldOf(s.t, s.mgr, s.run, member); held.Statuses {
		return titled(held.Rows, name)
	}
	stored, err := s.chars.GetCharacter(context.Background(), member)
	require.NoError(s.t, err)
	loaded, err := character.Load(context.Background(), stored)
	require.NoError(s.t, err)
	view, err := loaded.StatusView(&character.StatusViewInput{})
	require.NoError(s.t, err)
	n := 0
	for _, c := range view.View.Conditions {
		if c.Name == name {
			n++
		}
	}
	return n
}

// unlock is the member's try at the locked door, with the d20s decided.
func (s *disScene) unlock(member string, faces ...int) *session.UnlockOutput {
	s.t.Helper()
	s.dice.next(faces...)
	out, err := s.mgr.Unlock(context.Background(), &session.UnlockInput{Session: s.run, Member: member, Door: disadvantageDoor})
	require.NoError(s.t, err)
	require.Zero(s.t, s.dice.left(), "every decided d20 was drawn")
	return out
}

// doorRoll is the check the member is told their last try at the door made:
// the roll of the door act the member received, the last one that carries one.
func (s *disScene) doorRoll(member string) *session.Roll {
	s.t.Helper()
	var roll *session.Roll
	for _, f := range where[session.DoorAct](s.acts.of(member), func(a session.DoorAct) bool {
		return a.Roll != nil && a.By.ID == member
	}) {
		roll = f.body.Roll
	}
	require.NotNil(s.t, roll, "%s is told the roll of their try at the door", member)
	return roll
}

// beatRule is the keep rule the member's story names on the dice of the last
// beat called name that carries a d20 keep or a straight d20 pool: "" when the
// pool carries no keep record. The beat's own `calculation` is the record.
func (s *disScene) beatRule(member, name string) string {
	s.t.Helper()
	beats := beatsNamed(storyBeats(s.t, s.mgr, s.run, member), name)
	require.NotEmpty(s.t, beats, "%s's story holds a %s beat", member, name)
	var p struct {
		Calculation struct {
			Components []struct {
				Dice *struct {
					OriginalRolls []int `json:"original_rolls"`
					Keep          *struct {
						Rule string `json:"rule"`
					} `json:"keep"`
				} `json:"dice"`
			} `json:"components"`
		} `json:"calculation"`
	}
	require.NoError(s.t, json.Unmarshal(beats[len(beats)-1].Payload, &p))
	for _, c := range p.Calculation.Components {
		if c.Dice != nil && len(c.Dice.OriginalRolls) > 0 {
			if c.Dice.Keep == nil {
				return ""
			}
			return c.Dice.Keep.Rule
		}
	}
	require.FailNow(s.t, "the beat's calculation holds no dice")
	return ""
}

// influences are the names of the roll's sources of the kind.
func influences(roll *session.Roll, kind session.InfluenceKind) []string {
	var names []string
	for _, in := range roll.Influences {
		if in.Kind == kind {
			names = append(names, in.Name)
		}
	}
	return names
}

// rolledD20 is the d20 pool of the roll: the faces first rolled and the faces
// that counted.
func rolledD20(t *testing.T, roll *session.Roll) (rolled, kept []int) {
	t.Helper()
	require.NotEmpty(t, roll.Terms)
	require.Equal(t, 20, roll.Terms[0].DieSize)
	return roll.Terms[0].Rolled, roll.Terms[0].Faces
}

// Test 1. The site loads (the rulebook's `disadvantage` words are accepted at
// this pin), and a member given Cursed by a line holds it: the sheet's status
// view names it once.
func TestASiteWithDisadvantageStatusesLoadsAndALineGivesOne(t *testing.T) {
	s := newDisScene(t, session.Pass{})
	s.say("alice", "curse-me")

	require.Equal(t, 1, s.holds("alice", "Cursed"), "after the line she holds it, once")
}

// Test 2. Cursed makes a strength check at the locked door two d20s with the
// lower kept. 17 and 4 are decided: the kept face is 4, the check totals 7 and
// fails DC 15 where the 17 (total 20) would have beaten it. The told roll
// carries both faces, the disadvantage source named Cursed, and the story beat
// names the rule `disadvantage`. Bob's try at the same door is one d20.
func TestACursedMembersStrengthCheckAtTheDoorIsTwoD20sAndTheLowerCounts(t *testing.T) {
	s := newDisScene(t, session.Pass{})
	s.say("alice", "curse-me")

	out := s.unlock("alice", 17, 4)

	require.False(t, out.Beaten, "the 4 was kept: 4+3 does not reach DC 15")
	require.Equal(t, 7, out.Total)
	require.Equal(t, 15, out.DC)
	roll := s.doorRoll("alice")
	rolled, kept := rolledD20(t, roll)
	require.Equal(t, []int{17, 4}, rolled, "two d20, both faces told")
	require.Equal(t, []int{4}, kept, "the lower is kept")
	require.Equal(t, []string{"Cursed"}, influences(roll, session.InfluenceDisadvantage), "the roll names the status")
	require.Equal(t, "disadvantage", s.beatRule("alice", encounter.BeatDoor), "the story names the rule")

	// Bob, not cursed, at the same door: one d20. The same reader (doorRoll,
	// rolledD20 and influences) showed two d20 and a disadvantage source for
	// alice above; for bob it shows one and none.
	opened := s.unlock("bob", 17)
	require.True(t, opened.Beaten, "his single 17 beats the DC")
	bobRolled, bobKept := rolledD20(t, s.doorRoll("bob"))
	require.Equal(t, []int{17}, bobRolled, "one d20")
	require.Equal(t, []int{17}, bobKept)
	require.Empty(t, influences(s.doorRoll("bob"), session.InfluenceDisadvantage), "no disadvantage source on his roll")
	require.Equal(t, "", s.beatRule("bob", encounter.BeatDoor), "and his beat carries no keep rule")
}

// Test 5. A member given both Cursed (disadvantage on strength checks) and
// Steady (advantage on strength checks) rolls ONE d20 at the door; the told
// roll names both sources and the story beat names the rule `cancelled`. A
// member given Cursed alone, in the same scene, rolls two (the same reader's
// positive).
func TestAdvantageAndDisadvantageOnOneCheckCancelToOneD20(t *testing.T) {
	s := newDisScene(t, session.Pass{})
	s.say("alice", "curse-me")
	s.say("bob", "curse-me")
	s.say("bob", "steady-me")

	alone := s.unlock("alice", 17, 4)
	require.False(t, alone.Beaten)
	aloneRolled, _ := rolledD20(t, s.doorRoll("alice"))
	require.Equal(t, []int{17, 4}, aloneRolled, "Cursed alone: two d20")

	out := s.unlock("bob", 17)

	require.True(t, out.Beaten, "the one d20 is a 17: 17+3 beats DC 15")
	roll := s.doorRoll("bob")
	rolled, kept := rolledD20(t, roll)
	require.Equal(t, []int{17}, rolled, "one d20")
	require.Equal(t, []int{17}, kept)
	require.Equal(t, []string{"Cursed"}, influences(roll, session.InfluenceDisadvantage))
	require.Equal(t, []string{"Steady"}, influences(roll, session.InfluenceAdvantage))
	require.Equal(t, "cancelled", s.beatRule("bob", encounter.BeatDoor))
}

// Test 6. Cursed ends at a short rest taken through the rest door: before the
// rest alice's strength check is two d20 (the reader's positive), after it one.
func TestACursedMembersNextCheckAfterARestIsOneD20(t *testing.T) {
	s := newDisScene(t, session.Pass{})
	s.say("alice", "curse-me")
	first := s.unlock("alice", 17, 4)
	require.False(t, first.Beaten)
	before, _ := rolledD20(t, s.doorRoll("alice"))
	require.Equal(t, []int{17, 4}, before, "before the rest: two d20")
	require.Equal(t, 1, s.holds("alice", "Cursed"))

	_, err := s.mgr.Rest(context.Background(), &session.RestInput{
		Session: s.run, Kind: session.RestShort, Resters: []session.Rester{{Member: "alice"}},
	})
	require.NoError(t, err)
	require.Zero(t, s.holds("alice", "Cursed"), "the status ended at the rest (the reader that showed it once)")

	second := s.unlock("alice", 17)
	require.True(t, second.Beaten)
	after, _ := rolledD20(t, s.doorRoll("alice"))
	require.Equal(t, []int{17}, after, "after the rest: one d20")
}

// swing is the member's swing at the target through the Attack door, the d20s
// decided.
func (s *disScene) swing(attacker, target string, faces ...int) *session.AttackOutput {
	s.t.Helper()
	ctx := context.Background()
	var id string
	for _, d := range offeredTo(s.t, s.mgr, s.run, attacker) {
		if d.Verb == session.VerbAttack {
			id = d.ID
		}
	}
	require.NotEmpty(s.t, id, "%s is offered a swing", attacker)
	s.dice.next(faces...)
	out, err := s.mgr.Attack(ctx, &session.AttackInput{Session: s.run, Attacker: attacker, Target: target, DeclarationID: id})
	require.NoError(s.t, err)
	return out
}

func offeredTo(t *testing.T, mgr *session.Manager, run, member string) []session.Declaration {
	t.Helper()
	out, err := mgr.Afford(context.Background(), &session.AffordInput{Session: run, Member: member})
	require.NoError(t, err)
	return out.Declarations
}

// attackRoll is the roll of the last swing the member was told of, by the
// attacker at the target.
func (s *disScene) attackRoll(member, by, to string) *session.Roll {
	s.t.Helper()
	var roll *session.Roll
	for _, f := range where[session.AttackAct](s.acts.of(member), func(a session.AttackAct) bool {
		return a.Roll != nil && a.By.ID == by && a.To.ID == to
	}) {
		roll = f.body.Roll
	}
	require.NotNil(s.t, roll, "%s is told the roll of %s's swing at %s", member, by, to)
	return roll
}

// Test 3a. In a swing through the Attack door a cursed member's attack is two
// d20s, 18 and 3: the 3 is kept (total 8 against the sparrer's AC 10: a miss
// the 18 would have hit). The told roll carries both faces and the source
// Cursed; the story beat names the rule `disadvantage`.
func TestACursedMembersAttackIsMadeAtDisadvantage(t *testing.T) {
	s := newDisScene(t, session.Driver())
	s.say("alice", "curse-me")

	out := s.swing("alice", "sparrer", 18, 3)

	require.Zero(t, s.dice.left(), "both decided d20s were drawn")
	require.Equal(t, 3, out.Roll, "the lower face is kept")
	require.Equal(t, 8, out.Total)
	require.False(t, out.Hit, "8 misses AC 10")
	roll := s.attackRoll("alice", "alice", "sparrer")
	rolled, kept := rolledD20(t, roll)
	require.Equal(t, []int{18, 3}, rolled)
	require.Equal(t, []int{3}, kept)
	require.Equal(t, []string{"Cursed"}, influences(roll, session.InfluenceDisadvantage))
	require.Equal(t, "disadvantage", s.beatRule("alice", string(encounter.OutcomeMissed)))
}

// sparrerAttacks plays the fight out to the sparrer's turn after bob's swing
// at it and decides the d20s of its attack on alice: it is alice's turn, then
// bob's, then the sparrer's, who attacks whoever it can reach.
func (s *disScene) sparrerAttacks(faces ...int) {
	s.t.Helper()
	ctx := context.Background()
	s.swing("bob", "sparrer", 12)
	for _, member := range []string{"alice", "bob"} {
		turn, err := s.mgr.Turn(ctx, &session.TurnInput{Session: s.run, Member: member})
		require.NoError(s.t, err)
		require.Equal(s.t, member, turn.Active, "it is %s's turn", member)
		if member == "bob" {
			s.dice.next(faces...)
			require.Equal(s.t, len(faces), s.dice.left(), "the decided d20s wait to be drawn")
		}
		_, err = s.mgr.EndTurn(ctx, &session.EndTurnInput{
			Session: s.run, Member: member, DeclarationID: currentEndTurnID(s.t, s.mgr, s.run, member),
		})
		require.NoError(s.t, err)
	}
	require.Zero(s.t, s.dice.left(), "every decided d20 of the sparrer's attack was drawn")
}

// Test 11 (rpg-project#1556). "attacks against you" through the session's
// doors: a member given Marked by a line is attacked by the creature with two
// d20s and the lower kept, naming Marked; a member who is not marked is
// attacked with one d20.
func TestAMarkedMemberIsAttackedAtDisadvantageAndAnUnmarkedOneIsNot(t *testing.T) {
	marked := newDisScene(t, session.Driver())
	marked.say("alice", "mark-me")
	require.Equal(t, 1, marked.holds("alice", "Marked"), "the line gave Marked")

	marked.sparrerAttacks(15, 3)

	roll := marked.attackRoll("alice", "sparrer", "alice")
	rolled, kept := rolledD20(t, roll)
	require.Equal(t, []int{15, 3}, rolled, "two d20s against the marked member")
	require.Equal(t, []int{3}, kept, "the lower counts")
	require.Equal(t, []string{"Marked"}, influences(roll, session.InfluenceDisadvantage))

	plain := newDisScene(t, session.Driver())
	plain.sparrerAttacks(15)

	unmarked := plain.attackRoll("alice", "sparrer", "alice")
	one, _ := rolledD20(t, unmarked)
	require.Equal(t, []int{15}, one, "one d20 against the member who is not marked, read by the reader that showed two")
	require.Empty(t, influences(unmarked, session.InfluenceDisadvantage), "and no source of disadvantage")
}
