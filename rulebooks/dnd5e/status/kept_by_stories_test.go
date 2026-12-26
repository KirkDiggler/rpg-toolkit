// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

// Four stories of a status kept up by its giver (rpg-project#1696): the giver
// holds the giving's own record, with every ending the author wrote, and the
// receiver holds only what the status changes.

// kathyAlice is the same without Bob, and aliceKathy the other order.

// cursed waits for the blessing Kathy keeps up for Alice.
const cursedByKathysBlessing = `{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_when_given":"kathys-blessing"}],"again":"refused"}`
