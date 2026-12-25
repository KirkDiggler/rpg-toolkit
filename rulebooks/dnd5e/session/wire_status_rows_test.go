// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// WireStatusRowsSuite pins the wire fields the statuses work fills
// (session-plan P7a): declared once, here, so the pieces that fill them
// (P3, the sheet's rows; P5, the preview's) never edit one type together, and
// rpg-api's mapping has one shape to read.
type WireStatusRowsSuite struct {
	suite.Suite
}

func TestWireStatusRowsSuite(t *testing.T) { suite.Run(t, new(WireStatusRowsSuite)) }

// jsonFields is every field of v's type by name, with its JSON tag.
func jsonFields(v any) map[string]string {
	t := reflect.TypeOf(v)
	fields := make(map[string]string, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		fields[t.Field(i).Name] = t.Field(i).Tag.Get("json")
	}
	return fields
}

// TestTheWireDeclaresTheStatusRows: the two row types carry exactly these
// fields, and the sheet, the declaration and each candidate carry their
// status rows under these names.
func (s *WireStatusRowsSuite) TestTheWireDeclaresTheStatusRows() {
	s.Equal(map[string]string{
		"Ref": "ref", "Title": "title", "Detail": "detail,omitempty", "Giver": "giver,omitempty", "From": "from,omitempty", "Inert": "inert,omitempty",
		"Have": "have,omitempty", "Does": "does,omitempty",
	}, jsonFields(session.StatusRow{}), "a sheet's status row")
	s.Equal(map[string]string{
		"ID": "id", "Holder": "holder", "Ref": "ref", "Title": "title", "Detail": "detail,omitempty",
		"State": "state", "Does": "does,omitempty", "To": "to,omitempty", "Participation": "participation",
		"Why": "why,omitempty", "FromKind": "from_kind,omitempty", "FromID": "from_id,omitempty",
		"Giver": "giver,omitempty",
	}, jsonFields(session.StatusPreviewRow{}), "a preview's status row")

	rows := reflect.TypeOf([]session.StatusRow{})
	preview := reflect.TypeOf([]session.StatusPreviewRow{})
	for _, want := range []struct {
		owner any
		field string
		tag   string
		typ   reflect.Type
	}{
		{session.CharacterState{}, "Statuses", "statuses,omitempty", rows},
		{session.Declaration{}, "StatusRows", "status_rows,omitempty", preview},
		{session.TargetCandidate{}, "StatusRows", "status_rows,omitempty", preview},
		{session.TargetCandidate{}, "HeldStatusRows", "held_status_rows,omitempty", preview},
		{session.TargetCandidate{}, "OthersStatusRows", "others_status_rows,omitempty", preview},
	} {
		owner := reflect.TypeOf(want.owner)
		field, ok := owner.FieldByName(want.field)
		s.Require().True(ok, "%s.%s is declared", owner.Name(), want.field)
		s.Equal(want.tag, field.Tag.Get("json"), "%s.%s's JSON name", owner.Name(), want.field)
		s.Equal(want.typ, field.Type, "%s.%s's type", owner.Name(), want.field)
	}
}
