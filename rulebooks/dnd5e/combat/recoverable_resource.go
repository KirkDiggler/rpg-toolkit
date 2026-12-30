// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package combat provides D&D 5e combat mechanics implementation
package combat

import (
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/resources"
)

// Refill is how much of a pool comes back when a rest fills it. It is a
// value, read off the pool, never a function: the pool decides its own
// refill from its own data.
type Refill int

const (
	// RefillAll brings the pool back to its maximum. It is the zero value,
	// so a pool that says nothing refills to full.
	RefillAll Refill = iota

	// RefillHalfAtLeastOne brings back half the pool's maximum, rounded
	// down, at least one, never above the maximum (hit dice, PHB p.186).
	RefillHalfAtLeastOne
)

// RecoverableResource is a pool an owner spends and a rest refills: a
// mechanics/resources.Resource plus the rest that fills it (ResetType) and
// how much comes back (Refill).
//
// The pool manages its own refill: told which rest happened (Rest), it
// decides from its own data whether that rest fills it and by how much. It
// keeps no listener on the bus; whoever owns the pool tells it.
//
// Example: a monk's ki fills all the way on a short rest, a wizard's spell
// slots on a long one; hit dice come back half, at least one, on a long rest.
type RecoverableResource struct {
	Resource    *resources.Resource     // The underlying resource (use explicit field, not embedding)
	CharacterID string                  // The character this pool belongs to
	ResetType   coreResources.ResetType // The rest that fills it (a long rest also covers a short rest)
	Refill      Refill                  // How much comes back when a rest fills it
}

// Use consumes the specified amount from the resource.
// Returns an error if there isn't enough available.
func (r *RecoverableResource) Use(amount int) error {
	return r.Resource.Use(amount)
}

// Restore adds the specified amount back to the resource (up to maximum).
func (r *RecoverableResource) Restore(amount int) {
	r.Resource.Restore(amount)
}

// RestoreToFull restores the resource to its maximum value.
func (r *RecoverableResource) RestoreToFull() {
	r.Resource.RestoreToFull()
}

// IsEmpty returns true if the resource has no uses remaining.
func (r *RecoverableResource) IsEmpty() bool {
	return r.Resource.IsEmpty()
}

// IsFull returns true if the resource is at maximum capacity.
func (r *RecoverableResource) IsFull() bool {
	return r.Resource.IsFull()
}

// Current returns the current amount available.
func (r *RecoverableResource) Current() int {
	return r.Resource.Current
}

// Maximum returns the maximum capacity.
func (r *RecoverableResource) Maximum() int {
	return r.Resource.Maximum
}

// ID returns the resource identifier.
func (r *RecoverableResource) ID() string {
	return r.Resource.ID
}

// IsAvailable returns true if any resource is available.
func (r *RecoverableResource) IsAvailable() bool {
	return r.Resource.IsAvailable()
}

// RecoverableResourceConfig provides configuration for creating a recoverable resource
type RecoverableResourceConfig struct {
	ID          string                  // Unique identifier for the resource
	Maximum     int                     // Maximum value for the resource
	CharacterID string                  // Character this resource belongs to
	ResetType   coreResources.ResetType // When the resource recovers
	Refill      Refill                  // How much comes back (zero value: all of it)
}

// NewRecoverableResource creates a new recoverable resource with the given configuration.
// The resource starts at full capacity (Current = Maximum).
func NewRecoverableResource(config RecoverableResourceConfig) *RecoverableResource {
	return &RecoverableResource{
		Resource:    resources.NewResource(config.ID, config.Maximum),
		CharacterID: config.CharacterID,
		ResetType:   config.ResetType,
		Refill:      config.Refill,
	}
}

// Rest tells the pool a rest of the given kind happened. The pool answers
// for itself: a rest that satisfies its ResetType ([RestSatisfies]) fills
// it by its Refill; any other rest leaves it alone. It reports whether its
// count rose.
func (r *RecoverableResource) Rest(rest coreResources.ResetType) bool {
	if !RestSatisfies(rest, r.ResetType) {
		return false
	}

	before := r.Current()
	switch r.Refill {
	case RefillHalfAtLeastOne:
		r.Restore(max(1, r.Maximum()/2))
	default:
		r.RestoreToFull()
	}
	return r.Current() > before
}

// RestSatisfies reports whether a rest of one kind fills a pool that resets
// on another: like for like, and a long rest also fills what resets on a
// short one (PHB p.186). It is the one copy of that rule; character pools,
// item pools and the rest report all read it.
func RestSatisfies(rest, reset coreResources.ResetType) bool {
	return reset == rest || (rest == coreResources.ResetLongRest && reset == coreResources.ResetShortRest)
}
