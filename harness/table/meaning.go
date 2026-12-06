package table

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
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

// viaValues is the vocabulary of Flow.Via (docs/DESIGN.md §4): the values the Go, Dart and
// Rust tables use. A new value is added here and in the document.
var viaValues = map[string]bool{
	"asm-in":        true,
	"asm-out":       true,
	"assert":        true,
	"assign":        true,
	"call":          true,
	"call-arg":      true,
	"capture":       true,
	"channel":       true,
	"compare":       true,
	"control":       true,
	"conversion":    true,
	"deref":         true,
	"elem":          true,
	"fallthrough":   true,
	"field":         true,
	"format":        true,
	"future":        true,
	"index-select":  true,
	"interpolation": true,
	"join":          true,
	"key":           true,
	"macro-arg":     true,
	"operand":       true,
	"receiver":      true,
	"recover":       true,
	"return":        true,
	"std-callback":  true,
	"throw":         true,
	"tostring":      true,
	"variant":       true,
}

// KnownVia reports whether via is in the vocabulary of Flow.Via.
func KnownVia(via string) bool { return viaValues[via] }

// Meaning is the entry of one row in templates/<lang>/meaning/<Kind>.json (docs/DESIGN.md §4).
// Rows instead of Row is a class of operator rows (BinaryExpression#plus, ...): the entry is
// copied once per row, and {OP} in Body becomes the row's operator lexeme (a short
// "operator class" list that shares one meaning between operators that behave alike).
// Body is the code of the variant functions, with {SLOT} placeholders. A slot of a variant
// becomes source() (the From slot), sink (the To slot) or the constant 10*(i+1) of its position i (the others). Control is a slot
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
			if !KnownVia(f.Via) {
				return nil, fmt.Errorf("%s: %s: flow %q: unknown via %q (add it to viaValues and DESIGN.md §4)", path, m.Row, f.ID, f.Via)
			}
			funcs[fn] = true
		}
	}
	return ms, nil
}

// shadowRe finds a body line that declares a local named like a probe function (t, d, p, source,
// sink). In Dart a local hides the function in its whole block, also before the declaration, so
// the probe at the top of the variant would call the local (a compile error or a wrong call).
// Go and Rust only hide it after the declaration, where no probe is written, so CheckProbeShadow
// is for Dart.
var shadowRe = regexp.MustCompile(`\b(?:final|var|const|let(?:\s+mut)?|int|String|bool|double|num|dynamic|Object\??)\s+(?:()(t|d|p|source|sink))\b|^\s*(?:\w+\s*,\s*)*()(t|d|p|source|sink)\s*(?:,\s*\w+\s*)*:=`)

// rustOpTrait is the std::ops trait and its method that overload a Rust operator row: `+` is
// Add/add, `+=` is AddAssign/add_assign, and `-` / `!` of a NegationExpression row are Neg/neg
// and Not/not. {TRAIT} and {METHOD} are for the Rust tables only (Go and Dart have no operator traits): expandRows fills them in
// only for an entry that uses one of them, and fails where this gives no name.
func rustOpTrait(id, op string) (trait, method string) {
	names := map[string][2]string{"+": {"Add", "add"}, "-": {"Sub", "sub"}, "*": {"Mul", "mul"}, "/": {"Div", "div"}, "%": {"Rem", "rem"},
		"&": {"BitAnd", "bitand"}, "|": {"BitOr", "bitor"}, "^": {"BitXor", "bitxor"}, "<<": {"Shl", "shl"}, ">>": {"Shr", "shr"}}
	switch {
	case strings.Contains(id, ".NegationExpression#"):
		names = map[string][2]string{"-": {"Neg", "neg"}, "!": {"Not", "not"}}
	case strings.Contains(id, ".CompoundAssignmentExpression#"):
		if b, ok := strings.CutSuffix(op, "="); ok {
			n := names[b]
			return n[0] + "Assign", n[1] + "_assign"
		}
	}
	n := names[op]
	return n[0], n[1]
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
			pairs := []string{"{OP}", op}
			if text := strings.Join(append(append([]string{}, m.Body...), m.Decls...), "\n"); strings.Contains(text, "{TRAIT}") || strings.Contains(text, "{METHOD}") {
				trait, method := rustOpTrait(id, op)
				if trait == "" {
					return nil, fmt.Errorf("%s: {TRAIT} / {METHOD} are for the Rust operator rows: no trait for %q", id, op)
				}
				pairs = append(pairs, "{TRAIT}", trait, "{METHOD}", method)
			}
			sub := strings.NewReplacer(pairs...)
			e := m
			e.Row, e.Rows = id, nil
			e.Body, e.Decls = nil, nil
			for _, l := range m.Body {
				e.Body = append(e.Body, sub.Replace(l))
			}
			for _, l := range m.Decls {
				e.Decls = append(e.Decls, sub.Replace(l))
			}
			out = append(out, e)
		}
	}
	return out, nil
}

// CheckProbeShadow reports the Dart entries whose body declares a local named like a probe function.
func CheckProbeShadow(ms []Meaning) (errs []string) {
	for _, m := range ms {
		for _, l := range m.Body {
			if mm := shadowRe.FindStringSubmatch(l); mm != nil {
				errs = append(errs, fmt.Sprintf("%s: body line %q declares %q, which hides the probe function of that name", m.Row, l, mm[2]+mm[4]))
			}
		}
	}
	return errs
}
