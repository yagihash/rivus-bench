package axes

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The counts that docs/SPEC.md §11 and the README give are those of the plan and the tables: a variant added without them fails here, and
// the message has the text to put in.
func TestDocumentedCounts(t *testing.T) {
	root := filepath.Join("..", "..")
	langs := []string{"go", "dart", "rust"}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	table := "| | Go | Dart | Rust |\n|---|---:|---:|---:|\n"
	row := func(name string, n [3]int) {
		cells := make([]string, len(n))
		for i, v := range n {
			cells[i] = "—"
			if v > 0 {
				cells[i] = fmt.Sprint(v)
			}
		}
		table += fmt.Sprintf("| %s | %s |\n", name, strings.Join(cells, " | "))
	}
	var cells, fixtures, na [3]int
	shared, sharedVariants, dartVariants, goVariants, goDartVariants, goRustVariants := 0, 0, 0, 0, 0, 0
	var dartOnly, goOnly, goDart, goRust, uneven, partly []string
	// Of an axis of two languages that has variants not both have, each one's number.
	part := func(axis string, total int, a string, an int, b string, bn int) {
		if an != total || bn != total {
			partly = append(partly, fmt.Sprintf("; %s has %d of the `%s` ones and %s %d", a, an, axis, b, bn))
		}
	}
	for _, p := range Plan {
		var n [3]int
		for i, lang := range langs {
			for _, q := range PlanFor(lang) {
				if q.Axis == p.Axis {
					n[i] = len(q.Variants)
					cells[i] += n[i]
				}
			}
		}
		row("`"+p.Axis+"`", n)
		switch {
		case n[0] > 0 && n[1] > 0 && n[2] > 0 && (n[0] != n[1] || n[1] != n[2]):
			uneven = append(uneven, fmt.Sprintf(", and the `%s` axis of %d variants in Go, %d in Dart and %d in Rust", p.Axis, n[0], n[1], n[2]))
		case n[0] > 0 && n[1] > 0 && n[2] > 0:
			shared, sharedVariants = shared+1, sharedVariants+len(p.Variants)
		case n[0] == 0 && n[1] > 0 && n[2] == 0:
			dartOnly, dartVariants = append(dartOnly, "`"+p.Axis+"`"), dartVariants+len(p.Variants)
		case n[0] > 0 && n[1] == 0 && n[2] == 0:
			goOnly, goVariants = append(goOnly, "`"+p.Axis+"`"), goVariants+len(p.Variants)
		case n[0] > 0 && n[1] > 0 && n[2] == 0:
			goDart, goDartVariants = append(goDart, "`"+p.Axis+"`"), goDartVariants+len(p.Variants)
			part(p.Axis, len(p.Variants), "Go", n[0], "Dart", n[1])
		case n[0] > 0 && n[1] == 0 && n[2] > 0:
			goRust, goRustVariants = append(goRust, "`"+p.Axis+"`"), goRustVariants+len(p.Variants)
			part(p.Axis, len(p.Variants), "Go", n[0], "Rust", n[2])
		default:
			t.Fatalf("%s: the README's sentence has no words for an axis of these languages", p.Axis)
		}
	}
	for i, lang := range langs {
		tables, err := Load(TablesDir(root, lang))
		if err != nil {
			t.Fatal(err)
		}
		for _, tb := range tables {
			for _, v := range tb.Variants {
				if v.NA != "" {
					na[i]++
				}
			}
		}
		fixtures[i] = len(Fixtures(lang, tables))
	}
	row("cells", cells)
	row("fixtures", fixtures)
	row("`n/a` cells", na)

	if !strings.Contains(read("docs/SPEC.md"), "\n\n"+table+"\n") {
		t.Errorf("docs/SPEC.md §11 does not have the table of the counts:\n%s", table)
	}
	// "`a` axis", "`a` and `b` axes", "`a`, `b` and `c` axes".
	axesNamed := func(names []string) string {
		last := len(names) - 1
		if last == 0 {
			return names[0] + " axis"
		}
		return strings.Join(names[:last], ", ") + " and " + names[last] + " axes"
	}
	want := fmt.Sprintf("%d axes and %d variants per language, Go and Dart's %s of %d more, Go and Rust's %s of %d more, Dart's %s of %d more and Go's %s of %d more", shared, sharedVariants,
		axesNamed(goDart), goDartVariants, axesNamed(goRust), goRustVariants, axesNamed(dartOnly), dartVariants, axesNamed(goOnly), goVariants) + strings.Join(uneven, "") + strings.Join(partly, "") + ", SPEC §11)"
	if !strings.Contains(read("README.md"), want) {
		t.Errorf("README.md does not say %q", want)
	}
}
