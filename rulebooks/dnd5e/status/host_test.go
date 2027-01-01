// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// HostSuite is the rulebook's readers for a host: Find, FreeReactions,
// StatusNames, LoadHeld and ReadSheet, over the rulebook and a small site.
type HostSuite struct {
	suite.Suite
	game *status.Game
}

func TestHostSuite(t *testing.T) { suite.Run(t, new(HostSuite)) }

// hostSite is the site's statuses the tests hold, written as Go values.
var hostSite = map[string]status.Status{
	"held": {Title: "Held", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "pinned", On: []effects.Subject{status.Can}, Do: []status.Do{status.Cannot{What: []effects.Value{status.CanMove}}}}}},
	"bound": {Title: "Bound", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "tied", On: []effects.Subject{status.Can}, Do: []status.Do{status.Cannot{What: []effects.Value{status.CanMove, status.CanAct}}}}}},
	"glowing": {Title: "Glowing", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "glow", On: []effects.Subject{status.Appearance}, Do: []status.Do{status.Show{Drawn: "glow"}}}}},
	"warmed-up": {Title: "Warmed up", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "quick", On: []effects.Subject{status.Initiative}, Do: []status.Do{status.Bonus{Amount: 1}}}}},
	"feasted": {Title: "Feasted", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "full", On: []effects.Subject{status.MaxHitPoints}, Do: []status.Do{status.Bonus{Amount: 2}}}}},
	"heavy-handed": {Title: "Heavy-handed", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "grip", On: []effects.Subject{status.Wield},
			When: []effects.When{{status.FacetWeaponKind: {status.Melee}}}, Do: []status.Do{status.Use{Ability: []effects.Value{status.Str}}}}}},
	"iron-fist": {Title: "Iron fist", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "fist", On: []effects.Subject{status.Wield},
			When: []effects.When{{status.FacetUnarmed: {status.Yes}}},
			Do:   []status.Do{status.Use{DiceAtLeastBy: &status.Steps{Number: status.NumberFeet, Dice: map[int]string{1: "1d6"}}}}}}},
}

func (s *HostSuite) SetupTest() {
	site := map[string]json.RawMessage{}
	for id, st := range hostSite {
		text, err := status.Encode(st)
		s.Require().NoError(err, id)
		site[id] = text
	}
	g, err := status.RulebookGame().WithShapes(site)
	s.Require().NoError(err)
	s.Require().Empty(g.Check())
	s.game = g
}

// holding is what a creature holding saved has, loaded.
func (s *HostSuite) holding(saved ...status.Data) status.Held {
	held, err := s.game.LoadHeld(saved)
	s.Require().NoError(err)
	return held
}

func (s *HostSuite) TestFindReturnsTheFirstWithThatID() {
	saved := []status.Data{{ID: "prone"}, {ID: "blessed", Link: "cast#1"}, {ID: "blessed", Link: "cast#2"}}
	found, ok := status.Find(saved, "blessed")
	s.True(ok)
	s.Equal(status.Data{ID: "blessed", Link: "cast#1"}, found, "the first, with its link")
}

func (s *HostSuite) TestFindMissesAnAbsentID() {
	found, ok := status.Find([]status.Data{{ID: "prone"}}, status.ConcentratingID)
	s.False(ok)
	s.Equal(status.Data{}, found)
	_, ok = status.Find(nil, "prone")
	s.False(ok)
}

func (s *HostSuite) TestFreeReactionsIsTheOpportunityAttack() {
	s.Equal([]status.Data{{ID: "opportunity_attack"}}, status.FreeReactions())
	held := s.holding(status.FreeReactions()...)
	s.Equal([]string{"opportunity_attack"}, heldNames(held), "it loads from the rulebook with nothing given")
}

func (s *HostSuite) TestStatusNamesAreTheRulebooksTitles() {
	names := status.StatusNames()
	s.Equal("Prone", names["prone"])
	s.Equal("Concentrating", names[status.ConcentratingID])
	for _, st := range status.Rulebook() {
		_, named := names[st.Name]
		s.Equal(!status.RulebookGame().Quiet(st.Name), named, "%s: every status a player is told of, and no other", st.Name)
	}
}

func (s *HostSuite) TestLoadHeldNamesTheBadID() {
	held, err := s.game.LoadHeld([]status.Data{{ID: "prone"}, {ID: "nonesuch"}})
	s.Require().NoError(err, "an id the game has no status for loads inert")
	s.Equal([]status.InertStatus{{ID: "nonesuch", Why: status.InertGone}}, status.Inert(held))
	_, err = s.game.LoadHeld([]status.Data{{ID: "commanded", With: map[string]any{"giver": "c1"}}})
	s.ErrorContains(err, `"commanded"`, "a giving the status cannot take is named too")
}

func (s *HostSuite) TestReadSheetCannotMoveNamesItsStatuses() {
	read, err := status.ReadSheet(s.holding(status.Data{ID: "held"}, status.Data{ID: "bound"}), status.SheetFacts{})
	s.Require().NoError(err)
	s.Equal(map[effects.Value][]string{
		status.CanMove:  {"held", "bound"},
		status.CanAct:   {"bound"},
		status.CanReact: {"bound"},
	}, read.Cannot, "notice and speak are not taken, so not named; acting takes reacting with it")
	empty, err := status.ReadSheet(nil, status.SheetFacts{})
	s.Require().NoError(err)
	s.Empty(empty.Cannot)
	s.Nil(empty.Compelled)
}

func (s *HostSuite) TestReadSheetSeenAndCompelled() {
	read, err := status.ReadSheet(s.holding(
		status.Data{ID: "glowing"},
		status.Data{ID: "commanded", With: map[string]any{"giver": "c1", "word": "flee", "direction": "away", "pace": "walk", "cornered": "stand", status.NumberTurnEnds: 1}},
	), status.SheetFacts{})
	s.Require().NoError(err)
	s.Equal(status.Seen{Drawn: []status.SeenDrawn{{Visual: "glow", Statuses: []string{"glowing"}}}}, read.Seen)
	s.Require().NotNil(read.Compelled)
	s.Equal(status.Compelled{Word: "flee", By: "c1", Direction: status.CompelAway, Pace: status.PaceWalk, Cornered: status.CorneredStand}, *read.Compelled)
	s.Equal("commanded", read.CompelledBy)
}

func (s *HostSuite) TestReadSheetInitiativeIsPerStatus() {
	read, err := status.ReadSheet(s.holding(status.Data{ID: "warmed-up"}, status.Data{ID: "prone"}), status.SheetFacts{})
	s.Require().NoError(err)
	s.Equal([]status.Sourced{{Status: "warmed-up", Title: "Warmed up", Amount: 1}}, read.Initiative)
	s.Empty(read.MaxHitPoints)
}

func (s *HostSuite) TestReadSheetMaxHitPoints() {
	read, err := status.ReadSheet(s.holding(status.Data{ID: "feasted"}), status.SheetFacts{})
	s.Require().NoError(err)
	s.Equal([]status.Sourced{{Status: "feasted", Title: "Feasted", Amount: 2}}, read.MaxHitPoints)
	s.Empty(read.Initiative)
}

// A game's check refuses an answer on a sheet number that waits on a fact
// the number is not asked with, so only a held list built outside a game
// can carry one; the read still fails closed on it.
func (s *HostSuite) TestReadSheetRefusesADependsAnswer() {
	picky := status.Status{Name: "picky", Title: "Picky", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "strong start", On: []effects.Subject{status.Initiative},
			When: []effects.When{{status.FacetAbility: {status.Str}}}, Do: []status.Do{status.Bonus{Amount: 1}}}}}
	held := append(s.holding(status.Data{ID: "warmed-up"}), picky)
	_, err := status.ReadSheet(held, status.SheetFacts{})
	s.EqualError(err, `status: "picky" cannot be read on the sheet: its "strong start" on initiative depends: ability is missing`)
}

// An ending whose When depends fails the read as an answer that depends
// does: a sheet question has no fact to give it, and it is never dropped.
// A game's check refuses an ending on a question ("a question that is
// never heard"), so only a held list built outside a game can carry one;
// the read still fails closed on it.
func (s *HostSuite) TestReadSheetRefusesAnEndingThatDepends() {
	fickle := status.Status{Name: "fickle", Title: "Fickle", Again: effects.Ignore,
		Ends: []effects.Ending{{Name: "loses heart", On: []effects.Subject{status.Initiative},
			When: []effects.When{{status.FacetAbility: {status.Str}}}}}}
	held := append(s.holding(status.Data{ID: "warmed-up"}), fickle)
	_, err := status.ReadSheet(held, status.SheetFacts{})
	s.EqualError(err, `status: "fickle" cannot be read on the sheet: its ending "loses heart" on initiative depends: ability is missing`)
}

// The armor class is the sheet's own, raised by a Base, plus every bonus:
// unarmored defense reads its modifier from the sheet's numbers, and
// defense asks whether armor is worn.
func (s *HostSuite) TestReadSheetArmorClass() {
	monk := s.holding(
		status.Data{ID: "unarmored_defense", With: map[string]any{"mod": "wis_mod", "with_shield": "no"}},
		status.Data{ID: "shield_of_faith"},
	)
	read, err := status.ReadSheet(monk, status.SheetFacts{Armored: status.SaysNo, Shield: status.SaysNo, Sheet: 13, Numbers: map[string]int{"wis_mod": 3}})
	s.Require().NoError(err)
	s.Equal(13+3+2, read.ArmorClass, "unarmored: dex AC plus wisdom, plus shield of faith")

	read, err = status.ReadSheet(monk, status.SheetFacts{Armored: status.SaysNo, Shield: status.SaysYes, Sheet: 15, Numbers: map[string]int{"wis_mod": 3}})
	s.Require().NoError(err)
	s.Equal(15+2, read.ArmorClass, "a shield in hand stops the monk's unarmored defense")

	fighter := s.holding(status.Data{ID: "fighting_style_defense"})
	read, err = status.ReadSheet(fighter, status.SheetFacts{Armored: status.SaysYes, Sheet: 16})
	s.Require().NoError(err)
	s.Equal(17, read.ArmorClass)
	read, err = status.ReadSheet(fighter, status.SheetFacts{Armored: status.SaysNo, Sheet: 12})
	s.Require().NoError(err)
	s.Equal(12, read.ArmorClass, "defense needs armor")

	_, err = status.ReadSheet(monk, status.SheetFacts{Armored: status.SaysNo, Shield: status.SaysNo, Sheet: 13})
	s.ErrorContains(err, "wis_mod", "a number the sheet does not carry is an error, not a zero")
}

// Martial Arts and Shillelagh on one club are two sources, each with its
// own Use, so the caller can tell them apart (UseOf would merge them).
func (s *HostSuite) TestReadWieldNamesEachStatusThatOffers() {
	held := s.holding(
		status.Data{ID: "martial_arts"},
		status.Data{ID: "shillelagh", With: map[string]any{"slot": "main_hand", "item": "club-1", "ability": "wis"}},
	)
	club := status.WieldFacts{Slot: "main_hand", Item: "club-1", MonkWeapon: true}
	got, err := status.ReadWield(held, club, map[string]int{"monk_level": 1})
	s.Require().NoError(err)
	s.Equal([]status.SourcedUse{
		{Status: "martial_arts", Title: "Martial Arts", Use: status.Use{Ability: []effects.Value{status.Dex}, DiceAtLeast: "1d4"}},
		{Status: "shillelagh", Title: "Shillelagh", Use: status.Use{Ability: []effects.Value{status.Wis}, Dice: "1d8", Magical: true}},
	}, got)

	_, err = status.UseOf(got)
	s.Require().ErrorIs(err, status.ErrUseConflict, "Dexterity against Wisdom is the player's pick (R22), and none was made")
	s.EqualError(err, "Martial Arts and Shillelagh both change how this weapon attacks; the choice is yours and none was made")

	got, err = status.ReadWield(held, status.WieldFacts{Slot: "main_hand", Unarmed: true}, map[string]int{"monk_level": 5})
	s.Require().NoError(err)
	s.Equal([]status.SourcedUse{
		{Status: "martial_arts", Title: "Martial Arts", Use: status.Use{Ability: []effects.Value{status.Dex}, DiceAtLeast: "1d6"}},
	}, got, "an unarmed strike: no item, so shillelagh does not apply; the die from the numbers")

	got, err = status.ReadWield(held, status.WieldFacts{Slot: "off_hand", Item: "dagger-1"}, nil)
	s.Require().NoError(err)
	s.Empty(got, "another weapon, not a monk weapon")
}

func (s *HostSuite) TestReadWieldRefusesADependsAnswer() {
	_, err := status.ReadWield(s.holding(status.Data{ID: "heavy-handed"}), status.WieldFacts{Slot: "main_hand", Item: "club-1"}, nil)
	s.EqualError(err, `status: "heavy-handed" cannot be read on the sheet: its "grip" on weapon depends: weapon_kind is missing`)
}

func (s *HostSuite) TestReadWieldNamesANumberItLacks() {
	_, err := status.ReadWield(s.holding(status.Data{ID: "martial_arts"}), status.WieldFacts{Unarmed: true}, nil)
	s.ErrorContains(err, `"martial_arts"`, "the die needs monk_level, which the numbers lack")
}

// A key of With is used when it fills a hole, sizes a resource or names a
// number an effect reads; giver and link are carried by every giving;
// anything else is refused, so a typo cannot hide.
func (s *HostSuite) TestGiveRefusesAKeyItHasNoUseFor() {
	_, err := s.game.Give(&status.GiveInput{ID: "prone", With: map[string]any{"save_dcc": 13}})
	s.EqualError(err, `prone: given "save_dcc", which the status has no hole, resource or number for`)

	_, err = s.game.Give(&status.GiveInput{ID: "prone", With: map[string]any{status.GiverHole: "c1", status.LinkHole: "cast#1"}})
	s.Require().NoError(err, "giver and link go on every giving")
	_, err = s.game.Give(&status.GiveInput{ID: "sanctuary", With: map[string]any{status.GiverHole: "c1", status.NumberCasterSaveDC: 13}})
	s.Require().NoError(err, "a number an effect reads")
	_, err = s.game.Give(&status.GiveInput{ID: "inspired", With: map[string]any{status.GiverHole: "bard-1", "die": "1d6"}})
	s.Require().NoError(err, "a hole")
}

// An at-least die stepped on a number reads that number as any step does:
// a number only the giving supplies is a key the giving may carry, and a
// giving without it is refused (rpg-project#2036).
func (s *HostSuite) TestAnAtLeastDieReadsItsNumberLikeAnyStep() {
	_, err := s.game.Give(&status.GiveInput{ID: "iron-fist", With: map[string]any{status.NumberFeet: 1}})
	s.Require().NoError(err, "the number the die steps on")

	_, err = s.game.Give(&status.GiveInput{ID: "iron-fist"})
	s.ErrorContains(err, `reads "feet", which only its giving supplies`)
}

func (s *HostSuite) TestViewShowsEachHeldStatus() {
	held := s.holding(
		status.Data{ID: "inspired", With: map[string]any{status.GiverHole: "bard-1", "die": "1d8"}},
		status.Data{ID: "warmed-up"},
	)
	rows := status.RulebookGame().View(held)
	s.Require().Len(rows, 2)
	s.Equal(status.RefOf("inspired"), rows[0].Ref)
	s.Equal("Bardic Inspiration", rows[0].Title)
	s.Contains(rows[0].Detail, "Bardic Inspiration die")
	s.Equal("bard-1", rows[0].Giver)
	s.Equal(map[string]int{"die": 1}, rows[0].Have)
	s.NotEmpty(rows[0].Does)
	s.Equal(status.StatusRow{Ref: status.RefOf("warmed-up"), Title: "Warmed up", Does: []string{"quick: " + status.SayDo(status.Bonus{Amount: 1})}}, rows[1])
	s.Empty(status.RulebookGame().View(nil))
}

func (s *HostSuite) TestRulebookSheetReadsOutOfPlay() {
	read, rows, err := status.RulebookSheet(
		[]status.Data{{ID: "fighting_style_defense"}, {ID: "prone"}},
		status.SheetFacts{Armored: status.SaysYes, Sheet: 16},
	)
	s.Require().NoError(err)
	s.Equal(17, read.ArmorClass)
	s.Equal([]string{"Defense", "Prone"}, []string{rows[0].Title, rows[1].Title})
}

func (s *HostSuite) TestRulebookSheetRefusesASiteStatus() {
	_, _, err := status.RulebookSheet([]status.Data{{ID: "prone"}, {ID: "warmed-up"}}, status.SheetFacts{})
	s.EqualError(err, `status: a held status is not the game's: held status 1 ("warmed-up") is not the rulebook's: only the game it was given in can read it`)
	s.ErrorIs(err, status.ErrNotInGame, "a caller tells unreadable from refused")
}

// Check's rule for an Apply's With is Give's: a number the target only
// reads (sanctuary's caster_save_dc, read by its DCFrom and filling no
// hole) may be passed, and a key the target has no use for may not.
func (s *HostSuite) TestApplyWithFollowsGivesRule() {
	g, err := status.RulebookGame().WithShapes(map[string]json.RawMessage{
		"warding-word": json.RawMessage(`{"again":"replace","effects":[{"name":"ward","on":["taken"],` +
			`"do":[{"kind":"apply","status":"sanctuary","to":"holder","with":{"caster_save_dc":13}}]}]}`),
		"bad-word": json.RawMessage(`{"again":"replace","effects":[{"name":"ward","on":["taken"],` +
			`"do":[{"kind":"apply","status":"sanctuary","to":"holder","with":{"caster_save_dc":13,"save_dcc":13}}]}]}`),
	})
	s.Require().NoError(err)
	var problems []string
	for _, e := range g.Check() {
		problems = append(problems, e.Error())
	}
	s.Equal([]string{
		`bad-word: effect 0 applies "sanctuary": given "save_dcc", which the status has no hole, resource or number for`,
	}, problems)
	_, err = g.Give(&status.GiveInput{ID: "sanctuary", With: map[string]any{status.GiverHole: "c1", status.NumberCasterSaveDC: 13, "save_dcc": 13}})
	s.EqualError(err, `sanctuary: given "save_dcc", which the status has no hole, resource or number for`, "the same words at Give")
}

// Has answers for a rulebook status, a site's, and neither, and the
// rulebook's game does not have the site's.
func (s *HostSuite) TestHasNamesWhatTheGameDefines() {
	s.True(s.game.Has(status.ConcentratingID))
	s.True(s.game.Has("heavy-handed"))
	s.True(status.RulebookGame().Has("blessed"))
	s.False(s.game.Has("no-such-status"))
	s.False(s.game.Has(""))
	g, err := status.RulebookGame().WithShapes(map[string]json.RawMessage{
		"warding-word": json.RawMessage(`{"again":"replace"}`),
	})
	s.Require().NoError(err)
	s.True(g.Has("warding-word"))
	s.False(status.RulebookGame().Has("warding-word"))
}
