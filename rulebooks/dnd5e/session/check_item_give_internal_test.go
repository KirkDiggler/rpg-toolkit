// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// AN ITEM NAMING A STATUS IT CANNOT GIVE (rpg-project#1932). A thing's
// `give` names a status of the game by id, and the rules refuse one whose
// giving needs more than a giver and a link filled (`inspired` needs its
// bard's die). A site file cannot write one (the site compiler names only the
// site's own statuses), so the compiled tonic is changed after the
// load to name it: the content check refuses the item at its path, in the
// rules' words, and nothing else.
func TestAnItemNamingAStatusItCannotGiveIsRefusedAtItsPath(t *testing.T) {
	raw, err := os.ReadFile("testdata/a-thing-gives-a-status-walk.yaml")
	require.NoError(t, err)
	compiled, err := dungeonspec.Load(raw)
	require.NoError(t, err)
	checked, err := CheckContent(&CheckContentInput{Dungeon: &compiled, World: worldFile("testdata/a-thing-gives-a-status-walk.yaml")})
	require.NoError(t, err)
	require.Empty(t, checked.Items, "positive first: the tonic giving the site's status is refused by nothing")

	changed := 0
	walkCompiled(&compiled, reflect.TypeOf(encounter.ItemGrant{}), func(v reflect.Value) {
		g := v.Addr().Interface().(*encounter.ItemGrant)
		if g.ID != "bulls-tonic" || !bytes.Contains(g.Item, []byte(`"bulls-strength"`)) {
			return
		}
		var item map[string]any
		require.NoError(t, json.Unmarshal(g.Item, &item))
		lets, _ := item["lets"].([]any)
		require.NotEmpty(t, lets)
		let, _ := lets[0].(map[string]any)
		let["give"] = map[string]any{"status": "inspired"} // a rulebook status counts its own rounds
		edited, err := json.Marshal(item)
		require.NoError(t, err)
		g.Item = edited
		changed++
	})
	require.NotZero(t, changed, "the tonic now names inspired")

	checked, err = CheckContent(&CheckContentInput{Dungeon: &compiled, World: worldFile("testdata/a-thing-gives-a-status-walk.yaml")})
	require.NoError(t, err)
	require.Len(t, checked.Items, 1, "the one item is refused")
	require.Equal(t, "bulls-tonic", checked.Items[0].ItemID)
	require.Equal(t, "customItems.bulls-tonic", checked.Items[0].Path)
	require.Contains(t, checked.Items[0].Message, "`give.status` is \"inspired\", which a thing cannot give", "in the rules' words")
	t.Logf("refused with: %s", checked.Items[0].Message)
}
