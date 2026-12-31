// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A rider its target cannot hold (rpg-project#2072, comment 8260614423):
// a give that rides a hit or a failed save is told as not landing for the
// receiver whose sheet cannot answer it, and the outcome it rode still
// happens. Before, the landing refused the whole resolution
// (ErrGivingRefused), and a driven monster whose strike carried such a
// rider could never pass its turn: every retry picked the same strike.

// unholdable is a rider the ally cannot hold: Unarmored Movement reads a
// monk level the ally, a fighter, does not have.
const unholdable = "unarmored_movement"

// Door: a strike's OnHitStatuses (strikeMachine.statusGiveOnHit). The blow
// lands its damage; the rider is told Given false and refused on
// Output.Refused in the sheet's words, naming the ally and the status; the
// ally holds nothing new, and a rider she can hold beside it still lands.
func (s *StrikeCourierTestSuite) TestARiderItsTargetCannotHoldIsToldAndTheBlowLands() {
	in := s.strike()
	in.Definition = gives(unholdable, nil)
	in.Definition.Attack.OnHitStatuses = append(in.Definition.Attack.OnHitStatuses, in.Definition.Attack.OnHitStatuses[0])
	in.Definition.Attack.OnHitStatuses[1].ID = "prone"
	s.roll(15, 3)

	o, out := s.strikeAt(in, s.three(nil, nil, nil)...)

	s.True(o.Hit)
	s.Equal(6, o.Damage, "the blow's damage is dealt")
	s.Require().Len(o.Statuses, 2)
	s.Equal(*status.RefOf(unholdable), o.Statuses[0].Ref)
	s.False(o.Statuses[0].Given, "the rider does not land")
	s.Empty(o.Statuses[0].Imposed)
	s.True(o.Statuses[1].Given, "a rider she can hold still lands")
	s.NotContains(heldIDs(out, allyID), unholdable)
	s.Contains(heldIDs(out, allyID), "prone")
	s.Require().Len(out.Refused, 1)
	refused := out.Refused[0]
	s.Equal(allyID, refused.Holder, "the one whose sheet refused it")
	s.Equal(unholdable, refused.Status)
	s.Equal("Unarmored Movement", refused.Name)
	s.Contains(refused.Why, "cannot be held: ")
	s.Contains(refused.Why, "monk_level")
}

// Door: a failed save's statuses (contestMachine.statusGive). The save is
// failed and told; what it gives that the hero cannot hold is not given,
// told on Output.Refused, and what she can hold beside it is given.
func (s *SaveSeenTestSuite) TestAFailedSavesStatusItsSaverCannotHoldIsToldAndTheRestLands() {
	roller := &facesRoller{faces: []int{3}}
	gate := &saves.SaveGate{Abilities: []abilities.Ability{abilities.DEX}, DC: saves.DCStatic(30), OnSuccess: saves.Negated, Recurrence: saves.RecurrenceNone}
	cause := dnd5eEvents.SaveCause{Trigger: dnd5eEvents.SaveTriggerSpell, EffectRef: refs.Statuses.Prone(), InstigatorID: courierClericID}
	out := s.resolveSeen(NewContest(&ContestInput{
		Gate: gate, SaverID: heroID, Cause: cause, Roller: roller,
		Statuses: []combatActions.StatusGiving{{ID: unholdable}, {ID: "prone"}},
	}), roller, s.member(heroID), s.member(allyID), s.member(courierClericID))

	o, ok := out.Outcome.(ContestOutcome)
	s.Require().True(ok, "a contest outcome, not %T", out.Outcome)
	s.False(o.Succeeded, "DC 30 fails")
	s.NotContains(heldIDs(out, heroID), unholdable)
	s.Contains(heldIDs(out, heroID), "prone", "what she can hold is given")
	s.Require().Len(out.Refused, 1)
	s.Equal(heroID, out.Refused[0].Holder)
	s.Equal(unholdable, out.Refused[0].Status)
	s.Contains(out.Refused[0].Why, "cannot be held: ")
}

// Door: an attack cast's hit (castMachine.statusStruck). Guiding Bolt's
// hit is told and its damage dealt; a status its hit gives that the ally
// cannot hold is not given and is told on Output.Refused; the glow she can
// hold is given.
func (s *CastStatusTestSuite) TestAnAttackCastsHitStatusItsTargetCannotHoldIsToldAndTheHitLands() {
	d := s.definition(spells.GuidingBolt)
	d.Cast.Attack.OnHitStatuses = append([]combatActions.StatusGiving{{ID: unholdable}}, d.Cast.Attack.OnHitStatuses...)
	out, err := s.castDefined(d, "bolt-1", []string{allyID}, "", facedRoller{d20: 19, other: 1}, s.party(nil)...)
	s.Require().NoError(err)

	cast := s.castOf(out)
	s.Require().NotNil(cast.Targets[0].Attack)
	s.True(cast.Targets[0].Attack.Hit)
	s.Equal(map[string]string{"guiding_bolt": "bolt-1"}, links(statusesOf(out, allyID)), "the glow is given, nothing else")
	s.Require().Len(out.Refused, 1)
	s.Equal(allyID, out.Refused[0].Holder)
	s.Equal(unholdable, out.Refused[0].Status)
	s.Equal("bolt-1", out.Refused[0].Link, "under the cast's link")
	s.Contains(out.Refused[0].Why, "cannot be held: ")
}

// Door: a gated hit's save (strikeMachine.statusOnHit). A hit whose only
// rider its target cannot hold throws no save: the attack's and damage's
// dice are the only ones thrown, no contest is told, and the rider is told
// not held. A gated rider she can hold beside it is saved against as ever.
func (s *StrikeCourierTestSuite) TestAGatedHitWhoseRidersCannotBeHeldAsksNoSave() {
	in := s.strike()
	in.Definition = knockdown()
	in.Definition.Attack.OnHitStatuses = []combatActions.StatusGiving{{ID: unholdable}}
	s.roll(15, 3)

	o, out := s.strikeAt(in, s.three(nil, nil, nil)...)

	s.True(o.Hit)
	s.Require().Len(o.Statuses, 1)
	s.False(o.Statuses[0].Given)
	s.Nil(o.Statuses[0].Contest, "no save was asked")
	s.Empty(s.roller.faces, "only the attack's and the damage's dice")
	s.Require().Len(out.Refused, 1)
	s.Equal(unholdable, out.Refused[0].Status)

	in.Definition.Attack.OnHitStatuses = append(in.Definition.Attack.OnHitStatuses, combatActions.StatusGiving{ID: "prone"})
	s.roll(15, 3, 2)
	o, out = s.strikeAt(in, s.three(nil, nil, nil)...)
	s.Require().Len(o.Statuses, 2)
	s.Require().NotNil(o.Statuses[0].Contest, "the save is asked for the rider she can hold")
	s.False(o.Statuses[0].Given)
	s.True(o.Statuses[1].Given, "the failed save gives prone")
	s.Contains(heldIDs(out, allyID), "prone")
	s.Require().Len(out.Refused, 1, "the refusal is told once")
}
