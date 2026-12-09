// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import "time"

// hostTime is the host's clock for a test that exits the run and cares nothing
// for the time: an exit needs one, as a deal, a keep and a leave do.
var hostTime = time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
