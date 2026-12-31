// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// facesRoller answers every die, single or grouped, from one script in
// order, so a test names the faces the way they fall.
type facesRoller struct{ faces []int }

// Roll is the next face.
func (r *facesRoller) Roll(_ context.Context, _ int) (int, error) {
	if len(r.faces) == 0 {
		return 0, errors.New("faces roller: script exhausted")
	}
	next := r.faces[0]
	r.faces = r.faces[1:]
	return next, nil
}

// RollN is the next count faces.
func (r *facesRoller) RollN(ctx context.Context, count, size int) ([]int, error) {
	out := make([]int, 0, count)
	for i := 0; i < count; i++ {
		f, err := r.Roll(ctx, size)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

// strikeScenes are the strike's fixtures over the courier's: the hero
// (1,1) strikes the ally (1,2) beside it; the cleric stands at (2,1).
type strikeScenes struct {
	courierScenes
	roller *facesRoller
	// at moves a member from where the courier's room puts it.
	at map[string]spatial.Position
	// off leaves a member off the map.
	off map[string]bool
	// pack seats the hero and the cleric as monsters of one faction, so
	// each is the other's ally.
	pack bool
	// faction seats a member as a monster of an authored faction, which
	// stands neutral to every other authored faction and hostile to the
	// party unless a disposition says otherwise.
	faction map[string]encounter.FactionID
}

func (s *strikeScenes) SetupTest() {
	s.courierScenes.SetupTest()
	s.at = map[string]spatial.Position{}
	s.off = map[string]bool{}
	s.pack = false
	s.faction = nil
	s.roller = &facesRoller{}
}

// place is where id stands: where s.at moved it, or where it stands in
// the courier's room.
func (s *strikeScenes) place(id string, x, y float64) spatial.Position {
	if p, ok := s.at[id]; ok {
		return p
	}
	return spatial.Position{X: x, Y: y}
}

// members are the hero, the ally and the cleric where they stand, less any
// left off the map.
func (s *strikeScenes) members() []encounter.MemberInput {
	var out []encounter.MemberInput
	for _, m := range []encounter.MemberInput{
		{ID: heroID, Kind: encounter.KindPlayer, Position: s.place(heroID, 1, 1)},
		{ID: allyID, Kind: encounter.KindPlayer, Position: s.place(allyID, 1, 2)},
		{ID: courierClericID, Kind: encounter.KindPlayer, Position: s.place(courierClericID, 2, 1)},
	} {
		if s.pack && m.ID != allyID {
			m.Kind, m.Faction = encounter.KindMonster, strikePack
		}
		if f, ok := s.faction[string(m.ID)]; ok {
			m.Kind, m.Faction = encounter.KindMonster, f
		}
		if !s.off[string(m.ID)] {
			out = append(out, m)
		}
	}
	return out
}

// authored is every faction s.faction seats a member in, sorted.
func (s *strikeScenes) authored() []encounter.FactionID {
	var out []encounter.FactionID
	for _, f := range s.faction {
		if !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	slices.Sort(out)
	return out
}

// strikePack is the faction the hero and the cleric take when s.pack.
const strikePack encounter.FactionID = "pack"

// placedWorld is the courier's room, wide enough to stand 35 feet apart,
// with the members where s.at moved them.
func (s *strikeScenes) placedWorld() encounter.EncounterData {
	field := encounter.FieldInput{
		Canvas:  hexCanvas(),
		Regions: []encounter.RegionInput{rectRegion("room-1", 0, 12, 4)},
	}
	if s.pack {
		field.Factions = []encounter.FactionInput{{ID: strikePack}}
	}
	for _, f := range s.authored() {
		if !s.pack || f != strikePack {
			field.Factions = append(field.Factions, encounter.FactionInput{ID: f})
		}
	}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field:   field,
		Members: s.members(),
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{},
			Actors: encounter.Actors{Striker: noAttacksExpected{}, Mover: encounter.RefusingMover{}, Announcer: quietAnnouncer{}},
		},
	})
	s.Require().NoError(err)
	return enc.ToData()
}

// run resolves machine over the cast in the placed room with the scripted
// faces.
func (s *strikeScenes) run(machine Machine, cast ...Participant) (*Output, error) {
	return s.addressed(cast)(Resolve(s.ctx, &Input{
		World: s.placedWorld(), Participants: cast, Machine: machine, Game: s.game,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: s.roller, Actors: Actors,
		},
	}))
}

// three is the hero, the ally and the cleric, holding what each is given.
func (s *strikeScenes) three(hero, ally, cleric []status.Data) []Participant {
	return []Participant{s.member(heroID, hero...), s.member(allyID, ally...), s.member(courierClericID, cleric...)}
}

// reacting is a member with its turn's reaction to spend.
func (s *strikeScenes) reacting(id string, saved ...status.Data) Participant {
	p := s.member(id, saved...)
	p.Character.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
	}
	return p
}

// reactionsOf is what out wrote back of id's reactions, or -1 when it
// wrote nothing of id.
func reactionsOf(out *Output, id string) int {
	for _, ch := range out.DirtyCharacters {
		if ch.ID == id && ch.ActionEconomy != nil {
			return ch.ActionEconomy.ReactionsRemaining
		}
	}
	return -1
}

// strikeAt is the hero's strike, run over cast, and its outcome.
func (s *strikeScenes) strikeAt(in *StrikeInput, cast ...Participant) (StrikeOutcome, *Output) {
	out, err := s.run(NewStrike(in), cast...)
	s.Require().NoError(err)
	return s.outcomeOf(out), out
}

// roll scripts the faces the next strike rolls.
func (s *strikeScenes) roll(faces ...int) { s.roller.faces = faces }

// StrikeCourierTestSuite is the strike door on the statuses path (courier
// plan R6).
type StrikeCourierTestSuite struct {
	strikeScenes
}

func TestStrikeCourierSuite(t *testing.T) {
	suite.Run(t, new(StrikeCourierTestSuite))
}

// strike is the hero's dagger strike at the ally.
func (s *strikeScenes) strike() *StrikeInput {
	return &StrikeInput{AttackerID: heroID, TargetID: allyID, Definition: dagger(), Chooser: takeEveryOffer{}, Roller: s.roller}
}

// outcomeOf is out's strike outcome.
func (s *strikeScenes) outcomeOf(out *Output) StrikeOutcome {
	s.Require().NotNil(out)
	o, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok, "a strike outcome, got %T", out.Outcome)
	return o
}

func (s *StrikeCourierTestSuite) TestAPlainHitDealsItsDamage() {
	s.roll(15, 3)
	out, err := s.resolveWith(NewStrike(s.strike()), s.roller,
		s.member(heroID), s.member(allyID), s.member(courierClericID, status.Data{ID: "bystander"}))
	s.Require().NoError(err)
	o := s.outcomeOf(out)
	s.True(o.Hit)
	s.Equal(6, o.Damage, "1d4 of 3 and Dexterity's 3")
}

func (s *StrikeCourierTestSuite) TestRecklessAttackGrantsAndInvites() {
	reckless := []status.Data{{ID: "reckless_attack"}}

	s.roll(4, 16, 1)
	o, _ := s.strikeAt(s.strike(), s.three(reckless, nil, nil)...)
	s.Equal(16, o.Roll, "a reckless melee swing keeps the higher die")

	s.roll(4, 16, 1)
	o, _ = s.strikeAt(s.strike(), s.three(nil, reckless, nil)...)
	s.Equal(16, o.Roll, "a reckless target invites the higher die")

	s.roll(4, 1)
	in := s.strike()
	in.Opportunity = true
	o, _ = s.strikeAt(in, s.three(reckless, nil, nil)...)
	s.Equal(4, o.Roll, "an opportunity attack is not reckless: one die")
}

func (s *StrikeCourierTestSuite) TestProneAtFiveFeetAndBeyond() {
	prone := []status.Data{{ID: "prone"}}
	s.roll(4, 16, 1)
	o, _ := s.strikeAt(s.strike(), s.three(nil, prone, nil)...)
	s.Equal(16, o.Roll, "stood over from within 5 feet: advantage")

	s.at[allyID] = spatial.Position{X: 1, Y: 3}
	in := s.strike()
	in.Definition = javelin()
	s.roll(4, 16)
	o, _ = s.strikeAt(in, s.three(nil, prone, nil)...)
	s.Equal(4, o.Roll, "shot at lying down from beyond: disadvantage")
}

func (s *StrikeCourierTestSuite) TestImprovedCriticalLowersTheThreshold() {
	improved := []status.Data{{ID: "improved_critical", With: map[string]any{"crit_from": 19}}}
	s.roll(19, 2, 2)
	o, _ := s.strikeAt(s.strike(), s.three(improved, nil, nil)...)
	s.True(o.Critical, "19 crits under improved critical")
	s.Equal(7, o.Damage, "2d4 of 2 and 2 and Dexterity's 3")

	s.roll(19, 2)
	o, _ = s.strikeAt(s.strike(), s.three(nil, nil, []status.Data{{ID: "bystander"}})...)
	s.False(o.Critical, "19 does not crit without it")
}

func (s *StrikeCourierTestSuite) TestSanctuaryStopsTheAttackOnAFailedSave() {
	ward := []status.Data{{ID: "sanctuary", With: map[string]any{status.GiverHole: courierClericID, status.NumberCasterSaveDC: 13}}}
	s.roll(2)
	o, out := s.strikeAt(s.strike(), s.three(nil, ward, nil)...)
	s.Require().NotNil(o.Warded, "a failed Wisdom save stops the attack")
	s.False(o.Hit)
	s.Empty(s.roller.faces, "nothing else rolled")
	s.Nil(statusesOf(out, allyID), "the ward stands")
}

func (s *StrikeCourierTestSuite) TestSanctuaryLetsItThroughOnASuccess() {
	ward := []status.Data{{ID: "sanctuary", With: map[string]any{status.GiverHole: courierClericID, status.NumberCasterSaveDC: 13}}}
	s.roll(18, 15, 3)
	o, _ := s.strikeAt(s.strike(), s.three(nil, ward, nil)...)
	s.Nil(o.Warded)
	s.True(o.Hit)
	s.Equal(6, o.Damage)
}

func (s *StrikeCourierTestSuite) TestAWardedAttackSpendsNothingAndBreaksTheAttackersSanctuary() {
	mine := []status.Data{{ID: "sanctuary", With: map[string]any{status.GiverHole: courierClericID, status.NumberCasterSaveDC: 13}}}
	ward := []status.Data{{ID: "sanctuary", With: map[string]any{status.GiverHole: courierClericID, status.NumberCasterSaveDC: 13}}}
	s.roll(2)
	o, out := s.strikeAt(s.strike(), s.reacting(heroID, mine...), s.member(allyID, ward...), s.member(courierClericID))
	s.Require().NotNil(o.Warded)
	s.NotEqual(0, reactionsOf(out, heroID), "the warded attack spent nothing of the attacker's turn")
	s.Contains(endedReasons(out), [3]string{heroID, status.RefOf("sanctuary").String(), string(status.ReasonBroken)},
		"declaring the attack broke the attacker's own sanctuary")
}

func (s *StrikeCourierTestSuite) TestProtectionImposesDisadvantageFromBeside() {
	protector := s.reacting(courierClericID, status.Data{ID: "fighting_style_protection"})
	protector.Character.Inventory = []character.InventoryItemData{{Type: shared.EquipmentTypeArmor, ID: armor.Shield, Quantity: 1}}
	protector.Character.EquipmentSlots = character.EquipmentSlots{character.SlotOffHand: armor.Shield}
	s.at[courierClericID] = spatial.Position{X: 2, Y: 2}

	s.roll(16, 4, 1)
	o, out := s.strikeAt(s.strike(), s.member(heroID), s.member(allyID), protector)
	s.Equal(4, o.Roll, "the protector beside the target imposes the lower die")
	s.Equal(0, reactionsOf(out, courierClericID), "it cost the protector's reaction")

	s.at[courierClericID] = spatial.Position{X: 6, Y: 2}
	s.roll(16, 1)
	o, out = s.strikeAt(s.strike(), s.member(heroID), s.member(allyID), protector)
	s.Equal(16, o.Roll, "a protector out of reach is not offered")
	s.NotEqual(0, reactionsOf(out, courierClericID), "nor its reaction")
}

func (s *StrikeCourierTestSuite) TestWardingFlareNeedsThirtyFeet() {
	flare := status.Data{ID: "warding_flare"}
	in := s.strike()
	in.Definition = javelin()

	s.at[heroID] = spatial.Position{X: 6, Y: 2}
	s.roll(16, 4, 1)
	o, out := s.strikeAt(in, s.member(heroID), pooled(s.reacting(allyID, flare), flareUses, 1), s.member(courierClericID))
	s.Equal(4, o.Roll, "five cells off: the flare imposes the lower die")
	s.Equal(0, reactionsOf(out, allyID))

	s.at[heroID] = spatial.Position{X: 8, Y: 2}
	s.roll(16, 1)
	o, out = s.strikeAt(in, s.member(heroID), pooled(s.reacting(allyID, flare), flareUses, 1), s.member(courierClericID))
	s.Equal(16, o.Roll, "seven cells off: not offered")
	s.NotEqual(0, reactionsOf(out, allyID), "nor its reaction spent")
}

// TestAStatusHeldByABystanderChangesNoAttack: a status that grants advantage
// on its holder's own attacks changes nothing when a bystander holds it
// (reconcile group 8).
func (s *StrikeCourierTestSuite) TestAStatusHeldByABystanderChangesNoAttack() {
	s.roll(4, 1)
	o, _ := s.strikeAt(s.strike(), s.three(nil, nil, []status.Data{{ID: "reckless_attack"}, {ID: "prone"}})...)
	s.Equal(4, o.Roll, "one die: the cleric's reckless and prone touch nobody else's attack")
}

// javelin is the dagger thrown: a ranged attack out to 60 feet, never at
// long range in these rooms.
func javelin() combatActions.Definition {
	d := dagger()
	d.Attack.Delivery = combatActions.AttackDelivery{Ranged: &combatActions.RangedDelivery{NormalFeet: 60, LongFeet: 120}}
	return d
}

// hitPointsOf is what out wrote back of id's hit points, or -1 when it
// wrote nothing of id.
func hitPointsOf(out *Output, id string) int {
	for _, ch := range out.DirtyCharacters {
		if ch.ID == id {
			return ch.HitPoints
		}
	}
	return -1
}

func (s *StrikeCourierTestSuite) TestWrathOfTheStormAsksOnlyOneOffer() {
	wrath := status.Data{ID: "wrath_of_the_storm", With: map[string]any{"save_dc": 13}}

	s.roll(15, 3, 5, 4, 6)
	o, out := s.strikeAt(s.strike(), s.member(heroID), pooled(s.reacting(allyID, wrath), stormUses, 1), s.member(courierClericID))
	s.True(o.Hit)
	s.Empty(s.roller.faces, "one save and one 2d8: the second offer was not asked")
	s.Equal(0, reactionsOf(out, allyID), "the first yes spent the reaction")
	s.Equal(4, hitPointsOf(out, heroID), "a failed Dexterity save takes the whole 2d8 of 10")
	s.Equal(8, hitPointsOf(out, allyID), "the dagger still lands for 6")
	s.Require().Len(out.Saved, 1, "the status's save is told on Saved")
	s.Equal(status.RefOf("wrath_of_the_storm").String(), out.Saved[0].Source.Ref)
	s.Equal(encounter.MemberID(heroID), out.Saved[0].Save.Saver)
	s.Equal("dex", out.Saved[0].Save.Ability)
	s.Equal(13, out.Saved[0].Save.DC)
	s.False(out.Saved[0].Save.Succeeded)
	s.Require().Len(o.StatusDamage, 1, "the storm's damage is told on the strike")
	storm := o.StatusDamage[0]
	s.Equal(status.RefOf("wrath_of_the_storm").String(), storm.Status)
	s.Equal(allyID, storm.By)
	s.Equal(heroID, storm.TargetID)
	s.Equal(10, storm.Damage)
	s.NotEmpty(storm.DamageComponents)

	s.roll(15, 3, 18, 4, 6)
	o, out = s.strikeAt(s.strike(), s.member(heroID), pooled(s.reacting(allyID, wrath), stormUses, 1), s.member(courierClericID))
	s.Equal(9, hitPointsOf(out, heroID), "a made save takes half of 10")
	s.Require().Len(o.StatusDamage, 1)
	s.Equal(5, o.StatusDamage[0].Damage, "the halving is on the strike's record too")
}

// TestAnUnplacedProtectorIsNotOffered: protection measures the target to
// its holder; with the holder off the map it stands beside nobody, so
// Protection is not offered and the attack goes ahead on one die
// (finding 13; it was refused as unanswerable before).
func (s *StrikeCourierTestSuite) TestAnUnplacedProtectorIsNotOffered() {
	s.off[courierClericID] = true
	protector := s.reacting(courierClericID, status.Data{ID: "fighting_style_protection"})
	protector.Character.Inventory = []character.InventoryItemData{{Type: shared.EquipmentTypeArmor, ID: armor.Shield, Quantity: 1}}
	protector.Character.EquipmentSlots = character.EquipmentSlots{character.SlotOffHand: armor.Shield}
	s.roll(16, 4, 1)
	out, err := s.run(NewStrike(s.strike()), s.member(heroID), s.member(allyID), protector)
	s.Require().NoError(err)
	s.Nil(out.Posed, "nobody is asked about Protection")
	o, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Equal(16, o.Roll, "one die: no disadvantage from a protector beside nobody")
}

func (s *StrikeCourierTestSuite) TestPackTacticsNeedsAnAllyBeside() {
	pack := []status.Data{{ID: "pack_tactics"}}
	s.roll(4, 1)
	o, _ := s.strikeAt(s.strike(), s.three(pack, nil, nil)...)
	s.Equal(4, o.Roll, "an unsided cleric beside the target is no packmate")
}

// TestAnOfferWithNoChooserPausesTheStrikeAndTheAnswerResumesIt: a strike
// with no chooser pauses at warding flare's offer before its die; taken on
// the resume, the flare's disadvantage reaches the attacker's roll and the
// reaction is paid; declined, the roll stands alone and nothing is paid.
func (s *StrikeCourierTestSuite) TestAnOfferWithNoChooserPausesTheStrikeAndTheAnswerResumesIt() {
	flare := status.Data{ID: "warding_flare"}
	in := s.strike()
	in.Chooser = nil
	cast := func() []Participant {
		return []Participant{s.member(heroID), pooled(s.reacting(allyID, flare), flareUses, 1), s.member(courierClericID)}
	}
	out, err := s.run(NewStrike(in), cast()...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the strike paused at the offer")
	s.Equal(PauseBeforeRoll, out.Posed.Kind)
	s.Equal(allyID, out.Posed.Ask.Audience)
	posed := *out.Posed

	s.roll(16, 4, 1)
	m, err := Resume(&ResumeInput{Pause: posed, Answer: Take(""), Roller: s.roller})
	s.Require().NoError(err)
	out, err = s.run(m, cast()...)
	s.Require().NoError(err)
	o := s.outcomeOf(out)
	s.Equal(4, o.Roll, "the flare's disadvantage")
	s.Equal(0, reactionsOf(out, allyID), "the reaction is paid on the take")

	s.roll(16, 1)
	m, err = Resume(&ResumeInput{Pause: posed, Answer: Decline(), Roller: s.roller})
	s.Require().NoError(err)
	out, err = s.run(m, cast()...)
	s.Require().NoError(err)
	s.Equal(16, s.outcomeOf(out).Roll)
	s.NotEqual(0, reactionsOf(out, allyID))
}

// shieldSite is a Shield-like reaction for the test, which the rulebook
// does not hold: on hit its holder is given shielded, +5 armor class.
const shieldSite = `"shield_on_hit": {"again": "replace", "effects": [
    {"on": ["hit"], "do": [{"kind": "apply", "status": "shielded", "to": "holder"}]}]},
  "shielded": {"again": "replace", "effects": [{"on": ["armor_class"], "do": [{"kind": "bonus", "amount": 5}]}]},
  `

// TestShieldOnHitRereadsArmorClass: what a hit gives the target can raise
// its armor class, and the hit is settled again against it.
func (s *StrikeCourierTestSuite) TestShieldOnHitRereadsArmorClass() {
	s.game = s.gameOf(strings.Replace(courierSite, `"watchful":`, shieldSite+`"watchful":`, 1))
	s.roll(10)
	o, _ := s.strikeAt(s.strike(), s.member(heroID), s.member(allyID, status.Data{ID: "shield_on_hit"}), s.member(courierClericID))
	s.False(o.Hit, "10 + 5 beat 12, not 17")
	s.Equal(17, o.TargetAC)
	s.Empty(s.roller.faces)
}
