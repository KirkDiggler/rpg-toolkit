// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// sender_internal_test.go holds S3a of the one-door story (rpg-project#1583):
// a sender owns the words of the lists that answer to it, a list says its
// sender, and the world is the first sender with today's words.

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
)

// cardsSender is a test sender: its rows carry `{"card": n}` and say "plays a
// card". It refuses a card above 9, by its own reason.
type cardsSender struct {
	name  SenderName
	words string
}

func (c cardsSender) Name() SenderName                           { return c.name }
func (c cardsSender) Moments() []BeatWord                        { return nil }
func (c cardsSender) Notices() []string                          { return nil }
func (c cardsSender) Kind(*behavior.Answer) string               { return "" }
func (c cardsSender) Open(*behavior.Answer, behavior.Facts) bool { return true }
func (c cardsSender) Decode(raw []byte) (json.RawMessage, error) { return raw, nil }

func (c cardsSender) CheckRow(in *CheckRowInput) error {
	var card struct{ Card int }
	if len(in.Row.Host) == 0 {
		return fmt.Errorf("answer %q entry %d: a cards row carries a card: %w", in.Key, in.Index, ErrBadAnswer)
	}
	if err := json.Unmarshal(in.Row.Host, &card); err != nil || card.Card > 9 {
		return fmt.Errorf("answer %q entry %d: no card is above nine: %w", in.Key, in.Index, ErrBadAnswer)
	}
	return nil
}

func (c cardsSender) Words(in *RowWordsInput) (*RowWords, error) {
	return &RowWords{Full: c.words, Folded: c.words}, nil
}

func cards() cardsSender { return cardsSender{name: "cards", words: "plays a card"} }

func hostRow(raw string) Answer { return Answer{Weight: 1, Host: json.RawMessage(raw)} }

// cardsRoutine is a routine with the world's `time` list and a `hand` list
// that answers to `cards`.
func cardsRoutine(t *testing.T, hand ...Answer) *BehaviorInput {
	t.Helper()
	in := ordinaryBehavior(Table{AnswerTime: {{Weight: 1, Hold: true}}, "hand": hand})
	in.Instances[0].Lists = map[behavior.AnswerKey]SenderName{"hand": "cards"}
	return in
}

func withCards(t *testing.T) SenderSet {
	t.Helper()
	set, err := NewSenderSet(&NewSenderSetInput{Senders: []Sender{cards()}})
	require.NoError(t, err)
	return set
}

func TestAListWithNoSenderIsTheWorlds(t *testing.T) {
	in := ordinaryBehavior(holds())
	rt, err := newBehaviorRuntime(in, nil, nil)
	require.NoError(t, err)
	raw, err := json.Marshal(rt.toData())
	require.NoError(t, err)
	require.NotContains(t, string(raw), `"lists"`, "a save made before senders existed carries no `lists`, and loads")

	// Positive first: a routine that does name a sender carries it.
	named := cardsRoutine(t, hostRow(`{"card":3}`))
	rt, err = newBehaviorRuntime(named, nil, withCards(t))
	require.NoError(t, err)
	raw, err = json.Marshal(rt.toData())
	require.NoError(t, err)
	require.Contains(t, string(raw), `"lists":{"hand":"cards"}`)
}

func TestAWorldListRefusesFleeByTheWorldsRule(t *testing.T) {
	in := ordinaryBehavior(Table{AnswerTime: {{Weight: 1, Flee: true}}})
	_, err := newBehaviorRuntime(in, nil, nil)
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "answer \"time\" entry 0: `flee` answers a social verdict, not time")

	// Positive first for the other side of the same rule: a verdict takes it.
	require.NoError(t, validateEntry(AnswerSuccess, 0, Answer{Weight: 1, Flee: true}))
}

func TestTheWorldRefusesARowThatCarriesAnotherSendersAnswer(t *testing.T) {
	require.NoError(t, validateEntry(AnswerTime, 0, Answer{Weight: 1, Hold: true}))
	err := validateEntry(AnswerTime, 0, hostRow(`{"card":3}`))
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "not one of the world's words")
}

func TestAListIsJudgedByItsSendersRules(t *testing.T) {
	set := withCards(t)
	_, err := newBehaviorRuntime(cardsRoutine(t, hostRow(`{"card":3}`)), nil, set)
	require.NoError(t, err, "positive first: a card the sender allows binds")

	_, err = newBehaviorRuntime(cardsRoutine(t, hostRow(`{"card":12}`)), nil, set)
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "no card is above nine", "the sender's own reason, not the world's")

	// The shared checks still run first: a weight below one is the encounter's.
	bad := hostRow(`{"card":3}`)
	bad.Weight = 0
	_, err = newBehaviorRuntime(cardsRoutine(t, bad), nil, set)
	require.ErrorContains(t, err, "weighs 0")
}

func TestAListNamingASenderNobodyRegisteredIsRefusedByThatReason(t *testing.T) {
	_, err := newBehaviorRuntime(cardsRoutine(t, hostRow(`{"card":3}`)), nil, withCards(t))
	require.NoError(t, err, "positive first")

	_, err = newBehaviorRuntime(cardsRoutine(t, hostRow(`{"card":3}`)), nil, nil)
	require.ErrorIs(t, err, ErrBadSender)
	require.ErrorContains(t, err, `the list "hand" answers to the sender "cards", and none by that name is registered`)
}

func TestASenderNamedForAListTheRoutineLacksIsRefused(t *testing.T) {
	in := ordinaryBehavior(holds())
	in.Instances[0].Lists = map[behavior.AnswerKey]SenderName{"nowhere": "cards"}
	_, err := newBehaviorRuntime(in, nil, withCards(t))
	require.ErrorIs(t, err, ErrInvalidData)
	require.ErrorContains(t, err, `names a sender for the list "nowhere", and the routine has no such list`)
}

func TestASenderIsRegisteredOnlyWhole(t *testing.T) {
	set, err := NewSenderSet(&NewSenderSetInput{Senders: []Sender{cards()}})
	require.NoError(t, err, "positive first")
	got, ok := set.Of("cards")
	require.True(t, ok)
	require.Equal(t, SenderName("cards"), got.Name())
	_, ok = set.Of("")
	require.True(t, ok, "the empty name is the world's")

	for name, c := range map[string]struct {
		senders []Sender
		reason  string
	}{
		"no name":      {[]Sender{cardsSender{words: "x"}}, "has no name"},
		"the world":    {[]Sender{cardsSender{name: SenderWorld, words: "x"}}, "which is the world's"},
		"twice":        {[]Sender{cards(), cards()}, `"cards" is registered twice`},
		"no wording":   {[]Sender{cardsSender{name: "mute"}}, `sender "mute" has no wording for its rows`},
		"a nil sender": {[]Sender{nil}, "is nil"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := NewSenderSet(&NewSenderSetInput{Senders: c.senders})
			require.ErrorIs(t, err, ErrBadSender)
			require.ErrorContains(t, err, c.reason)
		})
	}
	_, err = NewSenderSet(nil)
	require.True(t, errors.Is(err, ErrNilInput))
}

func TestTheWorldIsAsASenderWhatTheRowsOfTodaySay(t *testing.T) {
	w := WorldSender()
	require.Equal(t, SenderWorld, w.Name())
	require.NotEmpty(t, w.Moments())
	require.Empty(t, w.Notices())
	_, err := w.Decode([]byte(`{}`))
	require.ErrorIs(t, err, ErrBadAnswer)

	got, err := w.Words(&RowWordsInput{Row: &Answer{Weight: 1, Attack: &Selector{Word: SelectorEnemy}}, Who: "the guard", Actor: "the one who acted"})
	require.NoError(t, err)
	require.Equal(t, "attacks the enemy", got.Full)
	require.Equal(t, "attacks the enemy", got.Folded)
	none, err := w.Words(&RowWordsInput{Row: &Answer{Weight: 1}, Who: "the guard"})
	require.NoError(t, err)
	require.Empty(t, none.Full, "a row that does nothing says nothing; the reader says so")
}

// The senders reach a member through the door a host uses: Setup, and a saved
// blob loaded again.
func TestSendersReachMembersThroughSetupAndLoad(t *testing.T) {
	mk := func(senders []Sender) (*Encounter, error) {
		m := MemberInput{ID: "goblin", Kind: KindMonster, Behaviors: cardsRoutine(t, hostRow(`{"card":3}`))}
		in := wakeSetup(&askedDriver{inner: BehaviorDriver{}}, m)
		in.Senders = senders
		return NewEncounter(in)
	}
	enc, err := mk([]Sender{cards()})
	require.NoError(t, err, "positive first")

	_, err = mk(nil)
	require.ErrorIs(t, err, ErrBadSender)
	_, err = mk([]Sender{cardsSender{name: "mute"}})
	require.ErrorIs(t, err, ErrBadSender)

	data := enc.ToData()
	raw, err := json.Marshal(data)
	require.NoError(t, err)
	var decoded EncounterData
	require.NoError(t, json.Unmarshal(raw, &decoded))
	caps := wakeCapabilities(&askedDriver{inner: BehaviorDriver{}})
	_, err = LoadEncounter(&LoadEncounterInput{Data: decoded, Capabilities: caps, Senders: []Sender{cards()}})
	require.NoError(t, err)
	_, err = LoadEncounter(&LoadEncounterInput{Data: decoded, Capabilities: caps})
	require.ErrorIs(t, err, ErrBadSender, "a save that names a sender loads only where the host passes it")
}
