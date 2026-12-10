// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"encoding/json"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
)

// A part kind claims a named group a keeper keeps one giving of (rpg-project#1711).
// Concentration is the group "concentration" and still sets its boolean; the
// kind one_at_a_time only claims a group.

// oneAtATime is the kind's name on the wire; a test pins it here.
const oneAtATime generic.KindName = "one_at_a_time"

func groupPart(key, group string) dndfx.PartDeclaration {
	return dndfx.PartDeclaration{Key: key, Kind: oneAtATime, Params: json.RawMessage(`{"group":"` + group + `"}`), OnTerminal: generic.EndApplication}
}

// THE KIND CLAIMS THE GROUP IT NAMES, and a part that claims none says "".
func (s *partsSuite) TestAPartClaimsTheGroupItNames() {
	song, err := dndfx.BindPart(partInput("one", oneAtATime, `{"group":"song"}`))
	s.Require().NoError(err)
	s.Equal(dndfx.PartCapabilities{Group: "song"}, song.Capabilities)

	hold, err := dndfx.BindPart(partInput("hold", dndfx.KindConcentration, ``))
	s.Require().NoError(err)
	s.Equal(dndfx.PartCapabilities{Concentration: true, Group: "concentration"}, hold.Capabilities)

	clock, err := dndfx.BindPart(partInput("clock", dndfx.KindDuration, `{"turn_ends":2}`))
	s.Require().NoError(err)
	s.Equal(dndfx.PartCapabilities{Duration: true}, clock.Capabilities)
}

// THE REFUSALS, each by its sentence.
func (s *partsSuite) TestOneAtATimeRefusesWhatItDoesNotKnow() {
	_, err := dndfx.BindPart(partInput("one", oneAtATime, `{"group":"song-2"}`))
	s.Require().NoError(err, "a short id binds")
	for name, tc := range map[string]struct{ params, says string }{
		"no name":        {`{}`, `one_at_a_time does not take the group name "": use a short id of lowercase letters, digits and hyphens`},
		"a blank name":   {`{"group":" "}`, `one_at_a_time does not take the group name " ": use a short id of lowercase letters, digits and hyphens`},
		"capitals":       {`{"group":"Song"}`, `one_at_a_time does not take the group name "Song": use a short id of lowercase letters, digits and hyphens`},
		"concentration":  {`{"group":"concentration"}`, `one_at_a_time does not take the group "concentration": a status joins it with the concentration word`},
		"no parameters":  {``, `effect params are required`},
		"another member": {`{"group":"song","dc":3}`, ``},
	} {
		s.Run(name, func() {
			_, err := dndfx.BindPart(partInput("one", oneAtATime, tc.params))
			s.Require().Error(err)
			if tc.says != "" {
				s.Equal(tc.says, err.Error())
			} else {
				s.ErrorContains(err, `unknown object member name "dc"`)
			}
		})
	}
}

// A GIVING CLAIMS AT MOST ONE GROUP, in a part list too.
func (s *MaintenanceDescriptionSuite) TestAGivingClaimsAtMostOneGroup() {
	hold := dndfx.PartDeclaration{Key: "hold", Kind: dndfx.KindConcentration, OnTerminal: generic.EndApplication}
	_, err := dndfx.DescribeMaintenance(&dndfx.DescribeMaintenanceInput{Parts: []dndfx.PartDeclaration{groupPart("one", "song")}})
	s.Require().NoError(err, "one group part is described")

	for name, tc := range map[string]struct {
		parts []dndfx.PartDeclaration
		says  string
	}{
		"two group parts":           {[]dndfx.PartDeclaration{groupPart("one", "song"), groupPart("two", "dance")}, `a giving claims at most one group: "song" and "dance"`},
		"the same group twice":      {[]dndfx.PartDeclaration{groupPart("one", "song"), groupPart("two", "song")}, `a giving claims at most one group: "song" and "song"`},
		"concentration and a group": {[]dndfx.PartDeclaration{hold, groupPart("one", "song")}, `a giving claims at most one group: "concentration" and "song"`},
		"a group and concentration": {[]dndfx.PartDeclaration{groupPart("one", "song"), hold}, `a giving claims at most one group: "song" and "concentration"`},
	} {
		s.Run(name, func() {
			_, err := dndfx.DescribeMaintenance(&dndfx.DescribeMaintenanceInput{Parts: tc.parts})
			s.Require().Error(err)
			s.ErrorContains(err, tc.says)
		})
	}
}
