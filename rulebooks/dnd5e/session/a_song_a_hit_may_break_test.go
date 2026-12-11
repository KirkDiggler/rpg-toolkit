// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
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
// after the record sequence given, one line each, in order. It does not carry
// the strike's own beat.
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
	s := newTurnsEndScene(t, session.Driver(), fighter("alice", hp), fighter("bob", 40), fighter("carol", 40))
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
)

// Case 1, a failing die. The hit asks alice for the constitution check; a 1
// fails it and Song is gone. Every member, carol behind the wall too, is handed
// the check (named for the status), a concentration-ended beat naming Song
// where a spell's name would be (reason damage), and a removal of Song (reason
// damage): the same ending as two beats, the FINDING this pins.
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
		"removed alice Song damage",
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

// Case 1, a miss: nothing is asked and nothing is told but the strike (the
// same reader that returned the strike for a hit returns it here).
func TestAMissAsksNoCheckOfASongAndTellsNothingEnded(t *testing.T) {
	s := givenInAFight(t, 40, "song-me")
	require.Equal(t, 1, s.holds("alice", songName), "alice holds Song")
	s.d20.next(1)
	marks := s.marks()

	s.passTurnsAround("alice")

	require.Zero(t, s.d20.left(), "the sparrer's strike drew the scripted miss")
	require.Equal(t, 1, s.holds("alice", songName), "Song is still held")
	told := s.toldAll(marks)
	for _, member := range []string{"alice", "bob", "carol"} {
		require.NotContains(t, told[member], "saved alice con roll=1 total=3 dc=10 succeeded=false Song", member)
		for _, line := range told[member] {
			require.NotContains(t, line, "removed", member)
			require.NotContains(t, line, "saved", member)
		}
	}
}

// Case 2. A hit that drops alice to zero ends Song with reason caster_down. The
// FINDING this pins: the ending reaches every member twice, once as a
// concentration-ended beat naming Song (where a spell's name would be) and once
// as a removal of the status, both with the reason caster_down. No check is
// asked.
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
		"removed alice Song caster_down",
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

// Case 5, a hit with a passing die: the check is told as made and passed, and
// Trance still ends by the damage, told twice as above.
func TestATranceHitWithAPassingDieIsToldTheCheckAndTheEndingTwice(t *testing.T) {
	s := givenInAFight(t, 40, "trance-me")
	s.d20.next(20, 20)
	marks := s.marks()

	s.passTurnsAround("alice")

	require.Zero(t, s.holds("alice", tranceName), "the hit ended Trance")
	told := []string{
		struckLine,
		"saved alice con roll=20 total=22 dc=10 succeeded=true Trance",
		"concentration_ended alice Trance damaged",
		"removed alice Trance damaged",
	}
	require.Equal(t, map[string][]string{"alice": told, "bob": told, "carol": told}, s.toldAll(marks))
}

// Case 4. Ward (concentration, ends when Hush is given) is held by alice, and a
// line gives her Hush. THE LINE IS REFUSED: the giving's landing has no record
// step to tell the concentration break its ending raises, and a landing handed
// concentration with nothing to tell it refuses (land.go, step 3). This pins the
// exact sentence; it is a gap and not a fix of this slice.
func TestAHushThatEndsAConcentratingWardIsRefusedBecauseAGivingTellsNoConcentration(t *testing.T) {
	s := givenInAFight(t, 40, "ward-me")
	require.Equal(t, 1, s.holds("alice", "Ward"), "alice holds Ward")

	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: s.run, Member: "alice", Target: "guard-1", OptionID: "hush-me",
	})

	require.EqualError(t, err, `speak: status "hush" for "alice": invalid encounter data: `+
		`0 concentration checks and 1 breaks with nothing to tell them (written [character:alice], failed [encounter:sess])`)
}
