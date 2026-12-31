// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package notinplay

// PretendNotTesting makes Unlist see a binary that is not a test, and
// returns the restore; running the restore twice is harmless.
func PretendNotTesting() (restore func()) {
	was := testingNow
	testingNow = func() bool { return false }
	return func() { testingNow = was }
}
