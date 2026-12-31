// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	effects "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// TestEveryReasonAStatusCanEndWithHasWords is the sweep: every reason an
// ending may write ([reasons]) and every reason the leaf reports itself
// ([leafReasons]) has words, so a reason added without words fails here.
// The words are never the id and never empty.
func TestEveryReasonAStatusCanEndWithHasWords(t *testing.T) {
	all := map[effects.Value]bool{}
	for why := range reasons {
		all[why] = true
	}
	for why := range leafReasons {
		all[why] = true
	}
	for why := range hostReasons {
		all[why] = true
	}
	require.NotEmpty(t, all)
	for why := range all {
		out, err := RulebookGame().EndedWords(&EndedWordsInput{Status: "blessed", Why: why})
		require.NoError(t, err, "reason %q", why)
		require.NotEmpty(t, out.Words, "reason %q", why)
		require.NotEqual(t, string(why), out.Words, "reason %q falls back to its id", why)
		require.NotContains(t, out.Words, "_", "reason %q reads as an id", why)
	}
}

// TestEveryEndedWordsLineIsAReason: the table words nothing that is not a
// reason, so a renamed reason cannot leave a stale line behind.
func TestEveryEndedWordsLineIsAReason(t *testing.T) {
	for why := range endedWords {
		require.True(t, reasons[why] || leafReasons[why] || hostReasons[why], "line %q is no reason", why)
	}
}

// TestEveryOverrideNamesARulebookStatusAndAReason: a per-status line names
// a status on the rulebook's list and a reason it can end with.
func TestEveryOverrideNamesARulebookStatusAndAReason(t *testing.T) {
	require.NotEmpty(t, endedWordsOf)
	for name, lines := range endedWordsOf {
		require.True(t, RulebookGame().Has(name), "override for %q, which the rulebook does not have", name)
		for why, words := range lines {
			require.True(t, reasons[why] || leafReasons[why] || hostReasons[why], "override %q/%q is no reason", name, why)
			require.NotEmpty(t, words)
		}
	}
}

// TestEveryEndingOfEveryRulebookStatusIsWorded: every Why a rulebook
// status's own endings or End steps write is worded for that status. An End
// that passes on its own status's reason (as_ended, as_kept_ended) writes
// none of its own.
func TestEveryEndingOfEveryRulebookStatusIsWorded(t *testing.T) {
	for _, st := range Rulebook() {
		if RulebookGame().Quiet(st.Name) {
			continue // Never worded: no player is told of it (ErrQuiet).
		}
		var whys []effects.Value
		for _, ending := range st.Ends {
			why := ending.Why
			if why == "" {
				why = effects.ByRule
			}
			whys = append(whys, why)
		}
		for _, effect := range st.Effects {
			for _, do := range effect.Do {
				end, ok := do.(End)
				if !ok || end.Why == WhyAsEnded || end.Why == WhyAsKeptEnded {
					continue
				}
				why := end.Why
				if why == "" {
					why = effects.Ended
				}
				whys = append(whys, why)
			}
		}
		for _, why := range whys {
			out, err := RulebookGame().EndedWords(&EndedWordsInput{Status: st.Name, Why: why})
			require.NoError(t, err, "%s ending %q", st.Name, why)
			require.False(t, strings.TrimSpace(out.Words) == "", "%s ending %q", st.Name, why)
		}
	}
}

// endedLines is every line a player can read: every reason's and every
// override's, named for a failure.
func endedLines() map[string]string {
	lines := map[string]string{}
	for why, words := range endedWords {
		lines[string(why)] = words
	}
	for name, overrides := range endedWordsOf {
		for why, words := range overrides {
			lines[name+"/"+string(why)] = words
		}
	}
	return lines
}

// TestEveryLineSpeaksInTheVoiceItClaims: every line is a clause that reads
// after "<Title> ended: " for its holder and for anyone who saw it: it
// starts lower case, ends with no stop, and never says "you".
func TestEveryLineSpeaksInTheVoiceItClaims(t *testing.T) {
	for name, words := range endedLines() {
		require.NotEmpty(t, words, name)
		first := words[:1]
		require.Equal(t, strings.ToLower(first), first, "%s starts upper case: %q", name, words)
		require.False(t, strings.HasSuffix(words, "."), "%s ends with a stop: %q", name, words)
		for _, word := range strings.Fields(strings.ToLower(words)) {
			word = strings.Trim(word, ",;:'")
			require.NotContains(t, []string{"you", "your", "yours", "you're", "yourself"}, word,
				"%s speaks to the reader: %q", name, words)
		}
	}
}

// TestAPassedOnReasonReadsTrueForWhoeverItPassesTo: a reason one status's
// ending hands to the statuses it ends (a lasting spell's [WhyAsEnded], a
// kept record's [keptPassesOn]) is read on its targets, whose holder is not
// the one who rested or whose turn came: its line names no holder.
func TestAPassedOnReasonReadsTrueForWhoeverItPassesTo(t *testing.T) {
	passed := map[effects.Value]bool{}
	for why := range keptPassesOn {
		passed[why] = true
	}
	for _, st := range Rulebook() {
		passesOn := false
		for _, effect := range st.Effects {
			for _, do := range effect.Do {
				if end, ok := do.(End); ok && end.Why == WhyAsEnded {
					passesOn = true
				}
			}
		}
		if !passesOn {
			continue
		}
		for _, ending := range st.Ends {
			// What ends with nothing left carrying its link passes its
			// reason to no one.
			if ending.Why != ReasonMembersEmpty {
				passed[ending.Why] = true
			}
		}
	}
	require.NotEmpty(t, passed)
	for why := range passed {
		require.NotContains(t, endedWords[why], "its holder", "passed-on reason %q names a holder", why)
	}
}

// TestAHostsReasonIsNoAuthorsWord: the reasons a host ends a status with
// ([hostReasons]: a place closed, a giving remade) are worded, and an author
// cannot write one: they are no ending's Why ([reasons]).
func TestAHostsReasonIsNoAuthorsWord(t *testing.T) {
	require.NotEmpty(t, hostReasons)
	for why := range hostReasons {
		require.False(t, reasons[why], "%q is an author's reason too", why)
		require.False(t, leafReasons[why], "%q is the leaf's", why)
	}
	require.True(t, hostReasons[ReasonClosed])
	require.True(t, hostReasons[ReasonRestarted])
}
