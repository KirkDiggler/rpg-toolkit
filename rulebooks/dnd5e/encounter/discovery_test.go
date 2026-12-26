// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
	"github.com/stretchr/testify/suite"
	"strings"
	"testing"
)

type discoveryConsult struct {
	member encounter.MemberID
	dc     int
}

type discoveryRoller struct {
	calls      int
	success    bool
	err        error
	nilVerdict bool
	order      []discoveryConsult
	// asked is every input the roller was handed, in order.
	asked []encounter.ResolveCheckInput
	// dimmed is what every verdict answers as [encounter.ResolveCheckOutput.Dimmed].
	dimmed *encounter.Dimmed
}

func (r *discoveryRoller) ResolveCheck(in *encounter.ResolveCheckInput) (*encounter.ResolveCheckOutput, error) {
	r.calls++
	r.asked = append(r.asked, *in)
	r.order = append(r.order, discoveryConsult{member: in.Member, dc: in.Approaches[0].DC})
	if r.err != nil {
		return nil, r.err
	}
	if r.nilVerdict {
		return nil, nil
	} // deliberate provider-contract violation
	return &encounter.ResolveCheckOutput{Beaten: r.success, Applied: in.Approaches[0], Total: 1, Dimmed: r.dimmed}, nil
}

func (r *discoveryRoller) ResolveDiscoveryCheck(in *encounter.ResolveCheckInput) (*encounter.ResolveCheckOutput, error) {
	return r.ResolveCheck(in)
}

type AutomaticDiscoverySuite struct{ suite.Suite }

func TestAutomaticDiscoverySuite(t *testing.T) { suite.Run(t, new(AutomaticDiscoverySuite)) }
func (s *AutomaticDiscoverySuite) world(private bool, max int, roller *discoveryRoller) *encounter.Encounter {
	in := discoveryFixture(roller)
	in.Members[0].PrivateDiscoveries = private
	in.Field.Concealments[0].Attempts = &encounter.DiscoveryPolicyInput{MaxAttempts: &max}
	enc, err := encounter.NewEncounter(in)
	s.Require().NoError(err)
	return enc
}
func (s *AutomaticDiscoverySuite) step(enc *encounter.Encounter, x int) {
	_, err := enc.Step(&encounter.StepInput{Member: "alice", To: spatial.Position{X: float64(x)}})
	s.Require().NoError(err)
}
func (s *AutomaticDiscoverySuite) results(enc *encounter.Encounter, member string) []map[string]any {
	out, err := enc.Story(&encounter.StoryInput{Audience: encounter.MemberID(member)})
	s.Require().NoError(err)
	var results []map[string]any
	for _, entry := range out {
		var body map[string]any
		s.Require().NoError(json.Unmarshal(entry.Payload, &body))
		if body["beat"] == encounter.BeatDiscoveryChecked {
			results = append(results, body)
		}
	}
	return results
}
func (s *AutomaticDiscoverySuite) TestDefaultOneTryAndFailureAudience() {
	r := &discoveryRoller{}
	enc := s.world(false, 1, r)
	s.step(enc, 1)
	s.step(enc, 2)
	s.Zero(r.calls)
	s.step(enc, 3)
	s.Equal(1, r.calls)
	s.step(enc, 1)
	s.step(enc, 3)
	s.Equal(1, r.calls)
	s.Len(s.results(enc, "alice"), 1)
	s.Len(s.results(enc, "bob"), 1)
	result := s.results(enc, "alice")[0]
	s.Equal("religion", result["ability"])
	s.Equal(false, result["beaten"])
	for _, key := range []string{"subject", "concealment", "dc", "position"} {
		s.NotContains(result, key)
	}
}
func (s *AutomaticDiscoverySuite) TestThreeHexRearmAndReload() {
	r := &discoveryRoller{}
	enc := s.world(true, 2, r)
	s.step(enc, 3)
	s.step(enc, 2)
	s.step(enc, 3)
	s.Equal(1, r.calls)
	s.step(enc, 1)
	data := enc.ToData()
	s.True(data.Discovery["alice"].Attempts["secret"].Armed)
	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: data, Capabilities: encounter.Capabilities{Sight: everyoneSeesTheWholeMap{}, Equipment: encounter.UnobservedEquipment{}, HeldStatuses: encounter.UnobservedEquipment{}, Sheets: zeroSheets{}, Participation: everyoneStanding{}, Initiative: orderAsGiven{}, Driver: passDriver{}, CheckResolver: r, Witness: nobodyPerceives{}, Actors: encounter.Actors{Striker: passStriker{}, Mover: quietMover{}, Announcer: quietAnnouncer{}}}})
	s.Require().NoError(err)
	s.Equal(1, r.calls, "load does not roll")
	s.step(loaded, 3)
	s.Equal(2, r.calls)
	s.step(loaded, 1)
	s.step(loaded, 3)
	s.Equal(2, r.calls)
	s.Empty(s.results(loaded, "bob"))
}

// learned reports whether the saved journal records member as knowing a
// concealment: the only place what a member found is written down.
func (s *AutomaticDiscoverySuite) learned(enc *encounter.Encounter, member encounter.MemberID) bool {
	journal := enc.ToData().Journal
	if journal == nil {
		return false
	}
	for _, fact := range journal.Facts {
		if fact.Actor == string(member) && strings.HasPrefix(fact.Kind, "known:concealment:") {
			return true
		}
	}
	return false
}

func (s *AutomaticDiscoverySuite) TestSharingToggleDoesNotEraseOrBackfill() {
	r := &discoveryRoller{success: true}
	enc := s.world(true, 1, r)
	s.step(enc, 3)
	s.Len(s.results(enc, "alice"), 1)
	s.Empty(s.results(enc, "bob"))
	s.True(s.learned(enc, "alice"))
	_, err := enc.RestoreDiscovery(&encounter.RestoreDiscoveryInput{Member: "alice", Private: false})
	s.Require().NoError(err)
	s.Empty(s.results(enc, "bob"))
	s.False(s.learned(enc, "bob"), "turning sharing on does not backfill what was found privately")
	r2 := &discoveryRoller{success: true}
	shared := s.world(false, 1, r2)
	s.step(shared, 3)
	s.True(s.learned(shared, "bob"))
	_, err = shared.RestoreDiscovery(&encounter.RestoreDiscoveryInput{Member: "alice", Private: true})
	s.Require().NoError(err)
	s.True(s.learned(shared, "bob"), "turning sharing off does not erase what was found")
}

// noticeWorld is the discovery fixture with the secret's concealment also
// hiding the floor at columns 5 and 6 of row 0: the idol at column 4 and
// those two cells are one concealment straddling three cells. An area named
// "smoke" stands on the given cells.
func (s *AutomaticDiscoverySuite) noticeWorld(roller *discoveryRoller, smoke ...spatial.Position) *encounter.Encounter {
	in := discoveryFixture(roller)
	in.Field.Concealments[0].Cells = []spatial.Position{{X: 5}, {X: 6}}
	enc := s.create(in)
	if len(smoke) > 0 {
		s.Require().NoError(enc.AddSightArea(&encounter.SightAreaInput{
			ID: "smoke", SourceKind: encounter.AreaSourcePlace, SourceID: "smoke", Cells: smoke,
		}))
	}
	return enc
}

// TestDiscoveryHandsTheFindersNotice: the automatic check tells the resolver
// that alice notices by her own roll, from one cell (five feet) off the
// concealment's nearest part, and that it stands in no place.
func (s *AutomaticDiscoverySuite) TestDiscoveryHandsTheFindersNotice() {
	r := &discoveryRoller{}
	enc := s.noticeWorld(r)
	s.step(enc, 1)
	s.step(enc, 2)
	s.step(enc, 3)
	s.Require().Len(r.asked, 1)
	s.Equal(&encounter.NoticeContext{Observer: "alice", Feet: 5}, r.asked[0].Notice)
}

// TestAConcealmentStraddlingSmokeIsInIt: smoke on one of the concealment's
// three cells — the far one, not the nearest — puts the whole concealment in
// smoke: In is the union over its cells.
func (s *AutomaticDiscoverySuite) TestAConcealmentStraddlingSmokeIsInIt() {
	r := &discoveryRoller{}
	enc := s.noticeWorld(r, spatial.Position{X: 6})
	s.step(enc, 1)
	s.step(enc, 2)
	s.step(enc, 3)
	s.Require().Len(r.asked, 1)
	s.Equal(&encounter.NoticeContext{Observer: "alice", In: []string{"smoke"}, Feet: 5}, r.asked[0].Notice)
}

// TestSmokeBesideTheFinderIsNotTheConcealments: smoke where alice stands is
// not where the concealment stands, so the check hands no place.
func (s *AutomaticDiscoverySuite) TestSmokeBesideTheFinderIsNotTheConcealments() {
	r := &discoveryRoller{}
	enc := s.noticeWorld(r, spatial.Position{X: 3})
	s.step(enc, 1)
	s.step(enc, 2)
	s.step(enc, 3)
	s.Require().Len(r.asked, 1)
	s.Equal(&encounter.NoticeContext{Observer: "alice", Feet: 5}, r.asked[0].Notice)
}

// TestAFailedFindSaysWhatDimmedIt: automatic discovery writes its beat for a
// failed find too, so the resolver's Dimmed is carried there; a nil one
// writes no key.
func (s *AutomaticDiscoverySuite) TestAFailedFindSaysWhatDimmedIt() {
	r := &discoveryRoller{dimmed: &encounter.Dimmed{Source: "smoke", Disadvantage: true}}
	enc := s.noticeWorld(r, spatial.Position{X: 6})
	s.step(enc, 1)
	s.step(enc, 2)
	s.step(enc, 3)
	got := s.results(enc, "alice")
	s.Require().Len(got, 1)
	s.Equal(false, got[0]["beaten"], "a failed find")
	s.Equal(map[string]any{"source": "smoke", "disadvantage": true}, got[0]["dimmed"])

	plain := &discoveryRoller{}
	enc = s.noticeWorld(plain)
	s.step(enc, 1)
	s.step(enc, 2)
	s.step(enc, 3)
	got = s.results(enc, "alice")
	s.Require().Len(got, 1)
	s.NotContains(got[0], "dimmed")
}
