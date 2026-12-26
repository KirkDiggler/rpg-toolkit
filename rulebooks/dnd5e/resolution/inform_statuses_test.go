// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// previewSite is the site the preview is tested with, beside the rulebook.
//
//	watchful   disadvantage on attacks against a holder that can see the attacker
//	fireproof  takes no fire damage
//	keen       +1 damage on an attack rolled with advantage
//	steady     its holder's Dexterity modifier added when it is attacked
const previewSite = `{
  "steady": {"title": "Steady", "again": "replace", "effects": [
    {"name": "braced", "on": ["attacked"], "do": [{"kind": "bonus", "amount_from": "dex_mod"}]}]},
  "keen": {"title": "Keen", "again": "replace", "effects": [
    {"on": ["damage"], "when": [{"mode": ["advantage"]}], "do": [{"kind": "bonus", "amount": 1}]}]},
  "watchful": {"title": "Watchful", "again": "replace", "effects": [
    {"on": ["attacked"], "when": [{"seen": ["yes"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]}]},
  "fireproof": {"title": "Fireproof", "again": "replace", "effects": [
    {"on": ["damaged"], "when": [{"type": ["fire"]}], "do": [{"kind": "immunity"}]}]}
}`

// PreviewTestSuite holds the preview of an attack (courier plan R11,
// design F, law 14): every status in the actor's view asked, never heard,
// from the actor's observed context and its own sheet alone, once with no
// target and once per candidate. It is the plan's PreviewSuite.
type PreviewTestSuite struct {
	suite.Suite
	ctx  context.Context
	game *status.Game
}

func TestPreviewTestSuite(t *testing.T) {
	suite.Run(t, new(PreviewTestSuite))
}

func (s *PreviewTestSuite) SetupTest() {
	s.ctx = context.Background()
	var written map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(previewSite), &written))
	game, err := shapesGame(written, nil)
	s.Require().NoError(err)
	s.game = game
}

// previewSeen is a conditions capability answering what each member holds by
// status id ([status.RefOf]), under the given link: a member it does not name
// has nothing to observe. It is read at each sight refresh, so a change to it
// is seen at the next and not before.
type previewSeen map[encounter.MemberID][]encounter.SeenStatus

func (m previewSeen) HeldStatuses(members []encounter.MemberID) (map[encounter.MemberID]*encounter.StatusSet, error) {
	out := make(map[encounter.MemberID]*encounter.StatusSet, len(members))
	for _, id := range members {
		out[id] = nil
		if keys, ok := m[id]; ok {
			out[id] = &encounter.StatusSet{Statuses: append([]encounter.SeenStatus{}, keys...)}
		}
	}
	return out, nil
}

// seenStatus is the key a sighting carries for status id under link.
func previewSeenStatus(id, link string) encounter.SeenStatus {
	return encounter.SeenStatus{StatusKey: encounter.StatusKey{StatusRef: status.RefOf(id).String(), Link: link}}
}

// scene seats the rogue beside goblin one, the lone goblin two well away and,
// when withFighter, the fighter on goblin one's far side — adjacent to it and
// two cells from the rogue. The goblins are hostile to the party. seen is what
// the conditions capability reports.
func (s *PreviewTestSuite) scene(sight encounter.Sight, withFighter bool, seen previewSeen) *encounter.Encounter {
	return s.sceneWithHands(sight, withFighter, seen, noHandsAreObserved{})
}

// sceneWithHands is [PreviewTestSuite.scene] with hands, what the equipment
// capability reports.
func (s *PreviewTestSuite) sceneWithHands(
	sight encounter.Sight, withFighter bool, seen previewSeen, hands encounter.Equipment,
) *encounter.Encounter {
	members := []encounter.MemberInput{
		{ID: informRogue, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
		{ID: informGoblin1, Kind: encounter.KindMonster, Position: spatial.Position{X: 2, Y: 1}, Faction: informGoblins},
		{ID: informGoblin2, Kind: encounter.KindMonster, Position: spatial.Position{X: 7, Y: 3}, Faction: informGoblins},
	}
	if withFighter {
		members = append(members, encounter.MemberInput{
			ID: informFighter, Kind: encounter.KindPlayer, Position: spatial.Position{X: 3, Y: 1},
		})
	}
	if seen == nil {
		seen = previewSeen{}
	}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:   hexCanvas(),
			Regions:  []encounter.RegionInput{rectRegion("cave", 0, 10, 5)},
			Factions: []encounter.FactionInput{{ID: informGoblins}},
			Dispositions: []encounter.DispositionInput{{
				Between: [2]encounter.FactionID{informGoblins, encounter.FactionParty}, Stance: encounter.StanceHostile,
			}},
		},
		Members: members,
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         sight,
			Equipment:     hands,
			HeldStatuses:  seen,
			Sheets:        standStillSheets{},
			Actors: encounter.Actors{
				Striker:   noAttacksExpected{},
				Mover:     encounter.RefusingMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	return enc
}

// given is status id given with with, under link, as a sheet saves it.
func (s *PreviewTestSuite) given(id, link string, with map[string]any) status.Data {
	out, err := s.game.Give(&status.GiveInput{ID: id, With: with})
	s.Require().NoError(err)
	st := out.Status
	st.Link = link
	data, err := status.ToData(st)
	s.Require().NoError(err)
	return data
}

// rogueData is a level-1 rogue's record, holding held.
func (s *PreviewTestSuite) rogueData(held ...status.Data) *character.Data {
	return &character.Data{
		ID: informRogue, PlayerID: "player-rogue", Name: "Rook", Level: 1, ClassID: classes.Rogue, RaceID: races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 10, abilities.DEX: 16, abilities.CON: 12,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 10,
		},
		HitPoints: 10, MaxHitPoints: 10, ProficiencyBonus: 2,
		Statuses: held,
	}
}

// rogue is the acting rogue's loaded sheet, holding held.
func (s *PreviewTestSuite) rogue(held ...status.Data) *character.Character {
	sheet, err := character.Load(s.ctx, s.rogueData(held...))
	s.Require().NoError(err)
	return sheet
}

// armed is the rogue holding bless, the archery style and sneak attack.
func (s *PreviewTestSuite) armed() *character.Character {
	return s.rogue(
		s.given("blessed", "bless-1", nil),
		s.given("fighting_style_archery", "", nil),
		s.given("sneak_attack", "", nil),
	)
}

// inform asks for actor's dagger rows over the scene's observed context.
func (s *PreviewTestSuite) inform(
	enc *encounter.Encounter, actor *character.Character, targets ...string,
) *InformAttackOutput {
	out, err := s.tryInform(enc, actor, targets...)
	s.Require().NoError(err)
	return out
}

// tryInform is [PreviewTestSuite.inform] handing back what InformAttack
// refused.
func (s *PreviewTestSuite) tryInform(
	enc *encounter.Encounter, actor *character.Character, targets ...string,
) (*InformAttackOutput, error) {
	observed, err := enc.ObservedContext(&encounter.ViewInput{Member: informRogue})
	s.Require().NoError(err)
	return InformAttack(&InformAttackInput{
		Observed: observed, Actor: actor, Attack: dagger().Attack, Targets: targets, Game: s.game,
	})
}

// rowOf finds the first row of name in rows, failing the test without one.
func (s *PreviewTestSuite) rowOf(rows []status.Row, name string) status.Row {
	for _, row := range rows {
		if row.Status == name {
			return row
		}
	}
	s.FailNow("no row", "no %s row in %+v", name, rows)
	return status.Row{}
}

// rowsOf is every row of name in rows.
func previewRowsOf(rows []status.Row, name string) []status.Row {
	var out []status.Row
	for _, row := range rows {
		if row.Status == name {
			out = append(out, row)
		}
	}
	return out
}

// TestThePreviewEqualsTheFiring is law 14, the bench's Example_preview as
// assertions. Blessed applies +1d4, archery does not apply with its reason,
// watchful (attacks against a holder that sees the attacker) depends on
// "seen", which the rogue cannot know, and so sneak attack depends on the
// mode. Then the same events are heard: the attack joins exactly the rows
// that applied, and being attacked refuses, naming the status and the fact
// the preview showed missing.
func (s *PreviewTestSuite) TestThePreviewEqualsTheFiring() {
	seen := previewSeen{informGoblin1: {previewSeenStatus("watchful", ""), previewSeenStatus("prone", "")}}
	enc := s.scene(everyoneSeesTheWholeMap{}, false, seen)
	actor := s.armed()
	out := s.inform(enc, actor, informGoblin1)

	mine := out.StatusRowsByTarget[informGoblin1]
	blessed := s.rowOf(mine, "blessed")
	s.Equal(generic.Applies, blessed.State)
	s.Equal("+1d4", blessed.Does)
	archery := s.rowOf(mine, "fighting_style_archery")
	s.Equal(generic.DoesNotApply, archery.State)
	s.NotEmpty(archery.Why)
	sneak := s.rowOf(mine, "sneak_attack")
	s.Equal(generic.Depends, sneak.State)
	s.Equal("Depends on whether the attack has advantage", sneak.Why)

	theirs := out.StatusRowsHeldByTarget[informGoblin1]
	watchful := s.rowOf(theirs, "watchful")
	s.Equal(generic.Depends, watchful.State)
	s.Equal("Depends on whether you can see it", watchful.Why)
	prone := previewRowsOf(theirs, "prone")
	s.Require().NotEmpty(prone)
	var proneApplies []string
	for _, row := range prone {
		if row.State == generic.Applies {
			proneApplies = append(proneApplies, row.Does)
		}
	}
	s.Equal([]string{"advantage"}, proneApplies, "within five feet, prone gives advantage and nothing else")

	// The firing: the same events, heard by the same statuses.
	observed, err := enc.ObservedContext(&encounter.ViewInput{Member: informRogue})
	s.Require().NoError(err)
	p, err := newPreview(&InformAttackInput{
		Observed: observed, Actor: actor, Attack: dagger().Attack, Targets: []string{informGoblin1}, Game: s.game,
	})
	s.Require().NoError(err)
	goblin := p.seen[informGoblin1]
	s.Require().True(goblin.known)
	s.Require().Empty(goblin.refused)
	goblinHeld := goblin.held
	frame, err := p.frame(informGoblin1)
	s.Require().NoError(err)
	in := &statusAttackInput{Frame: frame, Attack: dagger().Attack, Cast: p.cast}
	attack, err := statusAttackEvent(in)
	s.Require().NoError(err)
	attacked, err := statusAttackedEvent(in)
	s.Require().NoError(err)

	c := &courier{
		game: s.game, cast: p.cast,
		held: map[string]status.Held{informRogue: p.held, informGoblin1: goblinHeld},
	}
	heard, err := c.hear(s.ctx, courierEvent{Holder: informRogue, Event: attack})
	s.Require().NoError(err)
	fired := map[string][]string{}
	for _, a := range heard.Answers {
		fired[a.Status] = append(fired[a.Status], status.SayDo(a.Do))
	}
	previewed := map[string][]string{}
	m := p.moment(informRogue, p.held)
	m.ask(attack)
	for _, row := range m.rows() {
		if row.State == generic.Applies {
			previewed[row.Status] = append(previewed[row.Status], row.Does)
		}
	}
	s.Equal(previewed, fired, "the attack joins exactly the rows that applied")
	s.Equal(map[string][]string{"blessed": {"+1d4"}}, fired)

	_, err = c.hear(s.ctx, courierEvent{Holder: informGoblin1, Event: attacked})
	s.Require().ErrorIs(err, ErrStatusCannotAnswer)
	s.Contains(err.Error(), "watchful")
	s.Contains(err.Error(), "seen is missing")
}

// TestAPreviewSpendsNothing: helped is spent by the attack it helps, and
// sneak attack once a turn; previewing twice shows both the same way each
// time, and the actor's sheet holds exactly what it held before.
func (s *PreviewTestSuite) TestAPreviewSpendsNothing() {
	actor := s.rogue(
		s.given("helped", "help-1", map[string]any{status.GiverHole: informFighter}),
		s.given("sneak_attack", "", nil),
	)
	before := actor.Statuses()
	enc := s.scene(everyoneSeesTheWholeMap{}, true, previewSeen{informGoblin1: {}})

	first := s.inform(enc, actor, informGoblin1)
	second := s.inform(enc, actor, informGoblin1)

	s.Equal(first, second, "a preview changes nothing a second preview could see")
	helped := s.rowOf(first.StatusRowsByTarget[informGoblin1], "helped")
	s.Equal(generic.Applies, helped.State)
	s.Equal("advantage", helped.Does)
	sneak := s.rowOf(first.StatusRowsByTarget[informGoblin1], "sneak_attack")
	s.Equal(generic.Applies, sneak.State, "the fighter is seen beside the goblin: %s", sneak.Why)
	s.Equal(before, actor.Statuses(), "the sheet holds what it held")
}

// TestOnlySeenHoldingsAreAsked is K3, K4 and R16: what a candidate holds
// comes from the rogue's sightings and nothing else. Goblin two really holds
// prone, but the rogue cannot see that far; a sighting that observed nothing
// gives no rows; and a status goblin one takes after the sight pass is not
// asked until the next sight refresh sees it.
func (s *PreviewTestSuite) TestOnlySeenHoldingsAreAsked() {
	seen := previewSeen{
		informGoblin1: {previewSeenStatus("prone", "")},
		informGoblin2: {previewSeenStatus("prone", "")},
	}
	enc := s.scene(sightOf{informRogue: 3}, false, seen)
	out := s.inform(enc, s.armed(), informGoblin1, informGoblin2)
	s.NotEmpty(previewRowsOf(out.StatusRowsHeldByTarget[informGoblin1], "prone"))
	s.Contains(out.StatusRowsHeldByTarget, informGoblin2)
	s.Empty(out.StatusRowsHeldByTarget[informGoblin2], "an unsighted candidate gives no rows")

	unobserved := s.scene(everyoneSeesTheWholeMap{}, false, previewSeen{})
	out = s.inform(unobserved, s.armed(), informGoblin1)
	s.Contains(out.StatusRowsHeldByTarget, informGoblin1)
	s.Empty(out.StatusRowsHeldByTarget[informGoblin1], "a sighting that observed nothing gives no rows")
	s.Equal(generic.Depends, s.rowOf(out.StatusRowsByTarget[informGoblin1], "sneak_attack").State,
		"what an unobserved candidate holds is unknown, so the mode is too")

	seen[informGoblin1] = append(seen[informGoblin1], previewSeenStatus("watchful", ""))
	before := s.inform(enc, s.armed(), informGoblin1)
	s.Empty(previewRowsOf(before.StatusRowsHeldByTarget[informGoblin1], "watchful"), "not yet seen")
	_, err := enc.Recheck(&encounter.RecheckInput{Members: []encounter.MemberID{informGoblin1}})
	s.Require().NoError(err)
	after := s.inform(enc, s.armed(), informGoblin1)
	s.NotEmpty(previewRowsOf(after.StatusRowsHeldByTarget[informGoblin1], "watchful"), "once seen, it is asked")
}

// TestRowsNameTheStatusAndItsTitle: a row says its own id, who holds the
// status, its id, the title and description a player is shown, what it
// does, to what, and that it takes effect now; with no target the rogue's
// own statuses answer the attack and its damage, and sneak attack, which
// reads the mode, depends.
func (s *PreviewTestSuite) TestRowsNameTheStatusAndItsTitle() {
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, nil), s.armed())

	s.Equal(status.Row{
		ID: informRogue + ":blessed@bless-1:bless", Who: informRogue, Status: "blessed", Title: "Blessed",
		Detail: "Adds 1d4 to attack rolls and saving throws. Multiple Bless effects do not add extra dice to the same roll.",
		State:  generic.Applies, Does: "+1d4", To: "to the attack roll", Takes: status.TakesNow,
	}, s.rowOf(out.StatusRows, "blessed"))
	sneak := s.rowOf(out.StatusRows, "sneak_attack")
	s.Equal("Sneak Attack", sneak.Title)
	s.Equal(generic.Depends, sneak.State)
	s.Empty(out.StatusRowsByTarget)
	s.Empty(out.StatusRowsHeldByTarget)
}

// TestTheTargetsStatusesAreRowsUnderTheTarget: what a candidate was seen
// holding is listed under it, by its holder and title, and never among the
// rogue's own rows.
func (s *PreviewTestSuite) TestTheTargetsStatusesAreRowsUnderTheTarget() {
	seen := previewSeen{informGoblin1: {previewSeenStatus("prone", "")}}
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, seen), s.armed(), informGoblin1)

	for _, row := range previewRowsOf(out.StatusRowsHeldByTarget[informGoblin1], "prone") {
		s.Equal(informGoblin1, row.Who)
		s.Equal("Prone", row.Title)
	}
	s.NotEmpty(previewRowsOf(out.StatusRowsHeldByTarget[informGoblin1], "prone"))
	for _, row := range append(out.StatusRows, out.StatusRowsByTarget[informGoblin1]...) {
		s.Equal(informRogue, row.Who, "the rogue's rows are its own")
	}
	s.Empty(previewRowsOf(out.StatusRowsByTarget[informGoblin1], "prone"))
}

// TestADefenceThatDoesNotApplyHasNoBonusRow: a defence against fire answers
// a dagger's piercing damage as not applying, for its reason, so nothing it
// does counts. A defence whose kind was set when it was given (immunity's
// damage type) cannot be told from a sighting, and depends, in the root's
// words for it ([status.WhyNotGiven]).
func (s *PreviewTestSuite) TestADefenceThatDoesNotApplyHasNoBonusRow() {
	seen := previewSeen{informGoblin1: {previewSeenStatus("fireproof", ""), previewSeenStatus("immunity", "")}}
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, seen), s.armed(), informGoblin1)

	rows := previewRowsOf(out.StatusRowsHeldByTarget[informGoblin1], "fireproof")
	s.Require().NotEmpty(rows)
	for _, row := range rows {
		s.Equal(generic.DoesNotApply, row.State)
		s.Contains(row.Why, "piercing")
	}
	immunity := s.rowOf(out.StatusRowsHeldByTarget[informGoblin1], "immunity")
	s.Equal(generic.Depends, immunity.State)
	s.Equal(status.WhyNotGiven(informGoblin1), immunity.Why,
		"the root's words for a status seen without what it was given with, naming its holder (a creature seen, not cast, by its id)")
}

// TestEveryRulebookStatusHasATitle replaces the old display catalogue: every
// rulebook status has a title of its own, and that is what its rows show.
func (s *PreviewTestSuite) TestEveryRulebookStatusHasATitle() {
	for _, st := range status.Rulebook() {
		s.NotEmpty(st.Title, st.Name)
		s.NotEqual(st.Name, st.Title, st.Name)
		s.Equal(st.Title, status.TitleOf(status.Held{st}, st.Name))
	}
}

// TestSneakAttackAtRogueThreeReadsTheSheetsLevel is rpg-project#538's
// information half on the statuses path: a level-3 rogue's sneak attack,
// with the fighter seen beside the scout, applies for 2d6, read from the
// rogue's own record.
func (s *PreviewTestSuite) TestSneakAttackAtRogueThreeReadsTheSheetsLevel() {
	data := s.rogueData(s.given("sneak_attack", "", nil))
	data.Level = 3
	data.Levels = syntheticLevels(classes.Rogue, 3, 9, 6)
	data.MaxHitPoints, data.HitPoints = 21, 21
	sheet, err := character.Load(s.ctx, data)
	s.Require().NoError(err)

	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, true, previewSeen{informGoblin1: {}}), sheet, informGoblin1)
	sneak := s.rowOf(out.StatusRowsByTarget[informGoblin1], "sneak_attack")
	s.Equal(generic.Applies, sneak.State, sneak.Why)
	s.Equal("+2d6", sneak.Does)
}

// TestUnseenAllyLeavesRowsUnchanged is K3 and K5: the fighter really is
// beside the goblin, but the rogue cannot see that far, so the answer is
// exactly the answer of the same scene with no fighter at all.
func (s *PreviewTestSuite) TestUnseenAllyLeavesRowsUnchanged() {
	shortSighted := sightOf{informRogue: 1}
	seen := previewSeen{informGoblin1: {}}

	unseen := s.inform(s.scene(shortSighted, true, seen), s.armed(), informGoblin1)
	absent := s.inform(s.scene(shortSighted, false, seen), s.armed(), informGoblin1)

	s.Equal(absent.StatusRowsByTarget, unseen.StatusRowsByTarget)
	s.Equal(generic.Depends, s.rowOf(unseen.StatusRowsByTarget[informGoblin1], "sneak_attack").State)
}

// TestACreatureHoldingAStatusLoadsThere: the entry hands its Game to the
// load, so a status the actor's sheet holds is loaded and answers, and a
// rulebook status that no longer fits what it was saved with fails the
// call naming it — proof the load ran rather than skipped.
func (s *PreviewTestSuite) TestACreatureHoldingAStatusLoadsThere() {
	enc := s.scene(everyoneSeesTheWholeMap{}, false, nil)
	out := s.inform(enc, s.rogue(s.given("blessed", "bless-1", nil)))
	s.Equal(generic.Applies, s.rowOf(out.StatusRows, "blessed").State)

	observed, err := enc.ObservedContext(&encounter.ViewInput{Member: informRogue})
	s.Require().NoError(err)
	_, err = InformAttack(&InformAttackInput{
		Observed: observed, Actor: s.rogue(misfitBlessed), Attack: dagger().Attack, Game: s.game,
	})
	s.Require().Error(err)
	s.Contains(err.Error(), "blessed")
}

// TestEveryInformIsOnStatuses ([informOnStatuses]): with a game and no
// condition on the actor or in any sighting, the call reads statuses (the
// statuses' rows, none of the condition lists), whoever holds a status;
// with no game it is refused ([ErrNoGame]).
func (s *PreviewTestSuite) TestEveryInformIsOnStatuses() {
	plain := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, nil), s.rogue(), informGoblin1)
	s.Nil(plain.ByTarget, "a game and no condition is the statuses path")
	s.NotNil(plain.StatusRowsByTarget)

	mine := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, nil), s.armed(), informGoblin1)
	s.Nil(mine.ByTarget)
	s.Nil(mine.Effects)
	s.NotEmpty(mine.StatusRowsByTarget[informGoblin1])

	seen := previewSeen{informGoblin1: {previewSeenStatus("prone", "")}}
	theirs := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, seen), s.rogue(), informGoblin1)
	s.Nil(theirs.HeldByTarget)
	s.NotEmpty(previewRowsOf(theirs.StatusRowsHeldByTarget[informGoblin1], "prone"))

	armed := s.armed()
	s.game = nil
	_, err := s.tryInform(s.scene(everyoneSeesTheWholeMap{}, false, nil), armed, informGoblin1)
	s.Require().ErrorIs(err, ErrNoGame)
}

// TestAConditionHeldOrSeenIsNoStatus: an actor holding a condition blob
// cannot be built (the root's load refuses it, [character.ErrHoldsCondition]).
// A sighting naming a ref the game does not have (an old condition's) is
// one depending row naming why, as any status the game no longer knows;
// the preview is not refused for it.
func (s *PreviewTestSuite) TestAConditionHeldOrSeenIsNoStatus() {
	legacy := savedWithConditions(s.T(), s.rogueData(), legacyBlob(refs.Statuses.SneakAttack()))
	_, err := character.Load(s.ctx, legacy)
	s.Require().ErrorIs(err, character.ErrHoldsCondition, "a condition-holding actor never reaches the preview")
	s.ErrorContains(err, "sneak_attack")

	oldSighting := previewSeen{informGoblin1: {{StatusKey: encounter.StatusKey{StatusRef: "dnd5e:conditions:prone"}}}}
	out, err := s.tryInform(s.scene(everyoneSeesTheWholeMap{}, false, oldSighting), s.armed(), informGoblin1)
	s.Require().NoError(err, "a sighting the game cannot give is a row, not a refusal")
	held := out.StatusRowsHeldByTarget[informGoblin1]
	s.Require().Len(held, 1)
	s.Equal(generic.Depends, held[0].State)
	s.NotEmpty(held[0].Why)
}

// TestAProtectorNearLeavesTheModeUnsettled: helped gives the rogue advantage,
// so keen applies to the damage — until the fighter, seen beside the goblin,
// is seen holding protection. A protector's offer is the protector's choice,
// and whether it can raise a shield is not something the rogue knows, so the
// mode is not settled and keen depends on it. The protector's row is listed
// under the candidate, naming its holder.
func (s *PreviewTestSuite) TestAProtectorNearLeavesTheModeUnsettled() {
	actor := s.rogue(
		s.given("helped", "help-1", map[string]any{status.GiverHole: informFighter}),
		s.given("keen", "", nil),
	)
	alone := s.inform(s.scene(everyoneSeesTheWholeMap{}, true, previewSeen{informGoblin1: {}, informGoblin2: {}, informFighter: {}}),
		actor, informGoblin1)
	keen := s.rowOf(alone.StatusRowsByTarget[informGoblin1], "keen")
	s.Equal(generic.Applies, keen.State, keen.Why)
	s.Empty(alone.StatusRowsOthersByTarget[informGoblin1])

	guarded := s.inform(s.scene(everyoneSeesTheWholeMap{}, true, previewSeen{
		informGoblin1: {}, informGoblin2: {}, informFighter: {previewSeenStatus("fighting_style_protection", "")},
	}), actor, informGoblin1)
	keen = s.rowOf(guarded.StatusRowsByTarget[informGoblin1], "keen")
	s.Equal(generic.Depends, keen.State)
	s.Equal("Depends on whether the attack has advantage", keen.Why)
	protection := s.rowOf(guarded.StatusRowsOthersByTarget[informGoblin1], "fighting_style_protection")
	s.Equal(informFighter, protection.Who)
	s.Equal("Protection", protection.Title)

	unknown := s.inform(s.scene(everyoneSeesTheWholeMap{}, true, previewSeen{informGoblin1: {}, informGoblin2: {}}),
		actor, informGoblin1)
	s.Equal(generic.Depends, s.rowOf(unknown.StatusRowsByTarget[informGoblin1], "keen").State,
		"a sighted creature whose holdings are unknown may be a protector")
}

// TestABystandersRowsAreOnlyWhatHearsTheCandidateAttacked: the fighter,
// seen beside the goblin holding darkvision, a poison immunity, a piercing
// vulnerability and protection, lists under the candidate only
// protection's row for hearing another creature attacked. Every row its
// moment did not ask ([status.NotBearing]), protection's own other effects
// and the traits' alike, is not a bystander's. The candidate's own seen
// list is untouched. Catches: every status every bystander holds listed
// under each candidate.
func (s *PreviewTestSuite) TestABystandersRowsAreOnlyWhatHearsTheCandidateAttacked() {
	givenWith := func(id string, with map[string]any) encounter.SeenStatus {
		row := previewSeenStatus(id, "")
		key, err := status.GivenKey(with)
		s.Require().NoError(err)
		row.Given = key
		return row
	}
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, true, previewSeen{
		informGoblin1: {previewSeenStatus(status.DarkvisionID, "")},
		informGoblin2: {},
		informFighter: {
			previewSeenStatus(status.DarkvisionID, ""),
			givenWith("immunity", map[string]any{"type": "poison"}),
			givenWith("vulnerability", map[string]any{"type": "piercing"}),
			previewSeenStatus("fighting_style_protection", ""),
		},
	}), s.rogue(), informGoblin1)
	var others []string
	for _, row := range out.StatusRowsOthersByTarget[informGoblin1] {
		others = append(others, row.Who+"/"+row.Title+"/"+string(row.State))
	}
	s.Equal([]string{informFighter + "/Protection/" + string(generic.Depends)}, others)
	s.Equal(informGoblin1, s.rowOf(out.StatusRowsHeldByTarget[informGoblin1], status.DarkvisionID).Who,
		"the candidate's own list is untouched")
}

// TestASightingCarryingWhatWasGivenGivesItAgain: a sighting row carries
// what its status was given with ([encounter.SeenStatus] Given, as
// [status.GivenKey] writes it), and the preview gives the seen status again
// with that, under the row's source as its link. A seen vulnerability whose
// row says nothing depends (its damage type was filled at its giving); one
// whose row says piercing applies to the dagger, fire does not; a Given that
// does not read is a depending row saying it cannot be read here.
func (s *PreviewTestSuite) TestASightingCarryingWhatWasGivenGivesItAgain() {
	seeing := func(given string) *InformAttackOutput {
		row := previewSeenStatus("vulnerability", "")
		row.Given = given
		return s.inform(s.scene(everyoneSeesTheWholeMap{}, false, previewSeen{informGoblin1: {row}}), s.armed(), informGoblin1)
	}
	keyOf := func(with map[string]any) string {
		key, err := status.GivenKey(with)
		s.Require().NoError(err)
		return key
	}

	s.Equal(generic.Depends, s.rowOf(seeing("").StatusRowsHeldByTarget[informGoblin1], "vulnerability").State)

	row := s.rowOf(seeing(keyOf(map[string]any{"type": "piercing"})).StatusRowsHeldByTarget[informGoblin1], "vulnerability")
	s.Equal(generic.Applies, row.State, "the dagger pierces")
	s.Equal("double piercing damage", row.Does, "the row says the type it doubles")

	s.Equal(generic.DoesNotApply,
		s.rowOf(seeing(keyOf(map[string]any{"type": "fire"})).StatusRowsHeldByTarget[informGoblin1], "vulnerability").State)

	row = s.rowOf(seeing("not json").StatusRowsHeldByTarget[informGoblin1], "vulnerability")
	s.Equal(generic.Depends, row.State)
	s.Equal(status.WhyCannotRead("Damage Vulnerability", informGoblin1), row.Why, "in a player's words, never the refusal's text")
}

// TestASightingOfAStatusTheGameNoLongerHasIsShownAsNoLongerKnown: the
// goblin is seen holding a status the game has no entry for (a world
// status since taken off the list). The preview is not refused: the row
// depends, titled by its id, and says the status is no longer known.
func (s *PreviewTestSuite) TestASightingOfAStatusTheGameNoLongerHasIsShownAsNoLongerKnown() {
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false,
		previewSeen{informGoblin1: {previewSeenStatus("never_authored", "")}}), s.armed(), informGoblin1)
	row := s.rowOf(out.StatusRowsHeldByTarget[informGoblin1], "never_authored")
	s.Equal(generic.Depends, row.State)
	s.Equal(status.WhyNoLongerKnown("never_authored", informGoblin1), row.Why)
}

// TestEachUnreadSightingIsItsOwnRow: what cannot be read is the root's
// unread row ([status.UnreadRow]), its Takes not known. Two copies of one
// id seen under two links are two rows, and two seen with no link (given
// differently, neither readable) are told apart by where each was seen.
func (s *PreviewTestSuite) TestEachUnreadSightingIsItsOwnRow() {
	unreadable := func(given string) encounter.SeenStatus {
		row := previewSeenStatus("immunity", "")
		row.Given = given
		return row
	}
	seen := previewSeen{informGoblin1: {
		previewSeenStatus("never_authored", "cast-a"), previewSeenStatus("never_authored", "cast-b"),
		unreadable("not json"), unreadable("not json either"),
	}}
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, seen), s.armed(), informGoblin1)
	held := out.StatusRowsHeldByTarget[informGoblin1]
	s.ElementsMatch([]string{
		informGoblin1 + ":never_authored@cast-a:(unread)", informGoblin1 + ":never_authored@cast-b:(unread)",
		informGoblin1 + ":immunity#2:(unread)", informGoblin1 + ":immunity#3:(unread)",
	}, rowIDs(held))
	for _, row := range held {
		s.Equal(status.TakesUnknown, row.Takes, row.ID)
		s.Equal(generic.Depends, row.State, row.ID)
	}
}
