// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"maps"
)

// fixedWorldStatuses is a host's world list held in memory, by world id: a
// test's [WorldStatusRepository] that gathers nothing.
type fixedWorldStatuses map[string]map[string]json.RawMessage

// GetWorldStatuses is the list of world; empty when it has none.
func (f fixedWorldStatuses) GetWorldStatuses(_ context.Context, world string) (map[string]json.RawMessage, error) {
	return maps.Clone(f[world]), nil
}
