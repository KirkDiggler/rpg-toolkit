// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// line_has_internal_test.go is A LINE REQUIRES A THING CARRIED OR A SUM
// (rpg-project#1448, #1462), the encounter's half: a `has` requirement is a
// key the HOST says a member meets, per call. The encounter looks the key up
// and never works it out; absent, a `has` is not met and a `not` of one is.
//
// THE HALL is the posted hall with a guard beside alice and a chest: the
// guard's lines each ask one thing, the chest's line and deed ask the key.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	hsGuard  = MemberID("hs-guard")
	hsChest  = PropID("chest")
	hsKey    = HasKey("brass-key")
	hsPoster = HasKey("wanted-poster")
	hsFiveGP = HasKey("5 gp")
	hsFiveSP = HasKey("5 sp")
)

func hsLines() []Option {
	say := []Answer{{Weight: 1, Say: "Hm."}}
	return []Option{
		{ID: "show-key", Say: "Here is the key.", Requires: []Trigger{TriggerHas{Key: hsKey}}, Success: say},
		{ID: "pay-gp", Say: "Five gold.", Requires: []Trigger{TriggerHas{Key: hsFiveGP}}, Success: say},
		{ID: "pay-sp", Say: "Five silver.", Requires: []Trigger{TriggerHas{Key: hsFiveSP}}, Success: say},
		{ID: "no-poster", Say: "Nothing wanted here.", Requires: []Trigger{TriggerNot{Inner: TriggerHas{Key: hsPoster}}}, Success: say},
		{ID: "plain", Say: "Evening.", Success: say},
		{
			ID: "bargain-key", Say: "I have the key, you know.", Requires: []Trigger{TriggerHas{Key: hsKey}},
			Check:   []CheckApproach{{Ability: "persuasion", DC: soCheckDC}},
			Success: say, Failure: say,
		},
	}
}

type hsRoom struct {
	enc  *Encounter
	caps Capabilities
}

func hsOpen(t *testing.T) hsRoom {
	t.Helper()
	g := soListener(t, hsGuard, 2, 1, soRecipe(t), nil)
	g.Name, g.Options = "Guard", hsLines()
	no := false
	chest := PropInput{
		ID: hsChest, Ref: "dnd5e:props:test:chest", At: spatial.Position{X: 1, Y: 2},
		BlocksMovement: &no, BlocksLineOfSight: &no,
		Options: []Option{
			{ID: "knock", Say: "Knock.", Requires: []Trigger{TriggerHas{Key: hsKey}}, Success: []Answer{{Weight: 1, Say: "Clunk."}}},
			{ID: "unlock", Do: "You turn the key.", Requires: []Trigger{TriggerHas{Key: hsKey}}, Success: []Answer{{Weight: 1}}},
		},
	}
	in := postedSetup(everyoneSeesTheWholeMap{}, g)
	in.Field.Props = []PropInput{chest}
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return hsRoom{enc: enc, caps: in.Capabilities}
}

func hsOffered(t *testing.T, enc *Encounter, has []HasKey) []string {
	t.Helper()
	offered, err := enc.OptionsForHaving("alice", hsGuard, has)
	require.NoError(t, err)
	ids := []string{}
	for _, o := range offered {
		ids = append(ids, o.ID)
	}

	return ids
}

func hsSay(enc *Encounter, line string, has []HasKey) error {
	in := &SpeakInput{
		Range: rsReach, Actor: "alice", Target: hsGuard, OptionID: line, Roller: wakeRollsOne{},
		Revision: enc.noteRevision(hsGuard, "alice"), Has: has,
	}
	if line == "bargain-key" {
		in.Skill, in.DC, in.Total = "persuasion", soCheckDC, 8
	}
	_, err := enc.Speak(context.Background(), in)

	return err
}

// TEST 1: a line requiring an item is offered when the host says the key is
// met, and not when it hands in nothing, an empty set, or another key.
func TestALineRequiringAnItemIsOfferedOnlyWhenTheHostSaysItIsMet(t *testing.T) {
	room := hsOpen(t)

	require.Contains(t, hsOffered(t, room.enc, []HasKey{hsKey}), "show-key")
	require.NotContains(t, hsOffered(t, room.enc, nil), "show-key", "nothing handed in")
	require.NotContains(t, hsOffered(t, room.enc, []HasKey{}), "show-key", "an empty set")
	require.NotContains(t, hsOffered(t, room.enc, []HasKey{"copper-key"}), "show-key", "another key")
}

// TEST 2: saying it when not met is refused as a line whose requirement does
// not hold is refused today (ErrNoOption), and nothing is written.
func TestSayingALineWhoseKeyIsNotMetIsRefused(t *testing.T) {
	room := hsOpen(t)
	before, err := room.enc.NextStorySeq()
	require.NoError(t, err)

	err = hsSay(room.enc, "show-key", nil)
	require.ErrorIs(t, err, ErrNoOption)
	require.ErrorIs(t, hsSay(room.enc, "show-key", []HasKey{"copper-key"}), ErrNoOption)
	after, err := room.enc.NextStorySeq()
	require.NoError(t, err)
	require.Equal(t, before, after, "nothing was written")

	require.NoError(t, hsSay(room.enc, "show-key", []HasKey{hsKey}), "met, it is said")
}

// TEST 3: a sum is a key as written: 5 gp and 5 sp are different requirements,
// and the encounter converts nothing.
func TestASumIsAKeyAsWrittenAndNeverConverted(t *testing.T) {
	room := hsOpen(t)

	gp := hsOffered(t, room.enc, []HasKey{hsFiveGP})
	require.Contains(t, gp, "pay-gp")
	require.NotContains(t, gp, "pay-sp", "five gold is not five silver, and nothing converts")
	sp := hsOffered(t, room.enc, []HasKey{hsFiveSP})
	require.Contains(t, sp, "pay-sp")
	require.NotContains(t, sp, "pay-gp")
	require.NotContains(t, hsOffered(t, room.enc, []HasKey{"50 sp"}), "pay-gp", "a sum worth more is another key")
}

// TEST 4: `not: has` is offered when the key is NOT handed in, and not when it
// is.
func TestANotHasIsOfferedOnlyWhenTheKeyIsNotMet(t *testing.T) {
	room := hsOpen(t)

	require.Contains(t, hsOffered(t, room.enc, nil), "no-poster")
	require.Contains(t, hsOffered(t, room.enc, []HasKey{hsKey}), "no-poster", "another key leaves it")
	require.NotContains(t, hsOffered(t, room.enc, []HasKey{hsPoster}), "no-poster")
	require.ErrorIs(t, hsSay(room.enc, "no-poster", []HasKey{hsPoster}), ErrNoOption)
	require.NoError(t, hsSay(room.enc, "no-poster", nil))
}

// TEST 5: nothing handed in at all: a `has` is not met and a `not: has` is
// met, through the doors that take no input.
func TestWithNoInputAHasIsNotMetAndANotHasIs(t *testing.T) {
	room := hsOpen(t)

	offered, err := room.enc.OptionsFor("alice", hsGuard)
	require.NoError(t, err)
	ids := []string{}
	for _, o := range offered {
		ids = append(ids, o.ID)
	}
	require.Equal(t, []string{"no-poster", "plain"}, ids, "only what asks no key, or asks not to have one")
}

// TEST 7: a prop's line and deed ask the key the same way, through
// PropOptionsForHaving, Speak and Interact.
func TestAPropsLineAndDeedAskTheKeyToo(t *testing.T) {
	room := hsOpen(t)
	ids := func(has []HasKey) []string {
		offered, err := room.enc.PropOptionsForHaving("alice", hsChest, has)
		require.NoError(t, err)
		out := []string{}
		for _, o := range offered {
			out = append(out, o.ID)
		}
		return out
	}
	require.Empty(t, ids(nil), "precondition: no key, nothing offered")
	require.Equal(t, []string{"knock", "unlock"}, ids([]HasKey{hsKey}))

	say := &SpeakInput{Range: rsReach, Actor: "alice", Prop: hsChest, OptionID: "knock", Roller: wakeRollsOne{}}
	_, err := room.enc.Speak(context.Background(), say)
	require.ErrorIs(t, err, ErrNoOption, "Speak, no key")
	say.Has = []HasKey{hsKey}
	_, err = room.enc.Speak(context.Background(), say)
	require.NoError(t, err, "Speak, the key met")

	do := &InteractInput{Range: rsReach, Actor: "alice", Prop: hsChest, OptionID: "unlock", Roller: wakeRollsOne{}}
	_, err = room.enc.Interact(do)
	require.ErrorIs(t, err, ErrNoOption, "Interact, no key")
	do.Has = []HasKey{hsKey}
	_, err = room.enc.Interact(do)
	require.NoError(t, err, "Interact, the key met")
}

// The doors that choose a line ask it too.
func TestTheDoorsThatChooseALineAskTheKeyToo(t *testing.T) {
	room := hsOpen(t)
	reply := &ChooseOptionInput{
		Actor: "alice", Target: hsGuard, OptionID: "show-key", Revision: room.enc.noteRevision(hsGuard, "alice"), Range: rsReach,
	}

	_, err := room.enc.ChooseOption(reply)
	require.ErrorIs(t, err, ErrNoOption, "ChooseOption, no key")
	_, err = room.enc.Reserve(reply)
	require.ErrorIs(t, err, ErrNoOption)
	reply.Has = []HasKey{hsKey}
	_, err = room.enc.ChooseOption(reply)
	require.NoError(t, err)
}

// TEST 8: a waiting roll: the line is said with the key met and waits on a
// die; at landing the host hands in nothing and the verdict is refused, the
// window unlandable, as any requirement that stopped holding is.
func TestAWaitingRollWhoseKeyIsGoneIsUnlandable(t *testing.T) {
	room := hsOpen(t)
	revision := room.enc.noteRevision(hsGuard, "alice")
	opened, err := room.enc.RecordRollWindow(&RollWindowInput{
		Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8, Has: []HasKey{hsKey},
		For: &RollFor{Target: hsGuard, OptionID: "bargain-key", Revision: revision, Range: rsReach},
	})
	require.NoError(t, err, "the key met, the window opens")
	_, err = room.enc.RecordRollWindow(&RollWindowInput{
		Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8, Continues: opened.Seq,
		For: &RollFor{Target: hsGuard, OptionID: "bargain-key", Revision: revision, Range: rsReach},
	})
	require.ErrorIs(t, err, ErrNoOption, "a second question with the key gone is refused at the door")

	out, err := room.enc.CheckRollWindow(&RollWindowCheckInput{Window: opened.Seq, Has: []HasKey{hsKey}})
	require.NoError(t, err)
	require.Equal(t, RollWindowStands, out.Fate, "the key still met")
	out, err = room.enc.CheckRollWindow(&RollWindowCheckInput{Window: opened.Seq})
	require.NoError(t, err)
	require.Equal(t, RollWindowUnlandable, out.Fate)
	require.ErrorIs(t, out.Refusal, ErrNoOption)

	land := &SpeakInput{
		Range: rsReach, Actor: "alice", Target: hsGuard, OptionID: "bargain-key", Revision: revision,
		Skill: "persuasion", DC: soCheckDC, Total: 8, Roller: wakeRollsOne{}, RollWindow: opened.Seq,
	}
	_, err = room.enc.Speak(context.Background(), land)
	require.ErrorIs(t, err, ErrNoOption, "the key handed away while the roll waited")
	land.Has = []HasKey{hsKey}
	_, err = room.enc.Speak(context.Background(), land)
	require.NoError(t, err, "the key still met, the verdict lands")
}

// A window opened with no key is refused at the door, and writes nothing.
func TestAWindowIsRefusedWhereTheKeyIsNotMet(t *testing.T) {
	room := hsOpen(t)
	before, err := room.enc.NextStorySeq()
	require.NoError(t, err)

	_, err = room.enc.RecordRollWindow(&RollWindowInput{
		Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8,
		For: &RollFor{Target: hsGuard, OptionID: "bargain-key", Revision: room.enc.noteRevision(hsGuard, "alice"), Range: rsReach},
	})

	require.ErrorIs(t, err, ErrNoOption)
	after, err := room.enc.NextStorySeq()
	require.NoError(t, err)
	require.Equal(t, before, after)
}

// A `has` saved with the line loads again.
func TestAHasRequirementSurvivesASaveAndLoad(t *testing.T) {
	room := hsOpen(t)

	loaded := reload(t, room.enc, room.caps)

	require.Contains(t, hsOffered(t, loaded, []HasKey{hsKey}), "show-key")
	require.NotContains(t, hsOffered(t, loaded, nil), "show-key")
	require.Contains(t, hsOffered(t, loaded, nil), "no-poster")
}

// A post's pass cannot ask what a walker has: refused when the run is built.
func TestAPostsPassRefusesAHasRequirement(t *testing.T) {
	guard := holder(t, postedGuard, holdSouthWest, holdLeaf, holdSouthWest)
	for name, pass := range map[string]Trigger{
		"has":     TriggerHas{Key: hsKey},
		"not has": TriggerNot{Inner: TriggerHas{Key: hsKey}},
	} {
		t.Run(name, func(t *testing.T) {
			post := guard.Posts["posted"]
			post.Pass = []Trigger{pass}
			guard.Posts = map[string]Post{"posted": post, "alert": post}
			_, err := NewEncounter(holdSetup(everyoneSeesTheWholeMap{}, holdLeafDoor(DoorIsClosed()), holdSouthEast, guard))
			require.Error(t, err)
			require.Contains(t, err.Error(), "only a line can")
		})
	}
}

// A `has` as an ending's trigger, an arrival, or an until is refused.
func TestAWaitedForPredicateRefusesAHasRequirement(t *testing.T) {
	g := soListener(t, hsGuard, 2, 1, soRecipe(t), nil)
	in := postedSetup(everyoneSeesTheWholeMap{}, g)
	in.Endings = []EndingInput{{Key: "keyed", Trigger: TriggerHas{Key: hsKey}}}

	_, err := NewEncounter(in)

	require.ErrorIs(t, err, ErrNoEnding)
	require.Contains(t, err.Error(), "having a thing is only something a line requires")
}

// A joiner's lines are a running encounter's lines: the list follows the
// roster, a join adds its keys and an exit takes them away, however often it
// was read before (it is kept between changes).
func TestTheListFollowsAJoinerAndAnExit(t *testing.T) {
	room := hsOpen(t)
	listed := func() []HasKey {
		keys := []HasKey{}
		for _, r := range room.enc.HasRequirements() {
			keys = append(keys, r.Key)
		}
		return keys
	}
	require.Equal(t, []HasKey{"5 gp", "5 sp", hsKey, hsPoster}, listed(), "precondition: the hall's lines")
	require.Equal(t, listed(), listed(), "and kept")

	_, err := room.enc.Join(&JoinInput{
		Member: "carol", Kind: KindWorld, Cell: room.enc.field.cellAt(spatial.Position{X: 3, Y: 3}),
		Options: []Option{{ID: "dowry", Say: "A dowry.", Requires: []Trigger{TriggerHas{Key: "50 gp"}}, Success: []Answer{{Weight: 1, Say: "Ah."}}}},
	})
	require.NoError(t, err)
	require.Contains(t, listed(), HasKey("50 gp"), "a line added after launch is listed")

	_, err = room.enc.Exit(&ExitInput{Member: "carol"})
	require.NoError(t, err)
	require.NotContains(t, listed(), HasKey("50 gp"), "and a leaver's is not")
}
