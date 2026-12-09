// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"

// THE OTHER DESCRIPTION PATH (rpg-project#1653): DescribeCondition, which a
// host's active-conditions view reads, must not say a mark "contributes its
// configured effects" either. A recipient that carries no part is a mark's;
// the sentence is OUR wording ([MarkDetail]). A coordinator cannot be told: it
// knows nothing of its recipients' parts, so only the recipient's row changes.
func (s *linkedDataSuite) TestDescribeConditionSaysAMarkChangesNothing() {
	detailOf := func(config LinkedConditionConfig) string {
		description, err := DescribeCondition(&DescribeConditionInput{Condition: s.create("recipient", config)})
		s.Require().NoError(err)
		return description.Display.Detail
	}
	withChanges := linkedRecipientConfig()
	s.Equal("Contributes its configured effects under one linked application.", detailOf(withChanges),
		"positive first: a status with changes reads exactly as before")

	mark := linkedRecipientConfig()
	mark.Bindings.Parts = []dndfx.PartDeclaration{}
	s.Equal(MarkDetail, detailOf(mark))
}
