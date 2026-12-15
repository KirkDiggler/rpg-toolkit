package main

import (
	"os"
	"slices"
	"testing"
)

const fixtureDir = "testdata/shape"

func TestReadFields(t *testing.T) {
	for _, tc := range []struct {
		name string
		want []sourceField
	}{
		{"Record", []sourceField{{"A", "int"}, {"B", "int"}, {"URL", "*url.URL"}, {"Values", "map[string][]*Box[int]"}, {"Box", "Box[string]"}}},
		{"Enabled", []sourceField{{"Ready", "() bool"}, {"Send", "(n int, v ...string) (ok bool, err error)"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := (typeRef{fixtureDir, tc.name}).read(os.DirFS("."))
			if err != nil || !slices.Equal(got, tc.want) {
				t.Fatalf("read fields = %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}

func TestTypeNotFound(t *testing.T) {
	for _, name := range []string{"missing", "OnlyInTests"} {
		_, err := (typeRef{fixtureDir, name}).read(os.DirFS("."))
		want := "type testdata/shape." + name + " not found; no fields to list"
		if err == nil || err.Error() != want {
			t.Errorf("error = %v; want %q", err, want)
		}
	}
}

func TestFieldNotFound(t *testing.T) {
	ref := typeRef{fixtureDir, "Record"}
	fields, err := ref.read(os.DirFS("."))
	if err != nil {
		t.Fatal(err)
	}
	_, err = ref.field(fields, "Deleted")
	const want = `type testdata/shape.Record has no field "Deleted"; current fields: A, B, URL, Values, Box`
	if err == nil || err.Error() != want {
		t.Errorf("error = %v; want %q", err, want)
	}
}
