package main

import (
	"os"
	"strings"
	"testing"
)

func TestCodeBoxTitles(t *testing.T) {
	for _, tc := range []struct {
		kind  boxKind
		name  string
		title string
		want  string
	}{
		{typeBox, "Enabled", "", "shape.Enabled"},
		{exampleBox, "Record", "", "shape.Record"},
		{constantsBox, "Color", "", "shape.Color string"},
		{constantsBox, "Color", "Color choices", "Color choices"},
		{exampleBox, "Record", "Example: shape.Record", "Example: shape.Record"},
	} {
		b := box{kind: tc.kind, ref: typeRef{fixtureDir, tc.name}, title: tc.title, w: 320}
		f := figure{name: "titles", boxes: []box{b}}
		svg, err := f.render(os.DirFS("."))
		if err != nil || !strings.Contains(string(svg), ">"+tc.want+"</text>") {
			t.Errorf("title for %s with override %q: SVG did not contain %q (%v)", tc.name, tc.title, tc.want, err)
		}
	}
}

func TestExampleHeaderMarksValues(t *testing.T) {
	f := figure{name: "example", boxes: []box{
		{kind: typeBox, ref: typeRef{fixtureDir, "Record"}, w: 260},
		{kind: exampleBox, ref: typeRef{fixtureDir, "Record"}, x: 20, y: 80, w: 260},
		{kind: constantsBox, ref: typeRef{fixtureDir, "Color"}, y: 160, w: 260},
		{kind: noteBox, title: "Note", y: 240, w: 260},
	}}
	svg, err := f.render(os.DirFS("."))
	if err != nil {
		t.Fatal(err)
	}
	const tag = `<text class="values" x="268" y="99" text-anchor="end">values</text>`
	if !strings.Contains(string(svg), tag) || strings.Count(string(svg), ">values</text>") != 1 {
		t.Error("expected exactly one values tag at the right edge of the example's header")
	}
}

func TestExampleHeaderReservesSpace(t *testing.T) {
	f := figure{name: "narrow", boxes: []box{{ref: typeRef{fixtureDir, "Record"}, w: 128}}}
	repo := os.DirFS(".")
	if _, err := f.render(repo); err != nil {
		t.Fatalf("type box control: %v", err)
	}
	f.boxes[0].kind = exampleBox
	_, err := f.render(repo)
	if err == nil || !strings.Contains(err.Error(), `title "shape.Record" overruns by`) {
		t.Errorf("expected a title overrun when the tag needs room, got %v", err)
	}
}

func TestCodeBoxTitleRequiresTypeName(t *testing.T) {
	for _, kind := range []boxKind{typeBox, exampleBox, constantsBox} {
		name := "Record"
		if kind == constantsBox {
			name = "Color"
		}
		b := box{kind: kind, ref: typeRef{fixtureDir, name}, title: name + "ings", w: 320}
		f := figure{name: "titles", file: "titles.go", boxes: []box{b}}
		_, err := f.render(os.DirFS("."))
		want := `drawing titles, box ` + b.title + `: title must contain the type name "` + name + `"; edit titles.go, then run go -C docs/architecture/draw run .`
		if err == nil || err.Error() != want {
			t.Errorf("title error = %v; want %q", err, want)
		}
	}
}
