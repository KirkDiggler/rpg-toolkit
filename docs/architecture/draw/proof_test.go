package main

import (
	"testing"
	"testing/fstest"
)

const (
	proofPage  = "docs/architecture/components/example.md"
	proofGo    = "rules/rules_test.go"
	proofTable = "| Claim | Proof |\n|---|---|\n"
)

func TestCommittedProofs(t *testing.T) {
	count, err := checkProofs(openTestRepo(t).FS())
	t.Logf("Checked %d architecture proof test names.", count)
	if err != nil {
		t.Fatal(checkFailure(err))
	}
}

func TestProofTables(t *testing.T) {
	const source = `package rules
import "testing"
func TestExisting(t *testing.T) {}
type RulesSuite struct{}
func (*RulesSuite) TestHeld_2() {}
func Test7Rounds(t *testing.T) {}
func Testament(t *testing.T) {}
`
	const fixtures = "<details><summary>Proof: 1 claim</summary>\n\n" + proofTable
	const end = "\n</details>\n"
	for _, tc := range []struct {
		name, page, want string
		count            int
	}{
		{
			name: "control",
			page: "Outside the table: `TestNotAnAssertion`.\n\n" + fixtures +
				"| A row is proved. | `TestExisting`; `Testament`; `Test7Rounds` |\n" + end,
			count: 2,
		},
		{
			name: "missing",
			page: fixtures + "| An ordinary claim. | `TestVanished` |\n" + end,
			want: "docs/architecture/components/example.md:5: TestVanished (claim: An ordinary claim.): " +
				"the test was renamed or removed: find what proves this claim now and update the row, or mark the claim believed",
			count: 1,
		},
		{
			name: "suite method",
			page: "<details>\n<summary>Proof: 1 claim</summary>\n\n" + proofTable +
				"| A suite assertion. | `TestHeld_2`, `TestRulesSuite/TestHeld_2`, `(*RulesSuite).TestHeld_2` |\n" + end,
			count: 3,
		},
		{
			name: "near misses",
			page: fixtures + "| A test has three spellings. | `TestEXISTING`, `TestEx`, `TestExistign` |\n" + end,
			want: "docs/architecture/components/example.md:5: TestEXISTING (claim: A test has three spellings.): " +
				"the test was renamed or removed: find what proves this claim now and update the row, or mark the claim believed; did you mean TestExisting (rules/rules_test.go)?\n" +
				"docs/architecture/components/example.md:5: TestEx (claim: A test has three spellings.): " +
				"the test was renamed or removed: find what proves this claim now and update the row, or mark the claim believed; did you mean TestExisting (rules/rules_test.go)?\n" +
				"docs/architecture/components/example.md:5: TestExistign (claim: A test has three spellings.): " +
				"the test was renamed or removed: find what proves this claim now and update the row, or mark the claim believed; did you mean TestExisting (rules/rules_test.go)?",
			count: 3,
		},
		{
			name: "marked table",
			page: "<!-- check-proof -->\n\n" + proofTable + "| One marked row. | `TestExisting` |\n\n" +
				proofTable + "| An unmarked row. | `TestIgnored` |\n",
			count: 1,
		},
		{
			name: "component with no names",
			page: "<!-- a source-only component -->\n\n" + fixtures + "| Something is believed. | believed |\n" + end,
			want: "docs/architecture/components/example.md:3: Proof blocks name zero Go tests; cite a test in a proof row",
		},
		{
			name: "excluded source directories",
			page: fixtures + "| Excluded files do not prove this. | `TestHidden` |\n" + end,
			want: "docs/architecture/components/example.md:5: TestHidden (claim: Excluded files do not prove this.): " +
				"the test was renamed or removed: find what proves this claim now and update the row, or mark the claim believed",
			count: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := fstest.MapFS{
				proofPage: {Data: []byte(tc.page)},
				proofGo:   {Data: []byte(source)},
				"docs/architecture/draw/testdata/ignored.md": {Data: []byte(fixtures + "| A fixture. | `TestNeverIndexed` |\n" + end)},
			}
			const hidden = "package rules\nfunc TestHidden() {}\n"
			for _, dir := range []string{"vendor", "nested/.worktrees", "nested/testdata", "node_modules"} {
				repo[dir+"/hidden_test.go"] = &fstest.MapFile{Data: []byte(hidden)}
			}
			repo["rules/hidden.go"] = &fstest.MapFile{Data: []byte(hidden)}
			repo["rules/not_a_declaration_test.go"] = &fstest.MapFile{Data: []byte("package rules\n// func TestHidden() {}\n")}
			count, err := checkProofs(repo)
			var got string
			if err != nil {
				got = err.Error()
			}
			if count != tc.count || got != tc.want {
				t.Fatalf("checked %d (want %d)\nerror:\n%s\nwant:\n%s", count, tc.count, got, tc.want)
			}
			if err != nil {
				t.Log(checkFailure(err))
			}
		})
	}
}
