// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// EVERY LANDING TELLS THE REMOVALS ITS OUTCOME CARRIES (rpg-project#1735,
// rpg-project#1670). The run-and-retreat site with the status and line each
// example needs added to its text.

// removalTold is one condition-removed beat in a story: who held it, its name,
// and the reason it ended.
type removalTold struct{ Holder, Name, Reason string }

// removalsInStory is every condition-removed beat in the member's own story
// after the record sequence given, in order: the one reader here of what was
// told as ended.
func removalsInStory(t *testing.T, s *runWalkScene, member string, afterSeq uint64) []removalTold {
	t.Helper()
	var out []removalTold
	for _, b := range beatsNamed(storyBeatsAfter(t, s.mgr, "sess", member, afterSeq), encounter.BeatActivationResult) {
		result, _ := b.Fields["result"].(map[string]any)
		if kind, _ := result["kind"].(string); kind != string(encounter.ResultConditionRemoved) {
			continue
		}
		holder, _ := b.Fields["actor"].(string)
		name, _ := result["name"].(string)
		reason, _ := result["reason"].(string)
		out = append(out, removalTold{Holder: holder, Name: name, Reason: reason})
	}
	return out
}

// linkedHeld is how many linked-effects conditions (statuses) the NPC's stored
// sheet holds.
func (s *runWalkScene) linkedHeld(id string) int {
	s.t.Helper()
	if held := heldOf(s.t, s.mgr, "sess", id); held.Statuses {
		// On statuses a linked giving's piece is the status saved under
		// its link.
		n := 0
		for _, saved := range held.Saved {
			if saved.Link != "" {
				n++
			}
		}
		return n
	}
	n := 0
	for _, c := range s.sheet(id).Conditions {
		if strings.Contains(string(c), "linked-effects") {
			n++
		}
	}
	return n
}

// withTheLines adds a status and the one line that gives it to the creature
// spoken to, on the Skirmisher.
func withTheLines(text, statuses, line string) string {
	text = strings.Replace(text, "      skirmisher:\n        faction: garrison\n",
		"      skirmisher:\n        faction: garrison\n        options:\n          - use: the-lines\n", 1)
	return text + "\nstatuses:\n" + statuses + "conversations:\n  the-lines:\n    lines:\n" + line
}

// drivenDisengageEndings is what a driven Disengage that ends the holder's
// Elusive is told as ending, in the one system the holder is read in: Elusive,
// ended by the giving of disengaging; and over statuses, ruled kept, the
// Disengaging the creature gave itself expiring at its turn's end, told with
// the word "expired" (the legacy path tells no such ending).
func drivenDisengageEndings(t *testing.T, mgr *session.Manager, run, holder string) []removalTold {
	t.Helper()
	told := []removalTold{{Holder: holder, Name: "Elusive", Reason: givenEnding("disengaging").reason(t, mgr, run, holder)}}
	if heldOf(t, mgr, run, holder).Statuses {
		told = append(told, removalTold{Holder: holder, Name: "Disengaging", Reason: string(status.ReasonExpired)})
	}
	return told
}

// A driven Disengage ends a status its creature holds: the removal its
// activation carries is told to who sees the creature, once, by the status's
// own name with its reason, and the creature's sheet no longer holds it.
func TestADrivenDisengageThatEndsAStatusIsTold(t *testing.T) {
	s := newRunWalkScene(t, withTheLines(runWalkSite(t),
		"  elusive:\n    name: Elusive\n    maintenance: [ { ends_when_given: disengaging } ]\n    again: refused\n",
		"      - id: elusive-guard\n        say: Be elusive\n        success:\n          - say: Done.\n            apply_status: { status: elusive, to: spoken_to }\n"))
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "skirmisher", OptionID: "elusive-guard",
	})
	require.NoError(t, err, "alice speaks to the skirmisher")
	require.Positive(t, s.linkedHeld("skirmisher"), "the skirmisher holds the status before its turn")
	mark := lastSeq(storyBeats(t, s.mgr, "sess", "alice"))

	s.play(1)

	require.Zero(t, s.linkedHeld("skirmisher"), "its sheet has lost the status (the reader that showed it held)")
	require.Equal(t, drivenDisengageEndings(t, s.mgr, "sess", "skirmisher"),
		removalsInStory(t, s, "alice", mark), "alice, who sees it, is told the status ended, once")
}

// A boundary that ends a status and closes the run on the same crossing: the
// verb succeeds and the run is closed; nothing is told after the close.
func TestABoundaryThatEndsAStatusAndTheRunLetsTheVerbSucceed(t *testing.T) {
	text := withTheLines(runWalkSite(t),
		"  fleeting:\n    name: Fleeting\n    maintenance: [ { ends_on: next turn } ]\n",
		"      - id: fleeting-me\n        say: Make me fleeting\n        success:\n          - say: Done.\n            apply_status: { status: fleeting, to: speaker }\n") +
		"endings:\n  - { id: held-out, when: { round: 2 } }\n"
	s := newRunWalkScene(t, text)
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "skirmisher", OptionID: "fleeting-me",
	})
	require.NoError(t, err, "alice speaks to the skirmisher")
	before, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(t, err)
	open, err := before.Status()
	require.NoError(t, err)
	require.True(t, open.Open, "the run is open before the crossing")

	_, err = s.mgr.EndTurn(context.Background(), &session.EndTurnInput{
		Session: "sess", Member: "alice", DeclarationID: currentEndTurnID(t, s.mgr, "sess", "alice"),
	})

	require.NoError(t, err, "the verb whose crossing closed the run succeeds")
	after, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(t, err)
	closed, err := after.Status()
	require.NoError(t, err)
	require.False(t, closed.Open, "and the run is closed")
	require.NotNil(t, closed.Outcome)
	require.Equal(t, "held-out", closed.Outcome.Ending, "by the ending the site wrote")
}

// A driven Dash imposes no condition, so a status that ends when "dashing" is
// given stays held and nothing is told as ended: the activation carries no
// removal, and the landing's empty removals are the rule's shape. The party
// starts three cells from the Runner, within speaking reach; alice then walks
// four cells away, so the Runner is seven cells off (past his walk, within his
// dash) and takes the Dash on his turn. The test knows it was a Dash by the
// cause the Runner's own steps name (encounter:table:dash) and by his spent
// action on the stored sheet.
func TestADrivenDashImposesNoConditionSoNothingIsToldAsEnded(t *testing.T) {
	text := strings.Replace(runWalkSite(t), "partyStart: { q: -8, r: 4 }", "partyStart: { q: 0, r: 4 }", 1)
	text = strings.Replace(text, "      runner:\n        faction: garrison\n",
		"      runner:\n        faction: garrison\n        options:\n          - use: the-lines\n", 1)
	text += "\nstatuses:\n  hasty:\n    name: Hasty\n    maintenance: [ { ends_when_given: dashing } ]\n    again: refused\n" +
		"conversations:\n  the-lines:\n    lines:\n      - id: hasty-guard\n        say: Be hasty\n        success:\n          - say: Done.\n            apply_status: { status: hasty, to: spoken_to }\n"
	s := newRunWalkScene(t, text)
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "runner", OptionID: "hasty-guard",
	})
	require.NoError(t, err, "alice speaks to the runner")
	require.Positive(t, s.linkedHeld("runner"), "the runner holds the status before his turn")
	_, err = s.mgr.Move(context.Background(), &session.MoveInput{Session: "sess", Member: "alice", DeclarationID: currentMoveID(t, s.mgr, "sess", "alice"), Path: []spatial.Position{
		axial(-1, 4), axial(-2, 4), axial(-3, 4), axial(-4, 4), axial(-5, 4),
	}})
	require.NoError(t, err, "alice walks four cells away")

	s.play(1)

	steps := s.rounds[0].of("runner", "moved")
	require.NotEmpty(t, steps, "the runner moved")
	for _, step := range steps {
		require.Equal(t, "encounter:table:dash", step.Fields["cause"], "every step names the Dash as its cause")
	}
	require.Equal(t, 1, s.rounds[0].left["runner"].bonus, "his bonus action is left (the reader that then shows the action spent)")
	require.Zero(t, s.rounds[0].left["runner"].action, "and the Dash spent his action on the stored sheet")
	require.Positive(t, s.linkedHeld("runner"), "the status is still held, since a Dash gives no condition")
}

// newWardedScene launches the landing-ended site with Warded (Blade Ward ends
// it) and the line that gives it to the speaker, in free roam.
func newWardedScene(t *testing.T, sheets ...*character.Data) *statusScene {
	t.Helper()
	s := &statusScene{
		usedUpScene: &usedUpScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), run: "sess"},
		acts:        &actCapture{}, d20: &queueDice{},
	}
	s.chars = newFakeCharacters(sheets...)
	var err error
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(s.acts), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.d20,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(landingEndedSitePath)
	require.NoError(t, err)
	text := string(raw)
	for _, change := range [][2]string{
		{"statuses:\n", "statuses:\n  warded:\n    name: Warded\n    maintenance: [ { ends_when_given: blade_ward } ]\n    again: refused\n"},
		{"    lines:\n", "    lines:\n      - id: warded-me\n        say: Make me warded\n        success:\n          - say: Done.\n            apply_status: { status: warded, to: speaker }\n"},
	} {
		require.Contains(t, text, change[0])
		text = strings.Replace(text, change[0], change[1], 1)
	}
	s.compiled, err = dungeonspec.Load([]byte(text))
	require.NoError(t, err, "the site loads")
	party := make([]string, 0, len(sheets))
	for _, sheet := range sheets {
		party = append(party, sheet.ID)
	}
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: s.run, DungeonKey: "warded-site", Dungeon: &s.compiled, Party: party,
	})
	require.NoError(t, err)
	lookAgainLive(t, s.mgr, s.chars, s.sess, s.run)
	return s
}

// castBladeWard has the member cast Blade Ward on themself through the Cast door.
func (s *statusScene) castBladeWard(member string) error {
	s.t.Helper()
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: s.run, Member: member})
	require.NoError(s.t, err)
	for _, d := range out.Declarations {
		if d.Verb == session.VerbCast && d.Spell != nil && strings.HasSuffix(d.Spell.Ref, "blade-ward") && d.Available {
			_, err := s.mgr.Cast(context.Background(), &session.CastInput{Session: s.run, Member: member, DeclarationID: d.ID})
			return err
		}
	}
	require.FailNow(s.t, "no available Blade Ward row offered to "+member)
	return nil
}

// A cast that ends a status: the cast succeeds, and the holder and who sees her
// are told, once, that Warded ended, by its own name with its reason. Carol,
// behind the wall, is told by the rule that holds for a cast's own results.
func TestACastThatEndsAStatusIsToldAndNotRefused(t *testing.T) {
	s := newWardedScene(t, castingBard("alice", spells.BladeWard), fighter("bob", 40), fighter("carol", 40))
	s.hideBehindTheCornerWall("carol")
	s.say("alice", "guard-1", "warded-me")
	require.Equal(t, 1, s.holds("alice", "Warded"), "alice holds Warded")
	aliceMark, bobMark, carolMark := s.storyMark("alice"), s.storyMark("bob"), s.storyMark("carol")

	require.NoError(t, s.castBladeWard("alice"), "the cast succeeds")

	// The cast's own result first, then the ending after the cast's own record.
	told := []statusTell{
		{Holder: "alice", Name: "Blade Ward"},
		{Holder: "alice", Name: "Warded", Ended: true, Reason: givenEnding("blade_ward").reason(t, s.mgr, s.run, "alice")},
	}
	assert.Equal(t, told, s.storyTellsAfter("alice", aliceMark), "alice's story: the ward, then Warded ended, once")
	assert.Equal(t, told, s.storyTellsAfter("bob", bobMark), "bob's story: the same")
	assert.Equal(t, []statusTell{{Holder: "alice", Name: "Blade Ward"}}, s.storyTellsAfter("carol", carolMark),
		"carol, behind the wall, is told the cast's own result (the rule for a cast's results) and not the ending")
	require.Equal(t, 0, s.holds("alice", "Warded"), "her sheet no longer holds Warded")

	// A second cast replaces the first Blade Ward: a restart, told as nothing
	// ended (the same reader showed an ending above).
	again := s.storyMark("alice")
	require.NoError(t, s.castBladeWard("alice"), "the second cast succeeds")
	assert.Equal(t, []statusTell{{Holder: "alice", Name: "Blade Ward"}}, s.storyTellsAfter("alice", again),
		"alice's story: the new ward, and no ending for the one it replaced")
}
