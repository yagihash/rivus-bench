package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/codegen"
)

const input = "package main\n\ntype Cell struct{ v, w int }\n\ntype Getter interface {\n\tAlpha() int\n\tBeta() int\n}\n\ntype Field int\n\nconst (\n\tVi Field = iota\n\tWi\n)\n"

func generate(t *testing.T, shape, as string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/fixture.go", []byte(input), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	t.Setenv("GOFILE", "fixture.go")
	if err := run(shape, as, []string{typeFor(shape, as)}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(dir + "/fixture_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// typeFor is the type of input that a shape is generated for.
func typeFor(shape, as string) string {
	switch shape {
	case "table":
		return "Field"
	case "dispatch":
		if as == "method" {
			return "Getter"
		}
	}
	return "Cell"
}

func TestGenerators(t *testing.T) {
	for key, want := range map[string][]string{
		"accessor/method": {"func (c *Cell) GetV() int {rt.P(\"fixture_gen.go:7:", "if c == nil {", "func (c *Cell) GetW() int"},
		"accessor/func":   {"func CellGetW(c *Cell) int"},
		"copy/method":     {"func (c Cell) WithV(v int) Cell"},
		"copy/func":       {"return Cell{v: c.v, w: c.w}"},
		"call/func":       {"return onCell(v)"},
		"call/method":     {"return c.on(v)"},
		"format/method":   {"func (c Cell) String() string", `fmt.Sprintf("v=%v", c.v)`, "import \"fmt\""},
		"format/func":     {"func CellFormat(c Cell) string"},
		"encode/method":   {"func (c Cell) Encode() map[string]string", `"w": fmt.Sprint(c.w),`},
		"encode/func":     {"func CellEncode(c Cell) map[string]string"},
		"decode/method":   {"func (c *Cell) Decode(m map[string]string)", `fmt.Sscan(m["w"], &c.w)`},
		"decode/func":     {"func DecodeCell(m map[string]string) Cell", "return c"},
		"dispatch/func":   {"func CellGet(c Cell, name string) int", `case "w":`},
		"dispatch/method": {"type MockGetter struct", "func (m *MockGetter) Beta() int", "return m.BetaRet"},
		"table/func":      {`const _Field_name = "ViWi"`, "[...]uint8{0, 2, 4}", "func FieldName(i Field) string"},
		"table/method":    {"func (i Field) String() string"},
		"passthru/func":   {"func CellThru(v int) int"},
		"passthru/method": {"func (c Cell) Thru(v int) int"},
	} {
		shape, as, _ := strings.Cut(key, "/")
		got := generate(t, shape, as)
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("%s lacks %q:\n%s", key, w, got)
			}
		}
		if again := generate(t, shape, as); again != got {
			t.Errorf("%s: a second run writes something else", key)
		}
	}
}

func TestErrors(t *testing.T) {
	if err := run("accessor", "nope", []string{"Cell"}); err == nil {
		t.Error("an unknown generator")
	}
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/fixture.go", []byte(input), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	if err := run("accessor", "func", []string{"Missing"}); err == nil || !strings.Contains(err.Error(), "no struct or interface type Missing") {
		t.Errorf("a missing type: %v", err)
	}
}

func TestParseFlags(t *testing.T) {
	good := []string{"-shape=table", "-as=func", "-type=A,B"}
	if shape, as, typ, err := parseFlags(good); err != nil || shape != "table" || as != "func" || strings.Join(typ, "+") != "A+B" {
		t.Errorf("good flags: %q %q %q %v", shape, as, typ, err)
	}
	for want, args := range map[string][]string{
		"unknown flag -shpe":  {"-shpe=table", "-as=func", "-type=A"},
		"missing flag -as":    {"-shape=table", "-type=A"},
		"missing flag -type":  {"-shape=table", "-as=func", "-type="},
		"given twice":         {"-shape=table", "-shape=copy", "-as=func", "-type=A"},
		"not a flag of the f": {"shape=table", "-as=func", "-type=A"},
	} {
		if _, _, _, err := parseFlags(args); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: want an error with %q, got %v", args, want, err)
		}
	}
}

func generateInput(t *testing.T, src, shape, typ string) error {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/fixture.go", []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	t.Setenv("GOFILE", "fixture.go")
	return run(shape, "func", []string{typ})
}

func TestTableRejectsWhatStringerWouldMisread(t *testing.T) {
	long := strings.Repeat("N", 130)
	for want, src := range map[string]string{
		"is written out":      "package main\n\ntype F int\n\nconst (\n\tA F = iota\n\tB F = 5\n)\n",
		"a constant is named": "package main\n\ntype F int\n\nconst (\n\tA F = iota\n\t_\n\tB\n)\n",
		"255":                 "package main\n\ntype F int\n\nconst (\n\tA F = iota\n\t" + long + "\n\t" + long + "1\n)\n",
	} {
		if err := generateInput(t, src, "table", "F"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want an error with %q, got %v", want, err)
		}
	}
	// the same constants are fine for a shape that does not read them
	if err := generateInput(t, "package main\n\ntype F struct{ a int }\n\ntype G int\n\nconst X G = 7\n", "passthru", "F"); err != nil {
		t.Error(err)
	}
}

func TestDeclsSkipUntypedConstantsAndBlankFields(t *testing.T) {
	src := "package main\n\ntype C struct{ _ int; élan int }\n\ntype F int\n\nconst (\n\tU = 1\n\tA F = iota\n\tB\n)\n\nconst V = 2\n"
	fields, consts, bad, err := declsOf("fixture.go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(consts[""]) != 0 || strings.Join(consts["F"], ",") != "A,B" || len(bad) != 0 {
		t.Errorf("consts %v, not iota %v", consts, bad)
	}
	if len(fields["C"]) != 1 || fields["C"][0].Up != "Élan" {
		t.Errorf("fields %v", fields["C"])
	}
}

// goGenerateRE is the go:generate line of a fixture's hand-written file.
var goGenerateRE = regexp.MustCompile(`(?m)^//go:generate go run \.\./\.\./gen (-\S+(?: -\S+)*)$`)

// The generated text of a Go codegen variant is kept twice: as `gen.lines` in templates/go/codegen/*.json (what gen-codegen renders and
// commits) and in the templates above (what `go generate` writes). For every variant, the file gen-codegen renders must equal, byte for byte, the file this
// generator writes for the same hand-written file, shape, mechanism and types. A difference names the variant's id.
func TestGeneratorEqualsTable(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	files, errs := codegen.Generate(root, "go")
	if len(errs) > 0 {
		t.Fatal(strings.Join(errs, "\n"))
	}
	tables, err := codegen.Load(codegen.TablesDir(root, "go"))
	if err != nil {
		t.Fatal(err)
	}
	fixtures := codegen.Fixtures("go", tables)
	if len(fixtures) == 0 {
		t.Fatal("no Go codegen variant")
	}
	for _, f := range fixtures {
		dir := filepath.Join("codegen", "go", "fixtures", f.ID)
		hand, ok := files[filepath.Join(dir, "fixture.go")]
		if !ok {
			t.Errorf("%s: no rendered fixture.go", f.ID)
			continue
		}
		want, ok := files[filepath.Join(dir, "fixture_gen.go")]
		if !ok {
			t.Errorf("%s: no rendered fixture_gen.go", f.ID)
			continue
		}
		m := goGenerateRE.FindSubmatch(hand)
		if m == nil {
			t.Errorf("%s: no go:generate line in the rendered fixture.go", f.ID)
			continue
		}
		shape, as, typ, err := parseFlags(strings.Fields(string(m[1])))
		if err != nil {
			t.Errorf("%s: %v", f.ID, err)
			continue
		}
		tmp := t.TempDir()
		if err := os.WriteFile(filepath.Join(tmp, "fixture.go"), hand, 0o644); err != nil {
			t.Fatal(err)
		}
		t.Chdir(tmp)
		t.Setenv("GOFILE", "fixture.go")
		if err := run(shape, as, typ); err != nil {
			t.Errorf("%s: the generator fails: %v", f.ID, err)
			continue
		}
		got, err := os.ReadFile(filepath.Join(tmp, "fixture_gen.go"))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s: the generator and gen.lines of templates/go/codegen/%s.json differ\n--- gen-codegen\n%s\n--- generator\n%s", f.ID, f.Shape, want, got)
		}
	}
}
