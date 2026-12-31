// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// speedSheet is a human of class at level (every level in that class),
// holding saved: a 30-foot walker before any status.
func speedSheet(class classes.Class, level int, saved ...status.Data) *character.Data {
	levels := make([]character.LevelEntry, 0, level)
	for l := 1; l <= level; l++ {
		levels = append(levels, character.LevelEntry{Level: l, ClassID: class, HitPointGain: 8, HitPointMethod: character.HitPointMethodMax})
	}
	return &character.Data{
		ID: heroID, PlayerID: "player-1", Name: "Mira", Level: level,
		ClassID: class, RaceID: races.Human, Levels: levels,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 12, abilities.DEX: 16, abilities.CON: 14,
			abilities.INT: 10, abilities.WIS: 14, abilities.CHA: 8,
		},
		HitPoints: 8 * level, MaxHitPoints: 8 * level, ProficiencyBonus: 2,
		Statuses: saved,
	}
}

// speedRow is one holder and the speed its statuses give it.
type speedRow struct {
	name  string
	sheet func() *character.Data
	feet  int
}

// speedRows are the rests-on's door table (rpg-project#2072): the race's
// 30, exhaustion halving it and taking it to 0, a level-2 monk's Unarmored
// Movement unarmored and not in armor, and both together, added before
// halved.
func speedRows() []speedRow {
	unarmoredMovement := status.Data{ID: "unarmored_movement"}
	return []speedRow{
		{"a fighter with no status walks the race's 30", func() *character.Data { return speedSheet(classes.Fighter, 1) }, 30},
		{"exhaustion 2 halves it", func() *character.Data { return speedSheet(classes.Fighter, 1, exhaustedAt(2, "")) }, 15},
		{"exhaustion 5 takes it to 0", func() *character.Data { return speedSheet(classes.Fighter, 1, exhaustedAt(5, "")) }, 0},
		{"a monk 2 unarmored walks 40", func() *character.Data { return speedSheet(classes.Monk, 2, unarmoredMovement) }, 40},
		{"a monk 2 in armor walks 30", func() *character.Data {
			return armorWearing(speedSheet(classes.Monk, 2, unarmoredMovement), armor.Leather)
		}, 30},
		{"a monk 2 unarmored, exhaustion 2: added, then halved", func() *character.Data {
			return speedSheet(classes.Monk, 2, unarmoredMovement, exhaustedAt(2, ""))
		}, 20},
	}
}

// Door: Boundary, a turn start in a fight. The hero's economy refreshes for
// her turn with the movement her statuses give her, not the race's.
func (s *BoundaryTestSuite) TestATurnStartBanksTheSpeedTheStatusesGive() {
	for _, row := range speedRows() {
		s.Run(row.name, func() {
			machine, err := NewBoundary(&BoundaryInput{
				Crossed:     []encounter.Boundary{{Kind: encounter.TurnStarted, Subject: encounter.MemberID(heroID), Round: 2}},
				CombatTurns: map[string]int{heroID: 2},
			})
			s.Require().NoError(err)
			out, err := Resolve(s.ctx, &Input{Game: rulebookGame(), World: s.world(),
				Participants: []Participant{{Character: withEconomy(row.sheet())}}, Machine: machine,
				Capabilities: s.capabilities()})
			s.Require().NoError(err)
			s.Require().Len(out.DirtyCharacters, 1)
			s.Equal(2, out.DirtyCharacters[0].ActionEconomy.TurnNumber)
			s.Equal(row.feet, out.DirtyCharacters[0].ActionEconomy.MovementRemaining)
		})
	}
}

// Door: Boundary, a fight's entrant. A hero with no economy yet, seeded
// into the fight, starts the turn before her first with the movement her
// statuses give her. The crossing is not her turn start, so nothing
// refreshes it after.
func (s *BoundaryTestSuite) TestAnEntrantStartsWithTheSpeedTheStatusesGive() {
	for _, row := range speedRows() {
		s.Run(row.name, func() {
			machine, err := NewBoundary(&BoundaryInput{
				Crossed:     []encounter.Boundary{{Kind: encounter.TurnEnded, Subject: encounter.MemberID(heroID), Round: 1}},
				CombatTurns: map[string]int{heroID: 2},
			})
			s.Require().NoError(err)
			out, err := Resolve(s.ctx, &Input{Game: rulebookGame(), World: s.world(),
				Participants: []Participant{{Character: row.sheet()}}, Machine: machine,
				Capabilities: s.capabilities()})
			s.Require().NoError(err)
			s.Require().Len(out.DirtyCharacters, 1)
			economy := out.DirtyCharacters[0].ActionEconomy
			s.Require().NotNil(economy)
			s.Equal(1, economy.TurnNumber, "the turn before her first")
			s.Equal(row.feet, economy.MovementRemaining)
		})
	}
}

// Door: ProjectCharacter. The sheet's speed is the speed the statuses give,
// with its breakdown: the race's 30 first, then each status's part, and
// the parts come to the total.
func (s *ProjectionTestSuite) TestTheSheetsSpeedIsWhatTheStatusesGive() {
	for _, row := range speedRows() {
		s.Run(row.name, func() {
			out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(), Character: row.sheet()})
			s.Require().NoError(err)
			s.Equal(row.feet, out.Sheet.Speed.Feet)
			s.Require().NotEmpty(out.Sheet.Speed.Parts)
			s.Equal(status.SpeedPart{Title: status.SheetSpeedTitle, Add: 30}, out.Sheet.Speed.Parts[0], "the race's own speed first")
		})
	}

	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(),
		Character: speedSheet(classes.Monk, 2, status.Data{ID: "unarmored_movement"}, exhaustedAt(2, ""))})
	s.Require().NoError(err)
	s.Equal([]status.SpeedPart{
		{Title: status.SheetSpeedTitle, Add: 30},
		{Status: "unarmored_movement", Title: "Unarmored Movement", Add: 10},
		{Status: "exhaustion", Title: "Exhaustion", Num: 1, Den: 2},
	}, out.Sheet.Speed.Parts, "the race's 30, Unarmored Movement's 10 added, then halved")
}

// Door: Boundary and ProjectCharacter, failing closed. A fighter holding
// Unarmored Movement has no monk level for its feet. No giving lands it on
// her now ([CastStatusTestSuite.TestAStatusItsHolderCannotAnswerIsRefusedWhenGiven]),
// but a sheet saved holding it before is loaded as it was saved, and her
// speed cannot be read: the turn start and the entrant's seeding fail and bank nothing,
// and the projection refuses the sheet, rather than any of them banking or
// showing the race's 30.
func (s *BoundaryTestSuite) TestASpeedThatCannotBeReadBanksNothing() {
	unread := func() *character.Data {
		return speedSheet(classes.Fighter, 1, status.Data{ID: "unarmored_movement"})
	}
	for name, in := range map[string]*BoundaryInput{
		"a turn start": {
			Crossed:     []encounter.Boundary{{Kind: encounter.TurnStarted, Subject: encounter.MemberID(heroID), Round: 2}},
			CombatTurns: map[string]int{heroID: 2},
		},
		"an entrant": {
			Crossed:     []encounter.Boundary{{Kind: encounter.TurnEnded, Subject: encounter.MemberID(heroID), Round: 1}},
			CombatTurns: map[string]int{heroID: 2},
		},
	} {
		s.Run(name, func() {
			sheet := unread()
			if name == "a turn start" {
				sheet = withEconomy(sheet)
			}
			machine, err := NewBoundary(in)
			s.Require().NoError(err)
			out, err := Resolve(s.ctx, &Input{Game: rulebookGame(), World: s.world(),
				Participants: []Participant{{Character: sheet}}, Machine: machine,
				Capabilities: s.capabilities()})
			s.Require().ErrorIs(err, ErrBadStep)
			s.ErrorContains(err, "Unarmored Movement cannot be used")
			s.Nil(out)
		})
	}

	_, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(), Character: unread()})
	s.Require().ErrorIs(err, ErrBadStep)
	s.ErrorContains(err, "Unarmored Movement cannot be used")
}

// giveTo is GiveStatus of id to the hero from the ally, the hero being
// hero; the ally and the cleric stand beside her.
func (s *CastStatusTestSuite) giveTo(hero *character.Data, id string) (*GiveStatusOutput, error) {
	hero.ID = heroID
	cast := []Participant{{Character: hero}, s.scenes.member(allyID), caster(s.scenes.member(courierClericID, status.Data{ID: "marker"}))}
	return GiveStatus(s.ctx, &GiveStatusInput{
		Member: heroID, StatusID: id, ApplicationID: "gift", SourceID: allyID, Source: cookRef(),
		Interaction: &Input{
			World: s.scenes.world(), Participants: cast, Game: s.scenes.game,
			Capabilities: encounter.Capabilities{
				Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
				Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
				Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
			},
		},
	})
}

// Door: GiveStatus, the courier's one landing (courier.takeStatus). A
// level-1 barbarian given Unarmored Movement has no monk level for its
// feet: before, it was taken, and every turn start of hers failed the
// whole boundary. Now the giving is refused, naming her, the status and the
// number, and her sheet is left as it was. A level-2 monk is given it.
func (s *CastStatusTestSuite) TestAStatusItsHolderCannotAnswerIsRefusedWhenGiven() {
	out, err := s.giveTo(s.scenes.scenes.barbarian(), "unarmored_movement")
	s.Require().ErrorIs(err, ErrGivingRefused)
	s.Require().ErrorIs(err, status.ErrCannotHold)
	s.ErrorContains(err, `Grog cannot hold Unarmored Movement: status: its holder cannot answer it: unarmored_movement's "unarmored" on "speed"`)
	s.ErrorContains(err, "monk_level")
	s.Nil(out)

	out, err = s.giveTo(speedSheet(classes.Monk, 2), "unarmored_movement")
	s.Require().NoError(err)
	_, held := status.Find(statusesOf(out.Resolved, heroID), "unarmored_movement")
	s.True(held, "the monk holds it")
}
