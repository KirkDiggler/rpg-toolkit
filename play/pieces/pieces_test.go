// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package pieces_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
)

const (
	ana core.EntityID = "ana"
	bo  core.EntityID = "bo"
	eve core.EntityID = "eve"
)

var (
	t0    = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	after = t0.Add(3 * time.Second) // the cup's wait is over
)

// d6 is a die whose face 3 is worth 0 (a real value), as in a stated game.
func d6() pieces.Source {
	names := []string{"1", "2", "3", "4", "5", "6"}
	values := []int{1, 2, 0, 4, 5, 6}
	faces := make([]pieces.Face, len(names))
	for i := range names {
		faces[i] = pieces.Face{Name: names[i], Value: values[i]}
	}
	return pieces.Source{ID: "d6", Kind: pieces.KindDie, Faces: faces}
}

func cupRules() pieces.Rules {
	return pieces.Rules{
		Sources: []pieces.Source{d6()},
		Places: []pieces.Place{
			{ID: "unrolled", Seen: pieces.SeenOwner},
			{ID: "cup", Seen: pieces.SeenOwner, ShownAfterSeconds: 3},
			{ID: "kept", Seen: pieces.SeenEveryone},
			{ID: "pocket", Seen: pieces.SeenNobody},
			{ID: "hand", Seen: pieces.SeenEveryone, CountOnly: true},
		},
		Start: []pieces.Holding{{Source: "d6", Count: 5, Place: "unrolled"}},
	}
}

type PiecesSuite struct {
	suite.Suite
}

func TestPiecesSuite(t *testing.T) { suite.Run(t, new(PiecesSuite)) }

func (s *PiecesSuite) newBoard() *pieces.Board {
	b, err := pieces.New(&pieces.NewInput{Rules: cupRules(), Players: []core.EntityID{ana, bo}})
	s.Require().NoError(err)
	return b
}

func (s *PiecesSuite) rolled() *pieces.Board {
	b := s.newBoard()
	_, err := b.Roll(&pieces.RollInput{Player: ana, From: []string{"unrolled"}, To: "cup", Faces: []int{0, 2, 4, 1, 5}, At: t0})
	s.Require().NoError(err)
	return b
}

func (s *PiecesSuite) faces(b *pieces.Board, p core.EntityID, place string) []int {
	ps, err := b.Pieces(&pieces.PiecesInput{Player: p, Place: place})
	s.Require().NoError(err)
	out := make([]int, len(ps))
	for i, pc := range ps {
		out[i] = pc.Face
	}
	return out
}

func (s *PiecesSuite) TestASourceWithAFaceWithNoNameIsRefused() {
	r := cupRules()
	r.Sources[0].Faces[2].Name = ""
	_, err := pieces.New(&pieces.NewInput{Rules: r, Players: []core.EntityID{ana}})
	s.Require().ErrorIs(err, pieces.ErrBadRules)
	s.Contains(err.Error(), "Sources[0].Faces[2].Name")
}

func (s *PiecesSuite) TestRulesRefusalsNameTheField() {
	cases := map[string]func(r *pieces.Rules){
		"Faces":             func(r *pieces.Rules) { r.Sources[0].Faces = nil },
		"Faces[1].Name":     func(r *pieces.Rules) { r.Sources[0].Faces[1].Name = "1" },
		"Kind":              func(r *pieces.Rules) { r.Sources[0].Kind = "deck" },
		"Seen":              func(r *pieces.Rules) { r.Places[0].Seen = "some" },
		"ShownAfterSeconds": func(r *pieces.Rules) { r.Places[1].ShownAfterSeconds = -1 },
		"Start[0].Source":   func(r *pieces.Rules) { r.Start[0].Source = "d8" },
		"Start[0].Place":    func(r *pieces.Rules) { r.Start[0].Place = "nowhere" },
		"Start[0].Count":    func(r *pieces.Rules) { r.Start[0].Count = 0 },
	}
	for field, mutate := range cases {
		r := cupRules()
		mutate(&r)
		_, err := pieces.New(&pieces.NewInput{Rules: r, Players: []core.EntityID{ana}})
		s.Require().ErrorIs(err, pieces.ErrBadRules, field)
		s.Contains(err.Error(), field)
	}
}

func (s *PiecesSuite) TestNewRefusesBadPlayers() {
	for _, ps := range [][]core.EntityID{nil, {ana, ana}, {""}} {
		_, err := pieces.New(&pieces.NewInput{Rules: cupRules(), Players: ps})
		s.ErrorIs(err, pieces.ErrBadPlayer)
	}
}

func (s *PiecesSuite) TestStartPiecesAreFaceless() {
	b := s.newBoard()
	s.Equal([]int{pieces.NoFace, pieces.NoFace, pieces.NoFace, pieces.NoFace, pieces.NoFace}, s.faces(b, bo, "unrolled"))
}

func (s *PiecesSuite) TestRollFillsTheCupWithTheFacesHandedIn() {
	b := s.rolled()
	s.Equal([]int{0, 2, 4, 1, 5}, s.faces(b, ana, "cup"))
	s.Empty(s.faces(b, ana, "unrolled"))
	s.Equal([]int{pieces.NoFace, pieces.NoFace, pieces.NoFace, pieces.NoFace, pieces.NoFace}, s.faces(b, bo, "unrolled"), "another player is untouched")
}

func (s *PiecesSuite) TestRollRefusesTheWrongNumberOfFaces() {
	b := s.newBoard()
	before := b.ToData()
	_, err := b.Roll(&pieces.RollInput{Player: ana, From: []string{"unrolled"}, To: "cup", Faces: []int{0, 1, 2}, At: t0})
	s.Require().ErrorIs(err, pieces.ErrBadFaces)
	s.Contains(err.Error(), "5")
	s.Equal(before, b.ToData())
	// the same board accepts the right number: the refusal was about the count
	_, err = b.Roll(&pieces.RollInput{Player: ana, From: []string{"unrolled"}, To: "cup", Faces: []int{0, 1, 2, 3, 4}, At: t0})
	s.Require().NoError(err)
}

func (s *PiecesSuite) TestRollRefusesAFaceOutOfRange() {
	b := s.newBoard()
	before := b.ToData()
	for _, f := range []int{-1, 6} {
		_, err := b.Roll(&pieces.RollInput{Player: ana, From: []string{"unrolled"}, To: "cup", Faces: []int{0, 1, 2, 3, f}, At: t0})
		s.ErrorIs(err, pieces.ErrBadFace)
	}
	s.Equal(before, b.ToData())
}

func (s *PiecesSuite) TestRevealBeforeShownAfterIsRefusedTooSoon() {
	b := s.rolled()
	before := b.ToData()
	_, err := b.Reveal(&pieces.RevealInput{Player: ana, From: "cup", To: "kept", At: t0.Add(2 * time.Second)})
	s.Require().ErrorIs(err, pieces.ErrTooSoon)
	s.Equal(before, b.ToData())
	s.Len(s.faces(b, ana, "cup"), 5)
}

func (s *PiecesSuite) TestRevealAtShownAfterIsAllowed() {
	b := s.rolled()
	out, err := b.Reveal(&pieces.RevealInput{Player: ana, From: "cup", To: "kept", At: t0.Add(3 * time.Second)})
	s.Require().NoError(err)
	s.Equal([]int{0, 2, 4, 1, 5}, s.faces(b, ana, "kept"))
	s.Empty(s.faces(b, ana, "cup"))
	s.Require().Len(out.Milestones, 1)
	s.Equal(pieces.Revealed, out.Milestones[0].Kind)
}

func (s *PiecesSuite) TestMoveKeepsPickOrderAndSendsTheRestBack() {
	b := s.rolled()
	out, err := b.Move(&pieces.MoveInput{At: after, Player: ana, From: "cup", To: "kept", Picks: []int{3, 0}, Rest: "unrolled"})
	s.Require().NoError(err)
	s.Equal([]int{1, 0}, s.faces(b, ana, "kept"))
	s.Equal([]int{2, 4, 5}, s.faces(b, ana, "unrolled"))
	s.Empty(s.faces(b, ana, "cup"))
	s.Require().NotEmpty(out.Milestones)
	s.Equal(pieces.Moved, out.Milestones[0].Kind)
}

func (s *PiecesSuite) TestMoveWithNoRestLeavesTheUnpicked() {
	b := s.rolled()
	_, err := b.Move(&pieces.MoveInput{At: after, Player: ana, From: "cup", To: "kept", Picks: []int{1}})
	s.Require().NoError(err)
	s.Equal([]int{2}, s.faces(b, ana, "kept"))
	s.Equal([]int{0, 4, 1, 5}, s.faces(b, ana, "cup"))
}

func (s *PiecesSuite) TestMoveRefusesBadPicks() {
	for _, picks := range [][]int{{5}, {-1}, {1, 1}} {
		b := s.rolled()
		before := b.ToData()
		_, err := b.Move(&pieces.MoveInput{At: after, Player: ana, From: "cup", To: "kept", Picks: picks, Rest: "unrolled"})
		s.ErrorIs(err, pieces.ErrBadPick)
		s.Equal(before, b.ToData())
	}
}

func (s *PiecesSuite) TestTurnChangesOneFaceAndReportsTheOld() {
	b := s.rolled()
	out, err := b.Turn(&pieces.TurnInput{Player: ana, Place: "cup", Index: 2, Face: 5})
	s.Require().NoError(err)
	s.Equal(4, out.From)
	s.Equal([]int{0, 2, 5, 1, 5}, s.faces(b, ana, "cup"))
	s.Require().Len(out.Milestones, 1)
	s.Equal(pieces.Turned, out.Milestones[0].Kind)

	_, err = b.Turn(&pieces.TurnInput{Player: ana, Place: "cup", Index: 9, Face: 1})
	s.ErrorIs(err, pieces.ErrBadPick)
	_, err = b.Turn(&pieces.TurnInput{Player: ana, Place: "cup", Index: 0, Face: 6})
	s.ErrorIs(err, pieces.ErrBadFace)
}

func (s *PiecesSuite) placeView(v pieces.View, p core.EntityID, place string) pieces.PlaceView {
	for _, pv := range v.Players {
		if pv.Player != p {
			continue
		}
		for _, pl := range pv.Places {
			if pl.Place == place {
				return pl
			}
		}
	}
	s.FailNow("no such place view", "%s/%s", p, place)
	return pieces.PlaceView{}
}

func (s *PiecesSuite) TestViewForShowsTheOwnerTheirCup() {
	b := s.rolled()
	v, err := b.ViewFor(&pieces.ViewForInput{Viewer: ana})
	s.Require().NoError(err)
	cup := s.placeView(v, ana, "cup")
	s.Equal(5, cup.Count)
	s.Len(cup.Pieces, 5)
}

func (s *PiecesSuite) TestViewForHidesAnotherPlayersCupFaces() {
	b := s.rolled()
	v, err := b.ViewFor(&pieces.ViewForInput{Viewer: bo})
	s.Require().NoError(err)
	cup := s.placeView(v, ana, "cup")
	s.Equal(5, cup.Count)
	s.Nil(cup.Pieces)
}

// TestViewForWideningFails loops over every viewer and place so a change that
// shows any non-owner a face of an owner-only place fails.
func (s *PiecesSuite) TestViewForWideningFails() {
	b := s.rolled()
	rules := cupRules()
	viewers := []core.EntityID{ana, bo, eve}
	// positive first: the owner of an owner-only place sees pieces
	own, err := b.ViewFor(&pieces.ViewForInput{Viewer: ana})
	s.Require().NoError(err)
	s.NotNil(s.placeView(own, ana, "cup").Pieces)
	for _, viewer := range viewers {
		v, err := b.ViewFor(&pieces.ViewForInput{Viewer: viewer})
		s.Require().NoError(err)
		for _, pv := range v.Players {
			for _, pl := range rules.Places {
				got := s.placeView(v, pv.Player, pl.ID)
				switch {
				case pl.CountOnly, pl.Seen == pieces.SeenNobody:
					s.Nil(got.Pieces, "%s sees %s/%s", viewer, pv.Player, pl.ID)
				case pl.Seen == pieces.SeenOwner && viewer != pv.Player:
					s.Nil(got.Pieces, "%s sees %s/%s", viewer, pv.Player, pl.ID)
				}
			}
		}
	}
}

func (s *PiecesSuite) TestSeenEveryoneShowsEveryone() {
	b := s.rolled()
	_, err := b.Reveal(&pieces.RevealInput{Player: ana, From: "cup", To: "kept", At: t0.Add(3 * time.Second)})
	s.Require().NoError(err)
	v, err := b.ViewFor(&pieces.ViewForInput{Viewer: eve})
	s.Require().NoError(err)
	s.Equal([]pieces.Piece{{Source: "d6", Face: 0}, {Source: "d6", Face: 2}, {Source: "d6", Face: 4}, {Source: "d6", Face: 1}, {Source: "d6", Face: 5}}, s.placeView(v, ana, "kept").Pieces)
}

func (s *PiecesSuite) TestCountOnlyShowsACountToEveryone() {
	b := s.rolled()
	_, err := b.Move(&pieces.MoveInput{At: after, Player: ana, From: "cup", To: "hand", Picks: []int{0, 1}, Rest: "kept"})
	s.Require().NoError(err)
	s.Len(s.faces(b, ana, "kept"), 3, "the unpicked went to Rest, none lost")
	for _, viewer := range []core.EntityID{ana, bo} {
		v, err := b.ViewFor(&pieces.ViewForInput{Viewer: viewer})
		s.Require().NoError(err)
		hand := s.placeView(v, ana, "hand")
		s.Equal(2, hand.Count)
		s.Nil(hand.Pieces)
	}
}

func (s *PiecesSuite) TestMoveRefusesToOrRestEqualFrom() {
	for _, in := range []pieces.MoveInput{
		{From: "cup", To: "kept", Picks: []int{0}, Rest: "cup"},
		{From: "cup", To: "cup", Picks: []int{0}},
	} {
		b := s.rolled()
		before := b.ToData()
		in.At, in.Player = after, ana
		_, err := b.Move(&in)
		s.Require().ErrorIs(err, pieces.ErrBadPlace)
		s.Contains(err.Error(), "is From")
		s.Equal(before, b.ToData())
		s.Len(s.faces(b, ana, "cup"), 5)
	}
	b := s.rolled()
	_, err := b.Move(&pieces.MoveInput{At: after, Player: ana, From: "cup", To: "kept", Picks: []int{0}, Rest: "unrolled"})
	s.NoError(err, "the same call with Rest elsewhere works")
}

func (s *PiecesSuite) TestMoveOutOfAPlaceInsideItsWaitIsRefused() {
	b := s.rolled()
	// positive first: after the wait the move works
	_, err := b.Move(&pieces.MoveInput{At: after, Player: ana, From: "cup", To: "kept", Picks: []int{0}})
	s.Require().NoError(err)
	b = s.rolled()
	before := b.ToData()
	for _, in := range []pieces.MoveInput{
		{From: "cup", To: "kept", Picks: []int{0}},
		{From: "cup", To: "kept", Rest: "unrolled"},
	} {
		in.At, in.Player = t0.Add(2*time.Second), ana
		_, err = b.Move(&in)
		s.Require().ErrorIs(err, pieces.ErrTooSoon)
		s.Equal(before, b.ToData())
	}
	// a turn moves nothing out, so it is allowed inside the wait
	_, err = b.Turn(&pieces.TurnInput{Player: ana, Place: "cup", Index: 0, Face: 3})
	s.NoError(err)
}

// TestNoRollThenMoveShowsAFaceEarly tries every Move out of the cup, before
// the wait, to every place, then checks what other viewers can see.
func (s *PiecesSuite) TestNoRollThenMoveShowsAFaceEarly() {
	b := s.rolled()
	for _, p := range cupRules().Places {
		for _, picks := range [][]int{{0}, {0, 1, 2, 3, 4}} {
			for _, rest := range []string{"", "kept", "hand"} {
				for _, at := range []time.Time{t0, t0.Add(2 * time.Second)} {
					_, err := b.Move(&pieces.MoveInput{At: at, Player: ana, From: "cup", To: p.ID, Picks: picks, Rest: rest})
					s.Error(err)
				}
			}
		}
	}
	s.Len(s.faces(b, ana, "cup"), 5)
	for _, viewer := range []core.EntityID{bo, eve} {
		v, err := b.ViewFor(&pieces.ViewForInput{Viewer: viewer})
		s.Require().NoError(err)
		for _, pl := range cupRules().Places {
			got := s.placeView(v, ana, pl.ID)
			switch pl.ID {
			case "cup":
				s.Equal(5, got.Count)
				s.Nil(got.Pieces, "%s sees the cup", viewer)
			case "unrolled", "pocket", "hand", "kept":
				s.Equal(0, got.Count, "%s: %s holds nothing, so nothing moved out early", viewer, pl.ID)
				s.Empty(got.Pieces)
			}
		}
	}
}

func (s *PiecesSuite) TestAZeroTimeIsRefusedNamingTheField() {
	b := s.rolled()
	before := b.ToData()
	cases := map[string]error{}
	_, cases["RollInput.At"] = b.Roll(&pieces.RollInput{Player: bo, From: []string{"unrolled"}, To: "cup", Faces: []int{0, 0, 0, 0, 0}})
	_, cases["RevealInput.At"] = b.Reveal(&pieces.RevealInput{Player: ana, From: "cup", To: "kept"})
	_, cases["MoveInput.At"] = b.Move(&pieces.MoveInput{Player: ana, From: "cup", To: "kept", Picks: []int{0}})
	for field, err := range cases {
		s.Require().ErrorIs(err, pieces.ErrBadTime, field)
		s.Contains(err.Error(), field)
	}
	s.Equal(before, b.ToData())
}

func (s *PiecesSuite) TestMilestonesCarryTheFaces() {
	b := s.newBoard()
	out, err := b.Roll(&pieces.RollInput{Player: ana, From: []string{"unrolled"}, To: "cup", Faces: []int{0, 2, 4, 1, 5}, At: t0})
	s.Require().NoError(err)
	s.Equal([]pieces.Milestone{{Kind: pieces.Rolled, Player: ana, Place: "cup", Faces: []int{0, 2, 4, 1, 5}}}, out.Milestones)
	turn, err := b.Turn(&pieces.TurnInput{Player: ana, Place: "cup", Index: 2, Face: 5})
	s.Require().NoError(err)
	s.Equal([]pieces.Milestone{{Kind: pieces.Turned, Player: ana, Place: "cup", Faces: []int{4, 5}}}, turn.Milestones)
}

func (s *PiecesSuite) TestEmptyAndRepeatedIDsAreRefused() {
	cases := map[string]func(r *pieces.Rules){
		"Sources[0].ID": func(r *pieces.Rules) { r.Sources[0].ID = "" },
		"Sources[1].ID": func(r *pieces.Rules) { r.Sources = append(r.Sources, d6()) },
		"Places[0].ID":  func(r *pieces.Rules) { r.Places[0].ID = "" },
		"Places[1].ID":  func(r *pieces.Rules) { r.Places[1].ID = "unrolled" },
	}
	for field, mutate := range cases {
		r := cupRules()
		mutate(&r)
		_, err := pieces.New(&pieces.NewInput{Rules: r, Players: []core.EntityID{ana}})
		s.Require().ErrorIs(err, pieces.ErrBadRules, field)
		s.Contains(err.Error(), field)
	}
}

func (s *PiecesSuite) TestLoadRefusesASourceNoPlayerStartedWith() {
	rules := cupRules()
	rules.Sources = append(rules.Sources, pieces.Source{ID: "coin", Kind: pieces.KindDie, Faces: []pieces.Face{{Name: "h"}, {Name: "t"}}})
	b, err := pieces.New(&pieces.NewInput{Rules: rules, Players: []core.EntityID{ana}})
	s.Require().NoError(err)
	d := b.ToData()
	_, err = pieces.LoadBoard(d, rules)
	s.Require().NoError(err)
	d.Players[0].Places[3].Pieces = []pieces.Piece{{Source: "coin", Face: 0}}
	_, err = pieces.LoadBoard(d, rules)
	s.ErrorIs(err, pieces.ErrInvalidData)
	s.Contains(err.Error(), "never started")
}

func (s *PiecesSuite) TestSumAddsTheStatedValues() {
	b := s.rolled() // faces 0,2,4,1,5 are names "1","3","5","2","6"
	_, err := b.Move(&pieces.MoveInput{At: after, Player: ana, From: "cup", To: "kept", Picks: []int{0, 3, 4}})
	s.Require().NoError(err)                                                          // names "1","2","6"
	_, err = b.Turn(&pieces.TurnInput{Player: ana, Place: "kept", Index: 2, Face: 4}) // "6" becomes "5"
	s.Require().NoError(err)
	_, err = b.Turn(&pieces.TurnInput{Player: ana, Place: "kept", Index: 1, Face: 2}) // "2" becomes "3" worth 0
	s.Require().NoError(err)
	sum, err := b.Sum(&pieces.SumInput{Player: ana, Place: "kept"})
	s.Require().NoError(err)
	s.Equal(6, sum) // "1","3","5" = 1 + 0 + 5
}

func (s *PiecesSuite) TestSumRefusesAFacelessPiece() {
	b := s.newBoard()
	_, err := b.Sum(&pieces.SumInput{Player: ana, Place: "unrolled"})
	s.ErrorIs(err, pieces.ErrBadFace)
}

func (s *PiecesSuite) TestUnknownPlayerAndPlaceAreRefused() {
	b := s.newBoard()
	_, err := b.Pieces(&pieces.PiecesInput{Player: eve, Place: "cup"})
	s.ErrorIs(err, pieces.ErrBadPlayer)
	_, err = b.Pieces(&pieces.PiecesInput{Player: ana, Place: "nowhere"})
	s.ErrorIs(err, pieces.ErrBadPlace)
	_, err = b.Roll(&pieces.RollInput{Player: ana, From: []string{"nowhere"}, To: "cup", At: t0})
	s.ErrorIs(err, pieces.ErrBadPlace)
	_, err = b.ViewFor(&pieces.ViewForInput{})
	s.ErrorIs(err, pieces.ErrBadPlayer)
}

func (s *PiecesSuite) TestVerbsAreAtomic() {
	b := s.rolled()
	before := b.ToData()
	_, e1 := b.Roll(&pieces.RollInput{Player: ana, From: []string{"cup"}, To: "nowhere", Faces: []int{0, 0, 0, 0, 0}, At: t0})
	_, e2 := b.Reveal(&pieces.RevealInput{Player: ana, From: "cup", To: "nowhere", At: t0.Add(time.Hour)})
	_, e3 := b.Move(&pieces.MoveInput{At: after, Player: ana, From: "cup", To: "kept", Picks: []int{0}, Rest: "nowhere"})
	_, e4 := b.Turn(&pieces.TurnInput{Player: ana, Place: "cup", Index: 0, Face: 99})
	s.ErrorIs(e1, pieces.ErrBadPlace)
	s.ErrorIs(e2, pieces.ErrBadPlace)
	s.ErrorIs(e3, pieces.ErrBadPlace)
	s.ErrorIs(e4, pieces.ErrBadFace)
	s.Equal(before, b.ToData())
}

func (s *PiecesSuite) TestRoundTrip() {
	b := s.rolled()
	_, err := b.Move(&pieces.MoveInput{At: after, Player: ana, From: "cup", To: "kept", Picks: []int{2, 1}})
	s.Require().NoError(err)
	data := b.ToData()
	loaded, err := pieces.LoadBoard(data, cupRules())
	s.Require().NoError(err)
	s.Equal(data, loaded.ToData())
	// the filled time survived: a reveal at the edge behaves the same
	_, err = loaded.Reveal(&pieces.RevealInput{Player: ana, From: "cup", To: "kept", At: t0.Add(2 * time.Second)})
	s.ErrorIs(err, pieces.ErrTooSoon)
	// the data is a copy
	data.Players[0].Places[1].Pieces[0].Face = 3
	s.NotEqual(data, b.ToData())
}

func (s *PiecesSuite) TestLoadBoardRefusesUnreachableState() {
	mutations := map[string]func(d *pieces.BoardData){
		"unknown place":       func(d *pieces.BoardData) { d.Players[0].Places[0].Place = "nowhere" },
		"missing place":       func(d *pieces.BoardData) { d.Players[0].Places = d.Players[0].Places[1:] },
		"unknown source":      func(d *pieces.BoardData) { d.Players[0].Places[0].Pieces[0].Source = "d8" },
		"face out of range":   func(d *pieces.BoardData) { d.Players[0].Places[0].Pieces[0].Face = 6 },
		"face below NoFace":   func(d *pieces.BoardData) { d.Players[0].Places[0].Pieces[0].Face = -2 },
		"a piece is missing":  func(d *pieces.BoardData) { d.Players[0].Places[0].Pieces = d.Players[0].Places[0].Pieces[1:] },
		"a piece is extra":    func(d *pieces.BoardData) { d.Players[0].Places[1].Pieces = []pieces.Piece{{Source: "d6", Face: 0}} },
		"repeated player":     func(d *pieces.BoardData) { d.Players[1].Player = d.Players[0].Player },
		"no players":          func(d *pieces.BoardData) { d.Players = nil },
		"time without a fill": func(d *pieces.BoardData) { d.Players[0].Places[0].FilledAt = t0 },
		"filled, zero time":   func(d *pieces.BoardData) { d.Players[0].Places[0].Filled = true },
	}
	// the untouched data loads: the refusals below are about the mutation
	good := s.newBoard().ToData()
	_, err := pieces.LoadBoard(good, cupRules())
	s.Require().NoError(err)
	for name, mutate := range mutations {
		d := s.newBoard().ToData()
		mutate(&d)
		_, err := pieces.LoadBoard(d, cupRules())
		s.ErrorIs(err, pieces.ErrInvalidData, name)
	}
	badRules := cupRules()
	badRules.Sources[0].Faces = nil
	_, err = pieces.LoadBoard(good, badRules)
	s.ErrorIs(err, pieces.ErrBadRules)
}

func (s *PiecesSuite) TestNilInputs() {
	b := s.newBoard()
	calls := map[string]func() error{
		"New":     func() error { _, e := pieces.New(nil); return e },
		"Roll":    func() error { _, e := b.Roll(nil); return e },
		"Reveal":  func() error { _, e := b.Reveal(nil); return e },
		"Move":    func() error { _, e := b.Move(nil); return e },
		"Turn":    func() error { _, e := b.Turn(nil); return e },
		"Pieces":  func() error { _, e := b.Pieces(nil); return e },
		"ViewFor": func() error { _, e := b.ViewFor(nil); return e },
		"Sum":     func() error { _, e := b.Sum(nil); return e },
	}
	for name, call := range calls {
		s.ErrorIs(call(), pieces.ErrNilInput, name)
	}
}

// isRandomness reports an import path that brings randomness: math/rand,
// math/rand/v2, crypto/rand, or any path ending in /rand.
func isRandomness(path string) bool {
	return path == "math/rand" || path == "math/rand/v2" || path == "crypto/rand" || strings.HasSuffix(path, "/rand")
}

func (s *PiecesSuite) TestTheRandomnessBanCatchesEveryRandPackage() {
	for _, p := range []string{"math/rand", "math/rand/v2", "crypto/rand", "example.com/x/rand"} {
		s.True(isRandomness(p), p)
	}
	for _, p := range []string{"fmt", "time", "maps", "github.com/KirkDiggler/rpg-toolkit/core"} {
		s.False(isRandomness(p), p)
	}
}

func (s *PiecesSuite) TestNoProductionFileImportsBeyondCoreAndTheStandardLibrary() {
	files, err := filepath.Glob("*.go")
	s.Require().NoError(err)
	checked := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		s.Require().NoError(err)
		checked++
		for _, imp := range parsed.Imports {
			path := strings.Trim(imp.Path.Value, `"`)
			first, _, _ := strings.Cut(path, "/")
			std := !strings.Contains(first, ".")
			s.True(std || path == "github.com/KirkDiggler/rpg-toolkit/core", "%s imports %s", f, path)
			s.False(isRandomness(path), "%s imports %s: no randomness (R7)", f, path)
			s.NotEqual("context", path, "%s: no context (R2)", f)
		}
	}
	s.Positive(checked)
}

func (s *PiecesSuite) TestTheModuleRequiresOnlyCore() {
	raw, err := os.ReadFile("go.mod")
	s.Require().NoError(err)
	allowed := []string{"github.com/KirkDiggler/rpg-toolkit/core ", "github.com/stretchr/testify ", "github.com/davecgh/go-spew ", "github.com/pmezard/go-difflib ", "gopkg.in/yaml.v3 "}
	inRequire := false
	found := 0
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "require (":
			inRequire = true
			continue
		case line == ")":
			inRequire = false
			continue
		case strings.HasPrefix(line, "require "):
			line = strings.TrimPrefix(line, "require ")
		case !inRequire:
			continue
		}
		if line == "" {
			continue
		}
		found++
		ok := false
		for _, a := range allowed {
			ok = ok || strings.HasPrefix(line+" ", a)
		}
		s.True(ok, "unexpected require %q", line)
	}
	s.Positive(found)
}
