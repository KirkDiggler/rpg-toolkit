// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// SightArea is a current, observer-visible sight-obscuring footprint. It
// reveals no hidden creator identity and never instructs a client to infer rules.
type SightArea struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Ref  string `json:"ref"`
	// Cells is the area's footprint: the cells a member stands in to be
	// inside it, sorted and without repeats, as the encounter keeps them.
	Cells []spatial.Position `json:"cells"`
}

// Areas reports the active sight areas observable by the requested member.
// It shares View's session/member authorization scope; geometry is encounter-owned.
func (m *Manager) Areas(ctx context.Context, in *ViewInput) ([]SightArea, error) {
	if in == nil {
		return nil, fmt.Errorf("areas: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" {
		return nil, fmt.Errorf("areas: %w", ErrNoMemberID)
	}
	data, err := m.loadSessionData(ctx, in.Session)
	if err != nil {
		return nil, fmt.Errorf("areas: %w", err)
	}
	enc, err := m.loadWorld(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("areas: %w", err)
	}
	// Validate membership through the same owner read as View.
	if _, err := enc.View(&encounter.ViewInput{Member: encounter.MemberID(in.Member)}); err != nil {
		return nil, translate(err)
	}
	return projectAreas(enc, in.Member), nil
}

func projectAreas(enc *encounter.Encounter, member string) []SightArea {
	areas := enc.SightAreasFor(encounter.MemberID(member))
	out := make([]SightArea, 0, len(areas))
	for _, a := range areas {
		opaque := sha256.Sum256([]byte(a.ID))
		out = append(out, SightArea{ID: hex.EncodeToString(opaque[:16]), Name: a.Name, Ref: a.Ref, Cells: slices.Clone(a.Cells)})
	}
	return out
}
