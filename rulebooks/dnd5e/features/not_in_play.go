// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/internal/notinplay"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// notInPlay is every feature that can be held but does not deliver what it
// is for yet, by id, with what lifts it. A listed feature says so in its
// words ("Not yet implemented. Will …") and REFUSES ITS PRESS: it never
// spends a resource for nothing (ruled on rpg-toolkit#3226's closure). The
// commit that makes a feature work takes it off this list, and its words,
// its press and its row flip together.
var notInPlay = map[string]string{
	refs.Features.DeflectMissiles().ID: "toolkit#1992: the reduction and throw events have no consumer",
	refs.Features.FlurryOfBlows().ID:   "rpg-project#2060: no action makes the flurry strikes it banks until resolution's half lands",
	// Mechanics wait for the player-facing Stealth workflow; no issue is
	// filed for it.
	refs.Features.BlessingOfTheTrickster().ID: "the Stealth workflow",
}

// NotInPlay reports whether the feature ref names is held but not in play
// yet, and what lifts it. A feature not listed, and a nil ref, is in play;
// so is one a test has taken off the list ([notinplay.Unlist]), which is
// how the flip is proven before it is made.
func NotInPlay(ref *core.Ref) (string, bool) {
	if ref == nil {
		return "", false
	}
	if notinplay.Unlisted(ref.ID) {
		return "", false
	}
	lifts, listed := notInPlay[ref.ID]
	return lifts, listed
}

// inPlayPress is a listed feature's press as it runs once the feature is in
// play: its own check and its own act. It sits behind [refuseNotInPlay], so
// it is written and tested before it is reachable.
type inPlayPress interface {
	canPress(ctx context.Context, owner core.Entity, input FeatureInput) error
	press(ctx context.Context, owner core.Entity, input FeatureInput) error
}

// refuseNotInPlay refuses the press of a feature on the [notInPlay] list, in
// player words and before anything is spent; nil for a feature in play.
func refuseNotInPlay(ref *core.Ref, name string) error {
	if _, listed := NotInPlay(ref); !listed {
		return nil
	}
	return rpgerr.Newf(rpgerr.CodeNotAllowed, "%s is not yet implemented, so using it spends nothing", name)
}
