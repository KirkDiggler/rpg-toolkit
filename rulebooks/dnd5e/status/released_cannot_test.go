// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func (s *statusSuite) TestReleasedCannotValuesCompileAndSayTheSameWithTheFlagUnset() {
	for _, tc := range []struct{ name, what, sentence string }{
		{"act", `["act"]`, "Asleep: cannot act. It ends at the next rest. A second giving is ignored."},
		{"speak", `["speak"]`, "Asleep: cannot speak. It ends at the next rest. A second giving is ignored."},
		{"act, speak and move", `["act","speak","move"]`, "Asleep: cannot act and cannot speak and cannot move by its own will. It ends at the next rest. A second giving is ignored."},
	} {
		s.Run(tc.name, func() {
			doc := json.RawMessage(s.cannotDoc(tc.what))
			below, err := status.Compile(&status.CompileInput{ID: "asleep", Status: doc, AllowUnreleased: true})
			s.Require().NoError(err, "control: the status compiles with the flag set")
			above, err := status.Compile(&status.CompileInput{ID: "asleep", Status: doc})
			s.Require().NoError(err, "a site can write this status with the flag unset")
			s.Equal(string(below.Library), string(above.Library))
			s.Contains(string(above.Library), `"change-0":{"kind":"cannot","params":{"what":`+tc.what+`}}`)

			said, err := status.Say(&status.SayInput{ID: "asleep", Status: doc})
			s.Require().NoError(err)
			s.Equal(tc.sentence, said.Sentence)
			s.T().Log(said.Sentence)
		})
	}
}

func (s *statusSuite) TestCannotNoticeStaysHeldBackWithTheFlagUnset() {
	for _, tc := range []struct{ name, what, path string }{
		{"control: notice alone", `["notice"]`, "changes[0].cannot[0]"},
		{"control: move before notice", `["move","notice"]`, "changes[0].cannot[1]"},
		{"release: act before notice", `["act","notice"]`, "changes[0].cannot[1]"},
	} {
		s.Run(tc.name, func() {
			_, err := status.Compile(&status.CompileInput{ID: "asleep", Status: json.RawMessage(s.cannotDoc(tc.what))})
			s.Require().ErrorIs(err, status.ErrBadStatus)
			var refusal *status.Refusal
			s.Require().ErrorAs(err, &refusal)
			s.Equal(tc.path, refusal.Path)
			s.Equal(fmt.Sprintf(heldBackSentence, tc.path, "notice"), refusal.Error())
		})
	}
}
