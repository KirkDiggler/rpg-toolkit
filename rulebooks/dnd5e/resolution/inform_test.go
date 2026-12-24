// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	informRogue   = "rogue"
	informFighter = "fighter"
	informGoblin1 = "goblin-1"
	informGoblin2 = "goblin-2"
	informGoblins = "goblins"
)

// informSite is the site the preview is tested with, beside the rulebook.
//
//	watchful   disadvantage on attacks against a holder that can see the attacker
//	fireproof  takes no fire damage
const informSite = `{
  "watchful": {"title": "Watchful", "again": "replace", "effects": [
    {"on": ["attacked"], "when": [{"seen": ["yes"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]}]},
  "fireproof": {"title": "Fireproof", "again": "replace", "effects": [
    {"on": ["damaged"], "when": [{"type": ["fire"]}], "do": [{"kind": "immunity"}]}]}
}`

// InformAttackTestSuite holds the preview of an attack (courier plan R11,
// design F, law 14): every status in the actor's view asked, never heard,
// from the actor's observed context and its own sheet alone, once with no
// target and once per candidate. It is the plan's PreviewSuite.
type InformAttackTestSuite struct {
	suite.Suite
	ctx  context.Context
	game *status.Game
}

func TestInformAttackTestSuite(t *testing.T) {
	suite.Run(t, new(InformAttackTestSuite))
}

func (s *InformAttackTestSuite) SetupTest() {
	s.ctx = context.Background()
	var written map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(informSite), &written))
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: written})
	s.Require().NoError(err)
	s.game = game
}

// sightOf answers every member's sight range in cells, with an override per
// member; anybody not named sees the whole map.
type sightOf map[encounter.MemberID]int

func (m sightOf) Sight(members []encounter.MemberID) (map[encounter.MemberID]int, error) {
	out := make(map[encounter.MemberID]int, len(members))
	for _, id := range members {
		out[id] = unlimitedSight
		if cells, ok := m[id]; ok {
			out[id] = cells
		}
	}
	return out, nil
}

// informSeen is a conditions capability answering what each member holds by
// status id ([status.RefOf]), under the given link: a member it does not name
// has nothing to observe. It is read at each sight refresh, so a change to it
// is seen at the next and not before.
type informSeen map[encounter.MemberID][]encounter.ConditionKey

func (m informSeen) Conditions(members []encounter.MemberID) (map[encounter.MemberID]*encounter.ConditionSet, error) {
	out := make(map[encounter.MemberID]*encounter.ConditionSet, len(members))
	for _, id := range members {
		out[id] = nil
		if keys, ok := m[id]; ok {
			out[id] = &encounter.ConditionSet{Conditions: append([]encounter.ConditionKey{}, keys...)}
		}
	}
	return out, nil
}

// seenStatus is the key a sighting carries for status id under link.
func seenStatus(id, link string) encounter.ConditionKey {
	return encounter.ConditionKey{ConditionRef: status.RefOf(id).String(), SourceID: link}
}

// scene seats the rogue beside goblin one, the lone goblin two well away and,
// when withFighter, the fighter on goblin one's far side — adjacent to it and
// two cells from the rogue. The goblins are hostile to the party. seen is what
// the conditions capability reports.
func (s *InformAttackTestSuite) scene(sight encounter.Sight, withFighter bool, seen informSeen) *encounter.Encounter {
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
		seen = informSeen{}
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
			Equipment:     noHandsAreObserved{},
			Conditions:    seen,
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
func (s *InformAttackTestSuite) given(id, link string, with map[string]any) status.Data {
	out, err := s.game.Give(&status.GiveInput{ID: id, With: with})
	s.Require().NoError(err)
	st := out.Status
	st.Link = link
	data, err := status.ToData(st)
	s.Require().NoError(err)
	return data
}

// rogueData is a level-1 rogue's record, holding held.
func (s *InformAttackTestSuite) rogueData(held ...status.Data) *character.Data {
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
func (s *InformAttackTestSuite) rogue(held ...status.Data) *character.Character {
	sheet, err := character.Load(s.ctx, s.rogueData(held...))
	s.Require().NoError(err)
	return sheet
}

// armed is the rogue holding bless, the archery style and sneak attack.
func (s *InformAttackTestSuite) armed() *character.Character {
	return s.rogue(
		s.given("blessed", "bless-1", nil),
		s.given("fighting_style_archery", "", nil),
		s.given("sneak_attack", "", nil),
	)
}

// inform asks for actor's dagger rows over the scene's observed context.
func (s *InformAttackTestSuite) inform(
	enc *encounter.Encounter, actor *character.Character, targets ...string,
) *InformAttackOutput {
	observed, err := enc.ObservedContext(&encounter.ViewInput{Member: informRogue})
	s.Require().NoError(err)
	out, err := InformAttack(&InformAttackInput{
		Observed: observed, Actor: actor, Attack: dagger().Attack, Targets: targets, Game: s.game,
	})
	s.Require().NoError(err)
	return out
}

// rowOf finds the first row of name in rows, failing the test without one.
func (s *InformAttackTestSuite) rowOf(rows []status.Row, name string) status.Row {
	for _, row := range rows {
		if row.Status == name {
			return row
		}
	}
	s.FailNow("no row", "no %s row in %+v", name, rows)
	return status.Row{}
}

// rowsOf is every row of name in rows.
func rowsOf(rows []status.Row, name string) []status.Row {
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
func (s *InformAttackTestSuite) TestThePreviewEqualsTheFiring() {
	seen := informSeen{informGoblin1: {seenStatus("watchful", ""), seenStatus("prone", "")}}
	enc := s.scene(everyoneSeesTheWholeMap{}, false, seen)
	actor := s.armed()
	out := s.inform(enc, actor, informGoblin1)

	mine := out.ByTarget[informGoblin1]
	blessed := s.rowOf(mine, "blessed")
	s.Equal(generic.Applies, blessed.State)
	s.Equal("+1d4", blessed.Does)
	archery := s.rowOf(mine, "fighting_style_archery")
	s.Equal(generic.DoesNotApply, archery.State)
	s.NotEmpty(archery.Why)
	sneak := s.rowOf(mine, "sneak_attack")
	s.Equal(generic.Depends, sneak.State)
	s.Contains(sneak.Why, "missing")

	theirs := out.HeldByTarget[informGoblin1]
	watchful := s.rowOf(theirs, "watchful")
	s.Equal(generic.Depends, watchful.State)
	s.Equal("seen is missing", watchful.Why)
	prone := rowsOf(theirs, "prone")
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
	goblinHeld, known, refused, err := p.seenHolding(informGoblin1)
	s.Require().NoError(err)
	s.Require().True(known)
	s.Require().Empty(refused)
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
	for _, row := range status.Rows(informRogue, p.held, previewAsk(p.held, attack)) {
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
func (s *InformAttackTestSuite) TestAPreviewSpendsNothing() {
	actor := s.rogue(
		s.given("helped", "help-1", map[string]any{status.GiverHole: informFighter}),
		s.given("sneak_attack", "", nil),
	)
	before := actor.Statuses()
	enc := s.scene(everyoneSeesTheWholeMap{}, true, informSeen{informGoblin1: {}})

	first := s.inform(enc, actor, informGoblin1)
	second := s.inform(enc, actor, informGoblin1)

	s.Equal(first, second, "a preview changes nothing a second preview could see")
	helped := s.rowOf(first.ByTarget[informGoblin1], "helped")
	s.Equal(generic.Applies, helped.State)
	s.Equal("advantage", helped.Does)
	sneak := s.rowOf(first.ByTarget[informGoblin1], "sneak_attack")
	s.Equal(generic.Applies, sneak.State, "advantage settled from the rows, and the fighter beside: %s", sneak.Why)
	s.Equal(before, actor.Statuses(), "the sheet holds what it held")
}

// TestOnlySeenHoldingsAreAsked is K3, K4 and R16: what a candidate holds
// comes from the rogue's sightings and nothing else. Goblin two really holds
// prone, but the rogue cannot see that far; a sighting that observed nothing
// gives no rows; and a status goblin one takes after the sight pass is not
// asked until the next sight refresh sees it.
func (s *InformAttackTestSuite) TestOnlySeenHoldingsAreAsked() {
	seen := informSeen{
		informGoblin1: {seenStatus("prone", "")},
		informGoblin2: {seenStatus("prone", "")},
	}
	enc := s.scene(sightOf{informRogue: 3}, false, seen)
	out := s.inform(enc, s.armed(), informGoblin1, informGoblin2)
	s.NotEmpty(rowsOf(out.HeldByTarget[informGoblin1], "prone"))
	s.Contains(out.HeldByTarget, informGoblin2)
	s.Empty(out.HeldByTarget[informGoblin2], "an unsighted candidate gives no rows")

	unobserved := s.scene(everyoneSeesTheWholeMap{}, false, informSeen{})
	out = s.inform(unobserved, s.armed(), informGoblin1)
	s.Contains(out.HeldByTarget, informGoblin1)
	s.Empty(out.HeldByTarget[informGoblin1], "a sighting that observed nothing gives no rows")
	s.Equal(generic.Depends, s.rowOf(out.ByTarget[informGoblin1], "sneak_attack").State,
		"what an unobserved candidate holds is unknown, so the mode is too")

	seen[informGoblin1] = append(seen[informGoblin1], seenStatus("watchful", ""))
	before := s.inform(enc, s.armed(), informGoblin1)
	s.Empty(rowsOf(before.HeldByTarget[informGoblin1], "watchful"), "not yet seen")
	_, err := enc.Recheck(&encounter.RecheckInput{Members: []encounter.MemberID{informGoblin1}})
	s.Require().NoError(err)
	after := s.inform(enc, s.armed(), informGoblin1)
	s.NotEmpty(rowsOf(after.HeldByTarget[informGoblin1], "watchful"), "once seen, it is asked")
}

// TestRowsNameTheStatusAndItsTitle: a row says who holds the status, its id,
// the title a player is shown and what it does; with no target the rogue's
// own statuses answer the attack and its damage, and sneak attack, which
// reads the mode, depends.
func (s *InformAttackTestSuite) TestRowsNameTheStatusAndItsTitle() {
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, nil), s.armed())

	s.Equal(status.Row{
		Who: informRogue, Status: "blessed", Title: "Blessed", State: generic.Applies, Does: "+1d4",
	}, s.rowOf(out.Rows, "blessed"))
	sneak := s.rowOf(out.Rows, "sneak_attack")
	s.Equal("Sneak Attack", sneak.Title)
	s.Equal(generic.Depends, sneak.State)
	s.Empty(out.ByTarget)
	s.Empty(out.HeldByTarget)
}

// TestTheTargetsStatusesAreRowsUnderTheTarget: what a candidate was seen
// holding is listed under it, by its holder and title, and never among the
// rogue's own rows.
func (s *InformAttackTestSuite) TestTheTargetsStatusesAreRowsUnderTheTarget() {
	seen := informSeen{informGoblin1: {seenStatus("prone", "")}}
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, seen), s.armed(), informGoblin1)

	for _, row := range rowsOf(out.HeldByTarget[informGoblin1], "prone") {
		s.Equal(informGoblin1, row.Who)
		s.Equal("Prone", row.Title)
	}
	s.NotEmpty(rowsOf(out.HeldByTarget[informGoblin1], "prone"))
	for _, row := range append(out.Rows, out.ByTarget[informGoblin1]...) {
		s.Equal(informRogue, row.Who, "the rogue's rows are its own")
	}
	s.Empty(rowsOf(out.ByTarget[informGoblin1], "prone"))
}

// TestADefenceThatDoesNotApplyHasNoBonusRow: a defence against fire answers
// a dagger's piercing damage as not applying, for its reason, so nothing it
// does counts. A defence whose kind was set when it was given (immunity's
// damage type) cannot be told from a sighting, and depends, saying so.
func (s *InformAttackTestSuite) TestADefenceThatDoesNotApplyHasNoBonusRow() {
	seen := informSeen{informGoblin1: {seenStatus("fireproof", ""), seenStatus("immunity", "")}}
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, seen), s.armed(), informGoblin1)

	rows := rowsOf(out.HeldByTarget[informGoblin1], "fireproof")
	s.Require().NotEmpty(rows)
	for _, row := range rows {
		s.Equal(generic.DoesNotApply, row.State)
		s.Contains(row.Why, "piercing")
	}
	immunity := s.rowOf(out.HeldByTarget[informGoblin1], "immunity")
	s.Equal(generic.Depends, immunity.State)
	s.Contains(immunity.Why, "given")
}

// TestEveryRulebookStatusHasATitle replaces the old display catalogue: every
// rulebook status has a title of its own, and that is what its rows show.
func (s *InformAttackTestSuite) TestEveryRulebookStatusHasATitle() {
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
func (s *InformAttackTestSuite) TestSneakAttackAtRogueThreeReadsTheSheetsLevel() {
	data := s.rogueData(s.given("sneak_attack", "", nil))
	data.Level = 3
	data.Levels = syntheticLevels(classes.Rogue, 3, 9, 6)
	data.MaxHitPoints, data.HitPoints = 21, 21
	sheet, err := character.Load(s.ctx, data)
	s.Require().NoError(err)

	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, true, informSeen{informGoblin1: {}}), sheet, informGoblin1)
	sneak := s.rowOf(out.ByTarget[informGoblin1], "sneak_attack")
	s.Equal(generic.Applies, sneak.State, sneak.Why)
	s.Equal("+2d6", sneak.Does)
}

// TestUnseenAllyLeavesRowsUnchanged is K3 and K5: the fighter really is
// beside the goblin, but the rogue cannot see that far, so the answer is
// exactly the answer of the same scene with no fighter at all.
func (s *InformAttackTestSuite) TestUnseenAllyLeavesRowsUnchanged() {
	shortSighted := sightOf{informRogue: 1}
	seen := informSeen{informGoblin1: {}}

	unseen := s.inform(s.scene(shortSighted, true, seen), s.armed(), informGoblin1)
	absent := s.inform(s.scene(shortSighted, false, seen), s.armed(), informGoblin1)

	s.Equal(absent.ByTarget, unseen.ByTarget)
	s.Equal(generic.Depends, s.rowOf(unseen.ByTarget[informGoblin1], "sneak_attack").State)
}

// TestInformAttackInputCarriesNoTargetSheets is K4 by construction: the input
// has exactly the fields information may draw from, and none through which a
// target sheet or the cast could arrive.
func (s *InformAttackTestSuite) TestInformAttackInputCarriesNoTargetSheets() {
	kind := reflect.TypeOf(InformAttackInput{})
	fields := make([]string, 0, kind.NumField())
	for i := range kind.NumField() {
		fields = append(fields, kind.Field(i).Name)
	}

	// Game is the game's status definitions, never a sheet (courier plan R2).
	s.Equal([]string{"Observed", "Actor", "Attack", "Targets", "Game"}, fields)
	s.Equal(reflect.TypeOf([]string(nil)), kind.Field(3).Type, "targets are ids, never sheets")
}

// TestInformAttackRefusesWhatItCannotAnswerFrom: no observed context, an
// observed context that is somebody else's, a repeated target, statuses with
// no game, and either system's leftovers on the other's path (the one flip)
// are each an error rather than rows.
func (s *InformAttackTestSuite) TestInformAttackRefusesWhatItCannotAnswerFrom() {
	enc := s.scene(everyoneSeesTheWholeMap{}, true, nil)
	theirs, err := enc.ObservedContext(&encounter.ViewInput{Member: informFighter})
	s.Require().NoError(err)
	mine, err := enc.ObservedContext(&encounter.ViewInput{Member: informRogue})
	s.Require().NoError(err)

	_, err = InformAttack(nil)
	s.ErrorIs(err, ErrNilInput)
	_, err = InformAttack(&InformAttackInput{Actor: s.armed(), Attack: dagger().Attack, Game: s.game})
	s.ErrorIs(err, ErrNilInput)
	_, err = InformAttack(&InformAttackInput{Observed: theirs, Actor: s.armed(), Attack: dagger().Attack, Game: s.game})
	s.Error(err)
	_, err = InformAttack(&InformAttackInput{
		Observed: mine, Actor: s.armed(), Attack: dagger().Attack, Game: s.game,
		Targets: []string{informGoblin1, informGoblin1},
	})
	s.Error(err)
	_, err = InformAttack(&InformAttackInput{Observed: mine, Actor: s.armed(), Attack: dagger().Attack})
	s.ErrorIs(err, ErrNoGame)

	sneak, err := conditions.NewSneakAttackCondition(conditions.SneakAttackInput{MemberID: informRogue}).ToJSON()
	s.Require().NoError(err)
	legacy := s.rogueData()
	legacy.Conditions = []json.RawMessage{sneak}
	sheet, err := character.Load(s.ctx, legacy)
	s.Require().NoError(err)
	_, err = InformAttack(&InformAttackInput{Observed: mine, Actor: sheet, Attack: dagger().Attack, Game: s.game})
	s.ErrorIs(err, ErrLegacyHeld)

	oldSighting := s.scene(everyoneSeesTheWholeMap{}, false, informSeen{informGoblin1: {
		{ConditionRef: "dnd5e:conditions:prone"},
	}})
	observed, err := oldSighting.ObservedContext(&encounter.ViewInput{Member: informRogue})
	s.Require().NoError(err)
	_, err = InformAttack(&InformAttackInput{
		Observed: observed, Actor: s.armed(), Attack: dagger().Attack, Game: s.game, Targets: []string{informGoblin1},
	})
	s.ErrorIs(err, ErrLegacyHeld)
	s.True(strings.Contains(err.Error(), "dnd5e:conditions:prone"), err.Error())
}

// TestACreatureHoldingAStatusLoadsThere: the entry hands its Game to the
// load, so a status the actor's sheet holds is loaded and answers, and a
// saved status the game does not have fails the call naming it — proof the
// load ran rather than skipped.
func (s *InformAttackTestSuite) TestACreatureHoldingAStatusLoadsThere() {
	enc := s.scene(everyoneSeesTheWholeMap{}, false, nil)
	out := s.inform(enc, s.rogue(s.given("blessed", "bless-1", nil)))
	s.Equal(generic.Applies, s.rowOf(out.Rows, "blessed").State)

	observed, err := enc.ObservedContext(&encounter.ViewInput{Member: informRogue})
	s.Require().NoError(err)
	_, err = InformAttack(&InformAttackInput{
		Observed: observed, Actor: s.rogue(status.Data{ID: "nope"}), Attack: dagger().Attack, Game: s.game,
	})
	s.Require().Error(err)
	s.Contains(err.Error(), "nope")
}
