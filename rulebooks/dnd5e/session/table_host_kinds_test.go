// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

func TestTheSessionAnswersEveryKindTheTableAsks(t *testing.T) {
	s := newContestScene(t)
	host, err := s.mgr.NewTableCheckerForTest(context.Background(), "sess")
	require.NoError(t, err)
	ctx := context.Background()

	listed := map[string]bool{}
	for _, kind := range host.Kinds() {
		listed[kind.Kind] = kind.Changes
	}
	require.Equal(t, map[string]bool{
		tableplay.KindSkillCheck: false, tableplay.KindSavingThrow: false, tableplay.KindPassive: false,
		tableplay.KindRemake: false, tableplay.KindCoinHeld: false,
		tableplay.KindPay: true, tableplay.KindGiveStatus: true,
	}, listed, "every kind the table names, each a read or a change as the table asks it")

	s.script(12, 12)
	skill, err := host.Read(ctx, &tableplay.Request{Kind: tableplay.KindSkillCheck, Member: "alice", Body: []byte(`{"skill":"perception"}`)})
	require.NoError(t, err)
	require.NotEmpty(t, skill.Roll, "a roll's working is kept")
	save, err := host.Read(ctx, &tableplay.Request{Kind: tableplay.KindSavingThrow, Member: "alice", Body: []byte(`{"ability":"constitution"}`)})
	require.NoError(t, err)
	require.Equal(t, 14, save.Total, "d20 12 and Constitution 14 (+2)")
	passive, err := host.Read(ctx, &tableplay.Request{Kind: tableplay.KindPassive, Member: "alice", Body: []byte(`{"skill":"watch"}`)})
	require.NoError(t, err)
	require.Positive(t, passive.Total)
	s.script(15)
	again, err := host.Read(ctx, &tableplay.Request{
		Kind: tableplay.KindRemake, Member: "alice",
		Body: []byte(`{"standing":{"total":` + strconv.Itoa(skill.Total) + `,"roll":` + string(skill.Roll) + `},"situation":{"name":"both (placeholder)","entity":"alice"}}`),
	})
	require.NoError(t, err)
	require.LessOrEqual(t, again.Total, skill.Total, "a standing roll made again at disadvantage is never better")
	coin, err := host.Read(ctx, &tableplay.Request{Kind: tableplay.KindCoinHeld, Member: "guard-1"})
	require.NoError(t, err)
	require.Equal(t, s.purse("guard-1"), coin.Total, "a guard's coin is his sheet's")
}

func TestAChangeIsHeldUntilTheMoveCommits(t *testing.T) {
	s := newContestScene(t)
	host, err := s.mgr.NewTableCheckerForTest(context.Background(), "sess")
	require.NoError(t, err)
	pay := &tableplay.Request{
		Kind: tableplay.KindPay, Member: "alice",
		Body: []byte(`{"key":"stake","profile":{"pools":{"coin":5}}}`),
	}
	before := s.coins("alice")

	verdict, err := host.Would(context.Background(), pay)
	require.NoError(t, err)
	require.Empty(t, verdict.Refused, "positive first: alice can pay")
	done, err := host.Do(context.Background(), pay)
	require.NoError(t, err)
	require.Empty(t, done.Refused)
	require.Equal(t, before, s.coins("alice"), "the payment is held by the verb, and saved only when it commits")

	// A verb that fails after its pay leaves every sheet as it was: the whole-verb
	// checks are TestAVerbThatFailsAfterTheDrinkGivesNoStatus and TestAPayIsDroppedWhenTheVerbFails.
}
