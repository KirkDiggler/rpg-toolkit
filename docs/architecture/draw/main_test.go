package main

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func TestCommittedDrawings(t *testing.T) {
	if err := draw(openTestRepo(t), true); err != nil {
		t.Fatal(checkFailure(err))
	}
}

func openTestRepo(t *testing.T) *os.Root {
	t.Helper()
	start, err := os.Getwd()
	if err != nil {
		t.Fatal(checkFailure(err))
	}
	root, err := findRoot(start)
	if err != nil {
		t.Fatal(checkFailure(err))
	}
	repo, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(checkFailure(err))
	}
	t.Cleanup(func() {
		if err := repo.Close(); err != nil {
			t.Error(checkFailure(err))
		}
	})
	return repo
}

func TestCheckFailureExplainsWhatRan(t *testing.T) {
	const header = "An architecture drawing or proof no longer matches the code. This is docs/architecture/draw: see docs/architecture/draw/README.md.\n"
	err := run("", []string{"-check", "unexpected"})
	if err == nil || !strings.HasPrefix(err.Error(), header+"unexpected arguments") {
		t.Fatalf("check error = %v; want the check header followed by the argument error", err)
	}
	err = run("", []string{"unexpected"})
	if err == nil || strings.HasPrefix(err.Error(), header) {
		t.Fatalf("generator error = %v; want an argument error without the check header", err)
	}
}

func TestStaleDrawing(t *testing.T) {
	const file = "docs/architecture/drawings/example.svg"
	repo := fstest.MapFS{file: {Data: []byte("old drawing")}}
	for _, tc := range []struct{ file, want string }{
		{file, "drawing example: docs/architecture/drawings/example.svg differs; run go -C docs/architecture/draw run . and commit the changed files"},
		{"docs/architecture/drawings/missing.svg", "drawing example: docs/architecture/drawings/missing.svg is missing; run go -C docs/architecture/draw run . and commit the changed files"},
	} {
		err := checkSVG(repo, "example", tc.file, []byte("new drawing"))
		if err == nil || err.Error() != tc.want {
			t.Errorf("error = %v; want %q", err, tc.want)
		} else {
			t.Log(checkFailure(err))
		}
	}
	if err := checkSVG(repo, "example", file, []byte("old drawing")); err != nil {
		t.Fatalf("matching-file control: %v", err)
	}
}
