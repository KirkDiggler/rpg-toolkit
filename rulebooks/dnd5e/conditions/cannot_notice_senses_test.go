// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
)

type noticingSheet interface {
	SightFeet() int
	PassivePerception() int
}

type noticeCase struct {
	name, kind     string
	stored         monster.SensesData
	sight, passive int
}

var noticeCases = []noticeCase{
	{name: "character", kind: "character", sight: 120, passive: 11}, // the fixture has WIS 12 and no Perception proficiency
	{name: "monster with darkvision", kind: "monster", stored: monster.SensesData{Darkvision: 60, PassivePerception: 15}, sight: 60, passive: 15},
	{name: "monster without darkvision", kind: "monster", stored: monster.SensesData{PassivePerception: 12}, sight: 120, passive: 12},
}

func (tc noticeCase) world(t *testing.T) (slotWorld, noticingSheet) {
	t.Helper()
	w := newSlotWorldWithSenses(t, tc.kind, tc.stored)
	if w.pc != nil {
		return w, w.pc
	}
	return w, w.creature
}

func assertSenses(t *testing.T, sheet noticingSheet, sight, passive int, phase string) {
	t.Helper()
	assert.Equal(t, sight, sheet.SightFeet(), "%s: sight feet", phase)
	assert.Equal(t, passive, sheet.PassivePerception(), "%s: passive Perception", phase)
}

func TestCannotNoticeMasksBothSensesOnlyWhileHeld(t *testing.T) {
	for _, tc := range noticeCases {
		t.Run(tc.name, func(t *testing.T) {
			w, sheet := tc.world(t)
			assertSenses(t, sheet, tc.sight, tc.passive, "control before status")

			w.give(t, "notice")
			assertSenses(t, sheet, 0, 0, "holding cannot notice")
			if w.pc != nil {
				saved, err := w.pc.ToData()
				require.NoError(t, err)
				clean, err := character.Load(t.Context(), saved)
				require.NoError(t, err)
				require.False(t, clean.IsDirty(), "control: reload starts clean")
				assertSenses(t, clean, 0, 0, "reloaded while held")
				assert.False(t, clean.IsDirty(), "asking does not write the sheet")
			} else {
				saved := w.creature.ToData()
				require.Equal(t, tc.stored, saved.Senses, "control: held status does not change the stored senses")
				clean, err := monster.Load(t.Context(), saved)
				require.NoError(t, err)
				require.False(t, clean.IsDirty(), "control: reload starts clean")
				assertSenses(t, clean, 0, 0, "reloaded without attaching conditions")
				assert.False(t, clean.IsDirty(), "asking does not write the sheet")
				assert.Equal(t, tc.stored, clean.ToData().Senses, "stored senses are still intact")
			}

			w.end(t)
			assertSenses(t, sheet, tc.sight, tc.passive, "after the status ends")
		})
	}
}

func TestOtherCannotValuesLeaveSensesAlone(t *testing.T) {
	for _, tc := range noticeCases {
		t.Run(tc.name, func(t *testing.T) {
			for _, what := range []string{"act", "move", "speak"} {
				t.Run(what, func(t *testing.T) {
					w, sheet := tc.world(t)
					assertSenses(t, sheet, tc.sight, tc.passive, "control before status")
					w.give(t, what)
					assertSenses(t, sheet, tc.sight, tc.passive, "control while holding cannot "+what)
				})
			}
		})
	}
}

func TestMonsterSensesFailClosedWhenCarriedConditionsCannotBeRead(t *testing.T) {
	data := &monster.Data{ID: "watcher", Name: "Watcher", HitPoints: 10, MaxHitPoints: 10,
		Senses: monster.SensesData{Darkvision: 60, PassivePerception: 15}}
	unheld, err := monster.Load(t.Context(), data)
	require.NoError(t, err)
	assertSenses(t, unheld, 60, 15, "control before unreadable conditions")

	data.Conditions = []json.RawMessage{json.RawMessage(`{"ref":"dnd5e:conditions:unknown"}`)}
	held, err := monster.Load(t.Context(), data)
	require.NoError(t, err, "bare load carries the unreadable condition")
	_, err = held.CannotNotice()
	require.Error(t, err, "reading the carried condition fails")
	assertSenses(t, held, 0, 0, "unreadable conditions")
}
