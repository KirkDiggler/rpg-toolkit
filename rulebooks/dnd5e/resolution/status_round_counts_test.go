// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

const (
	roundDrunk     = "drunk:hero"
	firstCup       = "coffee:first"
	secondCup      = "coffee:second"
	afterCoffee    = `{"ends_after_given":{"status":"coffee","rounds":4}}`
	halvedByCoffee = `{"rounds_halve_when_given":"coffee"}`
	coffeeWords    = `{"name":"Coffee","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],` +
		`"when_given":[{"heal":1}],"again":"refused"}`
)
