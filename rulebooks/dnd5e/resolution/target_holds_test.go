// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// The world's list these tests are played with (rpg-project#2066): an
// authored ask of a rulebook status, an authored quiet mark, and an
// authored ask of that mark.
const (
	// holdsOpportunistDoc is advantage on attacks against a poisoned target.
	holdsOpportunistDoc = `{"name":"Opportunist","changes":[{"advantage":"attacks","when":{"target_holds":"poisoned"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	// holdsHuntedDoc is a mark no player is told of.
	holdsHuntedDoc = `{"name":"Hunted","told":"never","maintenance":[{"ends_on":"rest"}]}`
	// holdsHuntingDoc is +2 damage against a target holding the quiet mark.
	holdsHuntingDoc = `{"name":"Hunting","changes":[{"damage":2,"when":{"target_holds":"hunted"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	// holdsStalkerDoc is advantage on attacks against a target holding the
	// quiet mark: the ask on the attack itself, where a preview's own
	// attack event is built.
	holdsStalkerDoc = `{"name":"Stalker","changes":[{"advantage":"attacks","when":{"target_holds":"hunted"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
)

// holdsWorld is the rulebook's game with the three authored entries as the
// world's list.
func holdsWorld(t *testing.T) *status.Game {
	t.Helper()
	game, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{
		"opportunist": json.RawMessage(holdsOpportunistDoc),
		"hunted":      json.RawMessage(holdsHuntedDoc),
		"hunting":     json.RawMessage(holdsHuntingDoc),
		"stalker":     json.RawMessage(holdsStalkerDoc),
	})
	if err != nil {
		t.Fatal(err)
	}
	return game
}

// toldText is everything out tells, as JSON: every list and outcome, the
// encounter's record included, and nothing it stores (the sheets, monsters
// and places written back are the store, read by no player as words).
func toldText(t *testing.T, out *Output) string {
	t.Helper()
	if out == nil {
		return ""
	}
	told := *out
	told.DirtyCharacters, told.DirtyMonsters, told.DirtyPlaces = nil, nil, nil
	text, err := json.Marshal(told)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// carries is whether the rulebook lets a status ask target_holds on
// subject: read from the rulebook's own refusal ([status.Decode]), so the
// table this test holds the makers to is the rulebook's, never a copy.
func (s *StatusFactsTestSuite) carries(subject generic.Subject) bool {
	shape := `{"again":"ignore","effects":[{"on":["` + string(subject) + `"],"when":[{"` +
		string(status.TargetHolds("zz_asked")) + `":["yes"]}],"do":[{"kind":"end","link":"l"}]}]}`
	_, err := status.Decode("probe", []byte(shape))
	return err == nil || !strings.Contains(err.Error(), "zz_asked")
}

// holdingCast is s.cast(hero) on the statuses path of a world game whose
// statuses ask hunted and poisoned: the wolf holds the quiet mark.
func (s *StatusFactsTestSuite) holdingCast(cast *Participants) *Participants {
	game := holdsWorld(s.T())
	hunted, err := game.Give(&status.GiveInput{ID: "hunted"})
	s.Require().NoError(err)
	cast.courier = &courier{game: game, held: map[string]status.Held{wolfID: {hunted.Status}}, cast: cast}
	return cast
}

// Catches a moment that carries the target's statuses where the rulebook
// says it does not, or leaves them out where it says it does: each event
// maker fills target_holds of every asked id, yes for the quiet mark the
// wolf holds and no for poisoned, exactly on the events the rulebook's
// table names; the wield-time ask, which has no target, fills none, so a
// status asking it there depends.
func (s *StatusFactsTestSuite) TestEachEventMakerFillsWhatTheRulebooksTableSays() {
	hero := s.hero(weapons.Rapier, string(armor.Shield), armor.Leather)
	attack := s.mainHandAttack(hero)
	cast := s.holdingCast(s.cast(hero))
	in := &statusAttackInput{Frame: frame(heroID, wolfID, attack, duel()...), Attack: attack, Cast: cast}
	blow, _ := s.blow(false)
	blow.Cast = cast

	attackEvent, err := statusAttackEvent(in)
	s.Require().NoError(err)
	made := map[string]func() (generic.Event, error){
		"attack":          func() (generic.Event, error) { return attackEvent, nil },
		"declares_attack": func() (generic.Event, error) { return statusDeclaresAttackEvent(in) },
		"attacked":        func() (generic.Event, error) { return statusAttackedEvent(in) },
		"attack_proceeds": func() (generic.Event, error) { return statusAttackProceedsEvent(in) },
		"hit":             func() (generic.Event, error) { return statusHitEvent(in, false) },
		"other_attacked":  func() (generic.Event, error) { return statusOtherAttackedEvent(in, statusAllyID) },
		"rolled":          func() (generic.Event, error) { return statusRolledEvent(status.RollAttack, attackEvent, 12) },
		"damage":          func() (generic.Event, error) { return statusDamageEvent(blow) },
		"damaged": func() (generic.Event, error) {
			all, err := statusDamagedEvents(blow)
			if err != nil {
				return generic.Event{}, err
			}
			return all[0], nil
		},
		"hurt":            func() (generic.Event, error) { return statusHurtEvent(blow, 5) },
		"dropped_to_zero": func() (generic.Event, error) { return statusDroppedToZeroEvent(blow, 5) },
		"save": func() (generic.Event, error) {
			return statusSaveEvent(&statusSaveInput{SaverID: heroID, Ability: abilities.STR, Cast: cast})
		},
		"turn_start": func() (generic.Event, error) { return statusTurnEvent(cast, status.TurnStart, heroID, heroID) },
		"weapon":     func() (generic.Event, error) { return statusWieldEvent(cast, heroID, attack) },
		"stood_up":   func() (generic.Event, error) { return statusStoodUpEvent(cast, heroID) },
	}
	carriers := 0
	for name, make := range made {
		event, err := make()
		s.Require().NoError(err, name)
		s.Require().Equal(generic.Subject(name), event.Subject, name)
		if s.carries(event.Subject) {
			carriers++
			s.Equal(status.Yes, event.Facts[status.TargetHolds("hunted")], "%s carries what the wolf holds, a quiet mark included", name)
			s.Equal(status.No, event.Facts[status.TargetHolds("poisoned")], "%s: a real no", name)
			continue
		}
		s.NotContains(event.Facts, status.TargetHolds("hunted"), "%s carries no target_holds: the rulebook's table leaves it out", name)
		s.NotContains(event.Facts, status.TargetHolds("poisoned"), name)
	}
	s.Equal(10, carriers, "the ten events the rulebook's table names, each made here")

	for _, roll := range []generic.Subject{status.Attack, status.Damage} {
		held, ok := heldRollEvent(cast, heroID, attack, roll)
		s.Require().True(ok)
		s.NotContains(held.Facts, status.TargetHolds("hunted"), "the wield-time %s has no target: it depends", roll)
	}

	cast.courier = nil
	event, err := statusAttackEvent(in)
	s.Require().NoError(err)
	s.NotContains(event.Facts, status.TargetHolds("hunted"), "no courier, no held statuses read: left out")
}

// TargetHoldsDoorsTestSuite plays the authored asks through the real
// doors (the strike, the preview, a giving, a contest) on a world game, and
// holds every door that words a status to never naming a quiet one.
type TargetHoldsDoorsTestSuite struct {
	strikeScenes
}

func TestTargetHoldsDoorsSuite(t *testing.T) {
	suite.Run(t, new(TargetHoldsDoorsTestSuite))
}

func (s *TargetHoldsDoorsTestSuite) SetupTest() {
	s.strikeScenes.SetupTest()
	s.game = holdsWorld(s.T())
}

// Catches an authored ask of a rulebook status that does not reach the
// roll: the hero's Opportunist gives advantage on its attack at the
// poisoned ally (two d20s, the higher kept), and none at the ally who is
// not poisoned.
func (s *TargetHoldsDoorsTestSuite) TestAnAuthoredAskOfPoisonedChangesTheRoll() {
	opportunist := []status.Data{{ID: "opportunist"}}
	poisoned := []status.Data{{ID: "poisoned"}}

	s.roll(4, 16, 1)
	o, _ := s.strikeAt(s.strike(), s.three(opportunist, poisoned, nil)...)
	s.Equal(16, o.Roll, "the target holds poisoned: the higher die")

	s.roll(4, 1)
	o, _ = s.strikeAt(s.strike(), s.three(opportunist, nil, nil)...)
	s.Equal(4, o.Roll, "the target holds nothing: one die")
}

// Catches an authored ask of a quiet mark that does not reach the blow, or
// a strike that tells the mark: the hero's Hunting adds 2 to the dagger at
// the hunted ally, and nothing the strike tells (its outcome, its lists,
// the encounter's record) says Hunted or its id.
func (s *TargetHoldsDoorsTestSuite) TestAnAuthoredAskOfAQuietMarkAddsItsDamageAndNamesNothing() {
	hunting := []status.Data{{ID: "hunting"}}
	hunted := []status.Data{{ID: "hunted"}}

	s.roll(15, 3)
	o, out := s.strikeAt(s.strike(), s.three(hunting, hunted, nil)...)
	s.Require().True(o.Hit)
	s.Equal(8, o.Damage, "1d4 of 3, Dexterity's 3 and Hunting's 2")
	told := toldText(s.T(), out)
	s.NotContains(told, "Hunted")
	s.NotContains(told, `statuses:hunted"`)

	s.roll(15, 3)
	o, _ = s.strikeAt(s.strike(), s.three(hunting, nil, nil)...)
	s.Equal(6, o.Damage, "the target holds no mark: no 2")
}

// Catches a giving of a quiet mark told as a status given: the hunted
// mark lands on the ally and is in no list of givings, named nowhere.
func (s *TargetHoldsDoorsTestSuite) TestAGivingOfAQuietMarkIsToldNowhere() {
	out, err := GiveStatus(s.ctx, &GiveStatusInput{
		Member: allyID, SourceID: courierClericID, StatusID: "hunted", ApplicationID: "h-1", Source: cookRef(),
		Interaction: &Input{
			World: s.world(), Participants: s.three(nil, nil, nil), Game: s.game,
			Capabilities: encounter.Capabilities{
				Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
				Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
				Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
			},
		},
	})
	s.Require().NoError(err)
	s.Contains(heldIDs(out.Resolved, allyID), "hunted", "the mark landed")
	given, err := json.Marshal(out.Effects)
	s.Require().NoError(err)
	s.NotContains(string(given), "hunted", "the giving's own effects")
	told := toldText(s.T(), out.Resolved)
	s.NotContains(told, "Hunted")
	s.NotContains(told, `statuses:hunted"`)
}

// Catches a save that names a quiet mark as what it is against, or a
// removal of one told: a contest whose failure ends the ally's hunted mark
// is told against nothing, ends the mark, and tells no removal.
func (s *TargetHoldsDoorsTestSuite) TestAContestNeverNamesAQuietMark() {
	machine := NewContest(&ContestInput{
		Gate: mockeryGate(), SaverID: allyID, Cause: mockedCause(), SourceName: mockeryName,
		Roller:  facedRoller{d20: straightRoll, other: psychicFace},
		Removal: &StatusEnding{Owner: status.Address{Holder: allyID, Status: "hunted"}, Reason: string(status.ReasonDamaged)},
	})
	out, err := s.run(machine, s.three(nil, []status.Data{{ID: "hunted"}}, nil)...)
	s.Require().NoError(err)
	outcome, ok := out.Outcome.(ContestOutcome)
	s.Require().True(ok)
	s.Require().False(outcome.Succeeded)
	s.Empty(outcome.AtStake.Name)
	s.Empty(outcome.AtStake.Description, "a save against nothing a player is told of names nothing")
	s.Nil(outcome.AtStake.Ref)
	s.Empty(outcome.Imposed, "the removal is told as nothing")
	s.NotContains(heldIDs(out, allyID), "hunted", "and the mark is gone")
	told := toldText(s.T(), out)
	s.NotContains(told, "Hunted")
	s.NotContains(told, `statuses:hunted"`)
}

// Catches a quiet copy told once its world entry is gone: the ally's
// hunted mark, saved where the list had it and loaded where it does not
// (inert, gone), still carries that no player is told of it, so a contest
// that ends it is told against nothing and tells no removal.
func (s *TargetHoldsDoorsTestSuite) TestAQuietCopyWhoseEntryIsGoneIsStillToldNowhere() {
	hunted, err := s.game.Give(&status.GiveInput{ID: "hunted"})
	s.Require().NoError(err)
	saved, err := status.ToData(hunted.Status)
	s.Require().NoError(err)
	s.game = status.RulebookGame()

	machine := NewContest(&ContestInput{
		Gate: mockeryGate(), SaverID: allyID, Cause: mockedCause(), SourceName: mockeryName,
		Roller:  facedRoller{d20: straightRoll, other: psychicFace},
		Removal: &StatusEnding{Owner: status.Address{Holder: allyID, Status: "hunted"}, Reason: string(status.ReasonDamaged)},
	})
	cast := s.three(nil, nil, nil)
	cast[1].Character.Statuses = []status.Data{saved} // gone from this game's list, meant: it loads inert
	out, err := s.run(machine, cast...)
	s.Require().NoError(err)
	outcome, ok := out.Outcome.(ContestOutcome)
	s.Require().True(ok)
	s.Nil(outcome.AtStake.Ref)
	s.Empty(outcome.Imposed)
	s.Empty(out.Ended, "the inert copy's ending is in no list")
	told := toldText(s.T(), out)
	s.NotContains(told, "Hunted")
	s.NotContains(told, `statuses:hunted"`)
}

// Catches a refusal naming a quiet status: a held copy no player is told of
// that cannot answer (its ending's when asks a fact the moment left out)
// refuses with the words of the missing fact alone: no status, no title, no
// link, no step, and the engine's words name it neither.
func (s *TargetHoldsDoorsTestSuite) TestARefusalByAQuietStatusNamesNothing() {
	hunted, err := s.game.Give(&status.GiveInput{ID: "hunted"})
	s.Require().NoError(err)
	held := status.Held{hunted.Status}
	held[0].Link = "l-1"
	c := &courier{game: s.game, held: map[string]status.Held{allyID: held}}
	said := []status.Answer{{Status: "hunted", Link: "l-1", At: 0, State: generic.Depends, Ending: true,
		Facet: status.FacetSeen, Why: "seen is missing"}}
	refused := c.answerable(allyID, held, status.Attacked, said)
	s.Require().ErrorIs(refused, ErrStatusCannotAnswer)
	s.NotContains(refused.Error(), "hunted")
	steps := refused.(*cannotAnswer).refusedSteps()
	s.Require().NotEmpty(steps)
	s.Empty(steps[0].Status)
	s.Empty(steps[0].Name)
	s.Empty(steps[0].Link)
	s.Empty(steps[0].Step)
	s.NotEmpty(steps[0].Why, "the missing fact is still said")

	hunting, err := s.game.Give(&status.GiveInput{ID: "hunting"})
	s.Require().NoError(err)
	told := status.Held{hunting.Status}
	asked := []status.Answer{{Status: "hunting", At: 0, State: generic.Depends, Facet: status.TargetHolds("hunted"),
		Why: "target_holds:hunted is missing"}}
	refused = c.answerable(heroID, told, status.Damage, asked)
	s.Require().ErrorIs(refused, ErrStatusCannotAnswer)
	steps = refused.(*cannotAnswer).refusedSteps()
	s.Require().NotEmpty(steps)
	s.Equal("Hunting", steps[0].Name, "a status a player is told of is named")
	s.Equal("Depends on something about the target you are not shown", steps[0].Why,
		"its words are the world game's, which know the mark is quiet")
}

// Catches a save named against a quiet mark it gives: a contest whose
// failure gives the hunted mark is told against nothing, and the giving
// is in no list.
func (s *TargetHoldsDoorsTestSuite) TestAContestGivingAQuietMarkNamesNothing() {
	machine := NewContest(&ContestInput{
		Gate: mockeryGate(), SaverID: allyID, Cause: mockedCause(), SourceName: mockeryName,
		Roller:   facedRoller{d20: straightRoll, other: psychicFace},
		Statuses: []combatActions.StatusGiving{{ID: "hunted"}},
	})
	out, err := s.run(machine, s.three(nil, nil, nil)...)
	s.Require().NoError(err)
	outcome, ok := out.Outcome.(ContestOutcome)
	s.Require().True(ok)
	s.Require().False(outcome.Succeeded)
	s.Nil(outcome.AtStake.Ref)
	s.Empty(outcome.AtStake.Description)
	s.Contains(heldIDs(out, allyID), "hunted", "the mark landed")
	told := toldText(s.T(), out)
	s.NotContains(told, "Hunted")
	s.NotContains(told, `statuses:hunted"`)
}

// Catches a preview that names an authored ask's reason wrongly, or that
// tells whether a target she has not struck holds a quiet mark: the rogue
// holding Opportunist and Hunting previews a strike at a goblin seen
// poisoned and truly hunted. Opportunist applies, its reason naming
// Poisoned; Hunting depends, on something she is not shown, whether or not
// the goblin holds the mark, so the preview says the same of a hunted
// goblin and of one that is not; the mark has no row of its own, and no
// row anywhere names it.
func (s *PreviewTestSuite) TestAPreviewNamesPoisonedAndNeverTellsAQuietMark() {
	s.game = holdsWorld(s.T())
	actor := s.rogue(s.given("opportunist", "", nil), s.given("hunting", "", nil), s.given("stalker", "", nil))
	for name, seen := range map[string]previewSeen{
		"hunted":     {informGoblin1: {previewSeenStatus("poisoned", ""), previewSeenStatus("hunted", "")}},
		"not hunted": {informGoblin1: {previewSeenStatus("poisoned", "")}},
		"hunted, its giving unreadable": {informGoblin1: {previewSeenStatus("poisoned", ""),
			{StatusKey: encounter.StatusKey{StatusRef: status.RefOf("hunted").String()}, Given: "{"}}},
	} {
		out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, seen), actor, informGoblin1)
		mine := out.StatusRowsByTarget[informGoblin1]
		opportunist := s.rowOf(mine, "opportunist")
		s.Equal(generic.Applies, opportunist.State, name)
		s.Equal("The target is under Poisoned", opportunist.Why, name)
		hunting := s.rowOf(mine, "hunting")
		s.Equal(generic.Depends, hunting.State, name)
		s.Equal("Depends on something about the target you are not shown", hunting.Why, name)
		stalker := s.rowOf(mine, "stalker")
		s.Equal(generic.Depends, stalker.State, name+": the ask on the attack depends too")
		text, err := json.Marshal(out)
		s.Require().NoError(err)
		s.NotContains(string(text), "Hunted", name)
		s.NotContains(string(text), `statuses:hunted"`, name)
	}
}

// Catches the actor's own quiet mark shown in her preview: a world game's
// rows leave it out, where the rulebook's alone cannot know it is quiet.
func (s *PreviewTestSuite) TestAPreviewHasNoRowForItsActorsQuietMark() {
	s.game = holdsWorld(s.T())
	actor := s.rogue(s.given("hunted", "", nil))
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, nil), actor, informGoblin1)
	text, err := json.Marshal(out)
	s.Require().NoError(err)
	s.NotContains(string(text), "Hunted")
	s.NotContains(string(text), `statuses:hunted"`)
}
