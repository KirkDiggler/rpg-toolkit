// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// a_lock_asks_for_its_tool_test.go is rpg-project#1823 at the session: a rolled
// way that names a `tool:` is open only to a member whose SHEET holds that item,
// a rulebook tool or an item the site declares; a lock whose every rolled way is
// shut that way refuses before any die. Played on
// testdata/a-lock-asks-for-its-tool-site.yaml, copied from
// a-lock-opens-for-its-key-site.yaml: the servants' door (A) rolls `dex` with
// thieves' tools; the same door rewritten (B) lists a `str` way that needs
// nothing beside it; the gate (C) rolls `dex` with the site's masterwork picks,
// which a guard's line gives. alice's sheet holds thieves' tools; bob's and the
// cleric's do not.

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

const (
	toolSitePath = "testdata/a-lock-asks-for-its-tool-site.yaml"
	toolDoorA    = "a-lock-asks-for-its-tool-site/26369b41-e58f-475d-963a-95086d4cd868"
	toolDoorC    = "a-lock-asks-for-its-tool-site/gate-wall-door"
	// toolLockA is the site's own lock on door A, as written.
	toolLockA = "          - { ability: dex, dc: 1, tool: dnd5e:tools:thieves-tools }\n"
	// toolLockB is door B: the same way, and a `str` way that needs nothing.
	toolLockB = toolLockA + "          - { ability: str, dc: 30 }\n"
)

type toolScene struct {
	t   *testing.T
	mgr *session.Manager
	d   *drawDice
}

// newToolScene launches the site with the party beside door A, or, atTheGate,
// beside the gate. A non-empty lock rewrites door A's `locked:` list lines.
func newToolScene(t *testing.T, atTheGate bool, lock string) *toolScene {
	t.Helper()
	s := &toolScene{t: t, d: &drawDice{}}
	alice := talkingFighter("alice")
	alice.Inventory = append(alice.Inventory, character.InventoryItemData{
		Type: shared.EquipmentTypeTool, ID: "thieves-tools", Quantity: 1,
	})
	chars := newFakeCharacters(alice, talkingFighter("bob"), castingCleric())
	var err error
	sessions := newFakeSessions()
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.d,
		TurnDriver: session.Pass{}, Sessions: sessions, Encounters: newFakeEncounters(), Characters: chars,
	})
	require.NoError(t, err)
	raw, err := os.ReadFile(toolSitePath)
	require.NoError(t, err)
	text := string(raw)
	// The party starts beside the servants' door, or, at the gate, beside the gate.
	start := "{q: -5, r: 12}"
	if atTheGate {
		start = "{q: -3, r: 7}"
	}
	require.Contains(t, text, "partyStart: {q: -4, r: 11}")
	text = strings.Replace(text, "partyStart: {q: -4, r: 11}", "partyStart: "+start, 1)
	if lock != "" {
		require.Contains(t, text, "        locked:\n"+toolLockA)
		text = strings.Replace(text, "        locked:\n"+toolLockA, "        locked:\n"+lock, 1)
	}
	compiled, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(text)})
	require.NoError(t, err)
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "tool-site", Dungeon: &compiled, Party: []string{"alice", "bob", "cleric"},
	})
	require.NoError(t, err)
	lookAgainLive(t, s.mgr, chars, sessions, "sess")
	return s
}

func (s *toolScene) unlock(member, door string) (*session.UnlockOutput, error) {
	return s.mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: member, Door: door})
}

func (s *toolScene) say(member, line string) {
	s.t.Helper()
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: member, Target: "guard-1", OptionID: line,
	})
	require.NoError(s.t, err, "%s says %s", member, line)
}

func (s *toolScene) doorState(member, id string) string {
	s.t.Helper()
	out, err := s.mgr.Doors(context.Background(), &session.DoorsInput{Session: "sess", Member: member})
	require.NoError(s.t, err)
	for _, d := range out.Doors {
		if d.ID == id {
			return d.State
		}
	}
	require.FailNow(s.t, "no such door", id)
	return ""
}

// 1. Positive first: the member whose sheet holds thieves' tools opens door A,
// and the way applied is `dex`.
func TestAMemberHoldingThievesToolsRollsTheToolWay(t *testing.T) {
	s := newToolScene(t, false, "")

	out, err := s.unlock("alice", toolDoorA)

	require.NoError(t, err)
	require.Positive(t, s.d.count(), "a die was drawn")
	require.True(t, out.Beaten)
	require.Equal(t, "dex", out.Applied.Ability)
	require.Equal(t, "dnd5e:tools:thieves-tools", out.Applied.Tool)
	require.Equal(t, "open", out.Door.State)
}

// 2. Without them the same door is refused on a fresh run: before any die,
// naming the tool, with nothing written.
func TestAMemberWithoutThievesToolsIsRefusedBeforeAnyDie(t *testing.T) {
	s := newToolScene(t, false, "")
	before := lastSeq(storyBeats(t, s.mgr, "sess", "bob"))

	out, err := s.unlock("bob", toolDoorA)

	require.ErrorIs(t, err, session.ErrLockNeedsTool)
	require.Nil(t, out)
	require.Contains(t, err.Error(), `picking the lock on "`+toolDoorA+`" needs Thieves' Tools`)
	require.Zero(t, s.d.count(), "no die was drawn")
	require.Equal(t, before, lastSeq(storyBeats(t, s.mgr, "sess", "bob")), "nothing was written")
	require.Equal(t, "locked", s.doorState("bob", toolDoorA))
}

// 3. Door B: the member with the tools rolls the better `dex` way; the member
// without is handed the `str` way alone, so `str` is applied and a DC 30 is
// missed. Pins the filter: a way shut to them is never the one applied.
func TestAShutToolWayIsNeverTheOneAppliedEvenWhenItIsTheBetter(t *testing.T) {
	holder := newToolScene(t, false, toolLockB)
	opened, err := holder.unlock("alice", toolDoorA)
	require.NoError(t, err)
	require.Equal(t, "dex", opened.Applied.Ability, "with the tools the better way is open")
	require.True(t, opened.Beaten)

	s := newToolScene(t, false, toolLockB)
	out, err := s.unlock("bob", toolDoorA)
	require.NoError(t, err)
	require.Equal(t, "str", out.Applied.Ability, "without them only the str way was handed to the rules")
	require.Equal(t, 30, out.DC)
	require.False(t, out.Beaten, "and a DC 30 is not beaten on a 10")
	require.Equal(t, "locked", s.doorState("bob", toolDoorA))
}

// 4. Door C asks for the site's own masterwork picks: a member who said the line
// and was given them opens it; one who has not is refused naming the item's
// name. alice holds thieves' tools, which are not the picks.
func TestAMemberGivenTheSitesPicksOpensTheGateAndOneWithoutIsRefused(t *testing.T) {
	s := newToolScene(t, true, "")
	s.say("bob", "give-picks")
	out, err := s.unlock("bob", toolDoorC)
	require.NoError(t, err)
	require.Equal(t, "dex", out.Applied.Ability)
	require.True(t, out.Beaten)

	fresh := newToolScene(t, true, "")
	refused, err := fresh.unlock("alice", toolDoorC)
	require.ErrorIs(t, err, session.ErrLockNeedsTool)
	require.Nil(t, refused)
	require.Contains(t, err.Error(), `needs Masterwork picks`)
	require.Zero(t, fresh.d.count(), "no die was drawn")
}

// 5. A misspelt `tool:` is refused at load by name once the session's table is
// handed in; a real tool id and a declared item load. Positive first.
func TestAMisspeltToolIsRefusedWhenTheSessionsNamesAreHandedIn(t *testing.T) {
	raw, err := os.ReadFile(toolSitePath)
	require.NoError(t, err)
	site := string(raw)
	load := func(text string) error {
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(text), Tools: session.ToolNames()})
		return err
	}
	require.NoError(t, load(site), "thieves-tools and the declared masterwork-picks load")

	err = load(strings.Replace(site, "tool: dnd5e:tools:thieves-tools", "tool: dnd5e:tools:lockpiks", 1))

	require.Error(t, err)
	require.Contains(t, err.Error(), "lockpiks")
	require.Equal(t, "Thieves' Tools", session.ToolNames()["dnd5e:tools:thieves-tools"])
}
