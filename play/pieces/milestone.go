// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package pieces

import "github.com/KirkDiggler/rpg-toolkit/core"

// MilestoneKind names a boundary a verb crossed.
type MilestoneKind string

// The closed v1 milestone kind set.
const (
	// Rolled marks pieces taking faces; Faces are the faces handed in.
	Rolled MilestoneKind = "rolled"
	// Revealed marks pieces moved by a reveal; Place is where they went.
	Revealed MilestoneKind = "revealed"
	// Moved marks picked pieces moved; Place is where they went.
	Moved MilestoneKind = "moved"
	// Turned marks one piece's face changed; Faces are the old face then the new.
	Turned MilestoneKind = "turned"
)

// Milestone is a boundary returned, never published, by the verb that caused it (R4).
// Fields a kind does not use are zero.
type Milestone struct {
	Kind   MilestoneKind
	Player core.EntityID
	Place  string
	Faces  []int
}
