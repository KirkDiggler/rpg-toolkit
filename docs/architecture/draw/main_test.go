package main

import (
	"os"
	"testing"
	"testing/fstest"
)

func TestCommittedDrawings(t *testing.T) {
	start, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := run(start, []string{"-check"}); err != nil {
		t.Fatal(err)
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
			t.Log(err)
		}
	}
	if err := checkSVG(repo, "example", file, []byte("old drawing")); err != nil {
		t.Fatalf("matching-file control: %v", err)
	}
}
