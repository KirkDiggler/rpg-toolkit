// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// A SONG A HIT MAY BREAK, AND ONE SONG AT A TIME (rpg-project#1742,
// rpg-project#1670). The turn-end site (testdata/a-turns-end-is-handed-dice-walk.yaml)
// with one status per case: Song (concentration), Tune and Hymn (one at a
// time), Ward (concentration, ends when Hush is given), Trance (concentration,
// ends when damaged). Alice gives herself the status by a spoken line in a
// fight; the sparrer's strike is the hit. Each test reads what ALL THREE
// members were handed, by the one reader [statusScene.toldAbout]; a member's
// list is every save, concentration end and removal in their own story.

// toldAbout is the saves, concentration ends and removals in the member's story
// after the record sequence given, one line each, in order. The strike's own beat
// (struck or missed) is a line too.
func (s *statusScene) toldAbout(member string, afterSeq uint64) []string {
	s.t.Helper()
	out := []string{}
	for _, b := range storyBeatsAfter(s.t, s.mgr, s.run, member, afterSeq) {
		switch b.Beat {
		case encounter.BeatSaved:
			var body savedBeat
			b.decode(s.t, &body)
			out = append(out, fmt.Sprintf("saved %s %s roll=%d total=%d dc=%d succeeded=%t %s",
				body.Saver, body.Ability, body.Roll, body.Total, body.DC, body.Succeeded, body.Source.Name))
		case encounter.BeatConcentrationEnded:
			var body struct {
				Caster string           `json:"caster"`
				Spell  session.SpellRef `json:"spell"`
				Reason string           `json:"reason"`
			}
			b.decode(s.t, &body)
			out = append(out, fmt.Sprintf("concentration_ended %s %s %s", body.Caster, body.Spell.Name, body.Reason))
		case encounter.BeatActivationResult:
			result, _ := b.Fields["result"].(map[string]any)
			if kind, _ := result["kind"].(string); kind == string(encounter.ResultConditionRemoved) {
				out = append(out, fmt.Sprintf("removed %v %v %v", result["target"], result["name"], result["reason"]))
			}
		case string(encounter.OutcomeMissed):
			out = append(out, fmt.Sprintf("missed %v->%v", b.Fields["actor"], b.Fields["targets"]))
		case string(encounter.OutcomeStruck):
			out = append(out, fmt.Sprintf("struck %v->%v", b.Fields["actor"], b.Fields["targets"]))
		}
	}
	return out
}

// marks is every member's story position, taken before the verb under test.
func (s *statusScene) marks() map[string]uint64 {
	return map[string]uint64{"alice": s.storyMark("alice"), "bob": s.storyMark("bob"), "carol": s.storyMark("carol")}
}

// toldAll is what each member was told after the marks.
func (s *statusScene) toldAll(marks map[string]uint64) map[string][]string {
	s.t.Helper()
	return map[string][]string{
		"alice": s.toldAbout("alice", marks["alice"]),
		"bob":   s.toldAbout("bob", marks["bob"]),
		"carol": s.toldAbout("carol", marks["carol"]),
	}
}

// givenInAFight is the scene: alice (hp given), bob beside her, carol behind
// the corner wall; alice's strike at the sparrer starts the fight and alice
// gives herself the lines, in order, through the guard.
func givenInAFight(t *testing.T, hp int, lines ...string) *statusScene {
	t.Helper()
	return givenInAFightSharing(t, "", hp, lines...)
}

func givenInAFightSharing(t *testing.T, sharing encounter.Sharing, hp int, lines ...string) *statusScene {
	t.Helper()
	s := newTurnsEndSceneSharing(t, session.Driver(), sharing, fighter("alice", hp), fighter("bob", 40), fighter("carol", 40))
	s.hideBehindTheCornerWall("carol")
	s.swing("alice", "sparrer")
	for _, line := range lines {
		s.say("alice", "guard-1", line)
	}
	return s
}

const (
	songName   = "Song"
	hymnName   = "Hymn"
	tranceName = "Trance"
	struckLine = "struck sparrer->[alice]"
	missLine   = "missed sparrer->[alice]"
)

// Case 1, a failing die. The hit asks alice for the constitution check; a 1
// fails it and Song is gone. Every member, carol behind the wall too, is handed
// the check (named for the status), a concentration-ended beat naming Song
// where a spell's name would be (reason damage), and a removal of Song, which
// ended under that break (reason concentration_broken): the same ending as
// two beats, the FINDING this pins.
func TestASongIsBrokenByAHitAndAFailedCheckAndEveryMemberIsToldTheEndingAsTwoBeats(t *testing.T) {
	s := givenInAFight(t, 40, "song-me")
	require.Equal(t, 1, s.holds("alice", songName), "alice holds Song")
	s.d20.next(20, 1)
	marks := s.marks()

	s.passTurnsAround("alice")

	require.Zero(t, s.holds("alice", songName), "the failed check ended Song")
	told := []string{
		struckLine,
		"saved alice con roll=1 total=3 dc=10 succeeded=false Song",
		"concentration_ended alice Song damage",
		"removed alice Song concentration_broken",
	}
	require.Equal(t, map[string][]string{"alice": told, "bob": told, "carol": told}, s.toldAll(marks),
		"alice, bob and carol are each handed the check, a concentration end naming Song, and a removal of Song")
}

// Case 1, a passing die: Song is held and each member is handed the check that
// was made, and no ending.
func TestASongSurvivesAHitWhenTheCheckPassesAndEveryMemberIsToldTheCheck(t *testing.T) {
	s := givenInAFight(t, 40, "song-me")
	s.d20.next(20, 20)
	marks := s.marks()

	s.passTurnsAround("alice")

	require.Equal(t, 1, s.holds("alice", songName), "a passed check leaves Song held")
	told := []string{struckLine, "saved alice con roll=20 total=22 dc=10 succeeded=true Song"}
	require.Equal(t, map[string][]string{"alice": told, "bob": told, "carol": told}, s.toldAll(marks),
		"each member is handed the check that was made and nothing ended")
}

// Case 1, a miss: nothing is asked and nothing is told but the strike's miss
// (a reader that returns the miss and no save and no removal).
func TestAMissAsksNoCheckOfASongAndTellsNothingEnded(t *testing.T) {
	s := givenInAFight(t, 40, "song-me")
	require.Equal(t, 1, s.holds("alice", songName), "alice holds Song")
	drawn := s.d20.drawn
	s.d20.next(1)
	marks := s.marks()

	s.passTurnsAround("alice")

	require.Equal(t, drawn+1, s.d20.drawn, "the sparrer's strike drew the scripted miss, and nothing else was rolled")
	require.Equal(t, 1, s.holds("alice", songName), "Song is still held")
	told := []string{missLine}
	require.Equal(t, map[string][]string{"alice": told, "bob": told, "carol": told}, s.toldAll(marks),
		"each member is handed the miss and no check and no ending")
}

// Case 2. A hit that drops alice to zero ends Song with reason caster_down. The
// FINDING this pins: the ending reaches every member twice, once as a
// concentration-ended beat naming Song (where a spell's name would be) and once
// as a removal of the status: the break with the reason caster_down, the
// removal with concentration_broken, as Song ended under the break. No check
// is asked.
func TestASongIsEndedWhenAHitDropsAliceToZeroAndTheEndingReachesEveryMemberAsTwoBeats(t *testing.T) {
	s := givenInAFight(t, 2, "song-me")
	require.Equal(t, 1, s.holds("alice", songName), "alice holds Song")
	s.d20.next(20, 1)
	marks := s.marks()

	s.passTurnsAround("alice")

	require.Zero(t, s.holds("alice", songName), "Song is gone")
	told := []string{
		struckLine,
		"concentration_ended alice Song caster_down",
		"removed alice Song concentration_broken",
	}
	require.Equal(t, map[string][]string{"alice": told, "bob": told, "carol": told}, s.toldAll(marks))
}

// Case 3. Alice gives herself Tune (a Song, one_at_a_time: music), then Hymn
// (the same group). Tune is gone, Hymn is held. The older one's ending reason is
// recast, which the session tells (it is not the restart word replaced): alice
// and bob, who sees her, are each handed one removal of Song with reason recast;
// carol, behind the wall, is handed none (her reader returned alice's strike, the
// fight's start, before).
func TestAHymnReplacesASongOfTheSameGroupAndTheEndingIsToldToWhoSeesAlice(t *testing.T) {
	s := givenInAFight(t, 40, "tune-me")
	require.Equal(t, 1, s.holds("alice", songName), "alice holds Tune, named Song")
	marks := s.marks()
	require.Equal(t, []string{"struck alice->[sparrer]"}, s.toldAbout("carol", 0), "carol's reader returns the fight's start")

	s.say("alice", "guard-1", "hymn-me")

	require.Equal(t, 1, s.holds("alice", hymnName), "Hymn is held")
	require.Zero(t, s.holds("alice", songName), "Song is gone")
	ended := []string{"removed alice Song recast"}
	require.Equal(t, ended, s.toldAbout("alice", marks["alice"]), "alice is handed one removal, recast")
	require.Equal(t, ended, s.toldAbout("bob", marks["bob"]), "bob is handed the same")
	require.Equal(t, []string{}, s.toldAbout("carol", marks["carol"]), "carol is handed none")
}

// Case 5, a hit with a failing die. Trance (concentration and ends when
// damaged): the hit ends it, and every member is handed the ending twice: a
// concentration-ended beat naming Trance and a removal, both with reason
// damaged. No check is told.
func TestATranceHitWithAFailingDieEndsOnceButReachesEveryMemberAsTwoBeats(t *testing.T) {
	s := givenInAFight(t, 40, "trance-me")
	require.Equal(t, 1, s.holds("alice", tranceName), "alice holds Trance")
	s.d20.next(20, 1)
	marks := s.marks()

	s.passTurnsAround("alice")

	require.Zero(t, s.holds("alice", tranceName), "the hit ended Trance")
	told := []string{
		struckLine,
		"concentration_ended alice Trance damaged",
		"removed alice Trance damaged",
	}
	require.Equal(t, map[string][]string{"alice": told, "bob": told, "carol": told}, s.toldAll(marks))
}

// Case 5, a hit with a passing die: no check is told, by the lead's ruling
// on the flip: a status that ends on any damage has nothing for a check to
// decide, so the die is never asked. Trance ends by the damage, told twice
// as above, the same as the hit with a failing die.
func TestATranceHitWithAPassingDieIsToldNoCheckAndTheEndingTwice(t *testing.T) {
	s := givenInAFight(t, 40, "trance-me")
	require.Equal(t, 1, s.holds("alice", tranceName), "alice holds Trance")
	s.d20.next(20, 20)
	marks := s.marks()

	s.passTurnsAround("alice")

	require.Zero(t, s.holds("alice", tranceName), "the hit ended Trance")
	told := []string{
		struckLine,
		"concentration_ended alice Trance damaged",
		"removed alice Trance damaged",
	}
	require.Equal(t, map[string][]string{"alice": told, "bob": told, "carol": told}, s.toldAll(marks))
}

// Case 4. Ward (concentration, ends when Hush is given) is held by alice, and a
// line gives her Hush. The giving's landing tells the break the way a boundary
// does, so the line is no longer refused. Every member (carol behind the wall
// too, as a concentration is told to all) is handed the break and the removal of
// Ward once, with the reason given_hush, and Ward's ending does not arrive a
// second time through the endings a landing tells. The giving's own beat is
// told before: the actor of the break is alice, who keeps Ward up and gave it.
func TestAHushThatEndsAConcentratingWardIsToldOnceToEveryMember(t *testing.T) {
	s := givenInAFight(t, 40, "ward-me")
	require.Equal(t, 1, s.holds("alice", "Ward"), "alice holds Ward")
	marks := s.marks()

	s.say("alice", "guard-1", "hush-me")

	require.Zero(t, s.holds("alice", "Ward"), "Hush ended Ward")
	require.Equal(t, 1, s.holds("alice", "Hush"), "alice holds Hush")
	told := []string{"concentration_ended alice Ward given_hush", "removed alice Ward given_hush"}
	require.Equal(t, map[string][]string{"alice": told, "bob": told, "carol": told}, s.toldAll(marks),
		"each member is handed the break then the removal, once")
}

// An ability that ends a concentrating status by name: Bracing (concentration,
// ends when Dodging is given) and alice uses Dodge. The activation's record
// carries the break: its concentration end, then Bracing's removal once (the
// activation's own results leave that removal to the break). Every member is
// handed the sparrer's miss that came first and each of the two once.
func TestADodgeThatEndsAConcentratingStatusIsToldOnceToEveryMember(t *testing.T) {
	s := givenInAFight(t, 40, "brace-me")
	require.Equal(t, 1, s.holds("alice", "Bracing"), "alice holds Bracing")
	marks := s.marks()

	require.NoError(t, s.dodgeOnAlicesTurn())

	require.Zero(t, s.holds("alice", "Bracing"), "Dodge ended Bracing")
	dodged := givenEnding("dodging").reason(t, s.mgr, s.run, "alice")
	told := []string{
		missLine,
		"concentration_ended alice Bracing " + dodged,
		"removed alice Bracing " + dodged,
	}
	got := s.toldAll(marks)
	for _, member := range []string{"alice", "bob", "carol"} {
		require.Equal(t, told, got[member], member)
	}
}

// dodgeOnAlicesTurn has alice take the Dodge action on her next turn, the
// sparrer's strike scripted to miss in between.
func (s *statusScene) dodgeOnAlicesTurn() error {
	s.t.Helper()
	s.d20.next(1)
	s.passTurnsAround("alice")
	id := activationSelector(s.t, s.mgr, "alice", "dnd5e:combat_abilities:dodge")
	_, err := s.mgr.Activate(context.Background(), &session.ActivateInput{Session: s.run, Member: "alice", DeclarationID: id})
	return err
}

// A status with only one_at_a_time is refused when the site launches, with the
// compiler's own sentence: one_at_a_time is no ending.
func TestAStatusWithOnlyOneAtATimeIsRefusedAtLaunch(t *testing.T) {
	raw, err := os.ReadFile(turnsEndSitePath)
	require.NoError(t, err)
	text := strings.Replace(string(raw), "statuses:\n",
		"statuses:\n  lonely:\n    name: Lonely\n    maintenance: [ { one_at_a_time: music } ]\n    again: refused\n", 1)
	text = strings.Replace(text, "    lines:\n", "    lines:\n      - id: lonely-me\n        say: Make me lonely\n"+
		"        success:\n          - say: Done.\n            apply_status: { status: lonely, to: speaker }\n", 1)
	compiled, err := dungeonspec.Load([]byte(text))
	require.NoError(t, err, "the site loads")
	characters := newFakeCharacters(fighter("alice", 40))
	sessions := newFakeSessions()
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(&actCapture{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: &queueDice{},
		TurnDriver: session.Driver(), Sessions: sessions, Encounters: newFakeEncounters(),
		Characters: characters,
	})
	require.NoError(t, err)

	_, err = hostLaunch(mgr, context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "turns-end-site", Dungeon: &compiled, Party: []string{"alice"},
	})

	require.EqualError(t, err, `launch: no such content: status "lonely" at statuses.lonely: status: not a status this engine can run: `+
		`maintenance: needs at least one rule, or the status would never end`)
}
