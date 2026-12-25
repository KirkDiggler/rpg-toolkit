// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// reachApp is the link of the reach scenes' casts.
const reachApp = "reach-1"

// reachOf is every holder the statuses saved under link name as reached,
// as their text forms, each once.
func reachOf(saved []status.Data, link string) []string {
	var out []string
	for _, d := range saved {
		if d.Link != link {
			continue
		}
		for _, m := range d.Marks {
			if !slices.Contains(out, m) {
				out = append(out, m)
			}
		}
	}
	return out
}

// reached is the reach mark naming member.
func reached(member string) string { return status.ReachPrefix + "member:" + member }

// statusesOn is what p holds as saved.
func statusesOn(p Participant) []status.Data { return p.Character.Statuses }

// baneOnBoth is the party after the cleric's Bane under reachApp landed on
// the hero and the ally (both fail the save): hero, ally, cleric.
func (s *CastStatusTestSuite) baneOnBoth() []Participant {
	cast, err := s.castIn(spells.Bane, reachApp, []string{heroID, allyID}, "", facedRoller{d20: 1, other: 1}, s.party(nil)...)
	s.Require().NoError(err)
	party := s.party(cast)
	s.Require().ElementsMatch([]string{heroID, allyID, courierClericID}, twinHeldUnder(party, reachApp))
	return party
}

// blessOnHero is the party after the cleric's Bless under reachApp landed
// on the hero alone: hero, ally, cleric.
func (s *CastStatusTestSuite) blessOnHero() []Participant {
	cast, err := s.castIn(spells.Bless, reachApp, []string{heroID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	party := s.party(cast)
	s.Require().Equal(reachApp, links(statusesOn(party[0]))["blessed"])
	return party
}

// recordOf is p's record as JSON, to show a refused call moved nothing.
func (s *CastStatusTestSuite) recordOf(p Participant) string {
	written, err := json.Marshal(p.Character)
	s.Require().NoError(err)
	return string(written)
}

// TestACastMarksItsHoldWithWhomItReached: the cleric's Bane lands on the
// hero and the ally; every status she holds under its link names both,
// and neither target's copy names anyone.
func (s *CastStatusTestSuite) TestACastMarksItsHoldWithWhomItReached() {
	party := s.baneOnBoth()
	cleric := statusesOn(party[2])
	held := 0
	for _, d := range cleric {
		if d.Link != reachApp {
			continue
		}
		held++
		s.ElementsMatch([]string{reached(heroID), reached(allyID)}, d.Marks, "%s names both targets", d.ID)
	}
	s.GreaterOrEqual(held, 2, "concentrating and the spell's lasting: %+v", cleric)
	s.Empty(reachOf(statusesOn(party[0]), reachApp), "a target's copy reaches no one")
	s.Empty(reachOf(statusesOn(party[1]), reachApp))
}

// TestARestWithATargetAbsentIsRefusedNamingIt: the cleric rests with the
// hero handed in and the ally not; her rest would end the Bane on the
// ally, so it is refused, naming the ally, and nothing moves.
func (s *CastStatusTestSuite) TestARestWithATargetAbsentIsRefusedNamingIt() {
	party := s.baneOnBoth()
	before := s.recordOf(party[2])

	out, err := LongRest(s.ctx, &LongRestInput{Character: party[2].Character, Others: party[:1], Game: s.scenes.game})
	s.Require().ErrorIs(err, ErrHolderNotHandedIn)
	var missing *HolderNotHandedInError
	s.Require().ErrorAs(err, &missing)
	s.Equal([]string{allyID}, missing.Missing)
	s.Equal([]string{courierClericID}, missing.Givers)
	s.Equal(reachApp, missing.Link)
	s.Nil(out)
	s.JSONEq(before, s.recordOf(party[2]), "the caller's record must not move")
}

// TestARestWithBothTargetsEndsBaneOnBothAndTheHold: handed both targets,
// the cleric's rest ends her hold and the Bane on each.
func (s *CastStatusTestSuite) TestARestWithBothTargetsEndsBaneOnBothAndTheHold() {
	party := s.baneOnBoth()

	out, err := LongRest(s.ctx, &LongRestInput{Character: party[2].Character, Others: party[:2], Game: s.scenes.game})
	s.Require().NoError(err)
	s.Require().Len(out.ConcentrationBreaks, 1)
	s.Empty(reachOf(out.Character.Statuses, reachApp))
	s.NotContains(links(out.Character.Statuses), status.ConcentratingID)
	saved := map[string][]status.Data{}
	for _, sheet := range out.DirtyCharacters {
		saved[sheet.ID] = sheet.Statuses
	}
	s.NotContains(links(saved[heroID]), "baned")
	s.NotContains(links(saved[allyID]), "baned")
	s.Empty(out.ReachDropped)
}

// TestATargetsBaneEndingWithTheOtherAbsentKeepsTheHold: the hero leaves
// with the cleric handed in and the ally not. The hero's Bane ends and the
// cleric's hold stops naming the hero; the ally, absent, still counts as
// holding the link, so her concentration stands and still names the ally.
func (s *CastStatusTestSuite) TestATargetsBaneEndingWithTheOtherAbsentKeepsTheHold() {
	party := s.baneOnBoth()

	out, err := Depart(s.ctx, &DepartInput{Character: party[0].Character, Others: party[2:], Game: s.scenes.game})
	s.Require().NoError(err)
	s.Empty(out.ConcentrationBreaks, "the hold continues for the ally")
	s.NotContains(links(out.Character.Statuses), "baned")
	s.Require().Len(out.DirtyCharacters, 1)
	cleric := out.DirtyCharacters[0]
	s.Equal(courierClericID, cleric.ID)
	s.Equal(reachApp, links(cleric.Statuses)[status.ConcentratingID], "she still concentrates")
	s.Equal([]string{reached(allyID)}, reachOf(cleric.Statuses, reachApp), "the hero is let go of; the ally is not")
}

// TestAnUnrelatedCallWithAReachedHolderAbsentGoesOn: the refusal is lazy.
// A call that ends and counts nothing under the link is not refused for
// the absent ally the cleric's hold reaches.
func (s *CastStatusTestSuite) TestAnUnrelatedCallWithAReachedHolderAbsentGoesOn() {
	party := s.baneOnBoth()

	out, err := s.scenes.resolve(&courierProbe{at: doused(heroID)}, party[0], party[2])
	s.Require().NoError(err)
	s.Empty(out.ConcentrationBreaks)
	s.Empty(out.ReachDropped)
}

// TestALongRestEndingABlessCopyWithoutItsGiverIsRefused: the hero holds
// the cleric's Bless and rests alone. The rest would end the copy without
// its giver, leaving her concentrating on nothing, told to nobody; it is
// refused, naming the cleric, and nothing moves.
func (s *CastStatusTestSuite) TestALongRestEndingABlessCopyWithoutItsGiverIsRefused() {
	party := s.blessOnHero()
	before := s.recordOf(party[0])

	out, err := LongRest(s.ctx, &LongRestInput{Character: party[0].Character, Game: s.scenes.game})
	s.Require().ErrorIs(err, ErrHolderNotHandedIn)
	var missing *HolderNotHandedInError
	s.Require().ErrorAs(err, &missing)
	s.Equal([]string{courierClericID}, missing.Missing)
	s.Equal([]string{courierClericID}, missing.Givers)
	s.Equal(reachApp, missing.Link)
	s.Equal("blessed", missing.Status)
	s.Nil(out)
	s.JSONEq(before, s.recordOf(party[0]), "the caller's record must not move")
}

// TestATargetNamedNotHandedInLetsTheHoldEndAndIsTold: the ally has no
// sheet and the host says so. The cleric's rest ends her hold over the
// hero and lets the ally go, telling it.
func (s *CastStatusTestSuite) TestATargetNamedNotHandedInLetsTheHoldEndAndIsTold() {
	party := s.baneOnBoth()

	out, err := LongRest(s.ctx, &LongRestInput{
		Character: party[2].Character, Others: party[:1], Game: s.scenes.game,
		NotHandedIn: []HolderNotHandedIn{{ID: allyID, Reason: NotHandedInNoSheet}},
	})
	s.Require().NoError(err)
	s.Require().Len(out.ConcentrationBreaks, 1, "the hold ends over the rest")
	s.Empty(reachOf(out.Character.Statuses, reachApp))
	s.Require().Len(out.DirtyCharacters, 1)
	s.NotContains(links(out.DirtyCharacters[0].Statuses), "baned")
	s.Require().Len(out.ReachDropped, 1, "told once, not once per status of hers that let go")
	drop := out.ReachDropped[0]
	s.Equal(allyID, drop.Holder)
	s.Equal(courierClericID, drop.Giver)
	s.Equal(reachApp, drop.Link)
	s.NotEmpty(drop.Status)
	s.Equal(NotHandedInNoSheet, drop.Reason)
}

// TestASheetlessGiverLetsItsReceiversCopyEnd: the cleric has no sheet and
// the host says so. The hero's rest ends her Bless copy with no giver to
// tell, and says so.
func (s *CastStatusTestSuite) TestASheetlessGiverLetsItsReceiversCopyEnd() {
	party := s.blessOnHero()

	out, err := LongRest(s.ctx, &LongRestInput{
		Character: party[0].Character, Game: s.scenes.game,
		NotHandedIn: []HolderNotHandedIn{{ID: courierClericID, Reason: NotHandedInNoSheet}},
	})
	s.Require().NoError(err)
	s.NotContains(links(out.Character.Statuses), "blessed")
	s.Equal([]ReachDrop{{
		Holder: heroID, Giver: courierClericID, Link: reachApp, Status: "blessed", Reason: NotHandedInNoSheet,
	}}, out.ReachDropped)
}

// TestAHolderHandedInAndNamedNotHandedInIsRefused: a sheet handed in and
// named as not handed in contradict each other: a bad input, not a
// missing holder.
func (s *CastStatusTestSuite) TestAHolderHandedInAndNamedNotHandedInIsRefused() {
	party := s.baneOnBoth()

	out, err := LongRest(s.ctx, &LongRestInput{
		Character: party[2].Character, Others: party[:2], Game: s.scenes.game,
		NotHandedIn: []HolderNotHandedIn{{ID: allyID, Reason: NotHandedInNoSheet}},
	})
	s.Require().ErrorIs(err, ErrBadParticipant)
	s.NotErrorIs(err, ErrHolderNotHandedIn)
	s.ErrorContains(err, allyID)
	s.Nil(out)

	for _, reason := range []NotHandedInReason{"lost", "unreadable"} {
		_, err = LongRest(s.ctx, &LongRestInput{
			Character: party[2].Character, Others: party[:2], Game: s.scenes.game,
			NotHandedIn: []HolderNotHandedIn{{ID: "nobody", Reason: reason}},
		})
		s.Require().ErrorIs(err, ErrBadParticipant, "%q is no reason a host has", reason)
	}
}

// TestALapseWhoseGiverHasNoSheetEndsAndIsTold: at a boundary the hero's
// counted status lapses while its giver has no sheet. Named no_sheet, the
// status ends and the drop is told; not named, the boundary is refused
// naming the giver.
func (s *BoundaryStatusesTestSuite) TestALapseWhoseGiverHasNoSheetEndsAndIsTold() {
	const giver = "sheetless-cleric"
	hero := s.scenes.member(heroID, status.Data{ID: "lapsing", Link: "a", With: map[string]any{status.GiverHole: giver}})
	lapse := &BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "a", CountName: "spell"}}}

	_, err := s.cross(lapse, hero)
	s.Require().ErrorIs(err, ErrHolderNotHandedIn)
	s.ErrorContains(err, giver)

	s.scenes.notHandedIn = []HolderNotHandedIn{{ID: giver, Reason: NotHandedInNoSheet}}
	out, err := s.cross(lapse, hero)
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("lapsing"), "expired"}}, boundaryEnded(out))
	s.Equal([]ReachDrop{{Holder: heroID, Giver: giver, Link: "a", Status: "lapsing", Reason: NotHandedInNoSheet}},
		out.ReachDropped)
}

// handoffSite gives bound under link L, given by a cleric never handed in.
const handoffSite = `{
  "bound": {"again": "stack"},
  "handoff": {"again": "replace", "effects": [{"on": ["doused"], "do": [
    {"kind": "apply", "status": "bound", "to": "holder", "with": {"giver": "far-cleric"}, "link": "L"}]}]}
}`

// TestAGivingWhoseGiverIsAbsentIsRefused: a linked giving names a giver
// that was not handed in, whose hold could never learn whom it reached. It
// is refused naming the giver; named not handed in, it lands and the
// reach not written is told.
func (s *CourierTestSuite) TestAGivingWhoseGiverIsAbsentIsRefused() {
	s.game = s.gameOf(handoffSite)
	hero := func() Participant { return s.member(heroID, status.Data{ID: "handoff"}) }

	_, err := s.resolve(&courierProbe{at: doused(heroID)}, hero())
	s.Require().ErrorIs(err, ErrHolderNotHandedIn)
	var missing *HolderNotHandedInError
	s.Require().ErrorAs(err, &missing)
	s.Equal([]string{"far-cleric"}, missing.Missing)
	s.Equal([]string{"far-cleric"}, missing.Givers)
	s.Equal("L", missing.Link)
	s.Equal("bound", missing.Status)

	s.notHandedIn = []HolderNotHandedIn{{ID: "far-cleric", Reason: NotHandedInNoSheet}}
	out, err := s.resolve(&courierProbe{at: doused(heroID)}, hero())
	s.Require().NoError(err)
	s.Equal("L", links(statusesOf(out, heroID))["bound"], "it lands")
	s.Equal([]ReachDrop{{Holder: heroID, Giver: "far-cleric", Link: "L", Status: "bound", Reason: NotHandedInNoSheet}},
		out.ReachDropped)
}

// TestAnOccupantsCopyIsGivenByThePlace: the cleric's Fog Cloud opens a
// burning floor; the hero steps in with the cleric not handed in. The
// floor's scorched is given by the place, not the caster, so nothing
// refuses: the place is handed in, and its own status remembers the hero.
func (s *PlacesTestSuite) TestAnOccupantsCopyIsGivenByThePlace() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.FogCloud, SpellSaveDC: castStatusDC})
	s.Require().NotNil(d)
	d.Cast.Area.Place.Status = combatActions.StatusGiving{ID: "burning_floor", With: map[string]any{"dice": "2d6", "dc": 13, "rounds": 3}}
	machine, err := NewAction(&ActionInput{ApplicationID: "fog-1", Definition: *d, AttackerID: courierClericID,
		AreaCenter: &floorCentre, Roller: dice.NewRoller(), StaleTargetPolicy: StaleTargetRefuse})
	s.Require().NoError(err)
	cast, err := s.run(machine, dice.NewRoller(), s.placesWorld(outside), nil, s.party(nil, nil, nil)...)
	s.Require().NoError(err)

	areas := areasOf(nil, cast)
	s.Require().Len(areas, 1)
	// The floor's own size, so the step from outside enters it.
	areas[0] = circleArea(encounter.SightAreaInput{ID: areas[0].ID, SourceID: areas[0].SourceID, Name: areas[0].Name,
		Ref: areas[0].Ref, Told: areas[0].Told, Center: floorCentre, RadiusFeet: 5})
	roller := &facesRoller{faces: []int{2, 3, 4}}
	out, err := s.run(s.step(outside, onTheEdge, roller, nil), roller, s.placesWorld(outside, areas...),
		placesAfter(nil, cast), s.party(nil, nil, nil)[:2]...)
	s.Require().NoError(err, "the caster is not needed: the place gave it")
	scorched, ok := status.Find(statusesOf(out, heroID), "scorched")
	s.Require().True(ok)
	s.Equal("fog-1", scorched.Link)
	s.Equal("fog-1", scorched.With[status.GiverHole], "the place is the giver")
	s.Require().Len(out.DirtyPlaces, 1)
	s.Equal([]string{reached(heroID)}, reachOf(out.DirtyPlaces[0].Statuses, "fog-1"), "the place remembers the hero")
}

// TestEveryDoorThatCanEndALinkTakesNotHandedIn: checks, skill and save
// rolls, death saves and equips each hand NotHandedIn to the courier: the
// actor both handed in and named not handed in is refused by each.
func (s *CastStatusTestSuite) TestEveryDoorThatCanEndALinkTakesNotHandedIn() {
	both := []HolderNotHandedIn{{ID: heroID, Reason: NotHandedInNoSheet}}
	hero := func() *character.Data { return s.scenes.member(heroID, status.Data{ID: "marker"}).Character }
	game := s.scenes.game
	roller := &facesRoller{faces: []int{10, 10}}
	for name, call := range map[string]func() error{
		"check": func() error {
			_, err := MakeCheck(s.ctx, &CheckInput{Character: hero(), Game: game, NotHandedIn: both, Roller: roller,
				Approaches: []encounter.CheckApproach{route(skills.Perception, 10)}})
			return err
		},
		"skill roll": func() error {
			_, err := RollSkill(s.ctx, &SkillRollInput{Character: hero(), Game: game, NotHandedIn: both, Roller: roller,
				Skill: string(skills.Perception)})
			return err
		},
		"save roll": func() error {
			_, err := RollSave(s.ctx, &SaveRollInput{Character: hero(), Game: game, NotHandedIn: both, Roller: roller,
				Ability: abilities.CON})
			return err
		},
		"death save": func() error {
			_, err := DeathSave(s.ctx, &DeathSaveInput{Character: hero(), Game: game, NotHandedIn: both, Roller: roller})
			return err
		},
		"equip": func() error {
			_, err := Equip(s.ctx, &EquipInput{Character: hero(), Game: game, NotHandedIn: both, Slot: character.SlotMainHand})
			return err
		},
	} {
		err := call()
		s.Require().ErrorIs(err, ErrBadParticipant, name)
		s.ErrorContains(err, "named as not handed in", name)
	}
}

// TestASaveThatLetsTheFogGoWithThePlaceNamedNotHandedInIsTold: the
// cleric's save lets her hold go; the place is named not handed in, so the
// save goes on, and the reach let go is told.
func (s *PlacesTestSuite) TestASaveThatLetsTheFogGoWithThePlaceNamedNotHandedInIsTold() {
	_, _, cleric := s.clericsFog()
	out, err := RollSave(s.ctx, &SaveRollInput{
		Character: s.member(courierClericID, append(cleric, status.Data{ID: "letgo"})...).Character,
		Others:    s.others(), Game: s.game, Ability: abilities.CON, Roller: &facesRoller{faces: []int{10}},
		NotHandedIn: []HolderNotHandedIn{{ID: "fog-1", Reason: NotHandedInNoSheet}},
	})
	s.Require().NoError(err)
	s.Require().Len(out.ReachDropped, 1)
	s.Equal("fog-1", out.ReachDropped[0].Holder)
	s.Equal(courierClericID, out.ReachDropped[0].Giver)
	s.Equal(NotHandedInNoSheet, out.ReachDropped[0].Reason)
}

// TestADeathSaveThatEndsAHoldWithATargetWithoutASheetIsTold: the cleric
// who baned the hero and the ally is dying, and her death save lets her
// hold go. The ally has no sheet to hand in (no_sheet): the save resolves,
// the Bane on the hero ends with the hold, and the reach let go of the
// ally is told.
func (s *CastStatusTestSuite) TestADeathSaveThatEndsAHoldWithATargetWithoutASheetIsTold() {
	party := s.baneOnBoth()
	dying := party[2].Character
	dying.Statuses = append(dying.Statuses, status.Data{ID: "letgo"})
	dying.HitPoints = 0
	dying.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 7, Granted: map[character.GrantedActionKey]int{character.GrantedDeathSaves: 1},
	}

	out, err := DeathSave(s.ctx, &DeathSaveInput{
		Character: dying, Others: party[:1], Game: s.scenes.game, Roller: &facesRoller{faces: []int{12}},
		NotHandedIn: []HolderNotHandedIn{{ID: allyID, Reason: NotHandedInNoSheet}},
	})
	s.Require().NoError(err, "the ally is named not handed in, so the save goes on")
	s.Equal([]ReachDrop{{Holder: allyID, Giver: courierClericID, Link: reachApp,
		Status: status.ConcentratingID, Reason: NotHandedInNoSheet}}, out.ReachDropped, "told as the hold whose end reached her")
	s.NotContains(links(out.Character.Statuses), status.ConcentratingID, "her hold is let go")
	s.Require().Len(out.DirtyCharacters, 1)
	s.Equal(heroID, out.DirtyCharacters[0].ID)
	s.NotContains(links(out.DirtyCharacters[0].Statuses), "baned", "the hero's Bane ends with the hold")
}

// propGiven is the party after giver, a prop or a table game (from), gave
// the hero fed under its own link. The giver is no participant and holds
// no statuses.
func (s *GiveStatusStatusesTestSuite) propGiven(giver string, from status.Origin) ([]Participant, *GiveStatusOutput) {
	out, err := s.giveFromNothing(GiveStatusInput{
		Member: heroID, StatusID: "fed", ApplicationID: "status:" + giver, SourceID: giver, From: from,
	}, s.party(nil)...)
	s.Require().NoError(err, "a %s gives with nothing to hand in", from.Kind)
	return s.party(out.Resolved), out
}

// TestAPropOrTableGivenStatusLandsAndEndsWithItsGiverAbsent: an altar (a
// prop) and a mess-hall table (a table game) each give the hero a status
// under its own link. Neither holds statuses, so there is no reach to
// write and nothing to refuse: it lands unmarked with nothing dropped,
// and it later ends with its giver still absent.
func (s *GiveStatusStatusesTestSuite) TestAPropOrTableGivenStatusLandsAndEndsWithItsGiverAbsent() {
	for _, from := range []status.Origin{status.OriginOfProp("altar"), status.OriginOfTable("mess-hall-table")} {
		party, out := s.propGiven(from.ID, from)
		link := "status:" + from.ID
		s.Equal(link, links(party[0].Character.Statuses)["fed"], "%s: the hero holds it under its link", from)
		s.Empty(reachOf(party[0].Character.Statuses, link), "%s: no reach is written", from)
		s.Empty(out.Resolved.ReachDropped, "%s: nothing was dropped", from)

		left, err := Depart(s.ctx, &DepartInput{Character: party[0].Character, Others: party[1:], Game: s.scenes.game})
		s.Require().NoError(err, "%s: its ending needs no giver handed in", from)
		s.NotContains(links(left.Character.Statuses), "fed", "%s: it ends", from)
		s.Empty(left.ReachDropped, "%s: nothing was dropped", from)
	}
}

// TestAMemberGivenStatusWithTheMemberAbsentIsStillRefused: the same giving
// from a member who is not handed in is refused, naming the member, and
// so is one a member gave through a prop (the origin names the altar, the
// giver is the member).
func (s *GiveStatusStatusesTestSuite) TestAMemberGivenStatusWithTheMemberAbsentIsStillRefused() {
	for _, from := range []status.Origin{status.OriginOfMember("far-cleric"), status.OriginOfProp("altar"), status.OriginOfPlace("altar")} {
		_, err := s.giveFromNothing(GiveStatusInput{
			Member: heroID, StatusID: "fed", ApplicationID: "status:far", SourceID: "far-cleric", From: from,
		}, s.party(nil)...)
		s.Require().ErrorIs(err, ErrHolderNotHandedIn, from.String())
		var missing *HolderNotHandedInError
		s.Require().ErrorAs(err, &missing)
		s.Equal([]string{"far-cleric"}, missing.Missing, from.String())
	}
}
