// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

// Address is one held copy of a status on one creature: who holds it
// (Holder), the status's bare id (Status, as [Data].ID), and the link it
// was given under (Link, as [Data].Link). Link is exact identity: an empty
// Link names only a copy given under no link, and is never a wildcard, so
// one caster's copy can be ended without touching an otherwise identical
// copy somebody else gave.
type Address struct {
	Holder string `json:"holder"`
	Status string `json:"status"`
	Link   string `json:"link"`
}

// AddressOf is the address of the saved copy d on holder.
func AddressOf(holder string, d Data) Address {
	return Address{Holder: holder, Status: d.ID, Link: d.Link}
}
