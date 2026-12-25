// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A status kept up by its giver is kept ON its giver (rpg-project#1699, on the
// rules half rpg-project#1696): the giver's sheet holds the giving's own record
// and every ending the author wrote, the receiver's holds what the status
// changes. The bard gives, the hero receives.

// keptWords is a blessing its giver keeps up: it ends when its giver rests, takes
// damage or is dropped to zero.
const keptWords = `{"name":"Kept blessing","kept_by":"giver","changes":[{"advantage":"saves"}],` +
	`"maintenance":[{"ends_on":"rest"},{"ends_on":"damaged"},{"ends_on":"dropped to zero"}],"again":"refused"}`

// keptStatus compiles it the low-level way a site cannot: this module's tests
// pass the flag that releases the held-back words.
func (s *GiveStatusTestSuite) keptStatus(words string) *status.CompileOutput {
	compiled, err := status.Compile(&status.CompileInput{ID: "kept-blessing", Status: json.RawMessage(words), AllowUnreleased: true})
	s.Require().NoError(err)
	s.Require().True(compiled.KeptByGiver, "the rules say it is kept by its giver")

	return compiled
}

// giveFrom gives a compiled status to receiver on behalf of giver, as the
// session does with the status's own answer to a second giving.
func (s *GiveStatusTestSuite) giveFrom(
	fixtures *ContestDamageTestSuite, compiled *status.CompileOutput, giver, receiver string, sheets ...Participant,
) (*GiveStatusOutput, error) {
	out, err := GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: s.interaction(fixtures, sheets...), Member: receiver,
		Library: compiled.Library, StatusID: compiled.DefinitionID,
		SourceID: giver, Source: cookRef(), ApplicationID: compiled.DefinitionID + ":" + receiver,
		WhenGiven: compiled.WhenGiven, Again: compiled.Again,
	})
	if err == nil {
		s.Empty(out.Resolved.StatusRoundCountChanges, "no legacy fixture publishes a count change")
	}
	return out, err
}

// held is what one stored record says of itself: whose it is, its role, and
// the kinds of its parts, in order.
type heldRecord struct {
	Member string
	Role   conditions.LinkedRole
	Kinds  []string
}

// recordsOn reads every stored record on a sheet.
func (s *GiveStatusTestSuite) recordsOn(data *character.Data) []heldRecord {
	records := make([]heldRecord, 0, len(data.Conditions))
	for _, stored := range data.Conditions {
		var linked conditions.LinkedConditionData
		s.Require().NoError(json.Unmarshal(stored, &linked))
		record := heldRecord{Member: linked.MemberID, Role: linked.Role}
		for _, part := range linked.Bindings.Parts {
			record.Kinds = append(record.Kinds, string(part.Kind))
		}
		records = append(records, record)
	}

	return records
}

// keeperOn is whoever a loaded sheet's one held record says keeps its giving.
func (s *GiveStatusTestSuite) keeperOn(data *character.Data) string {
	loaded, err := character.Load(s.ctx, data)
	s.Require().NoError(err)
	held := loaded.GetConditions()
	s.Require().Len(held, 1)
	described, err := conditions.DescribeCondition(&conditions.DescribeConditionInput{Condition: held[0]})
	s.Require().NoError(err)

	return described.Display.Keeper
}

// sheetOr is a member's sheet an interaction handed back, or the one it was given.
func (s *GiveStatusTestSuite) sheetOr(fixtures *ContestDamageTestSuite, out *Output, id string, given *character.Data) *character.Data {
	for _, data := range out.DirtyCharacters {
		if data.ID == id {
			return data
		}
	}

	return given
}

// keptByTheBard is the hero holding the bard's kept blessing, with both sheets
// as the giving handed them back.
func (s *GiveStatusTestSuite) keptByTheBard(fixtures *ContestDamageTestSuite) (hero, bard *character.Data) {
	out, err := s.giveFrom(fixtures, s.keptStatus(keptWords), bardID, heroID,
		Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)})
	s.Require().NoError(err)

	return fixtures.sheet(out.Resolved, heroID), fixtures.sheet(out.Resolved, bardID)
}
