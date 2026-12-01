// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

// notes_test.go is "trace one note" (rpg-project#1001): from connections
// alone, what gives a topic, who comes to note it and how, about whom, and
// what reads it.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

// notePointer reports whether a statement repeats another's under a hub or
// as a way past a holder, rather than giving or reading a note itself.
func notePointer(st readback.Statement) bool {
	k := string(st.Kind)
	return k == "topic" || strings.HasPrefix(k, "topic.") || strings.HasPrefix(k, "fact.") || strings.HasPrefix(k, "place.way")
}

// edgesAt is st's connections of kind and role at topic.
func edgesAt(st readback.Statement, kind, role, topic string) []readback.Connection {
	var out []readback.Connection
	for _, c := range st.Connects {
		if c.Kind == kind && c.Role == role && c.At == topic {
			out = append(out, c)
		}
	}
	return out
}

// TestEveryNoteGivenOrReadSaysWho: over every content file, every statement
// that gives a topic says whom it is about, which taker words take it (with
// their way) and which creatures can come to note it; every statement that
// reads one says whom it asks about.
func TestEveryNoteGivenOrReadSaysWho(t *testing.T) {
	files, err := filepath.Glob("../testdata/*.yaml")
	require.NoError(t, err)
	more, err := filepath.Glob("testdata/*.yaml")
	require.NoError(t, err)
	gives, reads := 0, 0
	for _, f := range append(files, more...) {
		var rb *readback.ReadBack
		if filepath.Base(f) == filepath.Base(castlePath) {
			_, rb = theCastle(t)
		} else {
			raw, err := os.ReadFile(f)
			require.NoError(t, err)
			if rb, err = readback.Of(raw); err != nil {
				continue
			}
		}
		for _, st := range rb.Statements() {
			for _, c := range st.Connects {
				if c.Kind != "topic" {
					continue
				}
				where := fmt.Sprintf("%s %s %s", filepath.Base(f), st.Kind, st.Path)
				switch c.Role {
				case "grants":
					gives++
					require.Len(t, edgesAt(st, readback.ConnWho, "about", c.ID), 1, "%s: whom %s is about", where, c.ID)
					require.NotEmpty(t, edgesAt(st, readback.ConnWho, "takes", c.ID), "%s: who takes %s", where, c.ID)
					for _, n := range edgesAt(st, "creature", readback.RoleMayNote, c.ID) {
						require.NotEmpty(t, n.Is, "%s: the way %s comes by %s", where, n.ID, c.ID)
					}
				case "asks", "wakes-on":
					reads++
					require.Len(t, edgesAt(st, readback.ConnWho, "about", c.ID), 1, "%s: whom the read of %s asks about", where, c.ID)
				}
			}
		}
	}
	require.Positive(t, gives)
	require.Positive(t, reads)
}
