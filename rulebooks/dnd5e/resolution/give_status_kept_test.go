// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

// A status kept up by its giver is kept ON its giver (rpg-project#1699, on the
// rules half rpg-project#1696): the giver's sheet holds the giving's own record
// and every ending the author wrote, the receiver's holds what the status
// changes. The bard gives, the hero receives.

// keptWords is a blessing its giver keeps up: it ends when its giver rests, takes
// damage or is dropped to zero.
const keptWords = `{"name":"Kept blessing","kept_by":"giver","changes":[{"advantage":"saves"}],` +
	`"maintenance":[{"ends_on":"rest"},{"ends_on":"damaged"},{"ends_on":"dropped to zero"}],"again":"refused"}`
