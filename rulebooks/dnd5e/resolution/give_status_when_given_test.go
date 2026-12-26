// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

// THE REFUSALS of what a status does when given, each where the status is
// compiled — before any giving can name it — with its sentence. On the
// statuses path a giving names only a status the game holds; the legacy
// inputs that carried acts beside a giving (Library, WhenGiven,
// HoldsNothing, Name) are refused by name
// ([GiveStatusStatusesTestSuite.TestTheLegacyWordsAreRefusedByName]).
func (s *GiveStatusStatusesTestSuite) TestTheWhenGivenRefusalsComeBeforeAnythingIsGiven() {
	for name, tc := range map[string]struct{ words, said string }{
		"rounds of zero":           {`{"name":"March","when_given":[{"rounds":0}]}`, "when_given[0].rounds: must be a whole number of one or more, at most 1000"},
		"rounds over 1000":         {`{"name":"March","when_given":[{"rounds":1001}]}`, "when_given[0].rounds: must be a whole number of one or more, at most 1000"},
		"words with no text":       {`{"name":"March","when_given":[{"words":""}]}`, "when_given[0].words: must be non-empty text"},
		"relocate with a place":    {`{"name":"March","when_given":["fade_out",{"relocate":"region-cells"}]}`, "when_given[1].relocate: is written alone, with no value: - relocate"},
		"an unknown kind":          {`{"name":"March","when_given":[{"teleport":2}]}`, "when_given[0].teleport: not something done when given"},
		"changes and does nothing": {`{"name":"March"}`, "a status that changes nothing needs an end"},
	} {
		s.Run(name, func() {
			err := compiledWords("march", tc.words)
			s.Require().Error(err)
			s.Contains(err.Error(), tc.said)
		})
	}
}

// A STATUS THAT HOLDS NOTHING NEEDS ITS NAME, and a blank one is none.
func (s *GiveStatusStatusesTestSuite) TestAStatusThatHoldsNothingNeedsItsName() {
	for _, name := range []string{`""`, `"  "`} {
		err := compiledWords("march", `{"name":`+name+`,"when_given":[{"heal":2}]}`)
		s.Require().Error(err)
		s.Contains(err.Error(), "name: must be non-empty text")
	}
}

// A REFUSED GIVING OF A STATUS NAMES THE STATUS BY ITS ID, never `status ""`:
// a giving of a status the game does not hold says which.
func (s *GiveStatusStatusesTestSuite) TestARefusalOfAStatusNamesItByItsID() {
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "marched-to-the-cells", ApplicationID: "march-1"}, s.party(nil)...)
	s.Require().Error(err)
	s.Contains(err.Error(), `"marched-to-the-cells"`)
	s.NotContains(err.Error(), `status ""`)
	s.Nil(out)
}
