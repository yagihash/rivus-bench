package axes

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/truth"
)

// oneTypeTable is ctxTable for an axis that has the string pair only.
var oneTypeTable = strings.Replace(ctxTable, `"axis":"ctx",`, `"axis":"ctx","type":"string",`, 1)

func TestGenerateOneType(t *testing.T) {
	for _, c := range []struct{ lang, file, driver string }{
		{"go", "fixture.go", "main.go"}, {"dart", "fixture.dart", "main.dart"}, {"rust", "fixture.rs", "main.rs"},
	} {
		root := t.TempDir()
		writeTable(t, root, c.lang, "ctx", oneTypeTable)
		files, errs := Generate(root, c.lang)
		if len(errs) > 0 {
			t.Fatal(c.lang, errs)
		}
		dir := "axes/" + c.lang + "/fixtures/ctx--local/"
		fx := string(files[dir+c.file])
		if !strings.Contains(fx, "flow_string") || !strings.Contains(fx, "ctrl_string") || strings.Contains(fx, "flow_int") || strings.Contains(fx, "ctrl_int") {
			t.Errorf("%s: not the string pair only:\n%s", c.lang, fx)
		}
		if main := string(files[dir+c.driver]); strings.Contains(main, "_int") {
			t.Errorf("%s: the driver names the int pair:\n%s", c.lang, main)
		}
	}
}

func TestValidateType(t *testing.T) {
	root := t.TempDir()
	writeTable(t, root, "go", "ctx", strings.Replace(ctxTable, `"axis":"ctx",`, `"axis":"ctx","type":"bool",`, 1))
	if _, errs := Generate(root, "go"); len(errs) != 1 || !strings.Contains(errs[0], `the type is "bool"`) {
		t.Errorf("an unknown type: %v", errs)
	}
}

// The committed truth of an axis of one type has a flow and a control of that type, and no row of another.
func TestCheckTruthOneType(t *testing.T) {
	root := t.TempDir()
	writeTable(t, root, "go", "ctx", oneTypeTable)
	files, errs := Generate(root, "go")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if err := Write(root, "go", files); err != nil {
		t.Fatal(err)
	}
	row := func(typ string, flow bool, line string) string {
		role := RoleCtrl
		if flow {
			role = RoleFlow
		}
		b, err := truth.Canon(Row{Fixture: "ctx--local", Flow: flow, ID: RowID(typ, role), Source: "fixture.go:" + line + ":7", Sink: "fixture.go:" + line + ":9",
			Type: typ, Axis: "ctx", Variant: "local", Pair: PairID("ctx--local", typ)})
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	flow, ctrl := row("string", true, "10"), row("string", false, "20")
	for _, c := range []struct {
		name, file, want string
	}{
		{"the pair", flow + ctrl, ""},
		{"no control", flow, "no row string--ctrl"},
		{"no flow", ctrl, "no row string--flow"},
		{"a row of another type", flow + ctrl + row("int", true, "30"), `the row int--flow is of type "int"`},
	} {
		if err := WriteTruth(root, "go", map[string][]byte{"ctx--local.flow.jsonl": []byte(c.file), "ctx--local.calls.jsonl": nil}); err != nil {
			t.Fatal(err)
		}
		errs := CheckTruth(root, "go")
		if c.want == "" && len(errs) != 0 || c.want != "" && (len(errs) != 1 || !strings.Contains(errs[0], c.want)) {
			t.Errorf("%s: want %q, got %v", c.name, c.want, errs)
		}
	}
}

// _meta.json names the types of an axis that has not each of them, and has no key when there is none.
func TestMetaAxisTypes(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "truth", "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "truth", "go", "_meta.json"), []byte(`{"toolchain":"go1.27.5"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ table, want string }{{ctxTable, "null"}, {oneTypeTable, `{"ctx":["string"]}`}} {
		writeTable(t, root, "go", "ctx", c.table)
		b, err := Meta(root, "go")
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		got := "null"
		if v, ok := m["axis_types"]; ok {
			var x any
			if err := json.Unmarshal(v, &x); err != nil {
				t.Fatal(err)
			}
			out, _ := json.Marshal(x)
			got = string(out)
		}
		if got != c.want {
			t.Errorf("axis_types: %s, want %s", got, c.want)
		}
	}
}
