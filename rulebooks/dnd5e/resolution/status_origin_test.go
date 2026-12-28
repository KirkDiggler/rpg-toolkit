// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// status_origin_test.go: every held status records where it came from
// (rpg-project#1932), and what it contributes says both what it is and
// that origin, each in its own field. A roll source, an offer and a taken
// offer name the status as their Ref, always, and carry the origin as the
// giving recorded it: never mapped from the status's id, the zero Origin
// when none was recorded.

// from is a giving's With recording origin ([status.FromHole]).
func from(origin status.Origin) map[string]any {
	return map[string]any{status.FromHole: origin.String()}
}

// radiantOf is the one radiant component of o.
func radiantOf(s interface {
	Require() *require.Assertions
}, components []dnd5eEvents.DamageComponent,
) dnd5eEvents.DamageComponent {
	var found []dnd5eEvents.DamageComponent
	for _, c := range components {
		if c.DamageType == damage.Radiant {
			found = append(found, c)
		}
	}
	s.Require().Len(found, 1, "one radiant component")
	return found[0]
}

// TestDivineFavorsComponentIsTheStatusFromTheSpell: the hero's favor,
// recorded as the spell's, is a status's component (kind status, ref the
// status) whose source carries the spell as its origin; held with no
// origin recorded, the origin is the zero Origin. Catches: a source naming
// the spell in Ref, a kind word of the deleted vocabulary, or an origin
// guessed when none was recorded.
func (s *DamageCourierTestSuite) TestDivineFavorsComponentIsTheStatusFromTheSpell() {
	spell := status.OriginOfRef(refs.Spells.DivineFavor())
	for name, tc := range map[string]struct {
		with map[string]any
		want status.Origin
	}{
		"recorded":     {from(spell), spell},
		"not recorded": {nil, status.Origin{}},
	} {
		s.Run(name, func() {
			s.roll(15, 3, 2)
			o, _ := s.strikeAt(s.strike(), s.member(heroID, status.Data{ID: "divine_favor", With: tc.with}), s.member(allyID), s.member(courierClericID))
			favor := radiantOf(s, o.DamageComponents)
			s.Equal(dnd5eEvents.DamageSourceStatus, favor.Source)
			s.Require().NotNil(favor.Roll.Source.Ref)
			s.Equal(status.RefOf("divine_favor").String(), favor.Roll.Source.Ref.String())
			s.Equal(tc.want, favor.Roll.Source.Origin)
		})
	}
}

// TestDivineFavorCastIsRecordedAsTheSpells: through the cast door, the
// cleric's Divine Favor is given recording the spell, and her strike's
// radiant component carries it. Catches: the cast's own giving left
// unrecorded, so a real cast would show no origin.
func (s *CastStatusTestSuite) TestDivineFavorCastIsRecordedAsTheSpells() {
	out, err := s.castIn(spells.DivineFavor, "favor-1", nil, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	o, _, err := status.FromOf(findStatus(s, statusesOf(out, courierClericID), "divine_favor"))
	s.Require().NoError(err)
	s.Equal(status.OriginOfRef(refs.Spells.DivineFavor()), o)
}

// findStatus is id among held, required.
func findStatus(s interface {
	Require() *require.Assertions
}, held []status.Data, id string,
) status.Data {
	found, ok := status.Find(held, id)
	s.Require().True(ok, "holds %s", id)
	return found
}

// TestTwoWeaponFightingNamesTheClassItCameFrom: the style recorded as the
// fighter's (a style has no ref of its own; the class offers it) is a
// status's bonus whose origin is the class, exactly as recorded.
func TestTwoWeaponFightingNamesTheClassItCameFrom(t *testing.T) {
	class := status.OriginOfRef(&core.Ref{Module: refs.Module, Type: refs.TypeClasses, ID: "fighter"})
	hero := actionHero()
	hero.Statuses = []status.Data{{ID: "fighting_style_two_weapon_fighting", With: from(class)}}
	out, err := resolveHeroAttack(t, abilityWeaponDefinition(3, true), hero, &actionRoller{
		singles: []int{15},
		damage:  [][]int{{4}},
	})
	require.NoError(t, err)
	outcome := out.Outcome.(StrikeOutcome)
	require.Len(t, outcome.DamageComponents, 2)
	style := outcome.DamageComponents[1]
	require.Equal(t, dnd5eEvents.DamageSourceStatus, style.Source)
	require.Equal(t, status.RefOf("fighting_style_two_weapon_fighting").String(), style.Roll.Source.Ref.String())
	require.Equal(t, class, style.Roll.Source.Origin)
}

// TestWardingFlaresOfferNamesTheStatusAndTheFeature: the ally's flare,
// recorded as the feature's, is offered as the status (Ref) from the
// feature (Origin), alone and so with no choices; taken, the act says the
// same. Catches: the offer's or the taking's origin dropped, or Ref
// swapped for the feature.
func (s *StrikeCourierTestSuite) TestWardingFlaresOfferNamesTheStatusAndTheFeature() {
	feature := status.OriginOfRef(refs.Features.WardingFlare())
	flare := status.Data{ID: "warding_flare", Have: map[string]int{"uses": 1},
		With: map[string]any{"uses": 1, status.FromHole: feature.String()}}

	in := s.strike()
	in.Chooser = nil
	out, err := s.run(NewStrike(in), s.member(heroID), s.reacting(allyID, flare), s.member(courierClericID))
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed)
	s.Equal(*status.RefOf("warding_flare"), out.Posed.Ask.Offer.Ref)
	s.Equal(feature, out.Posed.Ask.Offer.Origin)
	s.Empty(out.Posed.Ask.Offer.Choices, "an offer alone is taken or declined")

	s.roll(16, 4)
	_, taken := s.strikeAt(s.strike(), s.member(heroID), s.reacting(allyID, flare), s.member(courierClericID))
	acts := takenOffers(taken)
	s.Require().Len(acts, 1)
	s.Equal(status.RefOf("warding_flare").String(), acts[0].Taken.Ref)
	s.Equal(feature, acts[0].Taken.Origin)
}

// TestGuidancesDieNamesTheSpellAfterItsStatusIsGone: Guidance's die is
// settled after its drain ended the status, and its source still carries
// the spell it was recorded from, read from the status as it was saved
// when it ended. Catches: an origin read only from what is still held.
func (s *CheckCourierTestSuite) TestGuidancesDieNamesTheSpellAfterItsStatusIsGone() {
	spell := status.OriginOfRef(refs.Spells.Guidance())
	out := s.perception(8, 2, status.Data{ID: "guided", With: from(spell)})
	s.Require().NotNil(out.DirtyCharacter)
	s.Empty(out.DirtyCharacter.Statuses, "the die's drain ended it")
	var found bool
	for _, c := range out.Calculation.Components {
		if c.Source.Ref != nil && c.Source.Ref.String() == status.RefOf("guided").String() {
			found = true
			s.Equal(spell, c.Source.Origin)
		}
	}
	s.True(found, "the die is a term of the check")
}

// TestTheStormsDamageNamesTheFeatureItCameFrom: the ally's wrath, recorded
// as the feature's and taken on the resume, deals its 2d8 as the status
// (StatusDamage keeps Status) whose components' roll sources carry the
// feature. Catches: a status's own damage lines left without the origin.
func (s *StrikeCourierTestSuite) TestTheStormsDamageNamesTheFeatureItCameFrom() {
	feature := status.OriginOfRef(&core.Ref{Module: refs.Module, Type: refs.TypeFeatures, ID: "wrath_of_the_storm"})
	wrath := status.Data{ID: "wrath_of_the_storm", Have: map[string]int{"uses": 1},
		With: map[string]any{"uses": 1, "save_dc": 13, status.FromHole: feature.String()}}
	cast := []Participant{s.member(heroID), s.reacting(allyID, wrath), s.member(courierClericID)}
	in := s.strike()
	in.Chooser = nil
	s.roll(15, 3)
	out, err := s.run(NewStrike(in), cast...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed)
	s.Equal(feature, out.Posed.Ask.Offer.Origin)

	s.roll(5, 4, 6)
	m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Take(stormThunder), Roller: s.roller})
	s.Require().NoError(err)
	out, err = s.run(m, cast...)
	s.Require().NoError(err)
	o := s.outcomeOf(out)
	s.Require().Len(o.StatusDamage, 1)
	s.Equal(status.RefOf("wrath_of_the_storm").String(), o.StatusDamage[0].Status, "StatusDamage names the status")
	var lines int
	for _, c := range o.StatusDamage[0].DamageComponents {
		if c.Source == dnd5eEvents.DamageSourceStatus && c.Roll.Source.Ref != nil && c.Roll.Source.Ref.ID == "wrath_of_the_storm" {
			lines++
			s.Equal(feature, c.Roll.Source.Origin)
		}
	}
	s.Positive(lines, "the storm's dice are a status's line")
}

// TestAStatusSaveNamesWhatItsAskerCameFrom: the save a held status asks
// names the status as its source and carries the asker's recorded origin
// ([courier.statusSaveInput]); the encounter's record drops it until its
// RollSource has the field, so this is read at the door. Catches: the save
// door's source left without the origin.
func (s *DamageCourierTestSuite) TestAStatusSaveNamesWhatItsAskerCameFrom() {
	feature := status.OriginOfRef(&core.Ref{Module: refs.Module, Type: refs.TypeFeatures, ID: "wrath_of_the_storm"})
	p := s.member(allyID, status.Data{ID: "wrath_of_the_storm", Have: map[string]int{"uses": 1},
		With: map[string]any{"uses": 1, "save_dc": 13, status.FromHole: feature.String()}})
	ch, err := character.Load(s.ctx, p.Character)
	s.Require().NoError(err)
	cast := &Participants{characters: map[string]*character.Character{allyID: ch}, order: []string{allyID}}
	s.Require().NoError(loadCourier(cast, s.game))
	save, err := cast.courier.statusSaveInput(sourced{Holder: allyID, Status: "wrath_of_the_storm",
		Do: status.AskSave{Ability: "dex", DC: 13}}, allyID, nil)
	s.Require().NoError(err)
	s.Equal(status.RefOf("wrath_of_the_storm").String(), save.Source.Ref.String())
	s.Equal(feature, save.Source.Origin)
}

// TestTheStatusKindsAreToldInTheStatusWord: what a contest imposes and an
// activation gives are held statuses, told by the stack's one pair of
// words, the root's own verbs: a status is given, and it ends. The
// deleted vocabulary ("condition", "condition-removed",
// "condition-applied") and the interim words ("status", "status-applied",
// "status-removed") are not spoken. Catches: a kind told in another word.
func TestTheStatusKindsAreToldInTheStatusWord(t *testing.T) {
	require.Equal(t, ImposedEffectKind("status-given"), ImposedStatusGiven)
	require.Equal(t, ImposedEffectKind("status-ended"), ImposedStatusEnded)
	require.Equal(t, ActivationEffectKind("status-given"), EffectStatusGiven)
	require.Equal(t, ActivationEffectKind("status-ended"), EffectStatusEnded)
	require.Equal(t, string(encounter.ResultStatusGiven), string(EffectStatusGiven), "the courier's words are the encounter's")
	require.Equal(t, string(encounter.ResultStatusEnded), string(EffectStatusEnded), "the courier's words are the encounter's")
}
