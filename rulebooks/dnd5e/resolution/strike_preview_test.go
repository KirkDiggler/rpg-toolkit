// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAProtectorsPreviewIsTheStrikesOtherAttacked: the preview asks a
// bystander the strike's own question — other_attacked, with the facts
// the strike raises — so a protector's row says what its firing does. The
// one difference is a fact the actor cannot see: whether the protector
// holds a shield, which the strike reads from the protector's sheet. The
// preview shows the row depending on it; given it, the same statuses asked
// the same event answer what the row says.
func (s *PreviewTestSuite) TestAProtectorsPreviewIsTheStrikesOtherAttacked() {
	seen := previewSeen{informFighter: {previewSeenStatus("fighting_style_protection", "")}}
	enc := s.scene(everyoneSeesTheWholeMap{}, true, seen)
	out := s.inform(enc, s.armed(), informGoblin1)
	row := s.rowOf(out.StatusRowsOthersByTarget[informGoblin1], "fighting_style_protection")
	s.Equal(informFighter, row.Who)
	s.Equal(generic.Depends, row.State)
	s.Equal("Depends on whether you have a shield in hand", row.Why, "the shield in the protector's hand is the one fact the actor cannot see")

	observed, err := enc.ObservedContext(&encounter.ViewInput{Member: informRogue})
	s.Require().NoError(err)
	p, err := newPreview(&InformAttackInput{
		Observed: observed, Actor: s.armed(), Attack: dagger().Attack, Targets: []string{informGoblin1}, Game: s.game,
	})
	s.Require().NoError(err)
	frame, err := p.frame(informGoblin1)
	s.Require().NoError(err)
	e, err := statusOtherAttackedEvent(&statusAttackInput{Frame: frame, Attack: dagger().Attack, Cast: p.cast}, informFighter)
	s.Require().NoError(err)
	e.Facts[status.FacetShield] = status.Yes

	c := &courier{game: s.game, cast: p.cast, held: map[string]status.Held{informFighter: p.seen[informFighter].held}}
	said, err := c.ask(courierEvent{Holder: informFighter, Event: e})
	s.Require().NoError(err)
	s.Require().Len(said, 1)
	s.Equal(row.Does, status.SayDo(said[0].Do), "with the shield, the firing offers what the row says")
}
