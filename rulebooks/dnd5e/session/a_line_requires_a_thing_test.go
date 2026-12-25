// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// a_line_requires_a_thing_test.go is rpg-project#1448's step 3 at the session:
// a line may require a carried thing or a sum, and the session reads the
// SHEET and tells the scene which of the site's requirements the speaker
// meets, every time it asks. Played on the small site
// testdata/a-line-requires-a-thing-site.yaml, never the castle. A key gets onto
// a sheet by a REAL give (a giving line), and the die a waiting roll asks about
// by a REAL Guidance cast through the Cast door.

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

const needSitePath = "testdata/a-line-requires-a-thing-site.yaml"

// readCounts is a character store that counts how many sheets were read.
type readCounts struct {
	*fakeCharacters
	mu    sync.Mutex
	reads int
}

func (r *readCounts) GetCharacter(ctx context.Context, id string) (*character.Data, error) {
	r.mu.Lock()
	r.reads++
	r.mu.Unlock()
	return r.fakeCharacters.GetCharacter(ctx, id)
}

func (r *readCounts) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.reads
}

// needScene is the site launched for alice, bob and the cleric, free roam.
type needScene struct {
	t     *testing.T
	mgr   *session.Manager
	chars *fakeCharacters
	repo  *readCounts
	encs  *fakeEncounters
	dice  *giveDice
}

// newNeedScene launches text (the site as given when empty) over a party of
// alice, bob and a cleric who knows Guidance.
func newNeedScene(t *testing.T, text string, rolls []int) (*needScene, error) {
	t.Helper()
	if text == "" {
		raw, err := os.ReadFile(needSitePath)
		require.NoError(t, err)
		text = string(raw)
	}
	s := &needScene{t: t, encs: newFakeEncounters(), dice: &giveDice{rolls: rolls}}
	s.chars = newFakeCharacters(talkingFighter("alice"), talkingFighter("bob"), castingCleric())
	s.repo = &readCounts{fakeCharacters: s.chars}
	var err error
	sessions := newFakeSessions()
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice,
		TurnDriver: session.Pass{}, Sessions: sessions, Encounters: s.encs, Characters: s.repo,
	})
	require.NoError(t, err)
	compiled, err := dungeonspec.Load([]byte(text))
	require.NoError(t, err)
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "need-site", Dungeon: &compiled, Party: []string{"alice", "bob", "cleric"},
	})
	if err == nil {
		lookAgainLive(t, s.mgr, s.chars, sessions, "sess")
	}
	return s, err
}

func mustNeedScene(t *testing.T, rolls []int) *needScene {
	t.Helper()
	s, err := newNeedScene(t, "", rolls)
	require.NoError(t, err)
	return s
}

func (s *needScene) say(member, line string) error {
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: member, Target: "guard-1", OptionID: line,
	})
	return err
}

// offered is the ids of the lines a member is offered at guard-1 on the panel.
func (s *needScene) offered(member string) []string {
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	require.NoError(s.t, err)
	var ids []string
	for _, d := range out.Declarations {
		for _, row := range d.SpeakOptions {
			if row.Target == "guard-1" {
				ids = append(ids, row.OptionID)
			}
		}
	}
	return ids
}

// offeredProp is the ids of the things a member is offered to do at the shelf.
func (s *needScene) offeredProp(member string) []string {
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	require.NoError(s.t, err)
	var ids []string
	for _, d := range out.Declarations {
		for _, row := range d.InteractOptions {
			if row.Prop == "shelf" {
				ids = append(ids, row.OptionID)
			}
		}
	}
	return ids
}

func (s *needScene) wallet(id string) int { return storedSheet(s.t, s.chars, id).Wallet.Copper }

func (s *needScene) holdsKey(id string) bool {
	for _, item := range heldAuthored(storedSheet(s.t, s.chars, id)) {
		if item.From.Item == "brass-key" {
			return true
		}
	}
	return false
}

// 1. Two members; one was given the key by a real give: the line that
// requires it is offered to them and not to the other.
func TestALineRequiringAKeyIsOfferedOnlyToWhoHoldsIt(t *testing.T) {
	s := mustNeedScene(t, nil)
	require.NoError(t, s.say("alice", "hand-key"), "a real give")
	require.True(t, s.holdsKey("alice"), "precondition: the give landed")

	require.Contains(t, s.offered("alice"), "open-servants-door")
	require.NotContains(t, s.offered("bob"), "open-servants-door")
	require.Contains(t, s.offered("bob"), "hand-key", "bob is offered the guard's other lines")
}

// 2. The other saying it anyway is refused as a line not offered, and nothing
// is written.
func TestSayingALineWhoseKeyYouLackIsRefusedAndWritesNothing(t *testing.T) {
	s := mustNeedScene(t, nil)
	require.NoError(t, s.say("alice", "hand-key"))
	before := lastSeq(storyBeats(t, s.mgr, "sess", "bob"))
	sheet := storedSheet(t, s.chars, "bob")

	err := s.say("bob", "open-servants-door")

	require.ErrorIs(t, err, session.ErrNoOption)
	require.Contains(t, err.Error(), "open-servants-door")
	require.Equal(t, before, lastSeq(storyBeats(t, s.mgr, "sess", "bob")), "nothing was written")
	require.Equal(t, sheet, storedSheet(t, s.chars, "bob"), "and bob's sheet is as it was")
}

// 3. A sum is compared in the rules' coin: exactly 5 gp meets it, one copper
// less does not, and 500 cp meets 5 gp.
func TestASumIsMetInTheRulesCoinNotTheWords(t *testing.T) {
	s := mustNeedScene(t, nil)
	require.Zero(t, s.wallet("alice")+s.wallet("bob")+s.wallet("cleric"), "precondition: everyone starts with nothing")
	require.NoError(t, s.say("alice", "ask-pay"), "5 gp by a real give")
	require.NoError(t, s.say("bob", "pay-499"), "499 cp by a real give")
	require.NoError(t, s.say("cleric", "pay-500"), "500 cp by a real give")
	require.Equal(t, 500, s.wallet("alice"))
	require.Equal(t, 499, s.wallet("bob"))
	require.Equal(t, 500, s.wallet("cleric"))

	require.Contains(t, s.offered("alice"), "pay-toll", "exactly 5 gp")
	require.NotContains(t, s.offered("bob"), "pay-toll", "one copper less")
	require.Contains(t, s.offered("cleric"), "pay-toll", "500 cp is 5 gp")
}

// 4. A `not` of a thing is offered only to who does not hold it.
func TestALineRequiringNotAKeyIsOfferedOnlyToWhoLacksIt(t *testing.T) {
	s := mustNeedScene(t, nil)
	require.NoError(t, s.say("alice", "hand-key"))

	require.NotContains(t, s.offered("alice"), "not-wanted")
	require.Contains(t, s.offered("bob"), "not-wanted")
}

// 5. Given, then offered, in one run: the next offer includes the door the
// key opens.
func TestAGivenKeyOffersTheDoorItOpensAtTheNextOffer(t *testing.T) {
	s := mustNeedScene(t, nil)
	require.NotContains(t, s.offered("alice"), "open-servants-door", "before the give")

	require.NoError(t, s.say("alice", "hand-key"))

	require.Contains(t, s.offered("alice"), "open-servants-door", "after the give")
}

// 6. A thing copied from ANOTHER site with the same item id is not the key.
func TestAKeyFromAnotherSiteDoesNotMeetTheRequirement(t *testing.T) {
	s := mustNeedScene(t, nil)
	sheet := storedSheet(t, s.chars, "bob")
	other, err := magicitems.New("brass-key-elsewhere", magicitems.Description{Name: "Brass key", Ref: core.Ref{Module: "site", Type: "items", ID: "brass-key"}},
		magicitems.Stamp{Site: "another-site", Item: "brass-key", Version: "v"})
	require.NoError(t, err)
	require.NoError(t, character.AddItem(sheet, other), "through the rules' own door")
	require.NoError(t, s.chars.SaveCharacter(context.Background(), sheet))
	require.True(t, s.holdsKey("bob"), "precondition: bob carries a brass key of another site")

	require.NotContains(t, s.offered("bob"), "open-servants-door", "another site's key is no key here")

	require.NoError(t, s.say("bob", "hand-key"), "the real key, by a real give")
	require.Contains(t, s.offered("bob"), "open-servants-door", "this site's key is")
}

// 7. A waiting roll on a line that requires the key still lands while the key is
// held, and another member's commit does not withdraw it. (Nothing in the engine
// takes a thing off a sheet yet, so the handed-away case waits for the slice
// that builds taking.)
func TestAWaitingRollOnARequiringLineLandsWhileTheKeyIsHeld(t *testing.T) {
	s := mustNeedScene(t, []int{6, 1, 1, 1})
	require.NoError(t, s.say("alice", "hand-key"))
	castGuidance(t, s, "cleric", "alice")

	out, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "guard-1", OptionID: "slip-through",
	})
	require.NoError(t, err)
	require.True(t, out.Paused, "alice misses and is asked about the die")

	require.NoError(t, s.say("bob", "hand-key"), "another member's commit asks every open window again")
	row := declarationsByVerb(mustAfford(t, s.mgr, "alice"))[session.VerbReact]
	require.NotEmpty(t, row.ID, "her question still stands after another member's commit")
	_, err = s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "alice", DeclarationID: row.ID, Answer: session.Decline(),
	})
	require.NoError(t, err, "the verdict lands: she still holds the key")
	require.Len(t, beatsNamed(storyBeats(t, s.mgr, "sess", "alice"), encounter.BeatSpoke), 2, "the key's give and the verdict")
}

func mustAfford(t *testing.T, mgr *session.Manager, member string) []session.Declaration {
	t.Helper()
	out, err := mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	require.NoError(t, err)
	return out.Declarations
}

// castGuidance is a real Guidance cast through the Cast door.
func castGuidance(t *testing.T, s *needScene, caster, target string) {
	t.Helper()
	var cast session.Declaration
	for _, d := range mustAfford(t, s.mgr, caster) {
		if d.Verb == session.VerbCast && d.Spell != nil && d.Spell.Ref == refs.Spells.Guidance().String() {
			cast = d
		}
	}
	require.NotEmpty(t, cast.ID, "the caster is offered Guidance")
	_, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: caster, DeclarationID: cast.ID, Target: target,
	})
	require.NoError(t, err)
}

// 8. A site whose line requires a sum in a unit that is no coin does not launch.
func TestASiteRequiringASumInNoCoinDoesNotLaunch(t *testing.T) {
	raw, err := os.ReadFile(needSitePath)
	require.NoError(t, err)
	text := strings.Replace(string(raw), "coins: 5 gp }\n        success:\n          - say: Pass.", "coins: 5 zz }\n        success:\n          - say: Pass.", 1)
	require.NotEqual(t, string(raw), text, "the site has the text being changed")

	_, err = newNeedScene(t, text, nil)

	require.ErrorIs(t, err, session.ErrUnknownContent)
	require.Contains(t, err.Error(), "5 zz")
	require.Contains(t, err.Error(), "pay-toll", "the refusal names the line")
}

// 9. A prop's line requires the key: the same through the prop's offer and
// Interact.
func TestAPropsLineRequiringAKeyIsOfferedAndDoneOnlyByWhoHoldsIt(t *testing.T) {
	s := mustNeedScene(t, nil)
	require.NoError(t, s.say("alice", "hand-key"))
	require.Contains(t, s.offeredProp("alice"), "open-drawer")
	require.NotContains(t, s.offeredProp("bob"), "open-drawer")

	_, err := s.mgr.Interact(context.Background(), &session.InteractInput{
		Session: "sess", Actor: "bob", Prop: "shelf", OptionID: "open-drawer",
	})
	require.ErrorIs(t, err, session.ErrNoOption, "bob is refused as for any line not offered")

	revision, err := offeredRevision(context.Background(), s.mgr, "sess", "alice", "", "shelf", "open-drawer")
	require.NoError(t, err)
	_, err = s.mgr.Interact(context.Background(), &session.InteractInput{
		Session: "sess", Actor: "alice", Prop: "shelf", OptionID: "open-drawer", Revision: revision,
	})
	require.NoError(t, err, "alice does it")
}

// 10. A site with no `has` reads no extra sheet per offer; one with a `has`
// reads one more, the member's own.
func TestASiteWithNoHasReadsNoExtraSheetPerOffer(t *testing.T) {
	plain := mustNeedScene(t, []int{})
	plainRaw, err := os.ReadFile(needSitePath)
	require.NoError(t, err)
	// The same site with every requiring line's `requires` removed asks nothing.
	stripped := stripRequires(string(plainRaw))
	none, err := newNeedScene(t, stripped, nil)
	require.NoError(t, err)

	before, beforeNone := plain.repo.count(), none.repo.count()
	plain.offered("alice")
	none.offered("alice")

	asking, notAsking := plain.repo.count()-before, none.repo.count()-beforeNone
	t.Logf("sheet reads for one Afford: asking site %d, site that asks nothing %d", asking, notAsking)
	require.Equal(t, notAsking+1, asking, "a site that asks reads exactly the member's own sheet once more")
}

// stripRequires removes every `requires:` block of the site's lines.
func stripRequires(text string) string {
	lines := strings.Split(text, "\n")
	var out []string
	for i := 0; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "requires:" {
			indent := len(lines[i]) - len(strings.TrimLeft(lines[i], " "))
			for i+1 < len(lines) && strings.HasPrefix(lines[i+1], strings.Repeat(" ", indent+2)) {
				i++
			}
			continue
		}
		out = append(out, lines[i])
	}
	return strings.Join(out, "\n")
}
