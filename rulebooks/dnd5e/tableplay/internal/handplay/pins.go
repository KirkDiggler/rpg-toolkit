// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay

// The pin move lands alone: these imports keep the three leaves required while
// go mod tidy runs, and the next commit replaces them with the real uses.
import (
	_ "github.com/KirkDiggler/rpg-toolkit/play/clock"
	_ "github.com/KirkDiggler/rpg-toolkit/play/game"
	_ "github.com/KirkDiggler/rpg-toolkit/play/pieces"
)
