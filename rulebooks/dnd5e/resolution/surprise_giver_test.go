// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"

	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// surprise_giver_test.go is a fight's start giving surprised and yet_to_act,
// and a creature out of the fight hearing left_fight (rpg-project#2066,
// #2069): the rulebook's two statuses come and go on the boundaries alone.

// started is a fight's start for subject, surprised or not.
func started(subject string, surprised bool) encounter.Boundary {
	b := turn(combatStarted, subject)
	b.Surprised = surprised
	return b
}

// Catches the giver missing, a joiner surprised, and a giving skipped for a
// creature that held nothing before: the hero the fight surprised is given
// surprised and yet_to_act; the ally beside him, and a joiner, are given
// yet_to_act only. Neither held anything before.
func (s *BoundaryStatusesTestSuite) TestAFightsStartGivesYetToActAndSurpriseToTheSurprised() {
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{started(heroID, true), started(allyID, false)}},
		s.scenes.member(heroID), s.scenes.member(allyID))
	s.Require().NoError(err)

	s.ElementsMatch([]string{"surprised", "yet_to_act"}, heldIDs(out, heroID))
	s.Equal([]string{"yet_to_act"}, heldIDs(out, allyID))
	for _, d := range statusesOf(out, heroID) {
		from, ok, err := status.FromOf(d)
		s.Require().NoError(err)
		s.Require().True(ok, "%s records where it came from", d.ID)
		s.Equal(status.OriginRef, from.Kind)
		own := map[string]string{"surprised": refs.Statuses.Surprised().String(), "yet_to_act": refs.Statuses.YetToAct().String()}
		s.Equal(own[d.ID], from.ID, "%s came from its own ref", d.ID)
	}
}

// Catches a status given at the start but heard by its first turn wrongly:
// surprised, the fight begins; the hero's turn starts (yet_to_act goes,
// as its first turn is taken) and ends (surprised goes, expired).
func (s *BoundaryStatusesTestSuite) TestTheFirstTurnTakesThemAway() {
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{started(heroID, true)}}, s.scenes.member(heroID))
	s.Require().NoError(err)
	saved := statusesOf(out, heroID)
	s.Require().Len(saved, 2)

	out, err = s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnStarted, heroID)}, CombatTurns: map[string]int{heroID: 1}},
		s.scenes.member(heroID, saved...))
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("yet_to_act"), string(status.ReasonNextTurn)}}, boundaryEnded(out))
	s.Equal([]string{"surprised"}, heldIDs(out, heroID))

	out, err = s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, heroID)}},
		s.scenes.member(heroID, statusesOf(out, heroID)...))
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("surprised"), string(status.ReasonExpired)}}, boundaryEnded(out))
}

// Catches left_fight not raised at a fight's end, or raised before
// fight_end: raging ends on fight_end first, then surprised and yet_to_act
// end on left_fight.
func (s *BoundaryStatusesTestSuite) TestAFightsEndEndsThemAfterFightEnd() {
	cast := s.scenes.member(heroID, raging("r"), status.Data{ID: "surprised"}, status.Data{ID: "yet_to_act"})
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.CombatEnded, heroID)}}, cast, s.scenes.member(allyID))
	s.Require().NoError(err)

	s.Equal([][3]string{
		{heroID, ref("raging"), string(status.ReasonFightEnded)},
		{heroID, ref("surprised"), string(status.ReasonLeftFight)},
		{heroID, ref("yet_to_act"), string(status.ReasonLeftFight)},
	}, boundaryEnded(out))
}

// Catches a leaver keeping them, and left_fight heard by anyone but the
// leaver: the hero leaves a fight that goes on; surprised and yet_to_act
// end, raging does not (whether leaving ends Rage is rpg-project#2078's),
// and the ally's are untouched.
func (s *BoundaryStatusesTestSuite) TestLeavingAFightEndsThemAtTheLeaverOnly() {
	holds := []status.Data{raging("r"), {ID: "surprised"}, {ID: "yet_to_act"}}
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(leftFight, heroID)}},
		s.scenes.member(heroID, holds...), s.scenes.member(allyID, status.Data{ID: "yet_to_act"}))
	s.Require().NoError(err)

	s.Equal([][3]string{
		{heroID, ref("surprised"), string(status.ReasonLeftFight)},
		{heroID, ref("yet_to_act"), string(status.ReasonLeftFight)},
	}, boundaryEnded(out))
	s.Equal([]string{"raging"}, heldIDs(out, heroID))
	s.Nil(statusesOf(out, allyID), "the ally's yet_to_act is not touched")
}

// Catches a second giving stacking: a start heard twice for one creature
// (a pause resumed, a host that repeats) leaves one copy of each.
func (s *BoundaryStatusesTestSuite) TestAStartHeardTwiceGivesOneCopy() {
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{started(heroID, true), started(heroID, true)}}, s.scenes.member(heroID))
	s.Require().NoError(err)
	ids := heldIDs(out, heroID)
	slices.Sort(ids)
	s.Equal([]string{"surprised", "yet_to_act"}, ids)
}

// TestTheLeftFightKindIsSpelledAsTheEncounterWillSpellIt pins the kind's
// spelling on this side, as combatStarted's and relocated's are.
func TestTheLeftFightKindIsSpelledAsTheEncounterWillSpellIt(t *testing.T) {
	if string(leftFight) != "left_fight" {
		t.Fatalf("leftFight is %q", leftFight)
	}
}

// Catches the facets unset on an attack, or read off the wrong status: the
// wolf holds yet_to_act and the hero surprised, so an attack on the wolf
// reads target_yet_to_act Yes and target_surprised No, and one on the hero
// the other way round. A target holding neither (in no fight) reads No.
func (s *StatusFactsTestSuite) TestTheTargetsSurpriseAndFirstTurnAreFacts() {
	hero := s.hero(weapons.Rapier, string(armor.Shield), armor.Leather)
	cast := s.cast(hero)
	game := rulebookGame()
	s.Require().NoError(loadCourier(cast, game))
	hold := func(holder, id string) {
		loaded, err := game.Load(&status.LoadInput{Saved: status.Data{ID: id}})
		s.Require().NoError(err)
		cast.courier.held[holder] = append(cast.courier.held[holder], loaded.Status)
	}
	attack := s.mainHandAttack(hero)
	bitten := bite().Attack
	facts := func() (onWolf, onHero map[string]string) {
		w, err := statusAttackEvent(&statusAttackInput{Frame: frame(heroID, wolfID, attack, duel()...), Attack: attack, Cast: cast})
		s.Require().NoError(err)
		h, err := statusAttackEvent(&statusAttackInput{Frame: frame(wolfID, heroID, bitten, duel()...), Attack: bitten, Cast: cast})
		s.Require().NoError(err)
		read := func(f map[generic.Facet]generic.Value) map[string]string {
			return map[string]string{
				"surprised": string(f[status.FacetTargetSurprised]), "yet_to_act": string(f[status.FacetTargetYetToAct]),
			}
		}
		return read(w.Facts), read(h.Facts)
	}

	onWolf, onHero := facts()
	no := map[string]string{"surprised": string(status.No), "yet_to_act": string(status.No)}
	s.Equal(no, onWolf, "a target in no fight holds neither")
	s.Equal(no, onHero)

	hold(wolfID, "yet_to_act")
	hold(heroID, "surprised")
	onWolf, onHero = facts()
	s.Equal(map[string]string{"surprised": string(status.No), "yet_to_act": string(status.Yes)}, onWolf)
	s.Equal(map[string]string{"surprised": string(status.Yes), "yet_to_act": string(status.No)}, onHero)
}

// Catches a start's giving stopped by an offer heard as it is given: the
// hero holds startoffer, which offers him something as he is given
// yet_to_act. A giving's Given is heard sealed, so the offer is passed over
// and told ([PassedCannotPause]), never a pause, and both statuses land.
func (s *BoundaryStatusesTestSuite) TestAnOfferAtAStartsGivingIsPassedOver() {
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{started(heroID, true)}}, s.scenes.member(heroID, status.Data{ID: "startoffer"}))
	s.Require().NoError(err)
	s.Nil(out.Posed, "a giving does not pause")
	s.Require().Len(out.Passed, 1)
	s.Equal(*status.RefOf("startoffer"), out.Passed[0].Ask.Offer.Ref)
	s.Equal([]string{"startoffer", "yet_to_act", "surprised"}, heldIDs(out, heroID))
}

// Catches a start for a creature not handed in refusing the boundary: a
// monster with no sheet is passed over by its host, holds nothing and is
// given nothing, and time passing goes on.
func (s *BoundaryStatusesTestSuite) TestAStartForACreatureNotHandedInGivesNothing() {
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{started("goblin-9", true), started(heroID, false)}}, s.scenes.member(heroID))
	s.Require().NoError(err)
	s.Equal([]string{"yet_to_act"}, heldIDs(out, heroID))
}
