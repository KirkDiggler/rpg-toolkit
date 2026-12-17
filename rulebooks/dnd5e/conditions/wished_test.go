// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later
package conditions_test

import (
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	"github.com/stretchr/testify/require"
)

// The wished files are six hand-written conditions written the way we wish
// they read, in the authored format that exists. The report says which load
// and, for the others, the words the rulebook refuses them with. The report
// file is produced by -update, never typed by hand.
var updateWished = flag.Bool("update", false, "rewrite testdata/wished/report.txt")

const wishedDir = "testdata/wished"

// wishedParts returns the file's parts in the order they are written, each
// as its raw JSON, so the report reads in the author's order.
func wishedParts(raw []byte) ([]string, map[string]jsontext.Value, error) {
	var top struct {
		Parts jsontext.Value `json:"parts"`
	}
	if err := jsonv2.Unmarshal(raw, &top); err != nil {
		return nil, nil, err
	}
	names, values := []string{}, map[string]jsontext.Value{}
	if len(top.Parts) == 0 {
		return names, values, nil
	}
	dec := jsontext.NewDecoder(bytes.NewReader(top.Parts))
	if _, err := dec.ReadToken(); err != nil {
		return nil, nil, err
	}
	for dec.PeekKind() != '}' {
		token, err := dec.ReadToken()
		if err != nil {
			return nil, nil, err
		}
		name := token.String()
		value, err := dec.ReadValue()
		if err != nil {
			return nil, nil, err
		}
		names = append(names, name)
		values[name] = value.Clone()
	}
	return names, values, nil
}

// refusalWords writes a refusal in our own words only. A refusal our code
// words is kept whole. One that comes from the JSON decoder is worded by the
// decoder differently from process to process, so its sentence is dropped and
// what it found is said from the error's structure: the unknown member's
// name, after whatever our own code put in front of it. Any other decoder
// refusal is not worded here; the report stops and says so.
func refusalWords(err error) (string, error) {
	var semantic *jsonv2.SemanticError
	if !errors.As(err, &semantic) {
		return err.Error(), nil
	}
	if !errors.Is(semantic.Err, jsonv2.ErrUnknownName) {
		return "", fmt.Errorf("a decoder refusal that is not an unknown name has no wording here: %w", err)
	}
	ours, found := strings.CutSuffix(err.Error(), semantic.Error())
	if !found {
		return "", fmt.Errorf("our words do not sit in front of the decoder's: %w", err)
	}
	return fmt.Sprintf("%sunknown word %q", ours, semantic.JSONPointer.LastToken()), nil
}

// wishedBlock asks the part validator about each part and the compiler about
// the whole file, and writes their refusals in our own words.
func wishedBlock(name string, raw []byte) (string, error) {
	names, values, err := wishedParts(raw)
	if err != nil {
		return "", err
	}
	lines := []string{}
	for _, part := range names {
		answer := "ok"
		var template dndfx.PartTemplate
		err := jsonv2.Unmarshal(values[part], &template, jsonv2.RejectUnknownMembers(true))
		if err == nil {
			_, err = dndfx.ValidatePartTemplate(&dndfx.ValidatePartTemplateInput{Template: template})
		}
		if err != nil {
			if answer, err = refusalWords(err); err != nil {
				return "", fmt.Errorf("part %q: %w", part, err)
			}
		}
		lines = append(lines, fmt.Sprintf("  part %q: %s", part, answer))
	}
	verdict, whole := "loads", "loads"
	if _, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: raw}); err != nil {
		verdict = "refused"
		if whole, err = refusalWords(err); err != nil {
			return "", fmt.Errorf("whole file: %w", err)
		}
	}
	lines = append(lines, "  whole file: "+whole)
	return name + ": " + verdict + "\n" + strings.Join(lines, "\n") + "\n", nil
}

func wishedReport(dir string) (string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return "", err
	}
	slices.Sort(files)
	blocks := []string{}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		block, err := wishedBlock(strings.TrimSuffix(filepath.Base(file), ".json"), raw)
		if err != nil {
			return "", fmt.Errorf("%s: %w", file, err)
		}
		blocks = append(blocks, block)
	}
	return strings.Join(blocks, "\n"), nil
}

func TestWishedConditionsReport(t *testing.T) {
	got, err := wishedReport(wishedDir)
	require.NoError(t, err)
	path := filepath.Join(wishedDir, "report.txt")
	if *updateWished {
		require.NoError(t, os.WriteFile(path, []byte(got), 0o644))
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err, "run with -update to write %s", path)
	require.Equal(t, string(want), got)
}

// A control, not expected to fail first: the same code path given a made-up
// kind says the file is refused and names the part.
func TestWishedReportRefusesAnUnknownKind(t *testing.T) {
	raw := []byte(`{"parts":{"fine":{"kind":"until_empty"},"odd":{"kind":"made_up_kind"}},"benefit_sets":{},"definitions":{"control":{"name":"Control","coordinator":"recipient","maintenance":[{"key":"empty","part":"fine"}],"benefits":[{"key":"odd","part":"odd"}]}}}`)
	block, err := wishedBlock("control", raw)
	require.NoError(t, err)
	require.Contains(t, block, "control: refused\n")
	require.Contains(t, block, `part "fine": ok`)
	require.Contains(t, block, `part "odd": unsupported effect template "made_up_kind"`)
	require.Contains(t, block, `whole file: parts["odd"]`)
}
