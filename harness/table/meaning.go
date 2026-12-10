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
	Type     string `json:"type,omitempty"` // "int" (the default) or "string" (docs/SPEC.md §4); the type of the source, the truth row's `type`
	// SinkType is the type of the sink when it differs from Type (a string source decides an int sink: a comparison;
	// an int selector decides a string sink); omitted = Type. The truth row has `sink_type` only then (§4.3).
	SinkType string `json:"sink_type,omitempty"`
	// Carry is the claim of a stdlib entry (stdlib.go): how much of the source the std call's result carries.
	Carry string `json:"carry,omitempty"`
}

// Value types of a flow (docs/SPEC.md §4, §5): what the source produces and the sink records.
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

// ValueType is the value type {TYPE} of the flow's variant (docs/SPEC.md §4): "string" if its type or its sink type
// is, else "int". It is what the variant's slots hold, except the entry's int slots.
func ValueType(f Flow) string {
	if FlowType(f) == TypeString || SinkType(f) == TypeString {
		return TypeString
	}
	return TypeInt
}

// Control is one control variant of an entry: Value is its value type and Sink the type of its sink.
type Control struct{ Name, ID, Value, Sink string }

// Controls are the entry's controls: ctrl_1 has the value type of the entry's first flow (int for an entry without
// flows) and, if some flow has the other value type, ctrl_2 has that one. A control's sink has the sink type
// of the flows of its value type (the loader checks that they agree).
func Controls(m Meaning) []Control {
	first := TypeInt
	if len(m.Flows) > 0 {
		first = ValueType(m.Flows[0])
	}
	sink := func(vt string) string {
		for _, f := range m.Flows {
			if ValueType(f) == vt {
				return SinkType(f)
			}
		}
		return vt
	}
	cs := []Control{{CtrlName, CtrlID, first, sink(first)}}
	for _, f := range m.Flows {
		if vt := ValueType(f); vt != first {
			return append(cs, Control{CtrlName2, CtrlID2, vt, sink(vt)})
		}
	}
	return cs
}

// Mixed tells whether the entry has flows of both value types.
func Mixed(m Meaning) bool { return len(Controls(m)) > 1 }

// IntSlot tells whether the slot always holds an int in the entry's variants (Meaning.IntSlots).
func IntSlot(m Meaning, slot string) bool {
	for _, s := range m.IntSlots {
		if s == slot {
			return true
		}
	}
	return false
}

// ControlSource is the type of a control's source: int in an int slot, else its value type.
func ControlSource(m Meaning, c Control) string {
	if IntSlot(m, m.Control) {
		return TypeInt
	}
	return c.Value
}

// placeholderNames are the {NAME}s the generator fills in itself; a slot cannot have one of these names.
var placeholderNames = map[string]bool{"V": true, "OP": true, "TYPE": true, "ZERO": true, "MARK": true, "TRAIT": true, "METHOD": true}

// viaValues is the vocabulary of Flow.Via (docs/SPEC.md §4): the values the Go, Dart and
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
	"std-call":      true,
	"std-callback":  true,
	"throw":         true,
	"tostring":      true,
	"variant":       true,
}

// KnownVia reports whether via is in the vocabulary of Flow.Via.
func KnownVia(via string) bool { return viaValues[via] }

// Meaning is the entry of one row in templates/<lang>/meaning/<Kind>.json (docs/SPEC.md §4).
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
	// `index-select` flows (docs/SPEC.md §4). Their constants are ints and a flow from one has type int.
	IntSlots []string `json:"int_slots,omitempty"`
	// FreshProcess runs every variant of the entry in a process of its own for each source value (docs/SPEC.md §4), for a row whose
	// value is set when a lazy or package-level initializer runs: it runs once per process, so one process could try one source value only.
	FreshProcess bool `json:"fresh_process,omitempty"`
	// Std, Pkg and Kind are the fields of a stdlib entry (stdlib.go): the std function, its package and the kind of the table.
	Std  string `json:"std,omitempty"`
	Pkg  string `json:"pkg,omitempty"`
	Kind string `json:"kind,omitempty"`
	// ImplicitCalls are the implicit-call kinds the entry's call makes (stdlib entries: `std-callback` for a closure that std calls). An implicit
	// call that a run observes and no listed kind claims fails the take; a listed kind that is not observed is allowed.
	ImplicitCalls []string `json:"implicit_calls,omitempty"`
	Flows         []Flow   `json:"flows"`
}

// FuncName is the name of the variant function of a flow id.
func FuncName(id string) string { return "flow_" + strings.ReplaceAll(id, "-", "_") }

// CtrlName is the name of the row's control function.
const CtrlName = "ctrl_1"

// CtrlName2 and CtrlID2 are the second control of an entry with int and string flows (Controls).
const (
	CtrlName2 = "ctrl_2"
	CtrlID2   = "ctrl-2"
)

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
		funcs := map[string]bool{CtrlName: true, CtrlName2: true} // function names only have to differ inside one row's fixture
		slot := map[string]bool{}
		for _, s := range m.Slots {
			slot[s] = true
		}
		if rows[m.Row] || len(m.Body) == 0 || !slot["SINK"] || !slot[m.Control] {
			return nil, fmt.Errorf("%s: %s: duplicate row, no body, no SINK slot or unknown control slot", path, m.Row)
		}
		rows[m.Row] = true
		if d := strings.Join(m.Decls, "\n"); Mixed(m) && usesTypeHolder(d) && !strings.Contains(d, "{V}") {
			return nil, fmt.Errorf("%s: %s: an entry with int and string flows whose decls use {TYPE}/{ZERO}/{MARK} needs {V} in them (one block per variant)", path, m.Row)
		}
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
				return nil, fmt.Errorf("%s: %s: flow %q: unknown via %q (add it to viaValues and docs/SPEC.md §4)", path, m.Row, f.ID, f.Via)
			}
			for _, ty := range []string{f.Type, f.SinkType} {
				if ty != "" && ty != TypeInt && ty != TypeString {
					return nil, fmt.Errorf("%s: %s: flow %q: type %q, want \"int\" or \"string\" (docs/SPEC.md §4)", path, m.Row, f.ID, ty)
				}
			}
			if f.SinkType != "" && f.SinkType == FlowType(f) {
				return nil, fmt.Errorf("%s: %s: flow %q: sink_type %q is the type already: write it only where it differs", path, m.Row, f.ID, f.SinkType)
			}
			for _, g := range m.Flows {
				if ValueType(g) == ValueType(f) && SinkType(g) != SinkType(f) {
					return nil, fmt.Errorf("%s: %s: flows %q and %q have the value type %s but different sink types (one control serves them, docs/SPEC.md §4)", path, m.Row, g.ID, f.ID, ValueType(f))
				}
			}
			if want := map[bool]string{true: TypeInt, false: ValueType(f)}[IntSlot(m, f.From)]; ValueType(f) == TypeString && FlowType(f) != want {
				return nil, fmt.Errorf("%s: %s: flow %q: type %q from slot %s, want %q (a flow from an int slot is int, any other one has the value type)", path, m.Row, f.ID, FlowType(f), f.From, want)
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

// usesTypeHolder tells whether the text has {TYPE}, {ZERO} or {MARK}.
func usesTypeHolder(text string) bool {
	return strings.Contains(text, "{TYPE}") || strings.Contains(text, "{ZERO}") || strings.Contains(text, "{MARK}")
}

// PerVariantDecls tells whether the entry's decls are written once per variant: they use a slot or {V}, or
// they use a type placeholder in an entry whose variants have two value types.
func PerVariantDecls(m Meaning) bool {
	d := strings.Join(m.Decls, "\n")
	if strings.Contains(d, "{V}") || Mixed(m) && usesTypeHolder(d) {
		return true
	}
	for _, s := range m.Slots {
		if strings.Contains(d, "{"+s+"}") {
			return true
		}
	}
	return false
}
