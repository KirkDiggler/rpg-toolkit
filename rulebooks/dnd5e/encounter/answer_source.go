// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// answerSource is where a run of the joined rows came from: the routine
// (bound instance), the state it was in when asked, and the list it answered
// from. From is the first joined row's index and Count how many rows it holds.
type answerSource struct {
	Routine string
	State   string
	List    AnswerKey
	From    int
	Count   int
}
