// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

// The part says itself: the giving is one its keeper keeps one of.
func (s *sayPartSuite) TestOneAtATimeSaysItsGroup() {
	s.Equal(SayPartOutput{Does: "is one its keeper keeps one of: a new giving of the group song by the same keeper replaces it"},
		s.sayFresh(partOf("p", "one_at_a_time", `{"group":"song"}`)))
}
