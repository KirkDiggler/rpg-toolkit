// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// EntriesGameTestSuite holds every exported entry that takes a Game to
// the interim rule ([callOnStatuses]): given the game, a statuses-only cast
// goes through; given the game and a status it does not know, the call is
// refused naming it ([ErrBadParticipant]), which only an entry that loads
// what is held can say; and given no game, that same unknown status is not
// even loaded: the call runs legacy and ignores it.
type EntriesGameTestSuite struct {
	courierScenes
	// saved is the status the hero holds.
	saved status.Data
}

func TestEntriesGameSuite(t *testing.T) {
	suite.Run(t, new(EntriesGameTestSuite))
}

// entryCall calls one entry over a hero holding s.saved, with game.
type entryCall func(s *EntriesGameTestSuite, game *status.Game) error

// held is the hero's sheet holding s.saved.
func (s *EntriesGameTestSuite) held() *character.Data {
	return s.member(heroID, s.saved).Character
}

// entries are the calls, by the name of the input each entry takes. An
// input with a Game field and no row here fails
// TestEveryEntryTakingAGameHasARow; the ones covered elsewhere say where.
var entries = map[string]entryCall{
	"DeathSaveInput": func(s *EntriesGameTestSuite, game *status.Game) error {
		hero := s.held()
		hero.HitPoints = 0
		hero.DeathSaveState = &saves.DeathSaveState{}
		hero.ActionEconomy = &character.ActionEconomyData{
			TurnNumber: 1, Granted: map[character.GrantedActionKey]int{character.GrantedDeathSaves: 1},
		}
		_, err := DeathSave(s.ctx, &DeathSaveInput{Character: hero, Roller: dice.NewRoller(), Game: game})
		return err
	},
	"EquipInput": func(s *EntriesGameTestSuite, game *status.Game) error {
		_, err := Equip(s.ctx, &EquipInput{Character: s.held(), Slot: character.SlotMainHand, Game: game})
		return err
	},
	"PreflightInput": func(s *EntriesGameTestSuite, game *status.Game) error {
		out, err := Preflight(s.ctx, &PreflightInput{Participants: []Participant{{Character: s.held()}}, Roller: refusingRoller{}, Game: game})
		if err != nil {
			return err
		}
		if len(out.Unreadable) > 0 {
			return out.Unreadable[0].Reason
		}
		return nil
	},
	"ParticipationInput": func(s *EntriesGameTestSuite, game *status.Game) error {
		_, err := Participation(s.ctx, &ParticipationInput{Participants: []Participant{{Character: s.held()}}, Game: game})
		return err
	},
	"DepartInput": func(s *EntriesGameTestSuite, game *status.Game) error {
		_, err := Depart(s.ctx, &DepartInput{Character: s.held(), Game: game})
		return err
	},
	"PayInput": func(s *EntriesGameTestSuite, game *status.Game) error {
		_, err := CanPay(s.ctx, &PayInput{Character: s.held(), Cost: coinCost(heroID, 1), Game: game})
		return err
	},
	"ProjectCharacterInput": func(s *EntriesGameTestSuite, game *status.Game) error {
		_, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Character: s.held(), Game: game})
		return err
	},
	"LongRestInput": func(s *EntriesGameTestSuite, game *status.Game) error {
		_, err := LongRest(s.ctx, &LongRestInput{Character: s.held(), Game: game})
		return err
	},
	"ShortRestInput": func(s *EntriesGameTestSuite, game *status.Game) error {
		_, err := ShortRest(s.ctx, &ShortRestInput{Character: s.held(), Roller: dice.NewRoller(), Game: game})
		return err
	},
	"CheckInput": func(s *EntriesGameTestSuite, game *status.Game) error {
		_, err := MakeCheck(s.ctx, &CheckInput{Character: s.held(), Approaches: []encounter.CheckApproach{route("perception", 10)}, Roller: dice.NewRoller(), Game: game})
		return err
	},
	"SaveRollInput": func(s *EntriesGameTestSuite, game *status.Game) error {
		_, err := RollSave(s.ctx, &SaveRollInput{Character: s.held(), Ability: abilities.WIS, Roller: dice.NewRoller(), Game: game})
		return err
	},
	"SkillRollInput": func(s *EntriesGameTestSuite, game *status.Game) error {
		_, err := RollSkill(s.ctx, &SkillRollInput{Character: s.held(), Skill: "perception", Roller: dice.NewRoller(), Game: game})
		return err
	},
	"Input": func(s *EntriesGameTestSuite, game *status.Game) error {
		saved := s.game
		defer func() { s.game = saved }()
		s.game = game
		_, err := s.resolve(&castShapedProbe{}, Participant{Character: s.held()})
		return err
	},
}

// readsHitPointsUnloaded are the rows whose legacy run (no game) reads the
// sheet's maximum hit points, which the root reads from its statuses over
// the rulebook alone when no game is set, failing closed on a status the
// rulebook does not have ([status.ErrNotInGame]): a long rest refills hit
// points to that maximum.
var readsHitPointsUnloaded = map[string]bool{"LongRestInput": true}

// coveredElsewhere are inputs with a Game whose loading is proved by their
// own tests, by name.
var coveredElsewhere = map[string]string{
	"attachAllInput":            "the attach every row above goes through",
	"preparedStabilization":     "StabilizationTargets' prepared form",
	"StabilizationTargetsInput": "unread: stabilization loads no statuses (game_inputs_test.go)",
	"HealingTargetsInput":       "Participation (a row), healing.go",
	"KnownCreatureTargetsInput": "Participation (a row), known_targets.go",
	"InformAttackInput":         "inform_statuses_test.go",
	"GiveStatusInput":           "Resolve (a row), give_status_test.go",
	"CheckResumeInput":          "attachChecker, as MakeCheck (a row)",
}

func (s *EntriesGameTestSuite) TestEveryEntryTakingAGameLoadsTheStatusesHeld() {
	names := make([]string, 0, len(entries))
	for name := range entries {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		call := entries[name]
		s.Run(name, func() {
			s.saved = status.Data{ID: "bystander"}
			s.Require().NoError(call(s, s.game), "with the game the held status loads")
			s.saved = status.Data{ID: "nobody_wrote_this"}
			if legacy := call(s, nil); readsHitPointsUnloaded[name] {
				s.Require().ErrorIs(legacy, status.ErrNotInGame,
					"no game: the sheet reads its maximum hit points over the rulebook alone, which fails closed on a site's status")
			} else {
				s.Require().NoError(legacy, "no game runs legacy and ignores statuses: not even loaded")
			}
			if unknown := call(s, s.game); readsHitPointsUnloaded[name] {
				// ROOT FINDING (f1cf0c81): the load is inert, but the sheet's
				// limits ([status.Game.ReadLimits], its maximum hit points)
				// still refuse a held id the game does not have, so a long
				// rest by a creature holding a gone world status fails.
				s.Require().ErrorIs(unknown, status.ErrNotInGame,
					"the root's limits read refuses an id the game does not have, though its load is inert")
			} else {
				s.Require().NoError(unknown, "with the game an id nobody has loads inert, never refusing its holder")
			}
			s.saved = misfitBlessed
			err := call(s, s.game)
			s.Require().ErrorIs(err, ErrBadParticipant,
				"with the game a statuses-only cast loads them, and a rulebook status that no longer fits is refused by name")
			s.ErrorContains(err, "blessed")
		})
	}
}

func (s *EntriesGameTestSuite) TestEveryEntryTakingAGameHasARow() {
	set := token.NewFileSet()
	paths, err := filepath.Glob("*.go")
	s.Require().NoError(err)
	var missing []string
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(set, path, nil, 0)
		s.Require().NoError(err)
		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			st, ok := spec.Type.(*ast.StructType)
			if !ok {
				return true
			}
			for _, f := range st.Fields.List {
				for _, fn := range f.Names {
					if fn.Name != "Game" {
						continue
					}
					_, row := entries[spec.Name.Name]
					_, other := coveredElsewhere[spec.Name.Name]
					if !row && !other {
						missing = append(missing, spec.Name.Name)
					}
				}
			}
			return true
		})
	}
	s.Empty(missing, "an input carrying a Game needs a row in entries (or a named place in coveredElsewhere)")
}
