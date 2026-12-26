// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
)

// SheetlessMonsterSuite pins the two places a monster with no stored sheet
// used to vanish silently: a changed sheet the record does not hold, and a
// rostered monster a driven strike gathers. Both fail closed, naming the
// monster (the lead's ruling: bugs regardless of reach).
type SheetlessMonsterSuite struct {
	suite.Suite
}

func TestSheetlessMonsterSuite(t *testing.T) {
	suite.Run(t, new(SheetlessMonsterSuite))
}

// TestAChangedSheetTheRecordDoesNotHoldIsRefused: resolution handing back a
// changed monster the session record does not hold is a broken run, refused
// with ErrInvalidSession naming it, and the record is left as it was.
func (s *SheetlessMonsterSuite) TestAChangedSheetTheRecordDoesNotHoldIsRefused() {
	scope := &writeScope{data: &SessionData{NPCs: []monster.Data{{ID: "goblin-1"}}}}

	err := scope.replaceMonsterSheet(&monster.Data{ID: "goblin-9"})

	s.Require().ErrorIs(err, ErrInvalidSession)
	s.Contains(err.Error(), `"goblin-9"`)
	s.False(scope.touched, "nothing was replaced")
	s.Len(scope.data.NPCs, 1, "nothing was added")
}

// TestAChangedSheetTheRecordHoldsIsReplaced is the control: a monster the
// record holds is replaced and the record is touched.
func (s *SheetlessMonsterSuite) TestAChangedSheetTheRecordHoldsIsReplaced() {
	scope := &writeScope{data: &SessionData{NPCs: []monster.Data{{ID: "goblin-1"}}}}

	s.Require().NoError(scope.replaceMonsterSheet(&monster.Data{ID: "goblin-1", HitPoints: 3}))

	s.True(scope.touched)
	s.Equal(3, scope.data.NPCs[0].HitPoints)
}

// TestADrivenStrikeRefusesARosteredMonsterWithNoSheet: castFor gathers every
// member; a rostered monster the session record holds no sheet for refuses
// with ErrNoSheet naming it, as compileResolutionCast does, instead of
// leaving it out of the cast.
func (s *SheetlessMonsterSuite) TestADrivenStrikeRefusesARosteredMonsterWithNoSheet() {
	m := &Manager{}
	scope := &writeScope{data: &SessionData{NPCs: []monster.Data{{ID: "goblin-1"}}}}
	roster := []encounter.Member{
		{ID: "goblin-1", Kind: encounter.MemberKind(KindMonster)},
		{ID: "goblin-9", Kind: encounter.MemberKind(KindMonster)},
	}

	_, err := m.castFor(context.Background(), scope, roster, nil)

	s.Require().ErrorIs(err, ErrNoSheet)
	s.Contains(err.Error(), `"goblin-9"`)
}

// TestADrivenStrikeGathersEveryMonsterWithASheet is the control: monsters
// the record holds go into the cast, and a placed world NPC contributes
// nothing.
func (s *SheetlessMonsterSuite) TestADrivenStrikeGathersEveryMonsterWithASheet() {
	m := &Manager{}
	scope := &writeScope{data: &SessionData{NPCs: []monster.Data{{ID: "goblin-1"}, {ID: "goblin-2"}}}}
	roster := []encounter.Member{
		{ID: "goblin-1", Kind: encounter.MemberKind(KindMonster)},
		{ID: "goblin-2", Kind: encounter.MemberKind(KindMonster)},
		{ID: "cook", Kind: encounter.MemberKind(KindWorld)},
	}

	cast, err := m.castFor(context.Background(), scope, roster, nil)

	s.Require().NoError(err)
	ids := make([]string, 0, len(cast))
	for _, p := range cast {
		ids = append(ids, p.ID())
	}
	s.Equal([]string{"goblin-1", "goblin-2"}, ids)
}
