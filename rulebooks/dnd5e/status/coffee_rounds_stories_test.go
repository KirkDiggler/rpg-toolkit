// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

const (
	drunkAfterRounds  = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"ends_after_given":{"status":"coffee","rounds":4}}],"again":"refused"}`
	drunkHalvesRounds = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"rounds_halve_when_given":"coffee"}],"again":"refused"}`
	drunkBothRounds   = `{"name":"Drunk","changes":[{"disadvantage":"saves"},{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"},{"ends_after_given":{"status":"coffee","rounds":4}},{"rounds_halve_when_given":"coffee"}],"again":"refused"}`
)
