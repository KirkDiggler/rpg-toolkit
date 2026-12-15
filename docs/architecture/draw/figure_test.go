package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestRowWidth(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  string
	}{
		{"1234", ""}, // Control: ends exactly 6 px before the right edge.
		{"12345", `drawing width, box Note: row "Key" value overruns by 7.25 px`},
	} {
		f := figure{name: "width", boxes: []box{{kind: noteBox, title: "Note", w: 82, nameWidth: 35, rows: []row{{name: "Key", value: tc.value}}}}}
		_, err := f.render(os.DirFS("."))
		switch {
		case tc.want == "":
			if err != nil {
				t.Fatalf("fitting control: %v", err)
			}
		case err == nil || err.Error() != tc.want:
			t.Errorf("error = %v; want %q", err, tc.want)
		default:
			t.Log(err)
		}
	}
}

func TestBoxKinds(t *testing.T) {
	f := figure{name: "kinds", file: "docs/architecture/draw/kinds.go", width: 600, height: 300, boxes: []box{
		{ref: typeRef{fixtureDir, "Record"}, layer: 1, w: 280, nameWidth: 60, rows: []row{{name: "A", value: "not a type"}}},
		{kind: exampleBox, ref: typeRef{fixtureDir, "Record"}, title: "Example Record", layer: 2, y: 80, w: 280, nameWidth: 60, rows: []row{{name: "A", value: "3 < 4"}}},
		{kind: noteBox, title: "Note", layer: 3, y: 160, w: 280, nameWidth: 60, rows: []row{{name: "Free", value: "not a field"}}},
	}}
	repo := os.DirFS(".")
	got, err := f.render(repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{`class="bx"`, `class="bx note"`, `.bx.note { stroke-dasharray:`, `class="ttl note"`, `>shape.Record</text>`, `>int</text>`, `>3 &lt; 4</text>`, `>Free</text>`} {
		if !bytes.Contains(got, []byte(fragment)) {
			t.Errorf("SVG missing %s", fragment)
		}
	}
	if bytes.Count(got, []byte(`class="bx note"`)) != 1 || bytes.Count(got, []byte(`class="bx"`)) != 2 || bytes.Contains(got, []byte("not a type")) {
		t.Error("expected only the note to be dashed and the type box to ignore the supplied value")
	}

	f.boxes[1].rows[0].name = "Deleted"
	_, err = f.render(repo)
	if err == nil || !strings.Contains(err.Error(), `drawing kinds, box Example Record: type testdata/shape.Record has no field "Deleted"; current fields: A, B, URL, Values, Box; edit docs/architecture/draw/kinds.go, then run go -C docs/architecture/draw run .`) {
		t.Errorf("example let an unknown field through or failed without repair instructions: %v", err)
	}
}

func TestMissingSourceRepair(t *testing.T) {
	for _, tc := range []struct {
		ref   typeRef
		title string
		rows  []row
		want  string
	}{
		{typeRef{fixtureDir, "Unknown"}, "Unknown source", nil, `drawing fixture, box Unknown source: type testdata/shape.Unknown not found; no fields to list; edit docs/architecture/draw/fixture.go, then run go -C docs/architecture/draw run .`},
		{typeRef{"testdata/absent", "Unknown"}, "Unknown source", nil, `drawing fixture, box Unknown source: type testdata/absent.Unknown: cannot read source directory "testdata/absent"; no fields to list:`},
		{typeRef{fixtureDir, "Record"}, "", []row{{name: "FormerField"}}, `drawing fixture, box shape.Record: type testdata/shape.Record has no field "FormerField"; current fields: A, B, URL, Values, Box`},
	} {
		f := figure{name: "fixture", file: "docs/architecture/draw/fixture.go", boxes: []box{{ref: tc.ref, title: tc.title, rows: tc.rows}}}
		_, err := f.render(os.DirFS("."))
		if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.HasSuffix(err.Error(), `; edit docs/architecture/draw/fixture.go, then run go -C docs/architecture/draw run .`) {
			t.Errorf("error = %v; want %q with repair instructions", err, tc.want)
		} else {
			t.Log(checkFailure(err))
		}
	}
}

func TestDrawingDeterministic(t *testing.T) {
	f := figure{name: "repeat", width: 280, height: 160, boxes: []box{
		{kind: noteBox, title: "Zulu", w: 150},
		{kind: noteBox, title: "Alfa", y: 80, w: 150},
	}}
	repo := os.DirFS(".")
	first, err := f.render(repo)
	if err != nil {
		t.Fatal(err)
	}
	second, err := f.render(repo)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Error("drawing twice did not yield identical bytes")
	}
	zulu, alfa := bytes.Index(first, []byte(">Zulu</text>")), bytes.Index(first, []byte(">Alfa</text>"))
	if zulu < 0 || alfa <= zulu {
		t.Error("boxes were not emitted in drawing order")
	}
}
