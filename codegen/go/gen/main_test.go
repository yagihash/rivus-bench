package main

import (
	"os"
	"strings"
	"testing"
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
