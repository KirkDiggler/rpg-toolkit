// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
)

// told_test.go records what every test's players are TOLD — the act stream
// each commit delivers ([ActStream]) — and diffs two recordings, so a change
// that should not change what anyone is told (a refactor, a path flip) can be
// shown not to, scene by scene and reader by reader.
//
// # How to use it
//
// Record the suite once at each revision, each into its own new directory:
//
//	TOLD_DIR=/tmp/told-before go test -count=1 ./...   # at the base
//	TOLD_DIR=/tmp/told-after  go test -count=1 ./...   # at the change
//
// Every [Config] a test builds wraps its stream in [Told], so with TOLD_DIR
// set each batch is also appended to TOLD_DIR/<test>.jsonl, the test found
// on the call stack (a suite method is recorded as <Suite>.<Method>). Without
// TOLD_DIR nothing is recorded and Told hands the stream back unchanged.
// Then diff the two:
//
//	TOLD_A=/tmp/told-before TOLD_B=/tmp/told-after \
//	  go test -count=1 -run TestToldDiff .
//
// TestToldDiff (skipped unless both are set) writes TOLD_B/_diff.txt: the
// scenes whose told acts differ, and for each, every reader's acts as a
// unified diff. Session, act ids and times are dropped and ULIDs blanked, so
// two runs of an unchanged tree differ only in a scene that is itself
// non-deterministic. A test new to one side is listed, not diffed.
//
// Record a fresh directory each time: the recorder appends, and an old
// directory's files would be read as part of the new run.

var (
	toldDir   = os.Getenv("TOLD_DIR")
	toldMu    sync.Mutex
	toldTestR = regexp.MustCompile(`^session(?:_test)?\.(?:\(\*([A-Za-z0-9_]+)\)\.)?(Test[A-Za-z0-9_]+)`)
	toldULID  = regexp.MustCompile(`\b[0-9A-HJKMNP-TV-Z]{26}\b`)
)

// Told is the act stream a test's [Config] uses: stream itself, or, with
// TOLD_DIR set, stream with every batch it is handed also recorded (see this
// file's godoc).
func Told(stream ActStream) ActStream {
	if toldDir == "" {
		return stream
	}
	return toldStream{next: stream}
}

// toldStream records each batch, then hands it to the stream it wraps.
type toldStream struct{ next ActStream }

// PublishActs records acts under the running test's name and delivers them
// to the wrapped stream, returning its error.
func (s toldStream) PublishActs(ctx context.Context, acts []Act) error {
	toldRecord(acts)
	return s.next.PublishActs(ctx, acts)
}

// toldTestName is the outermost test function on the call stack, or "".
func toldTestName() string {
	pcs := make([]uintptr, 256)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(3, pcs)])
	name := ""
	for {
		f, more := frames.Next()
		fn := f.Function[strings.LastIndex(f.Function, "/")+1:]
		if m := toldTestR.FindStringSubmatch(fn); m != nil {
			name = m[2]
			if m[1] != "" {
				name = m[1] + "." + m[2]
			}
		}
		if !more {
			return name
		}
	}
}

// toldRecord appends one batch to its test's file; a failure to record is
// ignored, so recording never fails a test.
func toldRecord(acts []Act) {
	if len(acts) == 0 {
		return
	}
	name := toldTestName()
	if name == "" {
		name = "_unknown"
	}
	toldMu.Lock()
	defer toldMu.Unlock()
	f, err := os.OpenFile(filepath.Join(toldDir, name+".jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	for _, a := range acts {
		if b, err := json.Marshal(a); err == nil {
			_, _ = f.Write(append(b, '\n'))
		}
	}
}

// toldLines reads one recording into each reader's acts, one normalized
// line each, in told order.
func toldLines(path string) (map[string][]string, error) {
	f, err := os.Open(path) //nolint:gosec // a recording the caller named
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	out := map[string][]string{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		var a map[string]any
		if json.Unmarshal(sc.Bytes(), &a) != nil {
			continue
		}
		reader, _ := a["Recipient"].(string)
		for _, k := range []string{"Session", "ID", "At", "Recipient"} {
			delete(a, k)
		}
		b, _ := json.Marshal(a)
		out[reader] = append(out[reader], toldULID.ReplaceAllString(string(b), "<ulid>"))
	}
	return out, sc.Err()
}

// toldUnified is a line diff of a against b, "-" for a's only and "+" for
// b's only, the lines both share kept as context, from a longest common
// subsequence.
func toldUnified(a, b []string) []string {
	n, m := len(a), len(b)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var out []string
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && a[i] == b[j]:
			out = append(out, "  "+a[i])
			i, j = i+1, j+1
		case j < m && (i == n || lcs[i][j+1] >= lcs[i+1][j]):
			out = append(out, "+ "+b[j])
			j++
		default:
			out = append(out, "- "+a[i])
			i++
		}
	}
	return out
}

// TestToldDiff diffs two recordings (see this file's godoc); it is skipped
// unless TOLD_A and TOLD_B are both set.
func TestToldDiff(t *testing.T) {
	dirA, dirB := os.Getenv("TOLD_A"), os.Getenv("TOLD_B")
	if dirA == "" || dirB == "" {
		t.Skip("set TOLD_A and TOLD_B to two recordings to diff them")
	}
	scenes := map[string]int{}
	for i, dir := range []string{dirA, dirB} {
		files, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			scenes[strings.TrimSuffix(filepath.Base(f), ".jsonl")] |= 1 << i
		}
	}
	names := make([]string, 0, len(scenes))
	for name := range scenes {
		names = append(names, name)
	}
	sort.Strings(names)

	var report strings.Builder
	differ := 0
	for _, name := range names {
		if scenes[name] != 3 {
			fmt.Fprintf(&report, "== %s: recorded only in %s\n", name, map[int]string{1: "A", 2: "B"}[scenes[name]])
			continue
		}
		a, err := toldLines(filepath.Join(dirA, name+".jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		b, err := toldLines(filepath.Join(dirB, name+".jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		readers := map[string]bool{}
		for r := range a {
			readers[r] = true
		}
		for r := range b {
			readers[r] = true
		}
		sorted := make([]string, 0, len(readers))
		for r := range readers {
			sorted = append(sorted, r)
		}
		sort.Strings(sorted)
		header := false
		for _, r := range sorted {
			if strings.Join(a[r], "\n") == strings.Join(b[r], "\n") {
				continue
			}
			if !header {
				fmt.Fprintf(&report, "== %s\n", name)
				header, differ = true, differ+1
			}
			fmt.Fprintf(&report, "-- reader %q\n", r)
			for _, line := range toldUnified(a[r], b[r]) {
				if line[0] != ' ' {
					report.WriteString(line + "\n")
				}
			}
		}
	}
	out := filepath.Join(dirB, "_diff.txt")
	if err := os.WriteFile(out, []byte(report.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d of %d scenes differ; report in %s", differ, len(names), out)
}
