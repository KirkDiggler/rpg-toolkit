// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// legacyBlob is a stored condition blob naming ref, which the statuses
// path refuses ([ErrLegacyHeld]) by the ref it routes on.
func legacyBlob(ref *core.Ref) json.RawMessage {
	return json.RawMessage(`{"ref":"` + ref.String() + `"}`)
}
