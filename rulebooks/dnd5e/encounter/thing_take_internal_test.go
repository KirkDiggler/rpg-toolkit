// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// thing_take_internal_test.go is A ROW TAKES AN ITEM OR COINS (rpg-project#1470,
// story #1448), the encounter's half: when a row that takes lands, the verb
// RETURNS what was handed over (the host takes it off the sheet), writes a
// `handed_over` beat to that member alone, and does it EVERY time the row lands.
// A line that takes requires what it takes (the compiler writes the `has`), so
// these lines carry that requirement by hand and the door admits them only for
// a member the host says has it. The dungeonspec and castletest tests prove the
// compiler writes it.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	tkGuard   = MemberID("tk-guard")
	tkBell    = PropID("bell")
	tkSoldier = HasKey("toy-soldier")
	tkToll    = HasKey("5 gp")
)

func tkSoldierItem() *ItemGrant {
	return &ItemGrant{ID: "toy-soldier", Name: "Toy soldier", Item: json.RawMessage(`{"name":"Toy soldier","unique":true}`)}
}

func tkRows() []Answer { return []Answer{{Weight: 1, Say: "Thank you."}} }

func tkLines() []Option {
	take := func(c TakeGrant) []RowGrant { return []RowGrant{{Row: 0, Consequence: Consequence{Take: &c}}} }
	return []Option{
		{ID: "hand-over", Say: "Here is the toy.", Requires: []Trigger{TriggerHas{Key: tkSoldier}}, Success: tkRows(),
			Grants: take(TakeGrant{Item: tkSoldierItem()})},
		{ID: "pay-toll", Say: "Here is the toll.", Requires: []Trigger{TriggerHas{Key: tkToll}}, Success: tkRows(),
			Grants: take(TakeGrant{Coins: "5 gp"})},
		{ID: "both", Say: "Everything.", Requires: []Trigger{TriggerHas{Key: tkToll}, TriggerHas{Key: tkSoldier}}, Success: tkRows(),
			Grants: []RowGrant{
				{Row: 0, Consequence: Consequence{Take: &TakeGrant{Coins: "5 gp"}}},
				{Row: 0, Consequence: Consequence{Take: &TakeGrant{Item: tkSoldierItem()}}},
			}},
		{ID: "gift", Say: "A gift.", Success: tkRows(),
			Grants: []RowGrant{{Row: 0, Consequence: Consequence{Coins: "1 cp"}}}},
		{ID: "bargain", Say: "A bargain.", Requires: []Trigger{TriggerHas{Key: tkSoldier}},
			Check:   []CheckApproach{{Ability: "persuasion", DC: soCheckDC}},
			Success: tkRows(), Failure: tkRows(),
			Grants: []RowGrant{{Row: 0, Consequence: Consequence{Take: &TakeGrant{Item: tkSoldierItem()}}}}},
	}
}

type tkRoom struct {
	enc  *Encounter
	caps Capabilities
}

func tkOpen(t *testing.T) tkRoom {
	t.Helper()
	g := soListener(t, tkGuard, 2, 1, soRecipe(t), nil)
	g.Name, g.Options = "Guard", tkLines()
	no := false
	bell := PropInput{
		ID: tkBell, Ref: "dnd5e:props:test:bell", At: spatial.Position{X: 1, Y: 2},
		BlocksMovement: &no, BlocksLineOfSight: &no,
		Options: []Option{{
			ID: "pay-the-bell", Do: "You drop the coin in the dish.", Requires: []Trigger{TriggerHas{Key: tkToll}},
			Success: []Answer{{Weight: 1}},
			Grants:  []RowGrant{{Row: 0, Consequence: Consequence{Take: &TakeGrant{Coins: "5 gp"}}}},
		}},
	}
	in := postedSetup(everyoneSeesTheWholeMap{}, g, spPerson("bob", 4))
	in.Field.Props = []PropInput{bell}
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return tkRoom{enc: enc, caps: in.Capabilities}
}

func tkSay(enc *Encounter, who MemberID, line string, has ...HasKey) (*SpeakOutput, error) {
	in := &SpeakInput{
		Range: rsReach, Actor: who, Target: tkGuard, OptionID: line, Roller: wakeRollsOne{},
		Revision: enc.noteRevision(tkGuard, who), Has: has,
	}
	if line == "bargain" {
		in.Skill, in.DC, in.Total, in.Beaten = "persuasion", soCheckDC, 12, true
	}

	return enc.Speak(context.Background(), in)
}

// beatsOf is the payloads of a member's `handed_over` beats.
func tkHandedOverBeats(t *testing.T, enc *Encounter, who MemberID) []map[string]any {
	t.Helper()
	story, err := enc.Story(&StoryInput{Audience: who})
	require.NoError(t, err)
	var out []map[string]any
	for _, entry := range story {
		var beat map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == BeatHandedOver {
			out = append(out, beat)
		}
	}

	return out
}

// TEST 1: a row takes an item: it is returned for that member, who alone holds
// the beat.
func TestARowTakesAnItemAndItIsReturnedToTheHost(t *testing.T) {
	room := tkOpen(t)

	out, err := tkSay(room.enc, "alice", "hand-over", tkSoldier)

	require.NoError(t, err)
	require.Len(t, out.HandedOver, 1)
	require.Equal(t, MemberID("alice"), out.HandedOver[0].Member)
	require.Equal(t, "toy-soldier", out.HandedOver[0].Item.ID)
	require.Equal(t, "Toy soldier", out.HandedOver[0].Item.Name)
	require.Empty(t, out.HandedOver[0].Coins)
	beats := tkHandedOverBeats(t, room.enc, "alice")
	require.Len(t, beats, 1)
	require.Equal(t, "toy-soldier", beats[0]["item"])
	require.Equal(t, "Toy soldier", beats[0]["name"])
	require.Empty(t, tkHandedOverBeats(t, room.enc, "bob"), "nobody else is told")
	require.Empty(t, tkHandedOverBeats(t, room.enc, tkGuard), "nor the one it was handed to")
}

// TEST 2: coins are returned as written, unread.
func TestARowTakesCoinsAsWritten(t *testing.T) {
	room := tkOpen(t)

	out, err := tkSay(room.enc, "alice", "pay-toll", tkToll)

	require.NoError(t, err)
	require.Equal(t, []HandedOverThing{{Member: "alice", Coins: "5 gp"}}, out.HandedOver)
	require.Equal(t, "5 gp", tkHandedOverBeats(t, room.enc, "alice")[0]["coins"])
}

// TEST 3 (the door): a line that takes is not said, and is not offered, for a
// member the host does not say has the thing; nothing is returned or written.
func TestALineThatTakesIsRefusedWhereTheThingIsNotThere(t *testing.T) {
	room := tkOpen(t)
	before, err := room.enc.NextStorySeq()
	require.NoError(t, err)

	out, err := tkSay(room.enc, "alice", "hand-over")
	require.ErrorIs(t, err, ErrNoOption)
	require.Nil(t, out)
	_, err = tkSay(room.enc, "alice", "hand-over", tkToll)
	require.ErrorIs(t, err, ErrNoOption, "another key is not the thing")

	after, err := room.enc.NextStorySeq()
	require.NoError(t, err)
	require.Equal(t, before, after, "nothing was written")
	offered, err := room.enc.OptionsForHaving("alice", tkGuard, nil)
	require.NoError(t, err)
	for _, o := range offered {
		require.NotEqual(t, "hand-over", o.ID)
	}
}

// TEST 6 (as built, see the gap): a take is NOT once to each character in a
// run: it lands every time its row lands, and a give lands once.
func TestATakeLandsEveryTimeItsRowLandsAndAGiveOnce(t *testing.T) {
	room := tkOpen(t)

	for i := 0; i < 2; i++ {
		out, err := tkSay(room.enc, "alice", "pay-toll", tkToll)
		require.NoError(t, err)
		require.Len(t, out.HandedOver, 1, "said time %d", i+1)
	}
	require.Len(t, tkHandedOverBeats(t, room.enc, "alice"), 2)

	first, err := tkSay(room.enc, "alice", "gift")
	require.NoError(t, err)
	second, err := tkSay(room.enc, "alice", "gift")
	require.NoError(t, err)
	require.Len(t, first.Given, 1, "a give lands the first time")
	require.Empty(t, second.Given, "and once to each character")
}

// TEST 7: a row that takes several things returns each, in the order written.
func TestAListOfTakesIsReturnedInTheOrderWritten(t *testing.T) {
	room := tkOpen(t)

	out, err := tkSay(room.enc, "alice", "both", tkToll, tkSoldier)

	require.NoError(t, err)
	require.Len(t, out.HandedOver, 2)
	require.Equal(t, "5 gp", out.HandedOver[0].Coins, "the sum, written first")
	require.Equal(t, "toy-soldier", out.HandedOver[1].Item.ID)
	beats := tkHandedOverBeats(t, room.enc, "alice")
	require.Len(t, beats, 2)
	require.Equal(t, "5 gp", beats[0]["coins"])
}

// TEST 8: a waiting roll: said with the key met and waits on a die; at landing
// the host says nothing: the landing is refused and nothing is handed over.
func TestAWaitingRollWhoseThingIsGoneHandsNothingOver(t *testing.T) {
	room := tkOpen(t)
	revision := room.enc.noteRevision(tkGuard, "alice")
	opened, err := room.enc.RecordRollWindow(&RollWindowInput{
		Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8, Has: []HasKey{tkSoldier},
		For: &RollFor{Target: tkGuard, OptionID: "bargain", Revision: revision, Range: rsReach},
	})
	require.NoError(t, err, "the thing in hand, the window opens")
	land := &SpeakInput{
		Range: rsReach, Actor: "alice", Target: tkGuard, OptionID: "bargain", Revision: revision,
		Skill: "persuasion", Beaten: true, DC: soCheckDC, Total: 12, Roller: wakeRollsOne{}, RollWindow: opened.Seq,
	}

	_, err = room.enc.Speak(context.Background(), land)
	require.ErrorIs(t, err, ErrNoOption, "handed away while the roll waited")
	require.Empty(t, tkHandedOverBeats(t, room.enc, "alice"), "nothing was handed over")

	land.Has = []HasKey{tkSoldier}
	out, err := room.enc.Speak(context.Background(), land)
	require.NoError(t, err)
	require.Len(t, out.HandedOver, 1, "the thing still in hand, the verdict lands and takes it")
}

// TEST 9: a prop's deed that takes: offered through PropOptionsForHaving only
// with the thing, and returned through Interact.
func TestAPropsDeedThatTakesIsOfferedAndHandsOver(t *testing.T) {
	room := tkOpen(t)
	offered := func(has ...HasKey) int {
		options, err := room.enc.PropOptionsForHaving("alice", tkBell, has)
		require.NoError(t, err)
		return len(options)
	}
	require.Zero(t, offered(), "no coin, not offered")
	require.Equal(t, 1, offered(tkToll))

	in := &InteractInput{Range: rsReach, Actor: "alice", Prop: tkBell, OptionID: "pay-the-bell", Roller: wakeRollsOne{}}
	_, err := room.enc.Interact(in)
	require.ErrorIs(t, err, ErrNoOption)
	in.Has = []HasKey{tkToll}
	out, err := room.enc.Interact(in)
	require.NoError(t, err)
	require.Equal(t, []HandedOverThing{{Member: "alice", Coins: "5 gp"}}, out.HandedOver)
}

// A state may not take: a machine's state is refused one with its sentence.
func TestAGrantThatTakesAndGivesIsOfTwoKinds(t *testing.T) {
	err := validatePassageGrant("grant", Consequence{Take: &TakeGrant{Coins: "5 gp"}, Coins: "1 cp"})
	require.ErrorContains(t, err, "one grant is one kind")
	require.ErrorContains(t, validatePassageGrant("grant", Consequence{Take: &TakeGrant{}}), "takes nothing")
	require.ErrorContains(t, validatePassageGrant("grant", Consequence{Take: &TakeGrant{Coins: "5"}}), "coins says its unit")
	require.ErrorContains(t, validateStateConsequence("outcome", "wary", Consequence{Take: &TakeGrant{Coins: "5 gp"}}, nil), "a state takes nothing")
}
