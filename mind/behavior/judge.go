// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package behavior

// judge.go is the two questions a pick asks of the one who wrote a HOST row.
//
// A host row carries [Answer.Host]: a sender's answer, whole and never read
// here. This module cannot say whether such a row is open now, because that
// depends on words it does not know, and cannot say what kind of row it is
// for a temperament, for the same reason. So it asks, and takes the answer.

// RowJudge answers, for a host row, the two things the pick cannot read off
// the row itself. It is handed only host rows: a typed row (hold, attack,
// toward, …) is judged by this module's own rules and never reaches it.
//
// A RowJudge must not change the row or its Host bytes; it is asked during a
// pick, possibly more than once for one row.
type RowJudge interface {
	// Open reports whether the row is on the table now, given the facts the
	// pick was handed. It is asked after the row's own `when` all hold; a
	// row the judge calls closed is ABSENT from the roll, as an unmet `when`
	// is, not weighted zero.
	Open(row *Answer, facts Facts) bool

	// Kind is the temperament word the row loads as: one of [AsWords], or
	// empty for 100. Any other word loads at 100.
	Kind(row *Answer) string
}

// isHost reports whether this row carries a sender's answer.
func (a *Answer) isHost() bool {
	return len(a.Host) > 0
}
