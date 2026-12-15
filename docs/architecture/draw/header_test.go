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
