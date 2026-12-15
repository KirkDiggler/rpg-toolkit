package main

import (
	"os"
	"strings"
	"testing"
)

func constantsFixture(typ string, names ...string) figure {
	rows := make([]row, 0, len(names))
	for _, name := range names {
		rows = append(rows, row{name: name})
	}
	return figure{name: "fixture", file: "docs/architecture/draw/fixture.go", boxes: []box{
		{kind: constantsBox, ref: typeRef{fixtureDir, typ}, layer: 1, w: 260, nameWidth: 75, rows: rows},
	}}
}

func TestConstantsBoxGroups(t *testing.T) {
	for _, tc := range []struct {
		typ   string
		names []string
		want  []string
	}{
		{"Color", []string{"Green", "Red", "Blue"}, []string{">shape.Color string</text>", ">Green</text>", ">&#34;green&#34;</text>", ">Red</text>", ">&#34;red&#34;</text>", ">Blue</text>", ">&#34;blue&#34;</text>"}},
		{"Level", []string{"Zero", "One", "Two"}, []string{">shape.Level int</text>", ">Zero</text>", ">iota</text>", `>One</text><text class="ft" x="87" y="62"></text>`, `>Two</text><text class="ft" x="87" y="82"></text>`}},
	} {
		t.Run(tc.typ, func(t *testing.T) {
			svg, err := constantsFixture(tc.typ, tc.names...).render(os.DirFS("."))
			if err != nil {
				t.Fatal(err)
			}
			rest := string(svg)
			if !strings.Contains(rest, `class="bx"`) || strings.Contains(rest, `class="bx note"`) {
				t.Error("constants box must be drawn as code, not as a note")
			}
			for _, want := range tc.want {
				_, after, found := strings.Cut(rest, want)
				if !found {
					t.Fatalf("SVG missing or out of order: %s", want)
				}
				rest = after
			}
		})
	}
}

func TestConstantsBoxConversionAndInheritance(t *testing.T) {
	repo := os.DirFS(".")
	svg, err := constantsFixture("Shade", "Warm", "Next").render(repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{">Shade(`warm`)</text>", `>Next</text><text class="ft" x="87" y="62"></text>`} {
		if !strings.Contains(string(svg), want) {
			t.Errorf("SVG missing %s", want)
		}
	}
	for _, name := range []string{"Code", "NextCode", "OtherShade", "AfterOther"} {
		_, err := constantsFixture("Shade", name).render(repo)
		want := `type testdata/shape.Shade has no constant "` + name + `"; current constants: Warm, Next;`
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("wrong-type error = %v; want %q", err, want)
		}
	}
}

func TestConstantsBoxRefusesStructOrInterface(t *testing.T) {
	for _, name := range []string{"Record", "Enabled"} {
		_, err := constantsFixture(name).render(os.DirFS("."))
		want := `drawing fixture, box shape.` + name + `: type testdata/shape.` + name + ` is a struct or interface; use a type box; edit docs/architecture/draw/fixture.go, then run go -C docs/architecture/draw run .`
		if err == nil || err.Error() != want {
			t.Errorf("wrong-kind error = %v; want %q", err, want)
		}
	}
}

func TestConstantsBoxRefusesWrongOrMissingName(t *testing.T) {
	for _, name := range []string{"Other", "Missing", "Zero"} {
		_, err := constantsFixture("Color", name).render(os.DirFS("."))
		want := `drawing fixture, box shape.Color string: type testdata/shape.Color has no constant "` + name + `"; current constants: Red, Blue, Green; edit docs/architecture/draw/fixture.go, then run go -C docs/architecture/draw run .`
		if err == nil || err.Error() != want {
			t.Errorf("error = %v; want %q", err, want)
		}
	}
}
