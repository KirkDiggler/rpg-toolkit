// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func (s *statusSuite) TestReleasedCannotValuesCompileAndSayTheSameWithTheFlagUnset() {
	for _, tc := range []struct{ name, what, sentence string }{
		{"act", `["act"]`, "Asleep: cannot act. It ends at the next rest. A second giving is refused while it is held."},
		{"speak", `["speak"]`, "Asleep: cannot speak. It ends at the next rest. A second giving is refused while it is held."},
		{"act, speak and move", `["act","speak","move"]`, "Asleep: cannot act and cannot speak and cannot move by its own will. It ends at the next rest. A second giving is refused while it is held."},
		{"notice", `["notice"]`, "Asleep: notices nothing. It ends at the next rest. A second giving is refused while it is held."},
		{"act, speak, move and notice", `["act","speak","move","notice"]`, "Asleep: cannot act and cannot speak and cannot move by its own will and notices nothing. It ends at the next rest. A second giving is refused while it is held."},
		{"act and notice", `["act","notice"]`, "Asleep: cannot act and notices nothing. It ends at the next rest. A second giving is refused while it is held."},
		{"move and notice", `["move","notice"]`, "Asleep: cannot move by its own will and notices nothing. It ends at the next rest. A second giving is refused while it is held."},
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
