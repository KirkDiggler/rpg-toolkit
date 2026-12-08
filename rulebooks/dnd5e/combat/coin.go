// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat

import coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"

// CoinPool is the key of coin in [SpendProfile.Pools].
//
// Amounts are COPPER, the one unit a wallet is kept in. The payer's own sheet
// answers it: a character from its wallet, a monster from the wallet on its
// sheet. The gate never learns which, and a sheet with no wallet answers zero,
// which refuses any cost in coin rather than charging it to nothing.
//
// Coin is a keyed pool and never a field of [SpendProfile]: a profile names
// currencies by key so a new one is a key, not a new field on every profile.
const CoinPool coreResources.ResourceKey = "coin"
