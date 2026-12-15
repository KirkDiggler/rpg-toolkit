package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"regexp"
	"strings"
)

const (
	architectureDir = "docs/architecture"
	proofMarker     = "<!-- check-proof -->"
	missingProof    = "the test was renamed or removed: find what proves this claim now and update the row, or mark the claim believed"
	testNamePattern = `Test[A-Z0-9][A-Za-z0-9_]*`
)

var (
	testName      = regexp.MustCompile(`^` + testNamePattern + `$`)
	proofTestName = regexp.MustCompile(`^(?:(?:` + testNamePattern + `/|\(\*[A-Za-z_][A-Za-z0-9_]*\)\.))?(` + testNamePattern + `)$`)
	inlineCode    = regexp.MustCompile("`([^`]+)`")
	detailsTag    = regexp.MustCompile(`</?details\b[^>]*>|</?summary\b[^>]*>`)
)

type proofRef struct {
	page, name, claim string
	line              int
}

// checkProofs counts cited occurrences, not distinct names. Resolve every
// occurrence so a renamed test points to each row a maintainer must revisit.
func checkProofs(repo fs.FS) (int, error) {
	var refs []proofRef
	var problems []error
	err := fs.WalkDir(repo, architectureDir, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && file == architectureDir+"/draw/testdata" {
			return fs.SkipDir
		}
		if entry.IsDir() || !entry.Type().IsRegular() || !strings.HasSuffix(file, ".md") {
			return nil
		}
		data, err := fs.ReadFile(repo, file)
		if err != nil {
			return err
		}
		found, firstProof := readProofRows(file, string(data))
		if firstProof > 0 && len(found) == 0 && strings.HasPrefix(file, architectureDir+"/components/") {
			problems = append(problems, fmt.Errorf("%s:%d: Proof blocks name zero Go tests; cite a test in a proof row", file, firstProof))
		}
		refs = append(refs, found...)
		return nil
	})
	if err != nil {
		return len(refs), fmt.Errorf("read architecture proof tables: %w", err)
	}
	if len(refs) == 0 {
		return 0, errors.Join(problems...)
	}
	tests, err := indexProofTests(repo)
	if err != nil {
		return len(refs), err
	}
	for _, ref := range refs {
		if _, ok := tests[ref.name]; ok {
			continue
		}
		message := missingProof
		if suggested := suggestTest(ref.name, tests); suggested != "" {
			message += fmt.Sprintf("; did you mean %s (%s)?", suggested, tests[suggested])
		}
		problems = append(problems, fmt.Errorf("%s:%d: %s (claim: %s): %s", ref.page, ref.line, ref.name, ref.claim, message))
	}
	return len(refs), errors.Join(problems...)
}

// Scan the guide's line-oriented tables, not other Markdown prose or fenced
// examples. Details can nest; a closing tag only closes its own block.
func readProofRows(file, text string) ([]proofRef, int) {
	var refs []proofRef
	var blocks []bool
	var firstProof, marked, fenceSize int
	var fence byte
	var summary bool
	for i, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if n := markdownFence(line); n > 0 {
			if fenceSize == 0 {
				fence, fenceSize = line[0], n
				marked = 0
			} else if line[0] == fence && n >= fenceSize && strings.TrimSpace(line[n:]) == "" {
				fenceSize = 0
			}
			continue
		}
		if fenceSize != 0 {
			continue
		}

		var tags bool
		blocks, summary, tags = proofDetails(line, blocks, summary)
		inProof := false
		for _, active := range blocks {
			inProof = inProof || active
		}
		if inProof && firstProof == 0 {
			firstProof = i + 1
		}
		if line == proofMarker {
			marked = 1
			continue
		}
		claim, tableRow := proofClaim(line)
		if !tableRow || tags {
			if line != "" || marked == 2 {
				marked = 0
			}
			continue
		}
		if !inProof && marked == 0 {
			continue
		}
		if marked != 0 {
			marked = 2
		}
		for _, code := range inlineCode.FindAllStringSubmatch(line, -1) {
			if name := proofTestName.FindStringSubmatch(code[1]); name != nil {
				refs = append(refs, proofRef{page: file, line: i + 1, claim: claim, name: name[1]})
			}
		}
	}
	return refs, firstProof
}

func markdownFence(line string) int {
	if len(line) < 3 || (line[0] != '`' && line[0] != '~') {
		return 0
	}
	n := len(line) - len(strings.TrimLeft(line, string(line[0])))
	if n < 3 {
		return 0
	}
	return n
}

func proofDetails(line string, blocks []bool, summary bool) ([]bool, bool, bool) {
	readSummary := func(text string) {
		if text = strings.TrimSpace(text); summary && len(blocks) > 0 && text != "" {
			blocks[len(blocks)-1] = strings.HasPrefix(text, "Proof")
			summary = false
		}
	}
	tags := detailsTag.FindAllStringIndex(line, -1)
	prev := 0
	for _, tag := range tags {
		readSummary(line[prev:tag[0]])
		switch text := line[tag[0]:tag[1]]; {
		case strings.HasPrefix(text, "<details"):
			blocks = append(blocks, false)
		case strings.HasPrefix(text, "</details") && len(blocks) > 0:
			blocks = blocks[:len(blocks)-1]
			summary = false
		case strings.HasPrefix(text, "<summary"):
			summary = true
		case strings.HasPrefix(text, "</summary"):
			summary = false
		}
		prev = tag[1]
	}
	readSummary(line[prev:])
	return blocks, summary, len(tags) != 0
}

func proofClaim(row string) (string, bool) {
	row = strings.TrimPrefix(row, "|")
	var inCode, escaped bool
	for i, c := range row {
		if escaped {
			escaped = false
			continue
		}
		switch c {
		case '\\':
			escaped = true
		case '`':
			inCode = !inCode
		case '|':
			if !inCode {
				return strings.TrimSpace(row[:i]), true
			}
		}
	}
	return "", false
}

func indexProofTests(repo fs.FS) (map[string]string, error) {
	tests := make(map[string]string)
	err := fs.WalkDir(repo, ".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case ".git", ".worktrees", "vendor", "testdata", "node_modules":
				return fs.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() || !strings.HasSuffix(file, "_test.go") {
			return nil
		}
		src, err := fs.ReadFile(repo, file)
		if err != nil {
			return err
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, src, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, decl := range parsed.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && testName.MatchString(fn.Name.Name) && tests[fn.Name.Name] == "" {
				tests[fn.Name.Name] = file
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("index Go proof tests: %w", err)
	}
	return tests, nil
}

func suggestTest(name string, tests map[string]string) string {
	best, score := "", 6
	for candidate := range tests {
		var rank int
		switch {
		case strings.EqualFold(name, candidate):
			rank = 0
		case strings.HasPrefix(candidate, name) || strings.HasSuffix(candidate, name):
			rank = 1
		default:
			if len(name)+3 < len(candidate) || len(candidate)+3 < len(name) {
				continue
			}
			distance := testNameDistance(name, candidate)
			if distance > 3 {
				continue
			}
			rank = 2 + distance
		}
		if rank < score || (rank == score && candidate < best) {
			best, score = candidate, rank
		}
	}
	return best
}

// Names admitted by testNamePattern are ASCII; each byte is one character.
func testNameDistance(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := range len(a) {
		diagonal := row[0]
		row[0] = i + 1
		for j := range len(b) {
			above := row[j+1]
			if a[i] != b[j] {
				diagonal++
			}
			row[j+1] = min(row[j]+1, above+1, diagonal)
			diagonal = above
		}
	}
	return row[len(b)]
}
