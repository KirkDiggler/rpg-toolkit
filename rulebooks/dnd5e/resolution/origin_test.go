// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// origin_test.go: every held status records what it came from
// (rpg-project#1932), written in one place, the courier's give
// ([status.FromHole]), from the origin each door hands it ([sourced.From]).

// recordedOrigin is what the status id held in saved came from, as
// status.FromOf reads it off the saved status; zero when it records none.
func recordedOrigin(s interface{ Require() *require.Assertions }, saved []status.Data, id string) status.Origin {
	found, held := status.Find(saved, id)
	s.Require().True(held, "precondition: %s is held", id)
	from, recorded, err := status.FromOf(found)
	s.Require().NoError(err)
	if !recorded {
		return status.Origin{}
	}
	return from
}

// originOf is recordedOrigin as the content ref it names; it must be one.
func originOf(s interface{ Require() *require.Assertions }, saved []status.Data, id string) *core.Ref {
	ref, isRef := recordedOrigin(s, saved, id).Ref()
	s.Require().True(isRef, "the origin of %s is a content ref", id)
	return ref
}

// TestAnActivationsStatusComesFromItsAbility: Dodge's dodging records the
// Dodge ability.
func (s *ActivateStatusTestSuite) TestAnActivationsStatusComesFromItsAbility() {
	out, err := s.activate(refs.CombatAbilities.Dodge(), "", facedRoller{d20: 20, other: 1}, s.scene(s.fixtures.barbarian(2))...)
	s.Require().NoError(err)
	s.Equal(refs.CombatAbilities.Dodge().String(), originOf(s, statusesOf(out, heroID), "dodging").String())
}

// TestAnEffectsStatusComesFromItsDescription: Rage, an effect whose body is
// raging, records Rage's description.
func (s *ActivateStatusTestSuite) TestAnEffectsStatusComesFromItsDescription() {
	hero := s.fixtures.barbarian(2)
	definition := s.fixtures.herRageDescription(hero)
	out, err := s.rage(hero, "rage-1")
	s.Require().NoError(err)
	s.Equal(definition.Ref.String(), originOf(s, statusesOf(out, heroID), "raging").String())
}

// TestACastsStatusComesFromItsSpell: Shield of Faith on the ally records
// the spell.
func (s *CastStatusTestSuite) TestACastsStatusComesFromItsSpell() {
	out, err := s.castIn(spells.ShieldOfFaith, "faith-1", []string{allyID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	from := originOf(s, statusesOf(out, allyID), "shield_of_faith")
	s.Require().NotNil(from)
	s.Equal(*refs.Spells.ShieldOfFaith(), *from)
}

// TestAnOnHitStatusComesFromTheWeapon: a dagger that knocks prone on a hit,
// described as the strike action, records the dagger, the weapon the swing
// was made with.
func (s *StrikeCourierTestSuite) TestAnOnHitStatusComesFromTheWeapon() {
	in := s.strike()
	in.Definition = gives("prone", nil)
	in.Definition.Ref = *refs.Actions.Strike()
	s.roll(15, 3)
	_, out := s.strikeAt(in, s.three(nil, nil, nil)...)
	s.Equal(refs.Weapons.Dagger().String(), originOf(s, statusesOf(out, allyID), "prone").String())
}

// TestAnOnHitStatusGivenOnAResumeComesFromTheWeapon: the knockdown's save
// pauses at Resistance's offer; the resume gives prone, and it still
// records the weapon.
func (s *StrikeCourierTestSuite) TestAnOnHitStatusGivenOnAResumeComesFromTheWeapon() {
	in := s.strike()
	in.Definition = knockdown()
	in.Chooser = nil
	want := in.Definition.Ref
	if in.Definition.Attack.Weapon != nil && in.Definition.Attack.Weapon.Ref != nil {
		want = *in.Definition.Attack.Weapon.Ref
	}
	s.roll(15, 3, 2)
	out, err := s.run(NewStrike(in), s.three(nil, []status.Data{{ID: "resistance"}}, nil)...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed)

	m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Decline(), Roller: s.roller})
	s.Require().NoError(err)
	s.roll(1)
	again, err := s.run(m, s.member(heroID), s.sheetFrom(out, allyID), s.member(courierClericID))
	s.Require().NoError(err)
	s.Equal(want.String(), originOf(s, statusesOf(again, allyID), "prone").String())
}

// TestAThingsStatusComesFromTheThing: a thing's grant is described as the
// rulebook's status ability; the caller names the thing (ActionInput.From)
// and the status records it, not the status ability.
func (s *EffectGiveRoundsTestSuite) TestAThingsStatusComesFromTheThing() {
	block := toughenedBlock("refused")
	data, _ := s.toughHolder(block, block)
	definition := s.toughUse(data, "tonic-a", block)
	thing := core.Ref{Module: "site", Type: "items", ID: "tonic-a"}
	machine, err := NewAction(&ActionInput{Definition: *definition, AttackerID: activationFighterID, StatusApplicationID: "tough-a", From: &thing})
	s.Require().NoError(err)
	out, err := Resolve(s.ctx, &Input{
		World: s.fixtures.fighterOnlyWorld(), Participants: []Participant{{Character: data}}, Machine: machine,
		Game:         s.scenes.game,
		Cost:         &Cost{PayerID: activationFighterID, Profile: definition.Cost, Turn: &Turn{Number: 1, Speed: 30}},
		Capabilities: s.fixtures.statusCapabilities(),
	})
	s.Require().NoError(err)
	s.Equal(thing.String(), originOf(s, statusesOf(out, activationFighterID), bullsID).String())

	unnamed, err := s.useOn(data, definition, "tough-a", 1)
	s.Require().NoError(err)
	s.Equal(definition.Ref.String(), originOf(s, statusesOf(unnamed, activationFighterID), bullsID).String(),
		"unnamed, the description's own ref")
}

// TestALinesStatusComesFromItsSource: a line's giving records the Source it
// names, not the status it gives.
func (s *GiveStatusStatusesTestSuite) TestALinesStatusComesFromItsSource() {
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1"}, s.party(nil)...)
	s.Require().NoError(err)
	cook := cookRef()
	s.Equal(cook.String(), originOf(s, statusesOf(out.Resolved, heroID), "fed").String())
}

// TestALinesStatusComesFromItsSitesOwnOrigin: a line said to a prop whose
// id is no ref ("the-mad-king/cooks-ledger") names it as a site's origin
// (GiveStatusInput.From); the status records it verbatim in place of
// Source. A From the rules cannot read is refused before anything is given.
func (s *GiveStatusStatusesTestSuite) TestALinesStatusComesFromItsSitesOwnOrigin() {
	ledger := status.OriginOfProp("the-mad-king/cooks-ledger")
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1", From: ledger}, s.party(nil)...)
	s.Require().NoError(err)
	s.Equal(ledger, recordedOrigin(s, statusesOf(out.Resolved, heroID), "fed"))

	_, err = s.give(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-2",
		From: status.Origin{Kind: "shelf", ID: "x"}}, s.party(nil)...)
	s.Require().ErrorIs(err, ErrBadAction)
	s.ErrorContains(err, "from")
}

// TestATablesStatusComesFromTheTable: a game table's giving names no
// Source, only the table (GiveStatusInput.From, status.OriginOfTable); the
// status records it verbatim, "table:<id>" with the id as written.
func (s *GiveStatusStatusesTestSuite) TestATablesStatusComesFromTheTable() {
	table := status.OriginOfTable("cellar/liars-dice")
	out, err := s.giveFromNothing(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1", From: table}, s.party(nil)...)
	s.Require().NoError(err)
	recorded := recordedOrigin(s, statusesOf(out.Resolved, heroID), "fed")
	s.Equal(table, recorded)
	s.Equal("table:cellar/liars-dice", recorded.String())
}

// TestACompelledWordsStatusComesFromTheCompulsion: grovel puts the hero
// prone, recording the compulsion that ordered it.
func (s *GiveStatusStatusesTestSuite) TestACompelledWordsStatusComesFromTheCompulsion() {
	commanded := *refs.Conditions.Commanded()
	out, err := Obey(s.ctx, &ObeyInput{Interaction: &Input{
		World: s.scenes.world(), Participants: s.party(nil), Game: s.scenes.game,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
		},
	}, Member: heroID, CasterID: courierClericID, Word: wordGrovel, Source: commanded})
	s.Require().NoError(err)
	s.Equal(commanded.String(), originOf(s, statusesOf(out.Resolved, heroID), "prone").String())
}

// originSite is the pause site with gifting: on a roll it offers, then
// gives its holder mark.
const originSite = `,
  "gifting": {"again": "replace", "effects": [
    {"on": ["rolled"], "do": [{"kind": "offer", "to": "holder", "for": "gift"}, {"kind": "apply", "status": "mark", "to": "holder"}]}]}`

// TestAnApplyStepsStatusComesFromTheApplyingStatusAcrossAPause: gifting's
// apply step waits behind its offer, frozen with the call; on the resume
// mark is given and records gifting, the status whose step gave it.
func (s *CourierPauseTestSuite) TestAnApplyStepsStatusComesFromTheApplyingStatusAcrossAPause() {
	s.courier.game = s.courier.gameOf(pauseSite(originSite))
	gifting := status.Data{ID: "gifting"}
	out, _, err := s.roll(10, &sequenceRoller{singles: []int{13}}, gifting)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the apply waits behind the offer")

	out, _, err = s.resume(out, Decline(), &sequenceRoller{}, gifting)
	s.Require().NoError(err)
	s.Equal(status.RefOf("gifting").String(), originOf(s, statusesOf(out, heroID), "mark").String())
}

// worldToughened is Toughened on a world's list, refused when given again.
const worldToughened = "world:toughened"

// TestAWorldStatusGivesLoadsAndRefusesThroughAGiving: a status on the world's
// list (status.GameInput.World) is given, loads from the saved
// sheet on the next call, and a second chosen giving is refused in the
// reader's words: the courier needs nothing of its own for world entries.
func (s *GiveStatusStatusesTestSuite) TestAWorldStatusGivesLoadsAndRefusesThroughAGiving() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site,
		World: map[string]json.RawMessage{worldToughened: json.RawMessage(toughenedBlock("refused"))}})
	s.Require().NoError(err)
	s.scenes.game = game

	first, err := s.give(GiveStatusInput{Member: heroID, StatusID: worldToughened, ApplicationID: "tough-1"}, s.party(nil)...)
	s.Require().NoError(err)
	s.Equal(map[string]string{worldToughened: "tough-1"}, links(statusesOf(first.Resolved, heroID)))
	cook := cookRef()
	s.Equal(cook.String(), originOf(s, statusesOf(first.Resolved, heroID), worldToughened).String())

	_, err = s.give(GiveStatusInput{
		Member: heroID, StatusID: worldToughened, ApplicationID: "tough-2", SourceID: allyID, Chosen: true,
	}, s.party(first.Resolved)...)
	s.Require().ErrorIs(err, ErrSecondGivingRefused, "loaded from her sheet and asked")
	s.ErrorContains(err, "already holding Toughened")
}

// TestAWorldStatusGivesAndRefusesThroughAThing: a thing whose grant names a
// world status by id gives it, and a second use is refused before paying.
func (s *EffectGiveRoundsTestSuite) TestAWorldStatusGivesAndRefusesThroughAThing() {
	block := toughenedBlock("refused")
	data, _ := s.toughHolder(block, block)
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(),
		World: map[string]json.RawMessage{worldToughened: json.RawMessage(block)}})
	s.Require().NoError(err)
	s.scenes.game = game
	use := func(sheet *character.Data, item string) *combatActions.Definition {
		d := s.toughUse(sheet, item, block)
		d.Effect.Status.ID, d.Effect.Status.Defined = worldToughened, nil
		return d
	}
	second := use(data, "tonic-b")

	first, err := s.useOn(data, use(data, "tonic-a"), "tough-a", 1)
	s.Require().NoError(err)
	sheet := dirty(first, activationFighterID)
	s.Require().NotNil(sheet)
	s.Contains(links(statusesOf(first, activationFighterID)), worldToughened)

	out, err := s.useOn(sheet, second, "tough-b", 2)
	s.Require().ErrorIs(err, ErrActivationRefused)
	s.ErrorContains(err, "already holding Toughened")
	s.Nil(out)
}

// TestAGivingThatNamesNothingThatGaveItRecordsNothing: a giving with no
// Source and no From (a table game's, until its origin is named) gives the
// status, named by StatusID alone, and records no origin: never the status
// as its own. A Source written wrong is still refused.
func (s *GiveStatusStatusesTestSuite) TestAGivingThatNamesNothingThatGaveItRecordsNothing() {
	out, err := s.giveFromNothing(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1"}, s.party(nil)...)
	s.Require().NoError(err)
	found, held := status.Find(statusesOf(out.Resolved, heroID), "fed")
	s.Require().True(held, "the status is given")
	_, recorded, err := status.FromOf(found)
	s.Require().NoError(err)
	s.False(recorded, "nothing gave it, so nothing is recorded")

	_, err = s.giveFromNothing(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-2",
		Source: core.Ref{Module: "site", Type: "statuses"}}, s.party(nil)...)
	s.Require().ErrorIs(err, ErrBadAction)
	s.ErrorContains(err, "source")
}

// TestALegacyGivingStillNamesItsSource: the legacy path reads Source as
// the site's status, so a library giving with none is refused.
func (s *GiveStatusStatusesTestSuite) TestALegacyGivingStillNamesItsSource() {
	_, err := s.giveFromNothing(GiveStatusInput{Member: heroID, Library: json.RawMessage(wellFedLibrary), StatusID: "well-fed",
		ApplicationID: "fed-1"}, s.party(nil)...)
	s.Require().ErrorIs(err, ErrBadAction)
	s.ErrorContains(err, "source")
}
