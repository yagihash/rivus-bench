package scale

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Knob is one per-shape size flag (-fields, -nest, ...): its range, its default, and the shapes that take it. The table Knobs drives Validate,
// the defaults, the flag help, the n3-min program of Committed and the meta fields, so a later shape adds an entry here, not another `if`.
type Knob struct {
	Flag          string
	Min, Def, Max int
	Shapes        []string
	MaxOf         map[string]int // a shape whose upper end is below Max; lookup only
	MinOf         map[string]int // a shape whose lower end is not Min; lookup only
	DefOf         map[string]int // a shape whose default is not Def; lookup only
	UpTo          string         // what the help says of the upper end, when it is not Max
	TimesN        int            // the product rule: -n times the value is at most this; 0 for none
	TimesNOf      map[string]int // a shape with a product rule of its own, in place of TimesN; lookup only
	// A size that follows N (-depth, -closures): DefN is its default in place of Def, DefHelp says it in the help, and the value is at most -n. Such
	// a knob has no n3-min program.
	DefN    func(n int) int
	DefHelp string
	AtMostN bool // a value above -n is refused; the default is at most MinN, so only a given value can be
}

// wrapWideForm names wrap with -wrap-arg wide in the knob table: it takes the knobs of wrap and of the wide value.
const wrapWideForm = "wrap -wrap-arg wide"

// MaxSlots caps the slot count S = (nest+1)*fields of a wide value.
const MaxSlots = 8192

// maxFills caps -n times -filled, the lines (per lane) that write the filled slots. A caller is about 8 lines, so this is what -n at its
// cap, MaxN, already makes; the fill lines come on top of the caller lines, so a program within the cap is about twice that of -n at MaxN
// at most.
const maxFills = 8 * MaxN

var wideForms = []string{"wide", wrapWideForm}

// MaxPlaces caps -places and -per-func.
const MaxPlaces = 20000

// maxRecFields caps -n times -fields of recclosure, a copy of which is about 5F+25 lines per lane (F = -fields). It lets -n reach MaxN
// with the default -fields.
const maxRecFields = 4 * MaxN

// maxAdapterFields caps -n times -fields of adapters, a class of which is about 2F+15 lines per lane (F = -fields).
const maxAdapterFields = 100000

// maxTableFields caps -n times -fields of tables, a table of which is about 100+20F lines per lane (F = -fields; at the
// default -hooks and -preds: Go 21F+89, Dart 18F+91, Rust 19F+117).
const maxTableFields = 40000

// maxCaptures caps -n times -captures of funnel, a call site of which is about 2M+5 lines per lane (M = -captures). It lets -n
// reach MaxN with the default -captures.
const maxCaptures = 4 * MaxN

// maxSiblings caps -n times -siblings of unwind, an element of which is one line per lane.
const maxSiblings = 100000

// maxChainValues caps -n times -chain of observed, the computed values of a lane (N columns of C = -chain each), each of them a class
// of its own. It lets -n reach MaxN with the default -chain.
const maxChainValues = 100000

// Knobs are the per-shape size flags. The caps are provisional: they limit code size, and a change is a one-number edit.
var Knobs = []Knob{
	// wide: scalar fields per level type; ctxscc: the fields of the context that carry values; recclosure: the fields read and captured;
	// adapters: the fields of each class; tables: the columns of each table
	{Flag: "fields", Min: 2, Def: 8, Max: 256, Shapes: []string{"wide", wrapWideForm, "ctxscc", "recclosure", "adapters", "tables"}, MaxOf: map[string]int{"ctxscc": CtxsccMaxFields},
		MinOf: map[string]int{"recclosure": 1, "tables": 1}, DefOf: map[string]int{"recclosure": 4, "adapters": 4, "tables": 4},
		TimesNOf: map[string]int{"recclosure": maxRecFields, "adapters": maxAdapterFields, "tables": maxTableFields}},
	// tables: the hooks of the configuration, and the predicates of the observed query
	{Flag: "hooks", Min: 1, Def: 2, Max: 1000, Shapes: []string{"tables"}},
	{Flag: "preds", Min: 1, Def: 2, Max: 1000, Shapes: []string{"tables"}},
	// unwind: the elements of each level
	{Flag: "siblings", Min: 1, Def: 3, Max: 1000, Shapes: []string{"unwind"}, TimesN: maxSiblings},
	// adapters: levels of wrapping beyond one of each class
	{Flag: "rewrap", Min: 0, Def: 0, Max: 1000, Shapes: []string{"adapters"}},
	// wide: nesting levels below the top type; hooks: levels of the written field
	{Flag: "nest", Min: 0, Def: 2, Max: 64, Shapes: append(slices.Clone(wideForms), "hooks"), DefOf: map[string]int{"hooks": 3}},
	{Flag: "hops", Min: 1, Def: 4, Max: 100000, Shapes: wideForms}, // shared pass-through functions the value travels
	{Flag: "rebuild", Min: 0, Def: 0, Max: 64, Shapes: wideForms},  // times the value is rebuilt field by field before the hops
	{Flag: "filled", Min: 1, Def: 1, Max: MaxSlots - 1, Shapes: wideForms, // slots a caller writes its source into
		UpTo: "S-1, S = (nest+1)*fields", TimesN: maxFills},
	// wrap: the wrappers a request passes before its handler; funnel: the functions the closure is handed through after run
	{Flag: "levels", Min: 1, Def: 4, Max: 1000, Shapes: []string{"wrap", wrapWideForm, "funnel"}, DefOf: map[string]int{"funnel": 1}},
	// funnel: the variables each closure captures
	{Flag: "captures", Min: 1, Def: 4, Max: 256, Shapes: []string{"funnel"}, TimesN: maxCaptures},
	{Flag: "depth", Min: 2, Max: MaxN, Shapes: []string{"recvswap"}, DefN: DefaultDepth, DefHelp: "max(2, N/2)", UpTo: "N"},   // spine length
	{Flag: "closures", Min: 0, Max: CtxsccMaxN, Shapes: []string{"ctxscc"}, DefN: DefaultClosures, DefHelp: "N/2", UpTo: "N"}, // ring edges made through a closure
	{Flag: "calls", Min: 1, Def: 1, Max: 8, Shapes: []string{"ctxscc"}},                                                       // calls into the group per function
	{Flag: "places", Min: 1, Def: 8, Max: MaxPlaces, Shapes: []string{"hooks", "tostring"}},                                   // stirring calls; tostring: the places
	{Flag: "per-func", Min: 1, Def: 100, Max: MaxPlaces, Shapes: []string{"hooks"}},                                           // stirring calls per function
	// visitor: node kinds, each a node class and a visit method of every visitor; whether the visitor changes at every node
	{Flag: "kinds", Min: 2, Def: 4, Max: 64, Shapes: []string{"visitor"}, TimesN: maxVisitorMethods},
	{Flag: "switch", Min: 0, Def: 0, Max: 1, Shapes: []string{"visitor"}},
	// tostring: the classes one place receives at run time
	{Flag: "mixed", Min: 1, Def: 2, Max: 8, Shapes: []string{"tostring"}, AtMostN: true, UpTo: "8, and at most N"},
	// cursors: the implementations of the cursor interface
	{Flag: "impls", Min: 3, Def: 3, Max: 9, Shapes: []string{"cursors"}, AtMostN: true, UpTo: "9, and at most N"},
	// observed: the computed values of each column, and the values each of them reads
	{Flag: "chain", Min: 1, Def: 1, Max: 100, Shapes: []string{"observed"}, TimesN: maxChainValues},
	{Flag: "reads", Min: 1, Def: 1, Max: 2, Shapes: []string{"observed"}},
}

// Help is the text of the knob's flag: the shapes that take it, the languages that have those shapes, its range and default, and its
// product rule.
func (k Knob) Help() string {
	var ls []string
	for _, l := range Langs {
		if slices.ContainsFunc(k.Shapes, func(form string) bool {
			shape, _, _ := strings.Cut(form, " ")
			_, ok := renderers[key{l, shape}]
			return ok
		}) {
			ls = append(ls, l)
		}
	}
	upTo := k.UpTo
	if upTo == "" {
		upTo = strconv.Itoa(k.Max)
	}
	for _, form := range k.Shapes {
		if v, ok := k.MaxOf[form]; ok {
			upTo += fmt.Sprintf(", %d for %s", v, form)
		}
	}
	for _, form := range k.Shapes {
		if v, ok := k.MinOf[form]; ok {
			upTo += fmt.Sprintf(", from %d for %s", v, form)
		}
	}
	if k.TimesN > 0 {
		upTo += fmt.Sprintf("; -n times -%s at most %d", k.Flag, k.TimesN)
	}
	for _, form := range k.Shapes {
		if v, ok := k.TimesNOf[form]; ok {
			upTo += fmt.Sprintf("; for %s, -n times -%s at most %d", form, k.Flag, v)
		}
	}
	def := k.DefHelp
	if def == "" {
		def = strconv.Itoa(k.Def)
		for _, form := range k.Shapes {
			if v, ok := k.DefOf[form]; ok {
				def += fmt.Sprintf(", %d for %s", v, form)
			}
		}
	}
	if len(ls) == 0 {
		ls = []string{"none yet"}
	}
	return fmt.Sprintf("-shape %s; lang %s (%d to %s; default %s)", k.takers(), strings.Join(ls, ", "), k.Min, upTo, def)
}

// defFor is the default of the knob for the shape (or form), for a default that does not follow N.
func (k Knob) defFor(form string) int {
	if v, ok := k.DefOf[form]; ok {
		return v
	}
	return k.Def
}

// timesNFor is the cap of -n times the knob for the shape (or form), 0 for none.
func (k Knob) timesNFor(form string) int {
	if v, ok := k.TimesNOf[form]; ok {
		return v
	}
	return k.TimesN
}

// minFor is the lower end of the knob for the shape (or form).
func (k Knob) minFor(form string) int {
	if v, ok := k.MinOf[form]; ok {
		return v
	}
	return k.Min
}

// maxFor is the upper end of the knob for the shape (or form).
func (k Knob) maxFor(form string) int {
	if v, ok := k.MaxOf[form]; ok {
		return v
	}
	return k.Max
}

// takers names the shapes that take the knob, for the help and the refusal of another shape.
func (k Knob) takers() string {
	names := k.Shapes
	if len(names) >= 2 && slices.Equal(names[:2], []string{"wrap", wrapWideForm}) {
		names = append([]string{"wrap (with or without -wrap-arg wide)"}, names[2:]...)
	}
	return strings.Join(names, " or ")
}

// KnobSet is the size flags of one program: the ones that were given. A flag that is not here has its default.
type KnobSet map[string]int

// Knob is the value of a flag: the given one, or its default. A default that follows N or the shape is not known here: a flag with a
// default that follows N, when not given, makes Knob panic, and one of DefOf gives the general Def; the caller must use Options.knob.
func (k KnobSet) Knob(flag string) int {
	if v, ok := k[flag]; ok {
		return v
	}
	for _, e := range Knobs {
		if e.Flag == flag {
			if e.DefN != nil {
				panic("knob " + flag + " has a default that follows N: use Options.knob")
			}
			return e.Def
		}
	}
	panic("no knob " + flag)
}

// knob is the value of a flag for the program: the given one, or its default, which may follow N or the shape.
func (o Options) knob(flag string) int {
	if _, ok := o.Knobs[flag]; !ok {
		for _, e := range Knobs {
			switch {
			case e.Flag != flag:
			case e.DefN != nil:
				return e.DefN(o.N)
			default:
				return e.defFor(o.form())
			}
		}
	}
	return o.Knobs.Knob(flag)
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

// MinKnobs is every knob of the shape at its minimum (the n3-min program), except a size that follows N; nil for a shape without such knobs.
func MinKnobs(shape string) KnobSet {
	var m KnobSet
	for _, k := range KnobsOf(shape) {
		if k.DefN != nil {
			continue
		}
		if m == nil {
			m = KnobSet{}
		}
		m[k.Flag] = k.minFor(shape)
	}
	return m
}

// minIsDefault says that every knob MinKnobs sets for the shape has its default at its minimum already.
func minIsDefault(shape string) bool {
	return !slices.ContainsFunc(KnobsOf(shape), func(k Knob) bool { return k.DefN == nil && k.defFor(shape) != k.minFor(shape) })
}

// validateKnobs refuses -wrap-arg for another shape, a flag that the shape does not take, or out of its range, and a wide value
// with too many slots, or a knob whose product with -n is above its cap.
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
			return fmt.Errorf("-%s %d: only %s takes it", f, v, k.takers())
		case v < k.minFor(o.form()) || v > k.maxFor(o.form()):
			return fmt.Errorf("-%s %d: must be from %d to %d", f, v, k.minFor(o.form()), k.maxFor(o.form()))
		case (k.DefN != nil || k.AtMostN) && v > o.N:
			return fmt.Errorf("-%s %d: must be from %d to -n %d", f, v, k.minFor(o.form()), o.N)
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
	for _, k := range Knobs {
		most := k.timesNFor(o.form())
		if most == 0 || !slices.Contains(k.Shapes, o.form()) {
			continue
		}
		if v := o.knob(k.Flag); o.N*v > most {
			return fmt.Errorf("-n %d and -%s %d: -n times -%s is %d, at most %d", o.N, k.Flag, v, k.Flag, o.N*v, most)
		}
	}
	return nil
}
