package gen

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/yagihash/rivus-bench/harness/table"
)

// FlowMarker starts the value-flow variants in a fixture; the static d()/t() counts stop there.
// FlowMarker is kept as it was when the meaning table was one file (the marker is part of the fixtures).
const FlowMarker = "// --- value-flow variants (templates/<lang>/meaning.json) ---"

// MaxDVariant is the limit of d() sites in one variant function (§4).
const MaxDVariant = 3

// kinds is how a variant is typed: srcType is the type of the source (the from slot), sinkType of the sink,
// and value is the variant's value type ({TYPE}), what the other slots hold.
type kinds struct{ lang, value, srcType, sinkType string }

// typeName is the name of the value type in the language: {TYPE} becomes it.
func typeName(lang, typ string) string {
	switch {
	case lang == "rust" && typ == table.TypeInt:
		return "i64"
	case typ == table.TypeInt:
		return "int"
	case lang == "dart" || lang == "rust":
		return "String"
	}
	return "string"
}

// fill puts the variant into one line of the table: the source at slot from ("" for none),
// sink at SINK, in the other slots the constant 10*(i+1) of the slot's position i in Slots
// (so that a branch changes what the sink sees), the variant's name at {V}. A string variant
// (§4.3) has sourceString(), sinkString and the string constant "c10" instead, except in the
// entry's int slots; {TYPE}, {ZERO} and {MARK} become the value type, its zero and a marker
// that no source or constant takes (int `int`, `0`, `-5`; string `string`/`String`, `""`, `"mark"`). Rust spells
// the int `i64` and its string `String`, so its string zero, marker and constants are `String::new()` and
// `"mark".to_string()`, `"c10".to_string()` (a `&str` literal is not a `String`, §4.3).
func fill(m table.Meaning, l, name, from string, k kinds) string {
	vt := k.value
	zero, mark := "0", "-5"
	if vt == table.TypeString {
		zero, mark = `""`, `"mark"`
		if k.lang == "rust" {
			zero, mark = `String::new()`, `"mark".to_string()`
		}
	}
	l = strings.NewReplacer("{TYPE}", typeName(k.lang, vt), "{ZERO}", zero, "{MARK}", mark).Replace(l)
	for i, s := range m.Slots {
		v := strconv.Itoa(10 * (i + 1))
		if vt == table.TypeString && !table.IntSlot(m, s) {
			v = `"c` + v + `"`
			if k.lang == "rust" {
				v += ".to_string()"
			}
		}
		if s == from {
			v = "source()"
			if k.srcType == table.TypeString {
				v = fnName(k.lang, "source") + "()"
			}
		} else if s == "SINK" {
			v = "sink"
			if k.sinkType == table.TypeString {
				v = fnName(k.lang, "sink")
			}
		}
		l = strings.ReplaceAll(l, "{"+s+"}", v)
	}
	l = strings.ReplaceAll(l, "{V}", name)
	if k.sinkType == table.TypeString { // a body that writes `sink(` itself (not {SINK}) gets the string sink too
		l = sinkCallRe.ReplaceAllString(l, fnName(k.lang, "sink")+"(")
	}
	return l
}

// fnName is the string form of the runtime function "source" or "sink" in the language: `sourceString`, Rust `source_string`.
func fnName(lang, f string) string {
	if lang == "rust" {
		return f + "_string"
	}
	return f + "String"
}

var sinkCallRe = regexp.MustCompile(`\bsink\(`)

// variant renders the declarations (if per variant) and one function of a meaning entry. The probe line is filled in by FillProbes.
func variant(lang string, m table.Meaning, name, from string, k kinds) string {
	k.lang = lang
	var b strings.Builder
	if perVariant(m) {
		for _, l := range m.Decls {
			b.WriteString(fill(m, l, name, from, k) + "\n")
		}
		if len(m.Decls) > 0 {
			b.WriteString("\n")
		}
	}
	if lang == "go" { // the probe is written by InsertProbes, like the other functions'
		b.WriteString("func " + name + "() {\n")
		for _, l := range m.Body {
			b.WriteString("\t" + fill(m, l, name, from, k) + "\n")
		}
		return b.String() + "}\n"
	}
	sig := "void " + name + "() {"
	if lang == "rust" { // pub: the driver of the take's copy calls it (docs/SPEC.md §4)
		sig = "pub fn " + name + "() {"
	} else if m.Async {
		sig = "Future<void> " + name + "() async {"
	}
	ind := "  "
	if lang == "rust" {
		ind = "    "
	}
	b.WriteString(sig + "\n" + ind + "@@PROBE " + name + "|" + name + "@@\n")
	for _, l := range m.Body {
		b.WriteString(ind + fill(m, l, name, from, k) + "\n")
	}
	return b.String() + "}\n"
}

// perVariant tells whether the declarations of the entry are written per variant (table.PerVariantDecls); if not, one block serves all variants.
func perVariant(m table.Meaning) bool { return table.PerVariantDecls(m) }

// Variants returns the variant functions of a row: one per flow, then the control. The
// entry's shared declarations (no slot, no {V}) come first, before the first variant.
func Variants(m table.Meaning) []string { return VariantsOf("dart", m) }

// VariantsOf is Variants for the language lang ("go", "dart" or "rust").
func VariantsOf(lang string, m table.Meaning) []string {
	var vs []string
	for _, f := range m.Flows {
		vs = append(vs, variant(lang, m, table.FuncName(f.ID), f.From, kinds{value: table.ValueType(f), srcType: table.FlowType(f), sinkType: table.SinkType(f)}))
	}
	for _, c := range table.Controls(m) {
		vs = append(vs, variant(lang, m, c.Name, m.Control, kinds{value: c.Value, srcType: table.ControlSource(m, c), sinkType: c.Sink}))
	}
	if len(m.Decls) > 0 && !perVariant(m) {
		var ds []string // shared declarations: the entry has one value type (the loader checks)
		for _, l := range m.Decls {
			ds = append(ds, fill(m, l, "", "", kinds{lang: lang, value: table.Controls(m)[0].Value}))
		}
		vs[0] = strings.Join(ds, "\n") + "\n\n" + vs[0]
	}
	return vs
}

var nameRe = regexp.MustCompile(`(?m)^(?:void|Future<void>|func|pub fn) (\w+)\(\) (?:async )?\{$`)

// variantName is the function name of a rendered variant.
func variantName(v string) string { return nameRe.FindStringSubmatch(v)[1] }
