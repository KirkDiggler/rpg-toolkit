// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import "strings"

// NotInPlayWords begin the detail of a status that is given but plays
// nothing yet: a mark held until its effects land ("Not yet implemented.
// Will give you …"). TestEveryMarkSaysWhetherItPlays holds every mark to
// it, unless a named reader plays the mark.
const NotInPlayWords = "Not yet implemented."

// SaysNotInPlay reports whether st says it plays nothing yet: its detail
// begins [NotInPlayWords]. An offer reads it to say which of what it gives
// does not play (rpg-project#2081).
func SaysNotInPlay(st Status) bool { return strings.HasPrefix(st.Detail, NotInPlayWords) }
