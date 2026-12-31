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
		require.True(t, reasons[why] || leafReasons[why], "line %q is no reason", why)
	}
}

// TestEveryOverrideNamesARulebookStatusAndAReason: a per-status line names
// a status on the rulebook's list and a reason it can end with.
func TestEveryOverrideNamesARulebookStatusAndAReason(t *testing.T) {
	require.NotEmpty(t, endedWordsOf)
	for name, lines := range endedWordsOf {
		require.True(t, RulebookGame().Has(name), "override for %q, which the rulebook does not have", name)
		for why, words := range lines {
			require.True(t, reasons[why] || leafReasons[why], "override %q/%q is no reason", name, why)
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
