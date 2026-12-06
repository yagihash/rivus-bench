package table

import (
	"strings"
	"testing"
)

func TestCheckStringReasons(t *testing.T) {
	str := Meaning{Row: "S", Flows: []Flow{{ID: "a", Type: "string"}}}
	mixed := Meaning{Row: "M", Flows: []Flow{{ID: "a"}, {ID: "b", Type: "string"}}}
	intOnly := func(row string) Meaning { return Meaning{Row: row, Flows: []Flow{{ID: "a"}}} }
	row := func(kind, reason, sr string) Row {
		return Row{Kind: kind, Variant: "-", Reason: reason, StringReason: sr}
	}
	for name, tc := range map[string]struct {
		rows []Row
		ms   []Meaning
		err  string
		warn string
	}{
		"ok int-only":           {[]Row{row("I", "no strings", "int-only")}, []Meaning{intOnly("I")}, "", ""},
		"ok string flow":        {[]Row{row("S", "", "")}, []Meaning{str}, "", ""},
		"ok mixed flows":        {[]Row{row("M", "", "")}, []Meaning{mixed}, "", ""},
		"unknown value":         {[]Row{row("I", "x", "bool-only")}, []Meaning{intOnly("I")}, `"bool-only" is not one of`, ""},
		"no meaning entry":      {[]Row{row("N", "x", "int-only")}, nil, "without a meaning entry", ""},
		"already has string":    {[]Row{row("S", "x", "int-only")}, []Meaning{str}, "has a string flow", ""},
		"mixed flows has some":  {[]Row{row("M", "x", "int-only")}, []Meaning{mixed}, "has a string flow", ""},
		"empty reason text":     {[]Row{row("I", "", "int-only")}, []Meaning{intOnly("I")}, "without a reason text", ""},
		"neither is a warning":  {[]Row{row("I", "", "")}, []Meaning{intOnly("I")}, "", "neither a string flow nor string_reason"},
		"no flow truth is fine": {[]Row{row("N", "", "")}, nil, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			errs, warns := CheckStringReasons(tc.rows, tc.ms)
			if got := strings.Join(errs, "\n"); (tc.err == "") != (got == "") || !strings.Contains(got, tc.err) {
				t.Errorf("errors %q, want %q", got, tc.err)
			}
			if got := strings.Join(warns, "\n"); (tc.warn == "") != (got == "") || !strings.Contains(got, tc.warn) {
				t.Errorf("warnings %q, want %q", got, tc.warn)
			}
		})
	}
}
