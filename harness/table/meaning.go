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
	Type     string `json:"type,omitempty"` // "int" (the default) or "string" (docs/DESIGN.md §4.3); the type of the source, the truth row's `type`
	// SinkType is the type of the sink when it differs from Type (a string source decides an int sink: a comparison;
	// an int selector decides a string sink); omitted = Type. The truth row has `sink_type` only then (§4.3).
	SinkType string `json:"sink_type,omitempty"`
}

// Value types of a flow (docs/DESIGN.md §3, §4.3): what the source produces and the sink records.
const (
	TypeInt    = "int"
	TypeString = "string"
)

// FlowType is the value type of the flow: its Type, "int" when the entry has none.
func FlowType(f Flow) string {
	if f.Type == "" {
		return TypeInt
	}
	return f.Type
}

// SinkType is the type of the sink of the flow: its SinkType, else its type.
func SinkType(f Flow) string {
	if f.SinkType == "" {
		return FlowType(f)
	}
	return f.SinkType
}

// EntryValueType is the value type {TYPE} of the entry's variants (docs/DESIGN.md §4.3): "string" if the type or the
// sink type of any flow is, else "int". An entry without flows is int.
func EntryValueType(m Meaning) string {
	for _, f := range m.Flows {
		if FlowType(f) == TypeString || SinkType(f) == TypeString {
			return TypeString
		}
	}
	return TypeInt
}

// EntrySinkType is the sink type of the entry's variants, the control's too (all flows have the same one).
func EntrySinkType(m Meaning) string {
	if len(m.Flows) == 0 {
		return TypeInt
	}
	return SinkType(m.Flows[0])
}

// IntSlot tells whether the slot always holds an int in the entry's variants (Meaning.IntSlots).
func IntSlot(m Meaning, slot string) bool {
	for _, s := range m.IntSlots {
		if s == slot {
			return true
		}
	}
	return false
}

// ControlType is the type of the control's source: int in an int slot, else the value type.
func ControlType(m Meaning) string {
	if IntSlot(m, m.Control) {
		return TypeInt
	}
	return EntryValueType(m)
}

// placeholderNames are the {NAME}s the generator fills in itself; a slot cannot have one of these names.
var placeholderNames = map[string]bool{"V": true, "OP": true, "TYPE": true, "ZERO": true, "MARK": true, "TRAIT": true, "METHOD": true}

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
// becomes source() (the From slot), sink (the To slot) or the constant 10*(i+1) of its
// position i (the others). Control is a slot that no flow reads: the generator puts the
// source there for the row's control variant.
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
	// IntSlots are slots that hold an int even in a string variant: the selector slots of `control`, `compare` and
	// `index-select` flows (docs/DESIGN.md §4.3). Their constants are ints and a flow from one has type int.
	IntSlots []string `json:"int_slots,omitempty"`
	Flows    []Flow   `json:"flows"`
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
		for _, sl := range m.Slots {
			if placeholderNames[sl] {
				return nil, fmt.Errorf("%s: %s: slot %q is a placeholder of the generator", path, m.Row, sl)
			}
		}
		for _, sl := range m.IntSlots {
			if !slot[sl] || sl == "SINK" {
				return nil, fmt.Errorf("%s: %s: int_slots: %q is not a slot of the entry, or is SINK", path, m.Row, sl)
			}
		}
		for _, f := range m.Flows {
			fn := FuncName(f.ID)
			if funcs[fn] || !slot[f.From] || f.To != "SINK" || f.From == m.Control || f.Via == "" {
				return nil, fmt.Errorf("%s: %s: bad flow %q (duplicate id, unknown slot, a flow from the control slot, or no via)", path, m.Row, f.ID)
			}
			if !KnownVia(f.Via) {
				return nil, fmt.Errorf("%s: %s: flow %q: unknown via %q (add it to viaValues and DESIGN.md §4)", path, m.Row, f.ID, f.Via)
			}
			for _, ty := range []string{f.Type, f.SinkType} {
				if ty != "" && ty != TypeInt && ty != TypeString {
					return nil, fmt.Errorf("%s: %s: flow %q: type %q, want \"int\" or \"string\" (docs/DESIGN.md §4.3)", path, m.Row, f.ID, ty)
				}
			}
			if f.SinkType != "" && f.SinkType == FlowType(f) {
				return nil, fmt.Errorf("%s: %s: flow %q: sink_type %q is the type already: write it only where it differs", path, m.Row, f.ID, f.SinkType)
			}
			if SinkType(f) != EntrySinkType(m) {
				return nil, fmt.Errorf("%s: %s: flow %q: sink type %q, but the entry's other flows have %q (one control serves the entry, docs/DESIGN.md §4.3)", path, m.Row, f.ID, SinkType(f), EntrySinkType(m))
			}
			if want := map[bool]string{true: TypeInt, false: EntryValueType(m)}[IntSlot(m, f.From)]; EntryValueType(m) == TypeString && FlowType(f) != want {
				return nil, fmt.Errorf("%s: %s: flow %q: type %q from slot %s, want %q (a flow from an int slot is int, any other one has the entry's value type)", path, m.Row, f.ID, FlowType(f), f.From, want)
			}
			funcs[fn] = true
		}
	}
	return ms, nil
}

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
