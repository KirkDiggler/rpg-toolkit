// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// answerSource is where a landing's picked row came from: the routine (bound
// instance), the state it was in when it picked, and the list it picked from.
type answerSource struct {
	Routine string
	State   string
	List    AnswerKey
}
