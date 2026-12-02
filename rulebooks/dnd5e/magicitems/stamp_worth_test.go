// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package magicitems_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
)

func madKing() magicitems.Stamp {
	return magicitems.Stamp{Site: "the-mad-king", Item: "brass-key", Version: "3f9a"}
}

// Test 7: the stamp.
func TestNewStampsTheCopyWithWhereItCameFromAndTheFormat(t *testing.T) {
	item, err := magicitems.New("taken-1", keyDescription(), madKing())
	require.NoError(t, err)

	assert.Equal(t, madKing(), item.From)
	assert.Equal(t, 1, item.Format)
	require.NoError(t, item.Validate())
}

func TestACopyWithoutItsStampOrFormatIsRefusedWithASentence(t *testing.T) {
	good, err := magicitems.New("taken-1", keyDescription(), madKing())
	require.NoError(t, err)

	cases := map[string]func(d *magicitems.Data){
		"no site":        func(d *magicitems.Data) { d.From.Site = "" },
		"no item":        func(d *magicitems.Data) { d.From.Item = "" },
		"no version":     func(d *magicitems.Data) { d.From.Version = "" },
		"no format":      func(d *magicitems.Data) { d.Format = 0 },
		"unknown format": func(d *magicitems.Data) { d.Format = 2 },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			bad := good.Clone()
			mutate(&bad)
			err := bad.Validate()
			require.Error(t, err)
			assert.Contains(t, err.Error(), `item "taken-1"`)
			assert.Contains(t, err.Error(), "copied from")
		})
	}

	_, err = magicitems.New("taken-1", keyDescription(), magicitems.Stamp{})
	require.Error(t, err, "a copy cannot be made without saying where it is from")
}

// Test 8: the worth.
func TestValueCompilesToTheAmountOnTheCopy(t *testing.T) {
	d := mustCompile(t, "brass-key", `{"name": "Brass key", "value": "50 gp"}`)

	require.NotNil(t, d.Worth)
	assert.Equal(t, currency.FromGold(50), *d.Worth)
}

func TestNoValueIsNoStampedWorth(t *testing.T) {
	d := mustCompile(t, "brass-key", `{"name": "Brass key"}`)
	assert.Nil(t, d.Worth)
}

func TestAValueThatIsNotAnAmountOfCoinIsRefusedNamingTheItem(t *testing.T) {
	for name, block := range map[string]string{
		"bare number":  `{"name": "Key", "value": 50}`,
		"bare text":    `{"name": "Key", "value": "50"}`,
		"unknown unit": `{"name": "Key", "value": "50 zz"}`,
		"negative":     `{"name": "Key", "value": "-5 gp"}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := compile(t, "brass-key", block)
			require.Error(t, err)
			assert.Contains(t, err.Error(), `item "brass-key"`)
			assert.Contains(t, err.Error(), "`value`")
		})
	}
}

func TestAWornItemMayCarryAWorthToo(t *testing.T) {
	d := mustCompile(t, "cloak", `{"name": "Cloak", "slot": "cloak", "value": "5 sp",
		"lets": [{"use": "second wind", "with": {"level": 1}}]}`)
	require.NotNil(t, d.Worth)
	assert.Equal(t, currency.FromSilver(5), *d.Worth)
}
