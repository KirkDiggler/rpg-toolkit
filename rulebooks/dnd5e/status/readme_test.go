// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ReadmeSuite holds README.md to the code: every example on it compiles and
// is given, its word table is the released one, and every link on it names
// a file that exists.
type ReadmeSuite struct {
	suite.Suite
	readme string
}

func TestReadmeSuite(t *testing.T) { suite.Run(t, new(ReadmeSuite)) }

func (s *ReadmeSuite) SetupSuite() {
	b, err := os.ReadFile("README.md")
	s.Require().NoError(err)
	s.readme = string(b)
}

// battleFury is the README's status written in Go, verbatim between the
// markers; TestTheGoExampleIsThisOne holds the README to it.
//
// readme:go begin
var battleFury = status.Status{
	Name:  "battle_fury",
	Title: "Battle fury",
	Again: effects.Replace,
	Ends: []effects.Ending{
		{On: []effects.Subject{status.LongRest}, Why: status.ReasonRested},
	},
	Effects: []status.Effect{{
		Name: "hits harder", On: []effects.Subject{status.Damage},
		When: []effects.When{{status.FacetReach: {status.Melee}}},
		Do:   []status.Do{status.Bonus{Amount: 2}},
	}},
}

// readme:go end

var (
	jsonBlock = regexp.MustCompile("(?s)((?:<!-- give: [^\n]*-->\n)*)```json\n(.*?)```")
	giveLine  = regexp.MustCompile(`<!-- give: (\S+)(?: (\{.*\}))? -->`)
	goBlock   = regexp.MustCompile("(?s)```go\n(.*?)```")
	link      = regexp.MustCompile(`\]\(([^)]+)\)`)
)

// giving is one giving the README names above an example.
type giving struct {
	id   string
	with map[string]any
}

// examples is every JSON example on the page as one world's list, and the
// givings each names.
func (s *ReadmeSuite) examples() (map[string]json.RawMessage, []giving) {
	world := map[string]json.RawMessage{}
	var givings []giving
	for _, m := range jsonBlock.FindAllStringSubmatch(s.readme, -1) {
		var block map[string]json.RawMessage
		s.Require().NoError(json.Unmarshal([]byte(m[2]), &block), "an example is a world's list: %s", m[2])
		for id, words := range block {
			_, dup := world[id]
			s.Require().False(dup, "two examples write %q", id)
			world[id] = words
		}
		for _, g := range giveLine.FindAllStringSubmatch(m[1], -1) {
			var with map[string]any
			if g[2] != "" {
				s.Require().NoError(json.Unmarshal([]byte(g[2]), &with))
			}
			givings = append(givings, giving{id: g[1], with: with})
		}
	}
	return world, givings
}

func (s *ReadmeSuite) TestEveryExampleIsCheckedClean() {
	world, _ := s.examples()
	s.Require().NotEmpty(world)
	for id := range world {
		s.Empty(status.CheckWorld(world, id), "%s checks clean", id)
	}
}

func (s *ReadmeSuite) TestEveryExampleIsGiven() {
	world, givings := s.examples()
	g, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), World: world})
	s.Require().NoError(err)
	given := map[string]bool{}
	for _, gv := range givings {
		_, err := g.Give(&status.GiveInput{ID: gv.id, With: gv.with})
		s.NoError(err, "%s is given", gv.id)
		given[gv.id] = true
	}
	for id := range world {
		s.True(given[id], "the page gives %s", id)
	}
}

func (s *ReadmeSuite) TestTheExamplesSayWhatThePageSays() {
	world, _ := s.examples()
	g, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), World: world})
	s.Require().NoError(err)

	words, refused, err := g.RefusesGiving([]status.Data{{ID: "drunk"}}, "drunk")
	s.Require().NoError(err)
	s.True(refused)
	s.Equal("already drunk", words)

	record, ok := g.KeptRecordOf("blessing")
	s.True(ok)
	s.Equal("blessing-kept", record)

	for id, want := range map[string]effects.Again{
		"asleep": effects.Overlap, "shaken": effects.Replace, "well_fed": effects.Stack,
	} {
		again, err := g.AgainOf(id)
		s.Require().NoError(err)
		s.Equal(want, again, id)
	}

	for _, id := range []string{"fog", "hearth_fire"} {
		place, err := g.ForPlaces(id)
		s.Require().NoError(err)
		s.True(place, "%s is a place's", id)
	}

	_, err = g.Give(&status.GiveInput{ID: "feast"})
	s.ErrorIs(err, status.ErrNothingGiven, "a feast that names no place is refused")
}

func (s *ReadmeSuite) TestTheGoExampleIsThisOne() {
	m := goBlock.FindAllStringSubmatch(s.readme, -1)
	s.Require().Len(m, 1, "the page has one Go example")
	src, err := os.ReadFile("readme_test.go")
	s.Require().NoError(err)
	text := string(src)
	begin := strings.Index(text, "// readme:go begin\n")
	end := strings.Index(text, "\n// readme:go end")
	s.Require().True(begin >= 0 && end > begin)
	s.Equal(strings.TrimSpace(text[begin+len("// readme:go begin\n"):end]), strings.TrimSpace(m[0][1]))

	g, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), battleFury)})
	s.Require().NoError(err)
	out, err := g.Give(&status.GiveInput{ID: "battle_fury"})
	s.Require().NoError(err)
	s.Equal("Battle fury", out.Status.Title)
}

func (s *ReadmeSuite) TestTheWordTableIsTheReleasedOne() {
	var want []string
	for _, w := range status.Words(&status.WordsInput{}).Words {
		want = append(want, fmt.Sprintf("| %s | `%s` |", w.Place, w.Word))
	}
	var got []string
	for _, line := range strings.Split(s.readme, "\n") {
		if m := regexp.MustCompile("^\\| ([a-z ]+) \\| `([a-z_]+)` \\|").FindStringSubmatch(line); m != nil {
			got = append(got, fmt.Sprintf("| %s | `%s` |", m[1], m[2]))
		}
	}
	s.Equal(want, got)
	for _, w := range status.Words(&status.WordsInput{}).Words {
		s.Contains(s.readme, w.Label, "the page says %s as the table does", w.Word)
	}
	s.Equal(valuesColumns(status.Words(&status.WordsInput{}).Words), s.readmeValuesColumns(), "the page lists each word's values as the table does")
}

// valuesColumns is each released word that takes values, keyed by place and
// word, with its value words in order.
func valuesColumns(words []status.Word) map[string][]string {
	out := map[string][]string{}
	for _, w := range words {
		if len(w.Values) == 0 {
			continue
		}
		key := fmt.Sprintf("%s %s", w.Place, w.Word)
		for _, v := range w.Values {
			out[key] = append(out[key], v.Word)
		}
	}
	return out
}

// readmeValuesColumns is each table row's values column, keyed by place and
// word: the backticked words in its third column ("one of: `a`, `b`").
func (s *ReadmeSuite) readmeValuesColumns() map[string][]string {
	row := regexp.MustCompile("^\\| ([a-z ]+) \\| `([a-z_]+)` \\| ([^|]*) \\|")
	value := regexp.MustCompile("`([^`]+)`")
	out := map[string][]string{}
	for _, line := range strings.Split(s.readme, "\n") {
		m := row.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		key := m[1] + " " + m[2]
		for _, v := range value.FindAllStringSubmatch(m[3], -1) {
			out[key] = append(out[key], v[1])
		}
	}
	return out
}

func (s *ReadmeSuite) TestEveryLinkNamesAFileThatExists() {
	for _, m := range link.FindAllStringSubmatch(s.readme, -1) {
		target := m[1]
		if strings.Contains(target, "://") || strings.HasPrefix(target, "#") {
			continue
		}
		target, _, _ = strings.Cut(target, "#")
		_, err := os.Stat(filepath.FromSlash(target))
		s.NoError(err, "the page links %s", m[1])
	}
}
