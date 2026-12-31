// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// WorldSuite holds a world's list of statuses (rpg-project#1932): handed
// in on every verb, never saved, each entry compiled the first time it is
// asked for. An id the rulebook does not have is the world's; one name is
// one status.
type WorldSuite struct {
	suite.Suite
}

func TestWorldSuite(t *testing.T) { suite.Run(t, new(WorldSuite)) }

const (
	worldFeasted = `{"name":"Feasted","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"stacks"}`
	worldSong    = `{"name":"Song","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"one_at_a_time":"music"}],"again":"refused"}`
	worldKept    = `{"name":"Prayer","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	worldBroken  = `{"name":"Broken","changes":[{"fly":1}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
)

// list is a world's list with the entries above.
func list() map[string]json.RawMessage {
	return map[string]json.RawMessage{
		"feasted": json.RawMessage(worldFeasted),
		"song":    json.RawMessage(worldSong),
		"prayer":  json.RawMessage(worldKept),
		"broken":  json.RawMessage(worldBroken),
	}
}

func (s *WorldSuite) game() *status.Game {
	g, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), World: list()})
	s.Require().NoError(err)
	return g
}

func (s *WorldSuite) TestAWorldStatusIsGivenSavedAndLoaded() {
	g := s.game()
	out, err := g.Give(&status.GiveInput{ID: "feasted"})
	s.Require().NoError(err)
	s.Equal("Feasted", out.Status.Title)
	s.Equal(effects.Stack, out.Status.Again, "a world entry says any of the four")
	data, err := status.ToData(out.Status)
	s.Require().NoError(err)
	held, err := s.game().LoadHeld([]status.Data{data})
	s.Require().NoError(err)
	s.Len(held, 1)
}

func (s *WorldSuite) TestAnEntryThatDoesNotCompileFailsOnlyItsOwnGiving() {
	g := s.game()
	s.True(g.Has("broken"), "it is on the list")
	_, err := g.Give(&status.GiveInput{ID: "broken"})
	s.Require().Error(err)
	s.Contains(err.Error(), `world status "broken"`)
	_, err = g.Give(&status.GiveInput{ID: "feasted"})
	s.NoError(err, "the rest of the list plays")
}

func (s *WorldSuite) TestAKeptEntryCarriesItsRecord() {
	g := s.game()
	record, ok := g.KeptRecordOf("prayer")
	s.True(ok)
	s.Equal("prayer-kept", record)
	_, err := g.Give(&status.GiveInput{ID: record, With: map[string]any{status.LinkHole: "l1", status.GiverHole: "kathy"}})
	s.NoError(err)
}

func (s *WorldSuite) TestAGroupIsFoundBeforeItsEntryIsAskedFor() {
	g := s.game()
	s.True(g.Has(status.GroupPrefix+"music"), "a saved group record loads in a later verb, before its status is given")
	s.True(g.Has("song"))
}

func (s *WorldSuite) TestARefusedEntryIsRefusedInWords() {
	words, refused, err := s.game().RefusesGiving([]status.Data{{ID: "song"}}, "song")
	s.Require().NoError(err)
	s.True(refused)
	s.Equal("already holding Song", words)
}

// The rulebook names a status a world entry also names (a release added
// it): the entry is left out, the game is built, and a held copy of the
// world's loads as the rulebook's when it fits and inert as a clash when
// it does not.
func (s *WorldSuite) TestARulebookNameTakenByARulebookStatusLoadsInertAsAClash() {
	saved := s.drunkSaved()
	drunk := status.Status{Name: "drunk", Title: "Drunk (rulebook)", Again: effects.Replace, Effects: []status.Effect{
		{On: []effects.Subject{status.Save}, Do: []status.Do{status.Mode{Toward: status.ModeDisadvantage}}}}}
	g, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), drunk),
		World: map[string]json.RawMessage{"drunk": json.RawMessage(worldDrunk), "feasted": json.RawMessage(worldFeasted)}})
	s.Require().NoError(err, "a release that takes a world's name stops no game")
	s.True(g.Has("feasted"), "the rest of the list plays")

	held, err := g.LoadHeld([]status.Data{{ID: "dodging"}, saved})
	s.Require().NoError(err, "the holder loads")
	s.Equal([]status.InertStatus{{ID: "drunk", Why: status.InertClash}}, status.Inert(held))
	s.Equal("the rulebook now has a status of this name", status.RulebookGame().View(held)[1].Detail)
	s.Equal("Drunk", held[1].Title, "the author's name it was given under, not the rulebook's")
	again, err := status.ToData(held[1])
	s.Require().NoError(err)
	s.Equal(saved, again, "saved unchanged")

	given, err := g.Give(&status.GiveInput{ID: "drunk"})
	s.Require().NoError(err)
	s.Equal("Drunk (rulebook)", given.Status.Title, "the name is the rulebook's")
	fits, err := g.LoadHeld([]status.Data{{ID: "drunk", Link: "l2"}})
	s.Require().NoError(err)
	s.Empty(status.Inert(fits), "a copy that fits the rulebook's is the rulebook's")

	_, err = status.RulebookGame().LoadHeld([]status.Data{saved})
	s.Require().NoError(err, "without the world's clashing entry, it is simply gone")
}

// A kept record whose entry is gone goes quiet like its receivers' copies:
// each loads inert, and nothing ends. The record's copy carries its own
// quietness ([status.TellingOf]); the receiver's, a status players are
// told of, carries none.
func (s *WorldSuite) TestAKeptRecordWhoseEntryIsGoneGoesQuiet() {
	g := s.game()
	record, ok := g.KeptRecordOf("prayer")
	s.Require().True(ok)
	kept, err := g.Give(&status.GiveInput{ID: record, With: map[string]any{status.LinkHole: "l1", status.GiverHole: "kathy"}})
	s.Require().NoError(err)
	prayer, err := g.Give(&status.GiveInput{ID: "prayer", With: map[string]any{status.LinkHole: "l1", status.GiverHole: "kathy"}})
	s.Require().NoError(err)
	keeper, err := status.ToData(kept.Status)
	s.Require().NoError(err)
	receiver, err := status.ToData(prayer.Status)
	s.Require().NoError(err)

	gone := status.RulebookGame()
	held, err := gone.LoadHeld([]status.Data{keeper})
	s.Require().NoError(err)
	s.Equal([]status.InertStatus{{ID: "prayer-kept", Why: status.InertGone, Told: status.ToldNever}}, status.Inert(held),
		"the record's copy carries that no player is told of it")
	held, err = gone.LoadHeld([]status.Data{receiver})
	s.Require().NoError(err)
	s.Equal([]status.InertStatus{{ID: "prayer", Why: status.InertGone}}, status.Inert(held))
	_, after, ended := held.Hear(effects.Event{Subject: status.LinkEnded, Facts: effects.Facts{status.FacetLink: "l1", status.FacetLeft: "0"}})
	s.Empty(ended, "nothing ends")
	s.Len(after, 1)
}

// worldDrunk is a world entry with an ending, so a gone status's marks can
// be seen kept.
const worldDrunk = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"ends_after_given":{"status":"coffee","rounds":4}}],"again":"refused"}`

// drunkSaved is drunk given from a game whose list has it, saved
// with a turn spent and a mark.
func (s *WorldSuite) drunkSaved() status.Data {
	g, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), World: map[string]json.RawMessage{"drunk": json.RawMessage(worldDrunk)}})
	s.Require().NoError(err)
	out, err := g.Give(&status.GiveInput{ID: "drunk", With: map[string]any{status.GiverHole: "bob"}})
	s.Require().NoError(err)
	data, err := status.ToData(out.Status)
	s.Require().NoError(err)
	data.Link = "l1"
	data.Marks = []string{"kept rest"}
	return data
}

// A held world status whose entry is gone from the list loads inert:
// missing is simply missing, and one creature's stale status never refuses
// the verbs that load her.
func (s *WorldSuite) TestAHeldStatusGoneFromTheListLoadsInert() {
	saved := s.drunkSaved()
	saved.Have = map[string]int{"uses": 2} // what an entry's pool had left, kept whatever it was
	empty := status.RulebookGame()
	held, err := empty.LoadHeld([]status.Data{{ID: "dodging"}, saved})
	s.Require().NoError(err, "the holder loads")
	s.Equal([]status.InertStatus{{ID: "drunk", Why: status.InertGone}}, status.Inert(held))
	_, inert := status.InertOf(held[0])
	s.False(inert)
	why, inert := status.InertOf(held[1])
	s.True(inert)
	s.Equal(status.InertGone, why)
	s.Equal("Drunk", held[1].Title, "titled by the name it was given under, never its id")
	s.Empty(held[1].Effects, "it answers nothing and hears nothing")
	s.Empty(held[1].Ends)

	read, err := status.ReadSheet(held, status.SheetFacts{})
	s.Require().NoError(err, "a reader over her statuses works")
	s.NotNil(read)
	rows := status.RulebookGame().View(held)
	s.Require().Len(rows, 2)
	s.Equal(status.InertGone, rows[1].Inert)
	s.Equal("gone from the world's list", rows[1].Detail)
	s.Empty(rows[1].Does)
	s.Empty(rows[0].Inert)

	again, err := status.ToData(held[1])
	s.Require().NoError(err)
	s.Equal(saved, again, "saved unchanged")

	_, err = empty.Give(&status.GiveInput{ID: "drunk"})
	s.True(errors.Is(err, status.ErrNotInGame), "never refreshed or stacked upon while gone")
	s.EqualError(err, `status: no status called "drunk" on the world's list`, "a giving's words, not a held status's")
}

// InertOf reads the reason from a status's Detail; a status that plays
// (an effect, or an ending) is never inert, whatever its Detail says.
func (s *WorldSuite) TestAPlayingStatusWithAnInertDetailIsNotInert() {
	held, err := status.RulebookGame().LoadHeld([]status.Data{s.drunkSaved()})
	s.Require().NoError(err)
	words := held[0].Detail
	s.Require().NotEmpty(words, "the inert load writes its reason as the Detail")

	withEffect := given(s.T(), status.RulebookGame(), "dodging", nil)
	withEffect.Detail = words
	s.Require().NotEmpty(withEffect.Effects)
	_, inert := status.InertOf(withEffect)
	s.False(inert, "a status with an effect plays")

	withEnd := withEffect
	withEnd.Effects = nil
	s.Require().NotEmpty(withEnd.Ends)
	_, inert = status.InertOf(withEnd)
	s.False(inert, "a status with an ending plays")
}

func (s *WorldSuite) TestTheEntryReturningRevivesIt() {
	saved := s.drunkSaved()
	inert, err := status.RulebookGame().LoadHeld([]status.Data{saved})
	s.Require().NoError(err)
	resaved, err := status.ToData(inert[0])
	s.Require().NoError(err)

	back, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), World: map[string]json.RawMessage{"drunk": json.RawMessage(worldDrunk)}})
	s.Require().NoError(err)
	held, err := back.LoadHeld([]status.Data{resaved})
	s.Require().NoError(err)
	s.Empty(status.Inert(held))
	s.Equal("Drunk", held[0].Title)
	s.NotEmpty(held[0].Effects)
	s.Equal("l1", held[0].Link)
	s.True(held[0].Marks["kept rest"], "its marks as they were")
}

// worldOf is a game whose world list holds drunk as words.
func (s *WorldSuite) worldOf(words string) *status.Game {
	g, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), World: map[string]json.RawMessage{"drunk": json.RawMessage(words)}})
	s.Require().NoError(err)
	return g
}

// A held world status whose entry was edited so that what it was saved
// with no longer fits loads inert and marked changed, apart from gone, in
// every way the load can refuse the saved data; its data is untouched, and
// an edit that fits again revives it.
func (s *WorldSuite) TestAHeldStatusItsEntryNoLongerFitsLoadsInertAsChanged() {
	saved := s.drunkSaved()
	keptDrunk := `{"name":"Drunk","kept_by":"giver","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	for name, tc := range map[string]struct {
		saved status.Data
		words string
	}{
		"a count for a resource it no longer declares": {func() status.Data { d := s.drunkSaved(); d.Have = map[string]int{"uses": 1}; return d }(), worldDrunk},
		"a key it no longer reads":                     {func() status.Data { d := s.drunkSaved(); d.With["dc"] = 13; return d }(), worldDrunk},
		"a hole it now has that was never filled":      {saved, keptDrunk},
		"a value of the wrong kind":                    {func() status.Data { d := s.drunkSaved(); d.With[status.FromHole] = 7; return d }(), worldDrunk},
	} {
		s.Run(name, func() {
			held, err := s.worldOf(tc.words).LoadHeld([]status.Data{{ID: "dodging"}, tc.saved})
			s.Require().NoError(err, "the holder loads")
			s.Equal([]status.InertStatus{{ID: "drunk", Why: status.InertChanged}}, status.Inert(held), "changed, not gone")
			s.Empty(held[1].Effects)
			rows := status.RulebookGame().View(held)
			s.Equal(status.InertChanged, rows[1].Inert)
			s.Equal("changed on the world's list since it was given: what it holds no longer fits", rows[1].Detail)
			again, err := status.ToData(held[1])
			s.Require().NoError(err)
			s.Equal(tc.saved, again, "saved unchanged")
		})
	}

	// An edit that fits again revives it.
	stale, err := s.worldOf(keptDrunk).LoadHeld([]status.Data{saved})
	s.Require().NoError(err)
	resaved, err := status.ToData(stale[0])
	s.Require().NoError(err)
	held, err := s.worldOf(worldDrunk).LoadHeld([]status.Data{resaved})
	s.Require().NoError(err)
	s.Empty(status.Inert(held))
	s.Equal("Drunk", held[0].Title)
}

// An entry on the list that does not compile loads its holder's status
// inert as broken; a giving of it is still refused, at the giving; an entry
// mended revives it.
func (s *WorldSuite) TestAnEntryThatDoesNotCompileLoadsInertAsBroken() {
	saved := s.drunkSaved()
	broken := s.worldOf(worldBroken)
	held, err := broken.LoadHeld([]status.Data{{ID: "dodging"}, saved})
	s.Require().NoError(err, "the holder loads")
	s.Equal([]status.InertStatus{{ID: "drunk", Why: status.InertBroken}}, status.Inert(held))
	rows := status.RulebookGame().View(held)
	s.Equal(status.InertBroken, rows[1].Inert)
	s.Equal("its entry on the world's list does not compile", rows[1].Detail)
	s.Equal("Drunk", held[1].Title, "the name it was given under: a broken entry's cannot be read")
	again, err := status.ToData(held[1])
	s.Require().NoError(err)
	s.Equal(saved, again, "saved unchanged")

	_, err = broken.Give(&status.GiveInput{ID: "drunk"})
	s.Require().Error(err, "a giving of it is refused at the giving")
	s.Contains(err.Error(), `world status "drunk"`)

	mended, err := s.worldOf(worldDrunk).LoadHeld([]status.Data{again})
	s.Require().NoError(err)
	s.Empty(status.Inert(mended))
}

// A rulebook status that does not fit what was saved is refused as before.
func (s *WorldSuite) TestARulebookStatusThatNoLongerFitsIsStillRefused() {
	_, err := status.RulebookGame().LoadHeld([]status.Data{{ID: "dodging", Have: map[string]int{"uses": 1}}})
	s.Require().Error(err)
}

// An id the game has no status for loads inert as gone, a rulebook typo
// included: quiet, not loud. Unknown is what keeps it loud: a host or a
// test asks it of what it holds.
func (s *WorldSuite) TestAnUnknownIDLoadsInertAndUnknownNamesIt() {
	g := s.game()
	saved := []status.Data{{ID: "dodging"}, {ID: "blesed"}, {ID: "feasted"}, {ID: "blesed", Link: "l2"}}
	held, err := g.LoadHeld(saved)
	s.Require().NoError(err)
	s.Equal([]status.InertStatus{{ID: "blesed", Why: status.InertGone}, {ID: "blesed", Why: status.InertGone}}, status.Inert(held))
	s.Equal([]string{"blesed"}, g.Unknown(saved), "the typo is named, once")
	s.Nil(g.Unknown(saved[:1]))
	s.Nil(g.Unknown([]status.Data{{ID: "prayer-kept"}, {ID: status.GroupPrefix + "music"}}), "a kept record and a group are the world's")
}

// The blocks a site writes are checked together, against the rulebook and
// the world's list, each refusal naming where it is written.
func (s *WorldSuite) TestCheckAuthored() {
	feasted := status.Authored{ID: "feasted", Status: json.RawMessage(worldFeasted), At: "lines/cook/0"}
	s.Empty(status.CheckAuthored(nil, []status.Authored{feasted}), "a site with no world")
	s.Empty(status.CheckAuthored(list(), []status.Authored{feasted}), "the same words the list has")
	spaced := status.Authored{ID: "feasted", At: "items/pie", Status: json.RawMessage(
		`{"again":"stacks", "name":"Feasted","maintenance":[{"ends_on":"rest"}],"changes":[{"advantage":"checks"}]}`)}
	s.Empty(status.CheckAuthored(nil, []status.Authored{feasted, spaced}), "the same words written twice are one entry")

	otherwise := status.Authored{ID: "feasted", At: "tables/dice/0", Status: json.RawMessage(worldDrunk)}
	s.Equal([]string{`status "feasted" is written two ways: at lines/cook/0 and at tables/dice/0`},
		messages(status.CheckAuthored(nil, []status.Authored{feasted, otherwise})))
	s.Equal([]string{`tables/dice/0: status "feasted" is written otherwise on the world's list`},
		messages(status.CheckAuthored(list(), []status.Authored{otherwise})))

	problems := messages(status.CheckAuthored(nil, []status.Authored{
		{ID: "dodging", Status: json.RawMessage(worldFeasted), At: "lines/a/0"},
		{ID: "song-kept", Status: json.RawMessage(worldFeasted), At: "lines/b/0"},
		{ID: "broken", Status: json.RawMessage(worldBroken), At: "lines/c/0"},
	}))
	s.Require().Len(problems, 3)
	s.Equal(`lines/a/0: status "dodging" has the name of a rulebook status`, problems[0])
	s.Contains(problems[1], `lines/b/0: status: world status "song-kept" has a name the rules reserve`)
	s.Contains(problems[2], `lines/c/0: world status "broken"`)
}

func (s *WorldSuite) TestCheckWorld() {
	s.Empty(status.CheckWorld(list(), "feasted"))
	s.Empty(status.CheckWorld(list(), "prayer"), "its kept record is checked beside it")
	s.NotEmpty(status.CheckWorld(list(), "broken"))
	s.NotEmpty(status.CheckWorld(list(), "none"))
	s.NotEmpty(status.CheckWorld(map[string]json.RawMessage{"dodging": json.RawMessage(worldFeasted)}, "dodging"),
		"a rulebook name is refused where it is written")
	s.NotEmpty(status.CheckWorld(map[string]json.RawMessage{"song-kept": json.RawMessage(worldFeasted)}, "song-kept"))
}

// staleWorld is a reading game and a holder's saved statuses beside her
// rulebook ones: one of each way a world status cannot play in it. gone
// is off the list; changed's entry now has a hole the saved copy never
// filled; broken's entry does not compile; clash's name the rulebook now
// has, written so the saved copy does not fit it.
func (s *WorldSuite) staleWorld() (*status.Game, []status.Data, []status.Data) {
	given := map[string]json.RawMessage{}
	for _, id := range []string{"gone", "changed", "broken", "clash"} {
		given[id] = json.RawMessage(worldDrunk)
	}
	from, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), World: given})
	s.Require().NoError(err)
	rulebook, err := from.LoadHeld([]status.Data{{ID: "dodging"}, {ID: "opportunity_attack"}})
	s.Require().NoError(err)
	var own []status.Data
	for _, st := range rulebook {
		d, err := status.ToData(st)
		s.Require().NoError(err)
		own = append(own, d)
	}
	stale := slices.Clone(own)
	for _, id := range []string{"gone", "changed", "broken", "clash"} {
		out, err := from.Give(&status.GiveInput{ID: id, With: map[string]any{status.GiverHole: "bob"}})
		s.Require().NoError(err)
		d, err := status.ToData(out.Status)
		s.Require().NoError(err)
		stale = append(stale, d)
	}
	clash := status.Status{Name: "clash", Title: "Clash", Again: effects.Replace, Effects: []status.Effect{
		{On: []effects.Subject{status.Save}, Do: []status.Do{status.Mode{Toward: status.ModeDisadvantage}}}}}
	keptDrunk := `{"name":"Drunk","kept_by":"giver","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	reading, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), clash), World: map[string]json.RawMessage{
		"changed": json.RawMessage(keptDrunk), "broken": json.RawMessage(worldBroken), "clash": json.RawMessage(worldDrunk),
	}})
	s.Require().NoError(err)
	return reading, own, stale
}

// Every root reader over a holder's statuses, in her game, reads a stale
// one as nothing: the same reading as without it, and no error.
func (s *WorldSuite) TestEveryReaderReadsAnInertStatusAsNothing() {
	g, own, stale := s.staleWorld()
	held, err := g.LoadHeld(stale)
	s.Require().NoError(err)
	s.Equal([]status.InertStatus{{ID: "gone", Why: status.InertGone}, {ID: "changed", Why: status.InertChanged},
		{ID: "broken", Why: status.InertBroken}, {ID: "clash", Why: status.InertClash}}, status.Inert(held))
	plain, err := g.LoadHeld(own)
	s.Require().NoError(err)

	for name, read := range map[string]func(saved []status.Data, held status.Held) (any, error){
		"limits": func(saved []status.Data, _ status.Held) (any, error) { return g.ReadLimits(saved, nil) },
		"sheet": func(_ []status.Data, held status.Held) (any, error) {
			return status.ReadSheet(held, status.SheetFacts{})
		},
		"wield": func(_ []status.Data, held status.Held) (any, error) {
			return status.ReadWield(held, status.WieldFacts{Slot: "main_hand", Item: "club-1"}, nil)
		},
		"veils": func(_ []status.Data, held status.Held) (any, error) {
			return status.ReadVeils(map[string]status.Held{"her": held}, map[string]status.Held{"fog": held})
		},
		"inert": func(_ []status.Data, held status.Held) (any, error) {
			return len(status.RulebookGame().View(held)), nil
		},
	} {
		s.Run(name, func() {
			got, err := read(stale, held)
			s.Require().NoError(err)
			want, err := read(own, plain)
			s.Require().NoError(err)
			if name == "inert" {
				s.Equal(want.(int)+4, got, "a row each, shown inert")
				return
			}
			s.Equal(want, got)
		})
	}
}

// Out of play no game is handed, so a saved status the rulebook does not
// have is not read as nothing: it fails closed, naming it.
func (s *WorldSuite) TestOutOfPlayAWorldStatusFailsClosed() {
	_, _, stale := s.staleWorld()
	_, err := status.RulebookLimits(stale, nil)
	s.ErrorIs(err, status.ErrNotInGame)
	s.ErrorContains(err, `"gone"`)
	_, _, err = status.RulebookSheet(stale, status.SheetFacts{})
	s.ErrorIs(err, status.ErrNotInGame)
}

// A clash is kept through WithShapes, either way round: the world handed
// first, or the shapes first and the world after.
func (s *WorldSuite) TestWithShapesKeepsTheClash() {
	saved := s.drunkSaved()
	drunk := status.Status{Name: "drunk", Title: "Drunk (rulebook)", Again: effects.Replace, Effects: []status.Effect{
		{On: []effects.Subject{status.Save}, Do: []status.Do{status.Mode{Toward: status.ModeDisadvantage}}}}}
	shapes := map[string]json.RawMessage{"tripwire": json.RawMessage(`{"again": "replace"}`)}
	world := map[string]json.RawMessage{"drunk": json.RawMessage(worldDrunk)}

	first, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), drunk), World: world})
	s.Require().NoError(err)
	worldFirst, err := first.WithShapes(shapes)
	s.Require().NoError(err)

	plain, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), drunk)})
	s.Require().NoError(err)
	shaped, err := plain.WithShapes(shapes)
	s.Require().NoError(err)
	shapesFirst, err := shaped.WithWorld(world)
	s.Require().NoError(err)

	for name, g := range map[string]*status.Game{"world first": worldFirst, "shapes first": shapesFirst} {
		s.Run(name, func() {
			s.True(g.Has("tripwire"))
			held, err := g.LoadHeld([]status.Data{saved})
			s.Require().NoError(err)
			s.Equal([]status.InertStatus{{ID: "drunk", Why: status.InertClash}}, status.Inert(held))
		})
	}
}

// An author's own words for a refused second giving (when_refused) are
// what RefusesGiving says, before its "already holding" fallback.
func (s *WorldSuite) TestAnAuthorsRefusalWordsAreTold() {
	feasted := `{"name":"Feasted","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"refused","when_refused":"already full"}`
	g, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{"feasted": json.RawMessage(feasted)})
	s.Require().NoError(err)
	words, refused, err := g.RefusesGiving([]status.Data{{ID: "feasted"}}, "feasted")
	s.Require().NoError(err)
	s.True(refused)
	s.Equal("already full", words)

	plain := s.game()
	words, _, err = plain.RefusesGiving([]status.Data{{ID: "song"}}, "song")
	s.Require().NoError(err)
	s.Equal("already holding Song", words, "with none, the fallback")
	words, _, err = status.RulebookGame().RefusesGiving([]status.Data{{ID: "raging"}}, "raging")
	s.Require().NoError(err)
	s.Equal("already raging", words, "the rulebook's own words, read the same way")

	said, err := status.Say(&status.SayInput{ID: "feasted", Status: json.RawMessage(feasted)})
	s.Require().NoError(err)
	s.Contains(said.Parts, status.SaidPart{Path: "when_refused", Text: "a refused second giving is told: already full"})
	s.True(strings.HasSuffix(said.Sentence, "A refused second giving is told: already full."), said.Sentence)
}

// when_refused is refused on a status whose second giving is not refused,
// when it is not text, and on a status that holds nothing.
func (s *WorldSuite) TestWhenRefusedIsRefusedWhereNothingIsRefused() {
	for name, tc := range map[string]struct{ doc, says string }{
		"again starts over": {`{"name":"F","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"starts over","when_refused":"already full"}`,
			`when_refused: only a status whose again is "refused" is refused a second giving; this one's is "starts over": remove when_refused`},
		"empty": {`{"name":"F","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"refused","when_refused":" "}`,
			"when_refused: must be non-empty text, the words a refused second giving is told in"},
		"holds nothing": {`{"name":"F","when_given":[{"heal":2}],"when_refused":"already full"}`,
			"when_refused: a status with no changes holds nothing, so no giving of it is refused: remove when_refused"},
	} {
		s.Run(name, func() {
			_, err := status.CompileStatus(&status.CompileInput{ID: "f", Status: json.RawMessage(tc.doc)})
			s.Require().Error(err)
			s.Contains(err.Error(), tc.says)
		})
	}
}

// An author writes blindness as cannot see: its holder still notices, and
// perceives only as far as it does without sight.
func (s *WorldSuite) TestAnAuthorWritesBlindness() {
	smoke := `{"name":"Smoke in the eyes","changes":[{"cannot":["see"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	g, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{"smoke": json.RawMessage(smoke)})
	s.Require().NoError(err)
	s.Require().Empty(status.CheckWorld(map[string]json.RawMessage{"smoke": json.RawMessage(smoke)}, "smoke"))
	held, err := g.LoadHeld([]status.Data{{ID: "smoke"}})
	s.Require().NoError(err)
	read, err := status.ReadSheet(held, status.SheetFacts{})
	s.Require().NoError(err)
	s.Equal(map[effects.Value][]string{status.CanSee: {"smoke"}}, read.Cannot)
	s.Equal(0, read.SightFeet(120), "no blindsight: nothing")
	s.Equal(12, read.PassivePerception(12), "it still notices")
	said, err := status.Say(&status.SayInput{ID: "smoke", Status: json.RawMessage(smoke)})
	s.Require().NoError(err)
	s.Contains(said.Sentence, "cannot see")
}

// Door: ToData. A world status saves the name it was shown under, the one
// word an inert load has no other source for; a rulebook status shown
// under the rulebook's own title saves none (the rulebook is code: its
// title goes only with its id).
func (s *WorldSuite) TestAWorldStatusSavesItsTitleARulebookOneDoesNot() {
	s.Equal("Drunk", s.drunkSaved().Title)
	dodging, err := status.RulebookGame().Give(&status.GiveInput{ID: "dodging"})
	s.Require().NoError(err)
	saved, err := status.ToData(dodging.Status)
	s.Require().NoError(err)
	s.Empty(saved.Title, "the rulebook's own title is not saved")
	raw, err := json.Marshal(saved)
	s.Require().NoError(err)
	s.NotContains(string(raw), `"title"`)
}

// Door: Load, changed. An entry on the list that compiles but no longer
// fits is read live for its name: the author's name now, not the one saved.
func (s *WorldSuite) TestAnInertChangedStatusIsTitledLive() {
	saved := s.drunkSaved()
	saved.Title = "Tipsy"
	saved.With["dc"] = 13
	held, err := s.worldOf(worldDrunk).LoadHeld([]status.Data{saved})
	s.Require().NoError(err)
	s.Equal([]status.InertStatus{{ID: "drunk", Why: status.InertChanged}}, status.Inert(held))
	s.Equal("Drunk", held[0].Title, "read live, the entry is there to read")
}

// Door: Load, a save written before titles were kept. The id is all there
// is, so the copy is titled by its id and a player is shown it in words
// ([status.TitleOf]); nothing migrates.
func (s *WorldSuite) TestAnOldSaveWithNoTitleIsTitledByItsID() {
	saved := s.drunkSaved()
	saved.Title = ""
	held, err := status.RulebookGame().LoadHeld([]status.Data{saved})
	s.Require().NoError(err)
	s.Equal([]status.InertStatus{{ID: "drunk", Why: status.InertGone}}, status.Inert(held))
	s.Equal("drunk", held[0].Title)
	s.Equal("Drunk", status.TitleOf(held, "drunk"), "a player is shown words, never the id")
	again, err := status.ToData(held[0])
	s.Require().NoError(err)
	s.Equal(saved, again, "saved unchanged: no title is invented")
}

// An inert copy of a rulebook id — a world entry the rulebook now names,
// saved under the world's title, which is the rulebook's own title too —
// keeps that title through every save. The rulebook's title is omitted only
// for a copy the rulebook plays: an inert copy is read only by its saved
// title, so omitting it once would show it as its id from then on.
func (s *WorldSuite) TestAnInertCopyTitledAsTheRulebookKeepsItsTitle() {
	g, err := status.NewGame(&status.GameInput{World: map[string]json.RawMessage{
		"dodging": json.RawMessage(`{"name":"Dodging","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`)}})
	s.Require().NoError(err)
	saved := status.Data{ID: "dodging", Title: "Dodging", With: map[string]any{"x": 1}}

	for range 2 {
		held, err := g.LoadHeld([]status.Data{saved})
		s.Require().NoError(err)
		s.Require().Len(status.Inert(held), 1, "control: the copy does not fit the rulebook's dodging")
		s.Equal("Dodging", held[0].Title)
		saved, err = status.ToData(held[0])
		s.Require().NoError(err)
		s.Equal("Dodging", saved.Title, "the saved name is kept")
	}
}
