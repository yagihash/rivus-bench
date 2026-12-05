package table

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Flow is one value flow of a row: the source goes into slot From and reaches the sink at slot To.
type Flow struct {
	ID       string `json:"id"`
	From     string `json:"from"`
	To       string `json:"to"`
	Via      string `json:"via"`
	Implicit bool   `json:"implicit"`
}

// ViaValues is the vocabulary of Flow.Via (docs/DESIGN.md §4): the values the Go, Dart and
// Rust tables use. A new value is added here and in the document.
var ViaValues = map[string]bool{
	"asm-in": true, "asm-out": true, "assert": true, "assign": true, "call": true, "call-arg": true, "capture": true, "channel": true,
	"compare": true, "control": true, "conversion": true, "deref": true, "elem": true,
	"fallthrough": true, "field": true, "format": true, "future": true, "index-select": true, "join": true,
	"interpolation": true, "key": true, "macro-arg": true, "operand": true, "receiver": true, "recover": true,
	"return": true, "std-callback": true, "throw": true, "tostring": true, "variant": true,
}

// Meaning is the entry of one row in templates/<lang>/meaning/<Kind>.json (docs/DESIGN.md §4).
// Rows instead of Row is a class of operator rows (BinaryExpression#plus, ...): the entry is
// copied once per row, and {OP} in Body becomes the row's operator lexeme (a short
// "operator class" list that shares one meaning between operators that behave alike).
// Body is the code of the variant functions, with {SLOT} placeholders. A slot of a variant
// becomes source() (the From slot), sink (the To slot) or 0 (the others). Control is a slot
// that no flow reads: the generator puts the source there for the row's control variant.
// Decls (Dart) are top-level declarations: written once per variant when they use a {SLOT}
// or {V} (so names can be made unique), otherwise once per entry. Async (Dart) makes the
// variants `Future<void> name() async`.
type Meaning struct {
	Row     string   `json:"row"` // Kind#Variant, as Row.ID
	Rows    []string `json:"rows,omitempty"`
	Slots   []string `json:"slots"`
	Control string   `json:"control"`
	Body    []string `json:"body"`
	Decls   []string `json:"decls,omitempty"` // Dart: top-level declarations of the variants; {V} becomes the variant's function name
	Async   bool     `json:"async,omitempty"` // Dart: the variants are Future<void> name() async
	Flows   []Flow   `json:"flows"`
}

// FuncName is the name of the variant function of a flow id.
func FuncName(id string) string { return "flow_" + strings.ReplaceAll(id, "-", "_") }

// CtrlName is the name of the row's control function.
const CtrlName = "ctrl_1"

// CtrlID is the id of the row's control in the truth.
const CtrlID = "ctrl-1"

// LoadMeaning reads a meaning table and validates it against its own slots. A missing
// file is an empty table.
func LoadMeaning(path string) ([]Meaning, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var ms []Meaning
	if err := dec.Decode(&ms); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	ms, err = expandRows(ms)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	rows := map[string]bool{}
	for _, m := range ms {
		funcs := map[string]bool{CtrlName: true} // function names only have to differ inside one row's fixture
		slot := map[string]bool{}
		for _, s := range m.Slots {
			slot[s] = true
		}
		if rows[m.Row] || len(m.Body) == 0 || !slot["SINK"] || !slot[m.Control] {
			return nil, fmt.Errorf("%s: %s: duplicate row, no body, no SINK slot or unknown control slot", path, m.Row)
		}
		rows[m.Row] = true
		for _, f := range m.Flows {
			fn := FuncName(f.ID)
			if funcs[fn] || !slot[f.From] || f.To != "SINK" || f.From == m.Control || f.Via == "" {
				return nil, fmt.Errorf("%s: %s: bad flow %q (duplicate id, unknown slot, a flow from the control slot, or no via)", path, m.Row, f.ID)
			}
			if !ViaValues[f.Via] {
				return nil, fmt.Errorf("%s: %s: flow %q: unknown via %q (add it to ViaValues and DESIGN.md §4)", path, m.Row, f.ID, f.Via)
			}
			funcs[fn] = true
		}
	}
	return ms, nil
}

// expandRows turns an entry with Rows into one entry per row, {OP} filled in.
func expandRows(ms []Meaning) ([]Meaning, error) {
	var out []Meaning
	for _, m := range ms {
		if len(m.Rows) == 0 {
			out = append(out, m)
			continue
		}
		if m.Row != "" {
			return nil, fmt.Errorf("%s: an entry has either row or rows", m.Row)
		}
		for _, id := range m.Rows {
			_, variant, _ := strings.Cut(id, "#")
			op, err := OperatorLexeme(variant)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", id, err)
			}
			e := m
			e.Row, e.Rows = id, nil
			e.Body = nil
			for _, l := range m.Body {
				e.Body = append(e.Body, strings.ReplaceAll(l, "{OP}", op))
			}
			out = append(out, e)
		}
	}
	return out, nil
}
