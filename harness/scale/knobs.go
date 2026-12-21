package scale

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Knob is one per-shape size flag (-fields, -nest, ...): its range, its default, the shapes that take it and, when not every language's
// renderer does, the languages (nil is all). The table Knobs drives Validate,
// the defaults, the n3-min program of Committed and the meta fields, so a later shape adds an entry here, not another `if`.
type Knob struct {
	Flag          string
	Min, Def, Max int
	Shapes        []string
	Langs         []string
}

// MaxSlots caps the slot count S = (nest+1)*fields of a wide value.
const MaxSlots = 8192

// Knobs are the per-shape size flags. The caps are provisional: they limit code size, and a change is a one-number edit.
var Knobs = []Knob{
	{"fields", 2, 8, 256, []string{"wide"}, nil},                     // scalar fields per level type
	{"nest", 0, 2, 64, []string{"wide"}, nil},                        // nesting levels below the top type
	{"hops", 1, 4, 100000, []string{"wide"}, nil},                    // shared pass-through functions the value travels
	{"rebuild", 0, 0, 64, []string{"wide"}, []string{"go"}},          // times the value is rebuilt field by field before the hops
	{"filled", 1, 1, MaxSlots - 1, []string{"wide"}, []string{"go"}}, // slots a caller writes its source into; also at most S-1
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

// takes says whether the renderer of the language takes the knob.
func (k Knob) takes(lang string) bool { return k.Langs == nil || slices.Contains(k.Langs, lang) }

// KnobsOf are the knobs the shape takes in the language, in table order.
func KnobsOf(shape, lang string) (ks []Knob) {
	for _, k := range Knobs {
		if slices.Contains(k.Shapes, shape) && k.takes(lang) {
			ks = append(ks, k)
		}
	}
	return
}

// MinKnobs is every knob of the shape at its minimum (the n3-min program); nil for a shape without knobs.
func MinKnobs(shape, lang string) KnobSet {
	var m KnobSet
	for _, k := range KnobsOf(shape, lang) {
		if m == nil {
			m = KnobSet{}
		}
		m[k.Flag] = k.Min
	}
	return m
}

// validateKnobs refuses a flag that the shape does not take, or out of its range, and a wide value with too many slots.
func (o Options) validateKnobs() error {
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
		case !slices.Contains(k.Shapes, o.Shape):
			return fmt.Errorf("-%s %d: only %s takes it", f, v, strings.Join(k.Shapes, ", "))
		case !k.takes(o.Lang):
			return fmt.Errorf("-%s %d: only -lang %s takes it", f, v, strings.Join(k.Langs, ", "))
		case v < k.Min || v > k.Max:
			return fmt.Errorf("-%s %d: must be from %d to %d", f, v, k.Min, k.Max)
		}
	}
	if o.Shape == "wide" {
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
