// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// perceivingWorld is a lent encounter whose perception the scene writes:
// who sees whom (observer → subject), who hears the caster, and whether
// the hearing read can be answered at all. It counts the hearing asks, so
// a scene can hold the set to being asked once.
type perceivingWorld struct {
	LiveWorld
	sees         map[[2]string]bool
	seesUnknown  map[[2]string]bool
	hears        map[string]bool
	hearsUnknown bool
	oneAsks      int
	setAsks      int
}

// SeesWithin is the scene's sight, at any range.
// A pair in seesUnknown answers a yes the world does not stand behind
// (known false): a read that honours only the yes fails open.
func (w *perceivingWorld) SeesWithin(observer, subject encounter.MemberID, _ int) (bool, bool) {
	pair := [2]string{string(observer), string(subject)}
	if w.seesUnknown[pair] {
		return true, false
	}
	return w.sees[pair], true
}

// HearsVoiceOf is the scene's hearing of one listener.
func (w *perceivingWorld) HearsVoiceOf(listener, _ encounter.MemberID) (bool, bool) {
	w.oneAsks++
	return w.hears[string(listener)], !w.hearsUnknown
}

// VoiceHearers is every listener the scene says hears.
func (w *perceivingWorld) VoiceHearers(_ encounter.MemberID) ([]encounter.MemberID, bool) {
	w.setAsks++
	if w.hearsUnknown {
		return nil, false
	}
	var out []encounter.MemberID
	for id, yes := range w.hears {
		if yes {
			out = append(out, encounter.MemberID(id))
		}
	}
	return out, true
}

// turning is a cast of the shape Turn Undead takes, named for nothing: a
// burst around the caster, a Wisdom save, turned on a failure, affecting
// undead that see or hear the caster.
func turning() combatActions.Definition {
	return combatActions.Definition{
		Ref:  core.Ref{Module: "test", Type: "actions", ID: "turning"},
		Name: "Turning",
		Cast: &combatActions.CastProfile{
			RangeFeet: 30, Target: combatActions.CastTargetArea,
			Area: &combatActions.CastArea{
				Footprint: combatActions.Footprint{Shape: combatActions.AreaRadius, SizeFeet: 30, Origin: combatActions.AreaOriginCaster},
				Catches:   combatActions.AreaCatchesOthers,
			},
			Save: &saves.SaveGate{Abilities: []abilities.Ability{abilities.WIS}, DC: saves.DCStatic(13),
				OnSuccess: saves.Negated, Recurrence: saves.RecurrenceNone},
			Effects: []combatActions.CastEffect{{Recipient: combatActions.CastRecipientTarget,
				Status: &combatActions.StatusGiving{ID: "turned"}, CounterpartHole: status.GiverHole}},
			Affects: &combatActions.CastAffects{
				CreatureTypes:   []string{"undead"},
				PerceivesCaster: []combatActions.Sense{combatActions.SenseSight, combatActions.SenseHearing},
			},
		},
	}
}

// turn resolves the turning by the bard over members in world, the wolf
// an undead unless the scene's wolf says otherwise; the save is a 2.
func (s *CastActionTestSuite) turn(world *perceivingWorld, wolf *monster.Data, members ...string) (*Output, error) {
	return s.turnWith(nil, world, wolf, members...)
}

// turnWith is [CastActionTestSuite.turn] with the turning's profile
// changed by mutate first (nil changes nothing).
func (s *CastActionTestSuite) turnWith(mutate func(*combatActions.CastProfile), world *perceivingWorld, wolf *monster.Data, members ...string) (*Output, error) {
	f := s.fixtures()
	d := turning()
	if mutate != nil {
		mutate(d.Cast)
	}
	roller := facedRoller{d20: 2, other: 1}
	action := &ActionInput{ApplicationID: "turn-1", Definition: d, AttackerID: bardID, AreaMembers: members, Roller: roller}
	if d.Cast.Area == nil {
		action.AreaMembers, action.TargetIDs = nil, members
	}
	machine, err := NewAction(action)
	s.Require().NoError(err)
	caps := encounter.Capabilities{
		Initiative:    orderAsGiven{},
		Driver:        passDriver{},
		Participation: everyoneParticipates{},
		Sight:         everyoneSeesTheWholeMap{},
		Equipment:     noHandsAreObserved{},
		HeldStatuses:  noHandsAreObserved{},
		Sheets:        noSheetsAsked{},
		Roller:        dice.Roller(roller),
		Actors:        Actors,
	}
	in := &Input{Game: rulebookGame(),
		Participants: []Participant{{Character: f.bard(1)}, {Character: f.saver(14)}, {Monster: wolf}},
		Machine:      machine,
		Capabilities: caps,
	}
	if world != nil {
		live, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: f.world(), Capabilities: caps})
		s.Require().NoError(err)
		world.LiveWorld = live
		in.Live = world
	} else {
		in.World = f.world()
	}
	return Resolve(s.ctx, in)
}

// undeadWolf is the scene's wolf, said to be undead.
func (s *CastActionTestSuite) undeadWolf() *monster.Data {
	wolf := s.fixtures().wolfData()
	wolf.CreatureType = "undead"
	return wolf
}

// turnedOn reports whether out wrote turned onto the wolf's sheet.
func turnedOn(out *Output) bool {
	for _, m := range out.DirtyMonsters {
		if m.ID == wolfID {
			return slices.ContainsFunc(m.Statuses, func(d status.Data) bool { return d.ID == "turned" })
		}
	}
	return false
}

// targetOf is id's outcome in cast.
func (s *CastActionTestSuite) targetOf(cast CastOutcome, id string) CastTargetOutcome {
	for _, t := range cast.Targets {
		if t.TargetID == id {
			return t
		}
	}
	s.Require().Failf("no outcome", "for %s", id)
	return CastTargetOutcome{}
}

// TestAHiddenUndeadThatHearsIsTurnedAndNotToldToTheCaster is the affects
// door and its seam: an undead the bard cannot see, and that cannot see
// her, hears her (the voice read, asked as a set once for the two caught)
// and is turned; the humanoid caught beside it is not affected, said in
// words, and hears nothing of the cast. The outcome the caster may read
// names the humanoid alone: the hidden undead is neither named nor
// counted. Catches: affects unread (the humanoid saves and is turned
// too), hearing unread (the unseen undead is passed over), a count or a
// name that leaks the listener behind the wall.
func (s *CastActionTestSuite) TestAHiddenUndeadThatHearsIsTurnedAndNotToldToTheCaster() {
	world := &perceivingWorld{
		sees:  map[[2]string]bool{{bardID, heroID}: true, {heroID, bardID}: true},
		hears: map[string]bool{wolfID: true, heroID: true},
	}
	out, err := s.turn(world, s.undeadWolf(), wolfID, heroID)
	s.Require().NoError(err)

	s.True(turnedOn(out), "the undead that hears her is turned")
	cast := s.castOutcomeOf(out)
	wolf := s.targetOf(cast, wolfID)
	s.Require().NotNil(wolf.Save, "it saved, and failed")
	s.False(wolf.Unaffected)
	s.True(wolf.Unperceived, "she does not perceive it")

	hero := s.targetOf(cast, heroID)
	s.True(hero.Unaffected)
	s.Equal("not undead", hero.UnaffectedWhy, "the truth keeps its reason")
	s.Nil(hero.Save, "a creature the cast does not affect makes no save")
	s.Empty(hero.Applied)
	s.False(hero.Unperceived)

	told := cast.CasterTold()
	s.Equal([]string{heroID}, targetIDs(told), "her record names only the one she perceives")
	s.True(told.Targets[0].Unaffected, "she sees it was unaffected")
	s.Empty(told.Targets[0].UnaffectedWhy, "and is not told why")
	s.Equal(1, world.setAsks, "several caught: the set is asked once")
	s.Zero(world.oneAsks)
}

// TestAnUndeadThatNeitherSeesNorHearsIsNotAffected: an undead that
// neither sees nor hears the bard is caught and not affected, in words.
// Catches: the senses unread, or any one sense read as all.
func (s *CastActionTestSuite) TestAnUndeadThatNeitherSeesNorHearsIsNotAffected() {
	for name, world := range map[string]*perceivingWorld{
		"neither": {},
		"sees":    {sees: map[[2]string]bool{{wolfID, bardID}: true}},
		"hears":   {hears: map[string]bool{wolfID: true}},
	} {
		s.Run(name, func() {
			out, err := s.turn(world, s.undeadWolf(), wolfID)
			s.Require().NoError(err)
			wolf := s.targetOf(s.castOutcomeOf(out), wolfID)
			if name == "neither" {
				s.True(wolf.Unaffected)
				s.Equal("does not see or hear the caster", wolf.UnaffectedWhy)
				s.False(turnedOn(out))
				return
			}
			s.False(wolf.Unaffected, "any one sense is enough")
			s.True(turnedOn(out))
			s.LessOrEqual(world.setAsks, 0, "one caught: asked of it alone")
		})
	}
}

// TestARequirementTheWorldCannotAnswerRefuses: the hearing read cannot be
// answered for an undead the bard sees (it does not see her), so her cast
// is refused in words, naming it, before anything is paid; a creature type
// the sheet does not say refuses too. Catches: an unknown read as a pass,
// or as "not affected", for a creature she perceives.
func (s *CastActionTestSuite) TestARequirementTheWorldCannotAnswerRefuses() {
	seen := map[[2]string]bool{{bardID, wolfID}: true}
	out, err := s.turn(&perceivingWorld{sees: seen, hearsUnknown: true}, s.undeadWolf(), wolfID)
	s.Require().ErrorIs(err, ErrBadAction)
	s.ErrorContains(err, "Turning asks whether Wolf perceives its caster: the world cannot say by hearing")
	s.Nil(out)

	out, err = s.turn(&perceivingWorld{sees: seen, hears: map[string]bool{wolfID: true}}, s.namelessWolf(), wolfID)
	s.Require().ErrorIs(err, ErrBadAction)
	s.ErrorContains(err, "Turning affects only undead, and the creature type of Wolf is not known")
	s.Nil(out)
}

// TestAnUnanswerableCreatureSheCannotSeeIsLeftUnaffectedSilently is
// rpg-toolkit#3311 closure m1: the same two unanswerable reads for an
// undead the bard does not perceive do not refuse her cast (a refusal
// would itself tell her something unseen is there): the creature is
// unaffected in the truth, with its reason, and her copy says nothing of
// it. Catches: a refusal over a creature she cannot perceive, or the
// creature turned on a read nobody could answer.
func (s *CastActionTestSuite) TestAnUnanswerableCreatureSheCannotSeeIsLeftUnaffectedSilently() {
	for name, tc := range map[string]struct {
		world *perceivingWorld
		wolf  *monster.Data
		why   string
	}{
		"hearing unknown": {&perceivingWorld{hearsUnknown: true}, s.undeadWolf(), "whether it perceives the caster is not known"},
		"type unknown":    {&perceivingWorld{hears: map[string]bool{wolfID: true}}, s.namelessWolf(), "its creature type is not known"},
	} {
		s.Run(name, func() {
			out, err := s.turn(tc.world, tc.wolf, wolfID)
			s.Require().NoError(err, "her cast is not refused over what she cannot see")
			s.False(turnedOn(out))
			cast := s.castOutcomeOf(out)
			wolf := s.targetOf(cast, wolfID)
			s.True(wolf.Unaffected)
			s.Contains(wolf.UnaffectedWhy, tc.why)
			s.True(wolf.Unperceived)
			s.Empty(cast.CasterTold().Targets, "and she is told nothing of it")
		})
	}
}

// namelessWolf is the undead wolf with no creature type on its sheet and
// a ref outside the catalogue, so nothing says its type.
func (s *CastActionTestSuite) namelessWolf() *monster.Data {
	wolf := s.undeadWolf()
	wolf.CreatureType = ""
	wolf.Ref = &core.Ref{Module: "test", Type: "monsters", ID: "thing"}
	return wolf
}

// TestAHearingOnlyCastAsksNoCreatureType is rpg-toolkit#3311 review I1: a
// cast that asks only whether its recipient hears the caster (Vicious
// Mockery's shape) asks nothing of a creature type, so a custom monster
// whose sheet names none is turned when it hears her and not refused.
// Catches: the type read on a cast that named no types.
func (s *CastActionTestSuite) TestAHearingOnlyCastAsksNoCreatureType() {
	custom := s.undeadWolf()
	custom.CreatureType = ""
	custom.Ref = &core.Ref{Module: "test", Type: "monsters", ID: "thing"}
	out, err := s.turnWith(func(p *combatActions.CastProfile) {
		p.Affects = &combatActions.CastAffects{PerceivesCaster: []combatActions.Sense{combatActions.SenseHearing}}
	}, &perceivingWorld{hears: map[string]bool{wolfID: true}}, custom, wolfID)
	s.Require().NoError(err)
	s.True(turnedOn(out), "it hears her, and type was never asked")
}

// TestTheCastersSightDecidesWhatSheIsToldAndFailsClosed pins the two reads
// the seam turns on (rpg-toolkit#3311 review m3): an undead that sees the
// bard while she cannot see it is unperceived (the read is hers of it, not
// its of her), and a sight answer the world does not stand behind is
// unperceived too. Catches: the direction reversed, and `known` ignored
// (an unanswerable read taken as perceived fails open).
func (s *CastActionTestSuite) TestTheCastersSightDecidesWhatSheIsToldAndFailsClosed() {
	for name, world := range map[string]*perceivingWorld{
		"it sees her, she cannot see it": {sees: map[[2]string]bool{{wolfID, bardID}: true}},
		"her sight of it is unknown": {seesUnknown: map[[2]string]bool{{bardID, wolfID}: true},
			hears: map[string]bool{wolfID: true}},
	} {
		s.Run(name, func() {
			out, err := s.turn(world, s.undeadWolf(), wolfID)
			s.Require().NoError(err)
			s.True(turnedOn(out), "it perceives her, so it is turned")
			cast := s.castOutcomeOf(out)
			s.True(s.targetOf(cast, wolfID).Unperceived)
			s.Empty(cast.CasterTold().Targets, "and she is told of nobody")
		})
	}
}

// TestAnUnaffectedTargetIsNotPreparedForTheCast is rpg-toolkit#3311 review
// m8: a cast caught a creature it does not affect, and whatever the cast
// would prepare for a recipient is not prepared for that one (here a
// stabilizing, which refuses a monster), so the cast is not refused over a
// creature it never reaches. Catches: the preflight preparing an
// unaffected target.
func (s *CastActionTestSuite) TestAnUnaffectedTargetIsNotPreparedForTheCast() {
	out, err := s.turnWith(func(p *combatActions.CastProfile) {
		p.Save, p.Effects, p.Area = nil, nil, nil
		p.Target, p.RangeFeet, p.MinTargets, p.MaxTargets = combatActions.CastTargetTouch, 5, 1, 1
		p.Stabilize = true
		p.Affects = &combatActions.CastAffects{CreatureTypes: []string{"humanoid"}}
	}, &perceivingWorld{}, s.fixtures().wolfData(), wolfID)
	s.Require().NoError(err)
	wolf := s.targetOf(s.castOutcomeOf(out), wolfID)
	s.True(wolf.Unaffected)
	s.Empty(wolf.Applied)
}

// TestAffectsWithNoWorldRefuses is the read's own door: with no world
// lent, whom a recipient perceives cannot be answered, and the read
// refuses in words. Catches: a missing world read as everyone affected.
func (s *CastActionTestSuite) TestAffectsWithNoWorldRefuses() {
	m := &castMachine{casterID: bardID, spellName: "Turning", profile: *turning().Cast}
	_, err := m.statusAffects(context.Background(), &Participants{}, []string{wolfID})
	s.Require().ErrorIs(err, ErrBadWorld)
	s.ErrorContains(err, "Turning asks who perceives whom")
}

// castOutcomeOf is out's cast outcome.
func (s *CastActionTestSuite) castOutcomeOf(out *Output) CastOutcome {
	cast, ok := out.Outcome.(CastOutcome)
	s.Require().True(ok, "a cast produces a CastOutcome")
	return cast
}

// targetIDs is each target's id in cast, in order.
func targetIDs(cast CastOutcome) []string {
	out := make([]string, 0, len(cast.Targets))
	for _, t := range cast.Targets {
		out = append(out, t.TargetID)
	}
	return out
}
