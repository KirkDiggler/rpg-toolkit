// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

const (
	nextTurnEnding = `{"ends_on":"next turn"}`
	waitingWords   = `{"name":"Shaken","maintenance":[` + nextTurnEnding + `],"again":"refused"}`
)
