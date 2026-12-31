// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// FromSuite holds what a held status came from (rpg-project#1932): an
// origin, a kind and an id, that any giving may record under
// status.FromHole, saved with the status and carried by the view and the
// rows.
type FromSuite struct {
	suite.Suite
}

func TestFromSuite(t *testing.T) { suite.Run(t, new(FromSuite)) }

var blessSpell = &core.Ref{Module: "dnd5e", Type: "spells", ID: "bless"}

// given is blessed given from, as it is saved.
func (s *FromSuite) given(from status.Origin) status.Data {
	out, err := status.RulebookGame().Give(&status.GiveInput{ID: "blessed", With: map[string]any{
		status.GiverHole: "kathy", status.FromHole: from.String(),
	}})
	s.Require().NoError(err)
	data, err := status.ToData(out.Status)
	s.Require().NoError(err)
	return data
}

func (s *FromSuite) TestARefIsSavedAndReadBack() {
	from, recorded, err := status.FromOf(s.given(status.OriginOfRef(blessSpell)))
	s.Require().NoError(err)
	s.True(recorded)
	s.Equal(status.Origin{Kind: status.OriginRef, ID: "dnd5e:spells:bless"}, from)
	ref, ok := from.Ref()
	s.True(ok)
	s.Equal(blessSpell, ref)
}

// A castle's prop id is not a ref's: slashes, and a colon too, survive a
// save and a load verbatim.
func (s *FromSuite) TestAPropWithSlashesSurvivesASaveAndALoad() {
	for _, id := range []string{"the-mad-king/cooks-ledger", "wall/gate-wall/span/1", "odd:id/with:colons"} {
		prop := status.OriginOfProp(id)
		saved := s.given(prop)
		s.Equal("prop:"+id, saved.With[status.FromHole])

		held, err := status.RulebookGame().LoadHeld([]status.Data{saved})
		s.Require().NoError(err, id)
		rows := status.RulebookGame().View(held)
		s.Require().Len(rows, 1)
		s.Equal(prop, rows[0].From, id)
		_, isRef := rows[0].From.Ref()
		s.False(isRef, "a prop names no ref")

		again, err := status.ToData(held[0])
		s.Require().NoError(err)
		from, _, err := status.FromOf(again)
		s.Require().NoError(err)
		s.Equal(prop, from, id)
	}
}

func (s *FromSuite) TestTheRowsCarryIt() {
	member := status.OriginOfMember("goblin-1")
	held, err := status.RulebookGame().LoadHeld([]status.Data{s.given(member)})
	s.Require().NoError(err)
	rows := status.RulebookGame().Rows(&status.RowsInput{Who: "alice", Held: held, Asked: []effects.Subject{status.Attack},
		Answers: []status.Answer{{Status: "blessed", Effect: "bless", State: effects.Applies, Do: []status.Do{status.Bonus{Dice: "1d4"}}}}})
	s.Require().Len(rows, 1)
	s.Equal(member, rows[0].From)
}

// A table game is its own kind: saved as "table:" and its id verbatim,
// loaded and shown as the table it came from.
func (s *FromSuite) TestATableGameIsItsOwnOrigin() {
	table := status.OriginOfTable("tbl-01H:night/2")
	saved := s.given(table)
	s.Equal("table:tbl-01H:night/2", saved.With[status.FromHole])

	held, err := status.RulebookGame().LoadHeld([]status.Data{saved})
	s.Require().NoError(err)
	rows := status.RulebookGame().View(held)
	s.Require().Len(rows, 1)
	s.Equal(table, rows[0].From)
	s.Equal(status.OriginTable, rows[0].From.Kind)
	_, isRef := rows[0].From.Ref()
	s.False(isRef, "a table names no ref")
	s.Require().NoError(table.Check())

	_, err = status.RulebookGame().Give(&status.GiveInput{ID: "dodging", With: map[string]any{status.FromHole: "table:"}})
	s.Error(err, "a table with no id")
}

func (s *FromSuite) TestNoneRecordedIsTheZeroOrigin() {
	from, recorded, err := status.FromOf(status.Data{ID: "dodging"})
	s.Require().NoError(err)
	s.False(recorded)
	s.True(from.IsZero())
	s.True(status.OriginOfRef(nil).IsZero())
}

func (s *FromSuite) TestAGivingFromSomethingThatIsNotAnOriginIsRefused() {
	for _, bad := range []any{
		"bless",           // no kind
		"spell:dnd5e:x:y", // a kind not in the set
		"prop:",           // no id
		"ref:not a ref",   // a ref kind whose id does not parse
		7,                 // not text
	} {
		_, err := status.RulebookGame().Give(&status.GiveInput{ID: "dodging", With: map[string]any{status.FromHole: bad}})
		s.Error(err, "%v", bad)
	}
}

func (s *FromSuite) TestParseOriginReadsWhatStringWrites() {
	for _, o := range []status.Origin{
		status.OriginOfRef(blessSpell), status.OriginOfProp("wall/gate-wall/span/1"), status.OriginOfMember("m:1"),
		status.OriginOfTable("table-7:night/2"), status.OriginOfPlace("the-mad-king/kitchen/fire-pit"),
	} {
		back, err := status.ParseOrigin(o.String())
		s.Require().NoError(err)
		s.Equal(o, back)
	}
}

// A held status's origin, as a host puts it on a roll term the status
// contributes: what its giving recorded (a spell's ref, a place), and the
// zero Origin when it recorded none.
func (s *FromSuite) TestOriginOfReadsTheHeldCopy() {
	for _, from := range []status.Origin{status.OriginOfRef(blessSpell), status.OriginOfPlace("the-mad-king/kitchen-fire")} {
		out, err := status.RulebookGame().Give(&status.GiveInput{ID: "blessed", With: map[string]any{
			status.GiverHole: "kathy", status.FromHole: from.String(),
		}})
		s.Require().NoError(err)
		s.Equal(from, status.OriginOf(out.Status))
	}
	out, err := status.RulebookGame().Give(&status.GiveInput{ID: "blessed", With: map[string]any{status.GiverHole: "kathy"}})
	s.Require().NoError(err)
	s.True(status.OriginOf(out.Status).IsZero(), "none recorded")
}
