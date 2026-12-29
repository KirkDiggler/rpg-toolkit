// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package checks

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// joinRollSources is first then second in one new slice, each source's ref
// copied, so nothing downstream aliases the caller's input. Both empty is nil.
func joinRollSources(first, second []dnd5eEvents.RollSource) []dnd5eEvents.RollSource {
	if len(first)+len(second) == 0 {
		return nil
	}
	out := make([]dnd5eEvents.RollSource, 0, len(first)+len(second))
	for _, source := range first {
		out = append(out, dnd5eEvents.CloneRollSource(source))
	}
	for _, source := range second {
		out = append(out, dnd5eEvents.CloneRollSource(source))
	}
	return out
}

// validateNamedSources refuses, before any die is rolled, a source that cannot
// say which rule it is and whose: a valid ref, a name and an entity.
func validateNamedSources(kind string, sources []dnd5eEvents.RollSource) error {
	for i, source := range sources {
		switch {
		case source.Ref == nil:
			return rpgerr.Newf(rpgerr.CodeInvalidArgument, "%s source %d has no ref", kind, i)
		case source.Ref.IsValid() != nil:
			return rpgerr.Wrapf(source.Ref.IsValid(), "%s source %d has an invalid ref", kind, i)
		case strings.TrimSpace(source.Name) == "":
			return rpgerr.Newf(rpgerr.CodeInvalidArgument, "%s source %d has no name", kind, i)
		case strings.TrimSpace(source.SourceID) == "":
			return rpgerr.Newf(rpgerr.CodeInvalidArgument, "%s source %d names no entity", kind, i)
		}
	}
	return nil
}
