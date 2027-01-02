// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// inspirationReachFeet is how far a bard's inspiration reaches: 60 feet, RAW.
//
// UNLIKE HELP'S FIVE, this one is the rule rather than a ruling. Help's reach
// was narrowed to "stand next to a friend" on purpose (see [helpReachFeet]);
// Bardic Inspiration says 60 feet and there is nothing fiddly about it to
// simplify. What IS diverged is the other half of RAW's sentence — "a creature
// who can hear you": the rule here is range only. That was written when no
// hearing primitive existed; one does now, in the encounter pinned here
// ([encounter.Encounter.HearsVoiceOf], rpg-toolkit#3303: who would hear a
// voice, read and not landed, a down or cannot-notice listener hearing
// nothing). Gating the candidates on it is owed and not yet built: the
// follow-up is to offer an ally only when HearsVoiceOf(ally, bard) is known and
// true, with an unknown pair refused as an unknown sighting is. Until then a
// deafened or out-of-earshot ally within 60 feet is still offered.
const inspirationReachFeet = 60

// allyCandidatesFor builds the candidate universe for one ability that takes an
// ally.
//
// A SWITCH ON THE REF, and deliberately not a table of reaches. The two
// abilities here differ by more than a number — inspiration also refuses a
// creature who already holds a die — and a shared table keyed by reach would
// have hidden that second difference behind the first. A ref this seam does
// not recognise falls back to Help's rule, which is the narrowest one: a new
// targeted ability reaching this switch is offered adjacent allies rather than
// the whole room, and the fix is a case here.
func (m *Manager) allyCandidatesFor(
	ctx context.Context,
	ability *core.Ref,
	enc *encounter.Encounter,
	standing encounter.Participation,
	roster []encounter.Member,
	positions map[string]spatial.Position,
	holdings []perception.Holding,
	member string,
) ([]targetPreflight, error) {
	if ability != nil && ability.ID == refs.Features.BardicInspiration().ID {
		return m.inspirationCandidates(ctx, enc, standing, roster, positions, holdings, member)
	}
	return helpCandidates(enc, standing, roster, positions, holdings, member)
}

// inspirationCandidates is Bardic Inspiration's candidate universe: allies this
// member can see, standing, within 60 feet, who are not already holding a die.
//
// # Not yourself, and that is free here
//
// RAW says "a creature other than yourself". The shared ally builder already
// skips the actor when it walks the holdings — you do not hold a sighting of
// yourself — so the rule is enforced by the mechanism rather than by a second
// check. The feature refuses a self-grant again at the point of activation,
// where both identities are in hand.
//
// # Already inspired is a SHORTFALL, not an error
//
// RAW allows one die at a time, and replacing one would spend a use to
// overwrite a use — the player would see a charge and no change. So the row
// stays, with "already inspired" on it, the way "ally is down" and "ally out of
// reach" do: visible before it is chosen rather than discovered by choosing it.
//
// # It reads sheets, and only the ones already in the answer
//
// Whether somebody holds a die is written on their sheet and nowhere else, so
// this asks. It asks ONLY about candidates that already passed sight, kind,
// standing and reach — the same cost argument the standing consult makes one
// layer up. A sheet it cannot read is an error, not an available candidate:
// "we could not check" and "they already have one" are different answers, and
// offering the die over the first would let a second one overwrite the first.
func (m *Manager) inspirationCandidates(
	ctx context.Context,
	enc *encounter.Encounter,
	standing encounter.Participation,
	roster []encounter.Member,
	positions map[string]spatial.Position,
	holdings []perception.Holding,
	member string,
) ([]targetPreflight, error) {
	allies, err := allyCandidates(
		enc, standing, roster, positions, holdings, member, inspirationReachFeet, "inspiration",
	)
	if err != nil {
		return nil, err
	}

	// The verb's game, kept on its standing seam: what a sheet's hold is read
	// with.
	var game *status.Game
	if seam, ok := standing.(standingSeam); ok {
		if game, err = seam.statusGame(); err != nil {
			return nil, fmt.Errorf("inspiration offers: %w", err)
		}
	}
	for i := range allies {
		if !allies[i].available {
			continue
		}
		words, held, err := m.holdsInspiration(ctx, string(allies[i].member), game)
		if err != nil {
			return nil, fmt.Errorf("inspiration offers: %w", err)
		}
		if held {
			why := Shortfall{Reason: ShortfallUnavailable, Text: words}
			allies[i].available = false
			allies[i].why = &why
			allies[i].refused = &CannotActivateError{Reason: words,
				cause: fmt.Errorf("%w: %s", resolution.ErrActivationRefused, words)}
		}
	}
	return allies, nil
}

// holdsInspiration reports whether a member's stored sheet already carries a
// Bardic Inspiration die.
//
// A sheet that is not a character's — a monster ally, a member the repository
// cannot produce — holds no die this seam can see, which is the honest answer
// to a question about a character sheet that does not exist. A sheet that
// exists but cannot be read, or that is read with no game to read its
// statuses by, is an error: "we could not check" is not "they hold none".
//
// The die is the inspired status among the ones the sheet holds.
func (m *Manager) holdsInspiration(ctx context.Context, member string, game *status.Game) (string, bool, error) {
	data, err := m.sheetsFor(nil).load(ctx, "ally", member)
	if err != nil {
		if errors.Is(err, ErrNoCharacter) {
			return "", false, nil
		}
		return "", false, err
	}
	if game == nil {
		return "", false, fmt.Errorf("ally %q: %w: no game to read their statuses by", member, ErrInvalidSession)
	}
	// The game says whether a second die is refused, and in what words
	// ([status.Game.RefusesGiving]): the session reads, it never rules.
	return game.RefusesGiving(data.Statuses, refs.Statuses.Inspired().ID)
}
