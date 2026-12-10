// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import "slices"

// HandResult is one hand as it closed: who was still in and what they
// kept, who won, what each was paid, and what carried. Every number is the
// leaf's; nothing here is computed again.
type HandResult struct {
	Hand    int          `json:"hand"`              // which hand of the sitting: the sitting's Hands once it closed
	Pot     int          `json:"pot"`               // copper in the pot when it closed
	Seats   []ResultSeat `json:"seats,omitempty"`   // seats still in at the close, play order; empty for a voided hand
	Winners []string     `json:"winners,omitempty"` // the best total's seats, play order; several on a tie
	Paid    []Payment    `json:"paid,omitempty"`    // each winner's share, play order
	Carry   int          `json:"carry,omitempty"`   // copper left for the next hand
	Voided  bool         `json:"voided,omitempty"`  // everyone left; the pot carried whole

	// Scores are the authored game's scores as they stood when the hand closed,
	// settled or called off, listed as View.Scores lists them (out seats
	// included). An older result, and the dice game's, has none.
	Scores []ScoreView `json:"scores,omitempty"`
}

// ResultSeat is one seat's showing at the close.
type ResultSeat struct {
	Member string `json:"member"`
	Kept   []int  `json:"kept,omitempty"`
	Done   bool   `json:"done,omitempty"`
	Total  int    `json:"total"`
}

// Payment is coins paid to one seat at the close, in copper.
type Payment struct {
	Member string `json:"member"`
	Amount int    `json:"amount"`
}

// cloneResult is a deep copy of a result that keeps nil slices nil.
func cloneResult(r HandResult) HandResult {
	r.Seats = slices.Clone(r.Seats)
	for i := range r.Seats {
		r.Seats[i].Kept = slices.Clone(r.Seats[i].Kept)
	}
	r.Winners = slices.Clone(r.Winners)
	r.Paid = slices.Clone(r.Paid)
	r.Scores = slices.Clone(r.Scores)
	return r
}

// cloneResults is a deep copy of a list of results that keeps nil as nil.
func cloneResults(results []HandResult) []HandResult {
	if results == nil {
		return nil
	}
	out := make([]HandResult, len(results))
	for i, r := range results {
		out[i] = cloneResult(r)
	}
	return out
}

// keepResult puts r first and keeps at most maxResults, newest first.
func keepResult(results []HandResult, r HandResult) []HandResult {
	out := append([]HandResult{r}, results...)
	if len(out) > maxResults {
		out = out[:maxResults]
	}
	return out
}
