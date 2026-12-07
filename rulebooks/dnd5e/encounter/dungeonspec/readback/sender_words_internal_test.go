// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// cardsWords is a test sender: it only has words, which is all a reader asks.
type cardsWords struct{ encounter.Sender }

func (cardsWords) Name() encounter.SenderName { return "cards" }
func (cardsWords) Words(in *encounter.RowWordsInput) (*encounter.RowWords, error) {
	return &encounter.RowWords{Full: "plays a card", Folded: "plays a card (folded)"}, nil
}

// routineWith is a spec with one routine, run by one monster, whose `hand`
// list answers to `cards` and whose `time` list is the world's.
func routineWith(hand behavior.Answer, lists map[behavior.AnswerKey]encounter.SenderName) *builder {
	spec := &dungeonspec.SingleRoomSpec{BehaviorDefinitions: map[string]dungeonspec.BehaviorDefinitionSpec{"gambler": {}}}
	spec.Room.Gameplay.MonsterDeclarations = []dungeonspec.RoomMonsterSource{{ID: "guard"}}
	uses := []dungeonspec.BehaviorBindingSpec{{Use: "gambler"}}
	spec.Room.Gameplay.MonsterBindings = map[string]dungeonspec.RoomMonsterBinding{"guard": {Behaviors: &uses}}
	b := &builder{spec: spec, names: map[string]string{"guard": "Guard"}, bundleSaid: map[string]string{},
		monsters: map[string]*dungeonspec.MonsterPlacement{"guard": {Behaviors: &encounter.BehaviorInput{Instances: []encounter.BoundBehavior{{
			Instance: behavior.InstanceSpec{ID: "gambler", Table: encounter.Table{
				"time": {{Weight: 1, Attack: &behavior.Selector{Word: behavior.SelectorEnemy}}},
				"hand": {hand},
			}},
			Lists: lists,
		}}}}}}
	return b
}

func rowTexts(b *builder) []string {
	var out []string
	for _, g := range b.routines() {
		for _, s := range g.Statements {
			if s.Kind == KindRoutineRow {
				out = append(out, s.Sentence)
			}
		}
	}
	return out
}

func TestReadBackTakesARowsWordsFromItsListsSender(t *testing.T) {
	host := behavior.Answer{Weight: 1, Host: json.RawMessage(`{"card":3}`)}
	b := routineWith(host, map[behavior.AnswerKey]encounter.SenderName{"hand": "cards"})
	b.senders = encounter.SenderSet{"cards": cardsWords{}}
	rows := strings.Join(rowTexts(b), "\n")

	// Positive first: the world's row in the same routine reads as it always did.
	require.Contains(t, rows, "`time` row 1 of `gambler`: Guard attacks the enemy")
	require.Contains(t, rows, "`hand` row 1 of `gambler`: Guard plays a card.")
	require.NotContains(t, rows, "does nothing")
}

func TestAHostRowSaysPlainlyWhenItsSenderWasNotGiven(t *testing.T) {
	host := behavior.Answer{Weight: 1, Host: json.RawMessage(`{"card":3}`)}
	b := routineWith(host, map[behavior.AnswerKey]encounter.SenderName{"hand": "cards"})
	rows := strings.Join(rowTexts(b), "\n")
	require.Contains(t, rows, "`time` row 1 of `gambler`: Guard attacks the enemy", "positive first: the world's row")
	require.Contains(t, rows, "which this read-back was not given, so it cannot say what the answer does")
	require.NotContains(t, rows, "does nothing")
}

func TestAFoldedHostRowIsSaidBySenderToo(t *testing.T) {
	host := behavior.Answer{Weight: 1, Host: json.RawMessage(`{"card":3}`)}
	b := &builder{names: map[string]string{}, bundleSaid: map[string]string{}, senders: encounter.SenderSet{"cards": cardsWords{}}, listSender: "cards"}
	require.Equal(t, "plays a card (folded)", b.shortRow(host))
	b.listSender = ""
	require.Equal(t, "attacks the enemy", b.shortRow(behavior.Answer{Weight: 1, Attack: &behavior.Selector{Word: behavior.SelectorEnemy}}), "the world's, folded, as before")
}

// mute is a sender whose words fail.
type mute struct{ cardsWords }

func (mute) Words(*encounter.RowWordsInput) (*encounter.RowWords, error) {
	return nil, errors.New("no words for this")
}

func TestARowItsSenderCannotSayStillReadsWithAVerb(t *testing.T) {
	host := behavior.Answer{Weight: 1, Host: json.RawMessage(`{"card":3}`)}
	lists := map[behavior.AnswerKey]encounter.SenderName{"hand": "cards"}
	good := routineWith(host, lists)
	good.senders = encounter.SenderSet{"cards": cardsWords{}}
	require.Contains(t, strings.Join(rowTexts(good), "\n"), "Guard plays a card.", "positive first: a sender that words the row")

	bad := routineWith(host, lists)
	bad.senders = encounter.SenderSet{"cards": mute{}}
	rows := strings.Join(rowTexts(bad), "\n")
	require.Contains(t, rows, "`hand` row 1 of `gambler`: Guard has an answer its sender `cards` could not say (no words for this).")
}
