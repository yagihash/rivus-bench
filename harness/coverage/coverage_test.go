package coverage

import (
	"bytes"
	"os"
	"testing"
)

func TestGolden(t *testing.T) {
	got, err := Render("testdata")
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("UPDATE_GOLDEN") != "" {
		os.WriteFile("testdata/COVERAGE.golden.md", got, 0o644)
	}
	want, err := os.ReadFile("testdata/COVERAGE.golden.md")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("COVERAGE.md differs from the golden file:\n%s", got)
	}
	again, _ := Render("testdata")
	if !bytes.Equal(got, again) {
		t.Error("output is not deterministic")
	}
}
