// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package notinplay lets a test take a feature off the not-in-play list
// (features.NotInPlay) for as long as the test runs, so the press, the row
// and the whole turn a listed feature will play are proven before the commit
// that unlists it (rpg-project#2060). It is internal to the rulebook: only
// the rulebook's own tests reach it, and nothing in production unlists.
//
// The list itself stays with the features, where its reasons are written;
// this package holds only what a test has taken off it.
package notinplay

import "sync"

var (
	mu       sync.Mutex
	unlisted = map[string]int{}
)

// Unlist takes the feature with id off the not-in-play list and returns
// the restore that puts it back: hand it to t.Cleanup. Unlistings stack, so
// a feature is listed again only when every restore has run; a restore run
// twice counts once.
func Unlist(id string) (restore func()) {
	mu.Lock()
	defer mu.Unlock()
	unlisted[id]++
	var once sync.Once
	return func() {
		once.Do(func() {
			mu.Lock()
			defer mu.Unlock()
			if unlisted[id]--; unlisted[id] <= 0 {
				delete(unlisted, id)
			}
		})
	}
}

// Unlisted reports whether a test has taken the feature with id off the
// not-in-play list.
func Unlisted(id string) bool {
	mu.Lock()
	defer mu.Unlock()
	return unlisted[id] > 0
}
