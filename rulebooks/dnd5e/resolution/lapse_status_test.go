// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

func (s *GiveStatusTestSuite) TestNewBoundaryRefusesNothingToAnnounceAndABlankLapse() {
	_, err := NewBoundary(&BoundaryInput{})
	s.ErrorIs(err, ErrBadBoundary)
	_, err = NewBoundary(&BoundaryInput{Lapses: []Lapse{}})
	s.ErrorIs(err, ErrBadBoundary)
	_, err = NewBoundary(&BoundaryInput{Lapses: []Lapse{{Member: "", ApplicationID: "held:hero"}}})
	s.ErrorIs(err, ErrBadBoundary, "a lapse needs its holder")
	_, err = NewBoundary(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: " "}}})
	s.ErrorIs(err, ErrBadBoundary, "a lapse needs its application")
}
