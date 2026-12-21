package scale

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Knob is one per-shape size flag (-fields, -nest, ...): its range, its default, and the shapes that take it. The table Knobs drives Validate,
// the defaults, the n3-min program of Committed and the meta fields, so a later shape adds an entry here, not another `if`.
type Knob struct {
	Flag          string
	Min, Def, Max int
	Shapes        []string
}

// wrapWideForm names wrap with -wrap-arg wide in the knob table: it takes the knobs of wrap and of the wide value.
const wrapWideForm = "wrap -wrap-arg wide"

// MaxSlots caps the slot count S = (nest+1)*fields of a wide value.
const MaxSlots = 8192

// Knobs are the per-shape size flags. The caps are provisional: they limit code size, and a change is a one-number edit.
var Knobs = []Knob{
	{"fields", 2, 8, 256, []string{"wide", wrapWideForm}},          // scalar fields per level type
	{"nest", 0, 2, 64, []string{"wide", wrapWideForm}},             // nesting levels below the top type
	{"hops", 1, 4, 100000, []string{"wide", wrapWideForm}},         // shared pass-through functions the value travels
	{"rebuild", 0, 0, 64, []string{"wide", wrapWideForm}},          // times the value is rebuilt field by field before the hops
	{"filled", 1, 1, MaxSlots - 1, []string{"wide", wrapWideForm}}, // slots a caller writes its source into; also at most S-1
	{"levels", 1, 4, 1000, []string{"wrap", wrapWideForm}},         // wrappers a request passes before its handler
}

// KnobSet is the size flags of one program: the ones that were given. A flag that is not here has its default.
type KnobSet map[string]int

// Knob is the value of a flag: the given one, or its default.
func (k KnobSet) Knob(flag string) int {
	if v, ok := k[flag]; ok {
		return v
	}
	for _, e := range Knobs {
		if e.Flag == flag {
			return e.Def
		}
	}
	panic("no knob " + flag)
}

// wrapWide says that the program is the overlap: wrap whose request is a wide value.
func (o Options) wrapWide() bool { return o.Shape == "wrap" && o.WrapArg == "wide" }

// form is the name of the program's shape in the knob table.
func (o Options) form() string {
	if o.wrapWide() {
		return wrapWideForm
	}
	return o.Shape
}

// KnobsOf are the knobs the shape (or form) takes, in table order.
func KnobsOf(shape string) (ks []Knob) {
	for _, k := range Knobs {
		if slices.Contains(k.Shapes, shape) {
			ks = append(ks, k)
		}
	}
	return
}

// MinKnobs is every knob of the shape at its minimum (the n3-min program); nil for a shape without knobs.
func MinKnobs(shape string) KnobSet {
	var m KnobSet
	for _, k := range KnobsOf(shape) {
		if m == nil {
			m = KnobSet{}
		}
		m[k.Flag] = k.Min
	}
	return m
}

// validateKnobs refuses -wrap-arg for another shape, a flag that the shape does not take, or out of its range, and a wide value
// with too many slots.
func (o Options) validateKnobs() error {
	switch {
	case o.WrapArg != "" && o.WrapArg != "lane" && o.WrapArg != "wide":
		return fmt.Errorf("-wrap-arg %q: lane or wide", o.WrapArg)
	case o.WrapArg != "" && o.Shape != "wrap":
		return fmt.Errorf("-wrap-arg %s: only wrap takes it", o.WrapArg)
	}
	var flags []string
	for f := range o.Knobs {
		flags = append(flags, f)
	}
	sort.Strings(flags)
	for _, f := range flags {
		v := o.Knobs[f]
		i := slices.IndexFunc(Knobs, func(k Knob) bool { return k.Flag == f })
		switch k := Knobs[max(i, 0)]; {
		case i < 0:
			return fmt.Errorf("-%s %d: not a size flag", f, v)
		case !slices.Contains(k.Shapes, o.form()):
			return fmt.Errorf("-%s %d: only %s takes it", f, v, strings.Join(k.Shapes, " or "))
		case v < k.Min || v > k.Max:
			return fmt.Errorf("-%s %d: must be from %d to %d", f, v, k.Min, k.Max)
		}
	}
	if o.Shape == "wide" || o.wrapWide() {
		w := wideSize(o.Knobs)
		s := w.Slots()
		if s > MaxSlots {
			return fmt.Errorf("-fields %d and -nest %d: %d slots, at most %d", w.Fields, w.Nest, s, MaxSlots)
		}
		if w.Filled >= s {
			return fmt.Errorf("-filled %d: must be less than the %d slots of -fields %d and -nest %d", w.Filled, s, w.Fields, w.Nest)
		}
	}
	return nil
}
