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

// fill puts the variant into one line of the table: the source at slot from ("" for none),
// sink at SINK, in the other slots the constant 10*(i+1) of the slot's position i in Slots
// (so that a branch changes what the sink sees), the variant's name at {V}. A string variant
// (typ is table.TypeString, §4.3) has sourceString(), sinkString and the string constant "c10" instead.
func fill(m table.Meaning, l, name, from, typ string) string {
	for i, s := range m.Slots {
		v := strconv.Itoa(10 * (i + 1))
		src, snk := "source()", "sink"
		if typ == table.TypeString {
			v, src, snk = `"c`+v+`"`, "sourceString()", "sinkString"
		}
		if s == from {
			v = src
		} else if s == "SINK" {
			v = snk
		}
		l = strings.ReplaceAll(l, "{"+s+"}", v)
	}
	return strings.ReplaceAll(l, "{V}", name)
}

// variant renders the declarations (if per variant) and one function of a meaning entry. The probe line is filled in by FillProbes.
func variant(lang string, m table.Meaning, name, from, typ string) string {
	var b strings.Builder
	if perVariant(m) {
		for _, l := range m.Decls {
			b.WriteString(fill(m, l, name, from, typ) + "\n")
		}
		if len(m.Decls) > 0 {
			b.WriteString("\n")
		}
	}
	if lang == "go" { // the probe is written by InsertProbes, like the other functions'
		b.WriteString("func " + name + "() {\n")
		for _, l := range m.Body {
			b.WriteString("\t" + fill(m, l, name, from, typ) + "\n")
		}
		return b.String() + "}\n"
	}
	sig := "void " + name + "() {"
	if lang == "rust" { // pub: the driver of the take's copy calls it (DESIGN.md §4.2)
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
		b.WriteString(ind + fill(m, l, name, from, typ) + "\n")
	}
	return b.String() + "}\n"
}

// perVariant tells whether the declarations of the entry use a slot or {V}; if not, one block serves all variants.
func perVariant(m table.Meaning) bool {
	d := strings.Join(m.Decls, "\n")
	if strings.Contains(d, "{V}") {
		return true
	}
	for _, s := range m.Slots {
		if strings.Contains(d, "{"+s+"}") {
			return true
		}
	}
	return false
}

// Variants returns the variant functions of a row: one per flow, then the control. The
// entry's shared declarations (no slot, no {V}) come first, before the first variant.
func Variants(m table.Meaning) []string { return VariantsOf("dart", m) }

// VariantsOf is Variants for the language lang ("go", "dart" or "rust").
func VariantsOf(lang string, m table.Meaning) []string {
	var vs []string
	for _, f := range m.Flows {
		vs = append(vs, variant(lang, m, table.FuncName(f.ID), f.From, table.FlowType(f)))
	}
	vs = append(vs, variant(lang, m, table.CtrlName, m.Control, table.EntryType(m)))
	if len(m.Decls) > 0 && !perVariant(m) {
		vs[0] = strings.Join(m.Decls, "\n") + "\n\n" + vs[0]
	}
	return vs
}

var nameRe = regexp.MustCompile(`(?m)^(?:void|Future<void>|func|pub fn) (\w+)\(\) (?:async )?\{$`)

// variantName is the function name of a rendered variant.
func variantName(v string) string { return nameRe.FindStringSubmatch(v)[1] }
