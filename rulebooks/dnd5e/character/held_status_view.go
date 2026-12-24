// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// HeldStatusView is the immutable projection of one status the character
// holds: its ref ([status.RefOf], "dnd5e:statuses:<id>"), the title a player
// is shown, the status's own detail, and the member who gave it. It is the
// statuses' row beside [ConditionView], which reads the old conditions; the
// two live side by side until the flip retires the condition rows.
type HeldStatusView struct {
	// Ref is the status's ref: {Module: "dnd5e", Type: "statuses", ID: id}.
	Ref core.Ref

	// Name is the status's title. Never empty: a status with no title is
	// named by its id.
	Name string

	// Detail is what the status says about itself. May be empty.
	Detail string

	// SourceMember is the member that gave the status (its With["giver"],
	// [status.GiverHole]), or nil for a status given with no giver, such as
	// one the character's class grants.
	SourceMember *string
}

// HeldStatusViewInput is the input to (*Character).HeldStatusView. It
// carries nothing today: the projection reads only the sheet's statuses.
type HeldStatusViewInput struct{}

// HeldStatusViewOutput wraps the projected rows.
type HeldStatusViewOutput struct {
	// Statuses is one row per held status, sorted by Ref.String(). Empty,
	// never nil, for a character holding none.
	Statuses []HeldStatusView
}

// HeldStatusView projects the statuses the character holds as rows a player
// reads: each loaded from the rulebook's status game ([status.RulebookGame])
// so its title and detail are the status's own. It reads the sheet's saved
// statuses only, changes nothing and never publishes; the rows are detached
// values.
//
// It fails, with no partial output, when a held status does not load from
// the rulebook (an unknown id, or a giving the status refuses), or when a
// status's giver is not a member id (a non-string, or empty).
func (c *Character) HeldStatusView(_ *HeldStatusViewInput) (*HeldStatusViewOutput, error) {
	held, err := status.RulebookGame().LoadHeld(c.statuses)
	if err != nil {
		return nil, rpgerr.Wrap(err, "held status view")
	}
	rows := make([]HeldStatusView, 0, len(held))
	for _, st := range held {
		giver, err := statusGiver(st.Name, st.Given)
		if err != nil {
			return nil, err
		}
		var source *string
		if giver != "" {
			source = &giver
		}
		name := st.Title
		if name == "" {
			name = st.Name
		}
		rows = append(rows, HeldStatusView{
			Ref:          *status.RefOf(st.Name),
			Name:         name,
			Detail:       st.Detail,
			SourceMember: source,
		})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		return rows[i].Ref.String() < rows[j].Ref.String()
	})
	return &HeldStatusViewOutput{Statuses: rows}, nil
}

// statusGiver is the giver a status was given with, "" when it names none,
// and an error when its giver is not a non-empty string.
func statusGiver(id string, given map[string]any) (string, error) {
	raw, ok := given[status.GiverHole]
	if !ok {
		return "", nil
	}
	giver, ok := raw.(string)
	if !ok || giver == "" {
		return "", rpgerr.Newf(rpgerr.CodeInvalidArgument,
			"held status %s names a giver that is not a member id: %v", id, raw)
	}
	return giver, nil
}
