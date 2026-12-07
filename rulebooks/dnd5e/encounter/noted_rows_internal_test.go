// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// noted_rows_internal_test.go holds S5b of the one-door story
// (rpg-project#1583, rpg-project#1591): a ROW tests what he has noted about the
// one the moment names, as a step's `noted:` guard does. The note is the
// holding the guard reads ([Encounter.recognizes]); a moment that names nobody
// holds nothing.

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// notedRow is a row that holds only for the creature that has noted nvTopic
// about the one the moment names.
func notedRow(row Answer) Answer {
	row.When = []behavior.When{{Noted: behavior.Name{Literal: string(nvTopic)}}}

	return row
}

// seenHall is the guard who, on seeing anyone, picks his `alarm` list, whose one
// row says its line only if he has noted nvTopic about the one he saw. alice
// starts outside his sight; bob stands where he is not seen.
func seenHall(t *testing.T) *Encounter {
	t.Helper()
	g := soGuardIn(t, nil)
	g.Behaviors.Instances[0].Instance.Recipe = *recipe(t, "calm", map[string]machine.State{
		"calm": {Transitions: []machine.Transition{{On: beatSeen, Do: []machine.Act{{Pick: "alarm"}}}}},
	})
	table := holds()
	table["alarm"] = []Answer{notedRow(Answer{Weight: 1, Say: saaLine})}
	g.Behaviors.Instances[0].Instance.Table = table
	sight := &saSight{}
	in := postedSetup(sight, g, MemberInput{ID: "bob", Kind: KindPlayer, Position: spatial.Position{X: 9, Y: 4}})
	in.Members[0].Position = sisStart
	enc, err := NewEncounter(in)
	require.NoError(t, err)
	sight.guard = sisRange

	return enc
}

func TestARowTestsWhatHeNotedAboutTheOneTheMomentNames(t *testing.T) {
	enc := seenHall(t)
	tbHold(t, enc, "barred", "alice")
	sisStepTo(t, enc, sisNear)
	require.Equal(t, 1, saaSaid(t, enc), "positive first: he holds the note about her and sees her, so the `noted` row is picked")

	enc = seenHall(t)
	sisStepTo(t, enc, sisNear)
	require.Zero(t, saaSaid(t, enc), "named, and nothing noted about her: the row is not eligible")

	enc = seenHall(t)
	tbHold(t, enc, "barred", "bob")
	sisStepTo(t, enc, sisNear)
	require.Zero(t, saaSaid(t, enc), "he holds it about someone else: seeing her does not make it hers")
}

// landPair is a guard of two routines on one `dealt` moment: the first has a
// STEP guarded by `noted:` and the second a ROW that says `noted`. The step and
// the row must agree, so the pair is read after one landing.
func landPair(t *testing.T) (*Encounter, func(about MemberID) (stepFired, rowAnswered bool)) {
	t.Helper()
	topic := string(nvTopic)
	guard := &machine.Guard{Fact: &machine.FactLeaf{Name: MachineNoted(topic), Op: machine.OpEq, Value: true}}
	stepRecipe := recipe(t, "calm", map[string]machine.State{
		"calm":  {Transitions: []machine.Transition{{On: "dealt", When: guard, To: "fired", Reason: "noted"}}},
		"fired": {},
	})
	rowRecipe := dealtRecipe(t, "dealt", nil)
	in := handRoutine(rowRecipe, notedRow(cardRow))
	step := fixtureBehavior(*stepRecipe, Table{AnswerTime: {{Weight: 1, Hold: true}}}).Instances[0]
	step.Instance.ID = "steps"
	in.Instances = append(in.Instances, step)
	g := soListener(t, soGuard, postedPost.X, postedPost.Y, rowRecipe, nil)
	g.Behaviors = in
	g.Options = []Option{nvLine("lie", nvTopic, "warned")}
	setup := postedSetup(everyoneSeesTheWholeMap{}, g, MemberInput{ID: "bob", Kind: KindPlayer, Position: spatial.Position{X: 2, Y: 1}})
	setup.Senders = []Sender{cards()}
	enc, err := NewEncounter(setup)
	require.NoError(t, err)
	nsSay(t, enc, "alice", "lie")

	return enc, func(about MemberID) (bool, bool) {
		state, err := enc.members[soGuard].behaviors.composer.StateOf(&behavior.InstanceStateInput{ID: "steps"})
		require.NoError(t, err)
		require.Equal(t, "calm", state.State, "precondition: the step has not fired")
		out, err := enc.Land(&LandInput{Creature: soGuard, Sender: "cards", Moment: "dealt", About: about, Die: &countDie{}})
		require.NoError(t, err)
		state, err = enc.members[soGuard].behaviors.composer.StateOf(&behavior.InstanceStateInput{ID: "steps"})
		require.NoError(t, err)

		return state.State == "fired", out.Answered
	}
}

// A row and a guard agree in all three cases: nobody named, named but nothing
// noted, noted. Positive first (the noted case).
func TestARowAndAGuardAgreeOnWhatHeNoted(t *testing.T) {
	enc, land := landPair(t)
	step, row := land("alice")
	require.True(t, step, "positive first: she is named and he noted a topic about her: the guard fires")
	require.True(t, row, "and the row holds")
	require.True(t, enc.recognizes(soGuard, "alice", nvTopic))

	_, land = landPair(t)
	step, row = land("bob")
	require.False(t, step, "named, and nothing noted about him: the guard does not fire")
	require.False(t, row, "and the row does not hold")

	_, land = landPair(t)
	step, row = land("")
	require.False(t, step, "nobody named: the guard reads false")
	require.False(t, row, "and the row holds nothing")
}

// What he noted is his own: B holds the topic about her and A does not, so A's
// row is false on the same landing.
func TestWhatHeNotedIsHisOwn(t *testing.T) {
	in := landSetup(handRoutine(dealtRecipe(t, "dealt", nil), notedRow(cardRow)))
	in.Members = append(in.Members, MemberInput{ID: "other", Kind: KindMonster, Faction: postedGarrison, Position: spatial.Position{X: 5, Y: 2},
		Behaviors: handRoutine(dealtRecipe(t, "dealt", nil), notedRow(cardRow))})
	enc, err := NewEncounter(in)
	require.NoError(t, err)
	tbHoldAs(t, enc, "other", string(nvTopic), "alice")

	out, err := enc.Land(&LandInput{Creature: "other", Sender: "cards", Moment: "dealt", About: "alice", Die: &countDie{}})
	require.NoError(t, err)
	require.True(t, out.Answered, "positive first: the one who noted it holds the row")

	out, err = enc.Land(&LandInput{Creature: lGuard, Sender: "cards", Moment: "dealt", About: "alice", Die: &countDie{}})
	require.NoError(t, err)
	require.False(t, out.Answered, "the other guard noted nothing, whoever else did")
}

// A `noted` row asks about the one the moment names, so every moment that picks
// its list must name one.
func TestANotedRowOnAMomentThatNamesNobodyIsRefused(t *testing.T) {
	seen := recipe(t, "calm", map[string]machine.State{"calm": {Transitions: []machine.Transition{{On: beatSeen, Do: []machine.Act{{Pick: "alarm"}}}}}})
	build := func(r *machine.Recipe) error {
		in := fixtureBehavior(*r, Table{AnswerTime: {{Weight: 1, Hold: true}}, "alarm": {notedRow(Answer{Weight: 1, Say: "Halt."})}})
		_, err := newBehaviorRuntime(in, nil, nil)

		return err
	}
	require.NoError(t, build(seen), "positive first: a list picked on `seen`, which names the one seen, binds")

	timed := recipe(t, "calm", map[string]machine.State{"calm": {Transitions: []machine.Transition{{On: beatTime, Do: []machine.Act{{Pick: "alarm"}}}}}})
	err := build(timed)
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "`time` picks it and is about nobody")
	require.ErrorContains(t, err, "seen, barred and approached")

	both := recipe(t, "calm", map[string]machine.State{"calm": {Transitions: []machine.Transition{
		{On: beatSeen, Do: []machine.Act{{Pick: "alarm"}}}, {On: beatTime, Do: []machine.Act{{Pick: "alarm"}}}}}})
	require.ErrorContains(t, build(both), "`time` picks it", "one picker that names nobody refuses it")

	// The world's own `time` list is picked by the clock, whatever a recipe says.
	in := ordinaryBehavior(Table{AnswerTime: {notedRow(Answer{Weight: 1, Hold: true})}})
	_, err = newBehaviorRuntime(in, nil, nil)
	require.ErrorContains(t, err, "about nobody")

	// A group's inner row and a `not` are asked as the row is.
	grouped := Answer{Weight: 1, Rows: []Answer{{Weight: 1, Hold: true, When: []behavior.When{{Not: &behavior.When{Noted: behavior.Name{Literal: "x"}}}}}}}
	in = fixtureBehavior(*timed, Table{AnswerTime: {{Weight: 1, Hold: true}}, "alarm": {grouped}})
	_, err = newBehaviorRuntime(in, nil, nil)
	require.ErrorContains(t, err, "about nobody")
}

// The walked scene in small: a guard has noted `cheat` about her through a
// line's grant (a noting path that exists), a sender's moment lands naming her,
// and his ROW holds; naming someone else it does not.
func TestAGuardWhoNotedHerThroughALineHoldsTheRowOnTheMomentNamingHer(t *testing.T) {
	build := func() *Encounter {
		g := soListener(t, soGuard, postedPost.X, postedPost.Y, dealtRecipe(t, "dealt", nil), nil)
		g.Options = []Option{nvLine("cheat-line", nvTopic, "cheat")}
		g.Behaviors.Instances[0].Instance.Table["hand"] = []Answer{notedRow(cardRow)}
		g.Behaviors.Instances[0].Lists = map[behavior.AnswerKey]SenderName{"hand": "cards"}
		in := postedSetup(everyoneSeesTheWholeMap{}, g, MemberInput{ID: "bob", Kind: KindPlayer, Position: spatial.Position{X: 2, Y: 1}})
		in.Senders = []Sender{cards()}
		enc, err := NewEncounter(in)
		require.NoError(t, err)
		nsSay(t, enc, "alice", "cheat-line")

		return enc
	}
	land := func(enc *Encounter, about MemberID) bool {
		out, err := enc.Land(&LandInput{Creature: soGuard, Sender: "cards", Moment: "dealt", About: about, Die: &countDie{}})
		require.NoError(t, err)

		return out.Answered
	}
	require.True(t, land(build(), "alice"), "positive first: he noted it about her, and she is named")
	require.False(t, land(build(), "bob"), "naming someone else, it does not hold")
}

// pickingNothingRecipe is a routine that steps on `seen` and picks no list.
func pickingNothingRecipe(t *testing.T) *machine.Recipe {
	t.Helper()

	return recipe(t, "calm", map[string]machine.State{"calm": {Transitions: []machine.Transition{{On: beatSeen}}}})
}

// The table's ask picks a list too, and it names nobody: a `noted` row on the
// `table` list, or on a list a state names for the table's ask, is refused.
func TestANotedRowOnTheTablesAskIsRefused(t *testing.T) {
	play := notedRow(Answer{Weight: 1, Play: "careful"})
	seen := recipe(t, "calm", map[string]machine.State{"calm": {Transitions: []machine.Transition{{On: beatSeen, Do: []machine.Act{{Pick: "alarm"}}}}}})
	ok := fixtureBehavior(*seen, Table{AnswerTime: {{Weight: 1, Hold: true}}, "alarm": {notedRow(Answer{Weight: 1, Say: "Halt."})}})
	_, err := newBehaviorRuntime(ok, nil, nil)
	require.NoError(t, err, "positive first: a list picked on `seen` binds")

	_, err = newBehaviorRuntime(fixtureBehavior(*pickingNothingRecipe(t), Table{AnswerTime: {{Weight: 1, Hold: true}}, AnswerTable: {play}}), nil, nil)
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "the table's ask picks it and is about nobody")

	named := recipe(t, "calm", map[string]machine.State{"calm": {
		Answers: map[string]string{string(AnswerTable): "style"}, Transitions: []machine.Transition{{On: beatSeen}}}})
	_, err = newBehaviorRuntime(fixtureBehavior(*named, Table{AnswerTime: {{Weight: 1, Hold: true}}, "style": {play}}), nil, nil)
	require.ErrorContains(t, err, "the table's ask picks it and is about nobody", "a list a state names for the ask is the ask's too")
}

// Three pickers the check must see, each alone.
func TestTheSiteCheckSeesTheClockASendersMomentsAndTurn(t *testing.T) {
	row := notedRow(Answer{Weight: 1, Hold: true})
	bind := func(r *machine.Recipe, table Table) error {
		_, err := newBehaviorRuntime(fixtureBehavior(*r, table), nil, nil)

		return err
	}
	// The clock picks the world's `time` list though no step does.
	require.NoError(t, bind(pickingNothingRecipe(t), Table{AnswerTime: {{Weight: 1, Hold: true}}}), "positive first")
	err := bind(pickingNothingRecipe(t), Table{AnswerTime: {row}})
	require.ErrorContains(t, err, "`time` picks it and is about nobody", "a `time` list with a `noted` row and no time step")

	// `turn` names nobody.
	turn := recipe(t, "calm", map[string]machine.State{"calm": {Transitions: []machine.Transition{{On: beatTurn, Do: []machine.Act{{Pick: "alarm"}}}}}})
	err = bind(turn, Table{AnswerTime: {{Weight: 1, Hold: true}}, "alarm": {row}})
	require.ErrorContains(t, err, "`turn` picks it and is about nobody")

	// A sender's moment names whom it says it names.
	set := withCards(t)
	cardsBind := func(on machine.Beat) error {
		r := recipe(t, "calm", map[string]machine.State{"calm": {Transitions: []machine.Transition{{On: on, Do: []machine.Act{{Pick: "hand"}}}}}})
		_, err := newBehaviorRuntime(handRoutine(r, notedRow(cardRow)), nil, set)

		return err
	}
	require.NoError(t, cardsBind("dealt"), "positive first: cards' `dealt` names the one it is about")
	require.ErrorContains(t, cardsBind("tallied"), "`tallied` picks it and is about nobody", "and its `tallied` does not")
}

// The saved form carries `noted`: a literal and a pattern survive a save.
func TestNotedSurvivesTheSavedForm(t *testing.T) {
	for _, name := range []behavior.Name{{Literal: "cheat"}, {Pattern: "war.*"}} {
		w := behavior.When{Noted: name}
		require.Equal(t, w, whenFromData(whenDataFrom(w)), "the condition round-trips: %v", name)
		row := Answer{Weight: 1, Hold: true, When: []behavior.When{w}}
		require.Equal(t, row.When, answerFromData(answerDataFrom(row)).When, "and so does the row that carries it")
	}
	require.NotEmpty(t, whenDataFrom(behavior.When{Noted: behavior.Name{Literal: "cheat"}}).Noted, "positive: the saved form holds the topic")
}

// The table beat's shorthand says it.
func TestTheTableBeatShorthandSaysNoted(t *testing.T) {
	w := behavior.When{Noted: behavior.Name{Literal: "cheat"}}
	require.Equal(t, "noted cheat", whenShorthand(&w))
	require.Equal(t, "enemy reach", whenShorthand(&behavior.When{Enemy: behavior.EnemyReach}), "positive first: a word beside it reads as it did")
}
