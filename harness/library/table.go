package library

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Way is how a caller turns on the setting that lets the value reach the sink.
type Way string

// Placement is where the library and its callers are.
type Placement string

// Main is the placement with the library and one given main in one module.
const Main Placement = "main"

// Ways are the ways of the set, in order.
var Ways = []Way{"ctor", "field", "mode", "arg", "setter", "option", "var"}

// Cell is one fixture of the plan.
type Cell struct {
	Way       Way
	Placement Placement
}

// ID is the id of the fixture of the cell.
func (c Cell) ID() string { return string(c.Way) + "--" + string(c.Placement) }

// goCells are the delivered cells of Go: a cell joins with its table, fixtures and truth, so that no cell is todo.
var goCells []Cell

// PlanFor is the delivered cells of lang, in order.
func PlanFor(lang string) []Cell {
	if lang == "go" {
		return goCells
	}
	return nil
}

// TablesDir is where the tables of a language are.
func TablesDir(root, lang string) string { return filepath.Join(root, "templates", lang, "library") }

// Edit is one replacement of a line of the unit: the line that is, without its indent, Old becomes New.
type Edit struct{ Old, New string }

// Table is the checked table of one way.
type Table struct {
	Lib   []string // the text of one unit of the library
	Ctrl2 Edit     // what makes the library of the unit ignore the setting
	Off   []string // the calls that leave the setting off
	On    []string // the calls that turn it on
}

// tableFile is a table as it is written: {"lib":[...],"ctrl2":[old,new],"off":[...],"on":[...]}.
type tableFile struct {
	Lib   []string `json:"lib"`
	Ctrl2 []string `json:"ctrl2"`
	Off   []string `json:"off"`
	On    []string `json:"on"`
}

var (
	// slotRE matches a slot, with or without an argument. A slot starts with a capital and has no space, so that code such as
	// []int{1} or Opts{raw: raw} is none.
	slotRE = regexp.MustCompile(`\{[A-Z][A-Z0-9]*(:[^{}\s]*)?\}`)
	// slots are the slots that the generator fills; a line with another one is wrong.
	slots = map[string]bool{"{F}": true, "{T}": true, "{SRC}": true, "{SINK}": true, "{K}": true}
)

// parseTable checks one table.
func parseTable(b []byte) (Table, []string) {
	var f tableFile
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&f); err != nil {
		return Table{}, []string{err.Error()}
	}
	if _, err := d.Token(); err != io.EOF {
		return Table{}, []string{"has text after the table"}
	}
	var errs []string
	for _, l := range []struct {
		name  string
		lines []string
	}{{"lib", f.Lib}, {"ctrl2", f.Ctrl2}, {"off", f.Off}, {"on", f.On}} {
		if len(l.lines) == 0 {
			errs = append(errs, l.name+": is empty")
		}
		for _, s := range l.lines {
			if strings.ContainsFunc(s, func(r rune) bool { return r != '\t' && unicode.IsControl(r) }) {
				errs = append(errs, fmt.Sprintf("%s: %q is not one line of text", l.name, s))
			}
			for _, slot := range slotRE.FindAllString(s, -1) {
				if !slots[slot] {
					errs = append(errs, fmt.Sprintf("%s: the slot %s in %q is unknown", l.name, slot, s))
				}
			}
		}
	}
	t := Table{Lib: f.Lib, Off: f.Off, On: f.On}
	if len(f.Ctrl2) != 2 {
		return t, append(errs, "ctrl2: is not [old line, new line]")
	}
	t.Ctrl2 = Edit{f.Ctrl2[0], f.Ctrl2[1]}
	if t.Ctrl2.Old == t.Ctrl2.New {
		errs = append(errs, fmt.Sprintf("ctrl2: replaces %q with itself", t.Ctrl2.Old))
	}
	if n := len(matches(f.Lib, t.Ctrl2.Old)); n != 1 {
		errs = append(errs, fmt.Sprintf("ctrl2: the line %q occurs %d times in lib, not once", t.Ctrl2.Old, n))
	}
	return t, errs
}

// matches are the indexes of the lines that are old, without their indent.
func matches(lines []string, old string) []int {
	var out []int
	for i, l := range lines {
		if strings.TrimLeft(l, " \t") == old {
			out = append(out, i)
		}
	}
	return out
}

// apply is lines with the edit made, the indent of the line kept. The table check has made sure that the old line occurs once.
func (e Edit) apply(lines []string) []string {
	out := slices.Clone(lines)
	for _, i := range matches(lines, e.Old) {
		out[i] = lines[i][:len(lines[i])-len(strings.TrimLeft(lines[i], " \t"))] + e.New
	}
	return out
}

// load reads the tables of the cells: each cell needs the table of its way, and each table a cell. With no cell and no table there is
// nothing to load.
func load(root, lang string, cells []Cell) (map[Way]Table, []string) {
	dir := TablesDir(root, lang)
	ents, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, []string{err.Error()}
	}
	tables := map[Way]Table{}
	var errs []string
	seen := map[Way]bool{} // the ways with a table file, good or not
	for _, e := range ents {
		name := e.Name()
		way := Way(strings.TrimSuffix(name, ".json"))
		if !slices.Contains(Ways, way) || string(way) == name || e.IsDir() {
			errs = append(errs, fmt.Sprintf("%q: is not the table of a way", name))
			continue
		}
		seen[way] = true
		if !slices.ContainsFunc(cells, func(c Cell) bool { return c.Way == way }) {
			errs = append(errs, name+": no cell of the plan uses this table")
		}
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		t, terrs := parseTable(b)
		for _, m := range terrs {
			errs = append(errs, name+": "+m)
		}
		tables[way] = t
	}
	for _, c := range cells {
		if !slices.Contains(Ways, c.Way) {
			errs = append(errs, fmt.Sprintf("%q: is not a way", c.Way))
		} else if !seen[c.Way] {
			errs = append(errs, fmt.Sprintf("%s: has no table %s.json", c.ID(), c.Way))
		}
		if c.Placement != Main {
			errs = append(errs, fmt.Sprintf("%s: the placement %q is not generated", c.ID(), c.Placement))
		}
	}
	return tables, errs
}
