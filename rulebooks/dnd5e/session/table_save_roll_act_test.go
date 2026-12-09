// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// The saver's act carries the working as the one shared Roll, built where the
// act is made: the server never decodes a calculation.
func TestTheSaversWorkingReachesHerActAsTheSharedRoll(t *testing.T) {
	s := newContestScene(t)
	_, err := s.drink("alice", 14)
	require.NoError(t, err)

	var found *session.TableStepAct
	for _, act := range tableActs(t, s.mgr, "alice") {
		if act.Step.Kind == tableplay.StepSaveWorking {
			found = &act
		}
	}
	require.NotNil(t, found, "positive first: the working act is there")
	require.NotNil(t, found.Roll, "and it carries the shared Roll")
	var saved tableplay.Step
	for _, act := range tableActs(t, s.mgr, "alice") {
		if act.Step.Kind == tableplay.StepSaved {
			saved = act.Step
		}
	}
	require.Equal(t, saved.Total, found.Roll.Total, "the roll's total is the save's total")
}
