package gen

import (
	"strconv"
	"strings"

	"github.com/yagihash/rivus-bench/harness/table"
)

// FlowMarker starts the value-flow variants in a fixture; the static d()/t() counts stop there.
// FlowMarker is kept as it was when the meaning table was one file (the marker is part of the fixtures).
const FlowMarker = "// --- value-flow variants (templates/<lang>/meaning.json) ---"

// MaxDVariant is the limit of d() sites in one variant function (§4).
const MaxDVariant = 3

// variant renders one function of a meaning entry: source() at slot from ("" for none),
// sink at SINK, in the other slots the constant 10*(i+1) of the slot's position i in Slots. The probe line is filled in by FillProbes.
func variant(m table.Meaning, name, from string) string {
	var b strings.Builder
	b.WriteString("void " + name + "() {\n  @@PROBE " + name + "|" + name + "@@\n")
	for _, l := range m.Body {
		for i, s := range m.Slots {
			v := strconv.Itoa(10 * (i + 1)) // its own constant, so that a branch changes what the sink sees
			if s == from {
				v = "source()"
			} else if s == "SINK" {
				v = "sink"
			}
			l = strings.ReplaceAll(l, "{"+s+"}", v)
		}
		b.WriteString("  " + l + "\n")
	}
	return b.String() + "}\n"
}

// Variants returns the variant functions of a row: one per flow, then the control.
func Variants(m table.Meaning) []string {
	var vs []string
	for _, f := range m.Flows {
		vs = append(vs, variant(m, table.FuncName(f.ID), f.From))
	}
	return append(vs, variant(m, table.CtrlName, m.Control))
}
