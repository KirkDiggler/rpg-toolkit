// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// sheetLoads are the loads of a sheet from data that only sheet_load.go
// may call, by package and function.
var sheetLoads = map[string][]string{
	"character":     {"Load", "LoadFromData", "LoadFromDataWithRoller"},
	"monster":       {"Load", "LoadFromData"},
	"monstertraits": {"LoadMonster"},
}

// TestEverySheetIsLoadedThroughTheOneLoader: no file but sheet_load.go
// loads a sheet from data, so no load site can forget to give the sheet
// the call's game to read its statuses in.
func (s *ActivateStatusTestSuite) TestEverySheetIsLoadedThroughTheOneLoader() {
	files, err := filepath.Glob("*.go")
	s.Require().NoError(err)
	fset := token.NewFileSet()
	var around []string
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") || name == "sheet_load.go" {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		s.Require().NoError(err)
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			for _, fn := range sheetLoads[pkg.Name] {
				if sel.Sel.Name == fn {
					around = append(around, fset.Position(sel.Pos()).String()+" "+pkg.Name+"."+fn)
				}
			}
			return true
		})
	}
	s.Empty(around, "a sheet loaded around sheet_load.go reads its statuses without the call's game")
}

// inCombat is the barbarian at level 2 on her first turn, with every slot.
func (s *ActivateStatusTestSuite) inCombat() *character.Data {
	hero := s.fixtures.barbarian(2)
	hero.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
	}
	return hero
}

// loaded is the cast the call builds from cast over game, as Resolve
// attaches it.
func (s *ActivateStatusTestSuite) loaded(game *status.Game, cast ...Participant) *Participants {
	loaded, err := attachAll(s.ctx, newSurface(events.NewEventBus()), &attachAllInput{
		Participants: cast, Game: game, Roller: dice.NewRoller(),
	})
	s.Require().NoError(err)
	return loaded
}

// TestAnAsleepHerosDodgeIsRefusedAndSpendsNothing: Dodge from a hero the
// site's asleep holds is refused by her own sheet, which reads asleep in
// the call's game (a sheet without it reads the rulebook's statuses alone,
// and fails on a site's), and nothing is written back; awake, the same
// Dodge is taken.
func (s *ActivateStatusTestSuite) TestAnAsleepHerosDodgeIsRefusedAndSpendsNothing() {
	s.withAsleep()
	out, err := s.activate(refs.CombatAbilities.Dodge(), "", dice.NewRoller(), s.scene(s.inCombat(), status.Data{ID: "asleep"})...)
	s.Require().ErrorIs(err, ErrActivationRefused, "her sheet, reading asleep in the call's game, refuses")
	s.ErrorContains(err, "Asleep")
	s.Nil(out, "nothing is spent or written back")

	out, err = s.activate(refs.CombatAbilities.Dodge(), "", dice.NewRoller(), s.scene(s.inCombat())...)
	s.Require().NoError(err, "awake, she dodges")
	s.Contains(s.holds(out, heroID), "dodging")
}

// TestAnAsleepHerosAbilityRowsAreUnusable: the sheet the call loads reads
// the site's asleep in the call's game, so its ability rows say it cannot
// use Dodge; awake, it can.
func (s *ActivateStatusTestSuite) TestAnAsleepHerosAbilityRowsAreUnusable() {
	s.withAsleep()
	dodge := func(hero *character.Character) character.AvailableAbility {
		for _, row := range hero.AvailableAbilities() {
			if row.Ref != nil && row.Ref.ID == refs.CombatAbilities.Dodge().ID {
				return row
			}
		}
		s.FailNow("no Dodge row")
		return character.AvailableAbility{}
	}
	asleep, _ := s.loaded(s.scenes.game, s.scene(s.inCombat(), status.Data{ID: "asleep"})...).Character(heroID)
	s.False(dodge(asleep).CanUse, "asleep, she cannot use Dodge")
	s.Contains(dodge(asleep).Reason, "Asleep", "and the row says why, naming the site's status")
	awake, _ := s.loaded(s.scenes.game, s.scene(s.inCombat())...).Character(heroID)
	s.True(dodge(awake).CanUse, "awake, she can")
}

// TestASiteStatusRaisingMaximumHitPointsIsReadEverywhere: Feasted, a
// site's status, raises the hero's maximum by five. Each read of the
// maximum the package makes off a sheet it loaded sees it: the facts a
// status is told ([sheetHitPoints]), the injured test of a contest
// ([saverIsInjured]), and the projection of her sheet.
func (s *ActivateStatusTestSuite) TestASiteStatusRaisingMaximumHitPointsIsReadEverywhere() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	compiled, err := status.CompileStatus(&status.CompileInput{ID: "feasted",
		Status: json.RawMessage(`{"name":"Feasted","changes":[{"max_hit_points":5}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`)})
	s.Require().NoError(err)
	for id, raw := range compiled.Site {
		site[id] = raw
	}
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
	s.Require().NoError(err)

	plain := s.loaded(game, s.scene(s.inCombat())...)
	_, base, ok := sheetHitPoints(plain, heroID)
	s.Require().True(ok)

	hero := s.inCombat()
	hero.HitPoints = base
	cast := s.loaded(game, s.scene(hero, status.Data{ID: "feasted"})...)
	hp, maximum, ok := sheetHitPoints(cast, heroID)
	s.Require().True(ok)
	s.Equal(base+5, maximum, "the facts a status is told")
	s.Equal(base, hp)
	injured, err := saverIsInjured(cast, heroID)
	s.Require().NoError(err)
	s.True(injured, "at her old maximum she is five short of the new one")

	hero = s.inCombat()
	hero.Statuses = []status.Data{{ID: "feasted"}}
	projected, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Character: hero, Game: game})
	s.Require().NoError(err)
	s.Equal(base+5, projected.Sheet.MaxHitPoints, "the projection of her sheet")
}
