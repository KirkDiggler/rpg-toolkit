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
	hears        map[string]bool
	hearsUnknown bool
	oneAsks      int
	setAsks      int
}

// SeesWithin is the scene's sight, at any range.
func (w *perceivingWorld) SeesWithin(observer, subject encounter.MemberID, _ int) (bool, bool) {
	return w.sees[[2]string{string(observer), string(subject)}], true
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
	f := s.fixtures()
	d := turning()
	roller := facedRoller{d20: 2, other: 1}
	machine, err := NewAction(&ActionInput{ApplicationID: "turn-1", Definition: d, AttackerID: bardID, AreaMembers: members, Roller: roller})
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
	s.Empty(wolf.Unaffected)
	s.True(wolf.Unperceived, "she does not perceive it")

	hero := s.targetOf(cast, heroID)
	s.Equal("not undead", hero.Unaffected)
	s.Nil(hero.Save, "a creature the cast does not affect makes no save")
	s.Empty(hero.Applied)
	s.False(hero.Unperceived)

	told := cast.CasterTold()
	s.Equal([]string{heroID}, targetIDs(told), "her record names only the one she perceives")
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
				s.Equal("does not see or hear the caster", wolf.Unaffected)
				s.False(turnedOn(out))
				return
			}
			s.Empty(wolf.Unaffected, "any one sense is enough")
			s.True(turnedOn(out))
			s.LessOrEqual(world.setAsks, 0, "one caught: asked of it alone")
		})
	}
}

// TestARequirementTheWorldCannotAnswerRefuses: the hearing read cannot be
// answered for an undead that does not see the bard, so the cast is
// refused in words before anything is paid; a creature type the sheet
// does not say refuses too. Catches: an unknown read as a pass, or as
// "not affected".
func (s *CastActionTestSuite) TestARequirementTheWorldCannotAnswerRefuses() {
	out, err := s.turn(&perceivingWorld{hearsUnknown: true}, s.undeadWolf(), wolfID)
	s.Require().ErrorIs(err, ErrBadAction)
	s.ErrorContains(err, "cannot say by hearing")
	s.Nil(out)

	nameless := s.undeadWolf()
	nameless.CreatureType = ""
	nameless.Ref = &core.Ref{Module: "test", Type: "monsters", ID: "thing"}
	out, err = s.turn(&perceivingWorld{hears: map[string]bool{wolfID: true}}, nameless, wolfID)
	s.Require().ErrorIs(err, ErrBadAction)
	s.ErrorContains(err, "creature type is not known")
	s.Nil(out)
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
