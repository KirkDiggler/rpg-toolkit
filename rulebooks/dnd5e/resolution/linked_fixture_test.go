// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"
	"sync/atomic"
	"testing"
)

var testApplicationSequence atomic.Uint64

// Test callers supply distinct invocation identities just as the host supplies
// act/ordinal keys. This is fixture construction, never a production fallback.
func testApplicationID(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("test:%s:%d", t.Name(), testApplicationSequence.Add(1))
}
