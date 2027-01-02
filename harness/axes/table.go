// Package axes is the axes set (G24): for each axis of the value flow (the request context, a field, an index, the receiver, the
// allocation site, an overwrite, a branch, a closure) a few variants, each a fixture with a pair of functions for each type of its axis. The flow
// function carries the source to the sink; its control is the same function with exactly one thing changed, so that the sink no longer
// depends on the source. The pair is the unit: a tool that cannot tell a pair apart (its control reports the flow's source and sink) fails
// it.
//
// The set is written in one table per axis, templates/<lang>/axes/<axis>.json (Table): the lines of the flow function and of its control, in
// the language's own syntax, with slots for what the types change. This package renders the fixtures from the tables (Generate), and
// takes their truth (Take, take.go): the flow check by running, the calls by running, and the position-pair rule (package pairs). The
// truth is in axes/<lang>/truth, the fixtures in axes/<lang>/fixtures/<axis>--<variant>.
package axes

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Plan is the axes and their variants, in the order of the set. A table must have an entry for each variant of its axis (or say why the
// language has none).
//
// Langs are the languages that have the axis; nil is all of them. A language joins an axis with the task that writes its table, and until
// then has no cell for it (so that no cell is todo meanwhile).
var Plan = []PlanAxis{
	{Axis: "ctx", Variants: []string{"local", "call"}},
	{Axis: "field", Variants: fieldVariants(), Only: fieldOnly()},
	{Axis: "index", Variants: indexVariants(), Only: indexOnly()},
	{Axis: "recv", Variants: []string{"static", "local", "call"}},
	{Axis: "alloc", Variants: []string{"local", "call"}},
	{Axis: "overwrite", Variants: overwriteVariants(), Only: map[string][]string{"restore": {"go"}, "restore-self": {"go"}}},
	{Axis: "branch", Variants: branchVariants()},
	{Axis: "closure", Variants: closureVariants(), Only: closureOnly()},
	{Axis: "depth", Variants: depthVariants(), Langs: []string{"go", "dart", "rust"}, Only: depthOnly()},
	{Axis: "combo", Variants: comboVariants(), Langs: []string{"go", "dart", "rust"}},
	{Axis: "lookup", Variants: lookupVariants(), Langs: []string{"go", "dart", "rust"}},
	{Axis: "alias", Variants: aliasVariants(), Langs: []string{"go", "dart", "rust"}},
	{Axis: "dyn", Variants: dynVariants(), Langs: []string{"go", "dart", "rust"}},
	{Axis: "shared", Variants: sharedVariants(), Langs: []string{"go", "dart", "rust"}},
	{Axis: "hostdep", Variants: hostdepVariants(), Langs: []string{"dart"}},
	{Axis: "throwstd", Variants: []string{"parse-int", "parse-json", "parse-date", "parse-uri", "future-error"}, Langs: []string{"dart"}},
	{Axis: "throwdep", Variants: throwdepVariants(), Langs: []string{"dart"}},
	{Axis: "stream", Variants: streamVariants(), Langs: []string{"dart"}},
	{Axis: "interp", Variants: interpVariants(), Langs: []string{"dart"}},
	{Axis: "options", Variants: optionsVariants(), Langs: []string{"go"}},
	{Axis: "writer", Variants: writerVariants(), Langs: []string{"go"}},
	{Axis: "defer", Variants: deferVariants(), Langs: []string{"go"}},
	{Axis: "callback", Variants: callbackVariants(), Langs: []string{"go", "dart"}, Only: map[string][]string{"reviver-decode": {"dart"}, "reviver-codec": {"dart"}, "fmt-string-ptr": {"go"}, "fmt-string-slice": {"go"}, "fmt-string-map": {"go"}, "fmt-string-val": {"go"}, "fmt-error": {"go"}, "fmt-write": {"go"}}},
	{Axis: "late", Variants: lateVariants(), Langs: []string{"go", "dart", "rust"}, Only: map[string][]string{"timer": {"rust"}, "when-complete": {"go", "rust"}}},
	{Axis: "bystander", Variants: bystanderVariants(), Langs: []string{"go", "dart", "rust"}, Only: map[string][]string{"values": {"dart"}, "values-alone": {"dart"}}},
	{Axis: "dep", Variants: depVariants(), Langs: []string{"go"}},
	{Axis: "request", Variants: requestVariants(), Langs: []string{"go"}},
	{Axis: "chan", Variants: chanVariants(), Langs: []string{"go", "rust"}},
	{Axis: "origin", Variants: originVariants(), Langs: []string{"go", "dart", "rust"}, Only: originOnly()},
	{Axis: "fnval", Variants: fnvalVariants(), Langs: []string{"go"}},
	{Axis: "depfield", Variants: depfieldVariants(), Langs: []string{"go"}},
	{Axis: "twice", Variants: twiceVariants(), Langs: []string{"go", "dart"}},
}

// overwriteVariants are the ways a variable that holds the source is, or is not, overwritten: by a constant in the same function (local),
// through a call that returns its argument (call) or that writes through a reference (ref), after a reference is passed to a function that
// does not keep it (fmt-cond, fmt-copy, fn-cond, len-cond, and noref-cond, which passes none), and by a function that writes back the value
// that it read through its pointer parameter, so that the value survives (restore and restore-self, Go only: a constant is written in
// between, or the value is read and written back with nothing in between). The control of the last two calls a function that ends with a constant.
func overwriteVariants() []string {
	return []string{"local", "call", "ref", "fmt-cond", "fmt-copy", "fn-cond", "len-cond", "noref-cond", "restore", "restore-self"}
}

// sharedVariants are the ways a program takes the same shared object out again for each
// use: getter and factory are Dart only (Go and Rust have no property that calls a
// function and no constructor), stream and promise share a global channel or one-shot.
func sharedVariants() []string {
	return []string{"field", "method", "func", "first-use", "child", "getter", "factory", "stream", "promise"}
}

// streamVariants are the ways one value is taken out of a Stream without await for, Dart only (Go and Rust have no Stream in their
// standard library): first, first-where (a predicate of the program picks it), to-list (the list is indexed) and bounded (first, on a
// stream whose element type is a bounded type parameter). The stream holds one object with a field from outside and a constant one; the
// control reads the constant.
func streamVariants() []string {
	return []string{"first", "first-where", "to-list", "bounded"}
}

// interpVariants are the objects that hold a string, are written into a string by interpolation and have the piece taken out again by a
// function of the program, Dart only: a list, a map, a record, and, to compare the others with, a class with a toString of its own. The
// language or the standard library writes the text of the first three. The control builds the object of the other string (class: swaps the
// arguments), and the second control writes a constant.
func interpVariants() []string {
	return []string{"list", "map", "record", "class"}
}

// PlanAxis is one axis of Plan.
type PlanAxis struct {
	Axis     string
	Variants []string
	Langs    []string
	// Only names the variants that not every language of the axis has, with the languages that have them.
	Only map[string][]string
}

// PlanFor is the axes of Plan that lang has, each with the variants that lang has.
func PlanFor(lang string) []PlanAxis {
	var out []PlanAxis
	for _, p := range Plan {
		if p.Langs == nil || slices.Contains(p.Langs, lang) {
			p.Variants = slices.DeleteFunc(slices.Clone(p.Variants), func(v string) bool {
				l, ok := p.Only[v]
				return ok && !slices.Contains(l, lang)
			})
			out = append(out, p)
		}
	}
	return out
}

// indexVariants are the variants of the index axis: a constant index in the same function (local), through a call (call) and a map (map);
// then the elements of a slice or list taken as a parameter, each read in one way (param-<way>-<what>): for (a loop that returns the first
// element), first (first() / .first), get (get(0) / elementAt(0)) and next (iter().next() / .iterator / a pull closure in Go); the element is
// a struct read by a field (fld; lit is a caller that passes an array literal, vec one that builds a vector or list first) or the value itself
// (elem). The control puts the value in the other field, or in the other element.
func indexVariants() []string {
	out := []string{"local", "call", "map"}
	for _, w := range []string{"for-fld-lit", "for-fld-vec", "first-fld", "get-fld", "next-fld", "for-elem", "first-elem", "get-elem", "next-elem"} {
		out = append(out, "param-"+w)
	}
	// param-<way>-fld: a field of an element of a parameter, the element taken in one more way: the one with the largest key (max), the
	// last one removed (pop), by a generic function of the program (generic), the first value of a map (mapval) or a pattern (pattern).
	for _, w := range []string{"max", "pop", "generic", "mapval", "pattern"} {
		out = append(out, "param-"+w+"-fld")
	}
	// take-<way>: the struct elements of a local container, one taken out in the way the name says (const index, variable index, last,
	// a loop that stops at the first, after skipping one); the control takes another element.
	for _, w := range []string{"const", "var", "last", "for", "skip"} {
		out = append(out, "take-"+w)
	}
	// mapval-<shape>: a map whose values are lists (mapval-list reads, mapval-list-set writes then reads; the control reads the other element) or
	// structs and lists under two keys (mapval-key-struct, -list, -call: the control reads the value of the other key).
	for _, w := range []string{"list", "list-set", "key-struct", "key-list", "key-call"} {
		out = append(out, "mapval-"+w)
	}
	// write-<way>: an element of a struct container taken out and its field written inside a function (by a reference or pointer to the
	// element, through a variable, to the last element, or by a method); the flow reads that element, the control another one.
	for _, w := range []string{"index", "local", "last", "method"} {
		out = append(out, "write-"+w)
	}
	// move-<way>: a read after the elements are reordered (swap, reverse), grown (insert at the front) or shrunk (remove the first); where the
	// element ends up decides what the flow reads and what the control reads. No sort: its comparator is an implicit call, which the set has none.
	for _, w := range []string{"swap", "reverse", "insert", "remove"} {
		out = append(out, "move-"+w)
	}
	// put-<way>: a value put into an empty map under a constant key and taken out again. local and param differ only in where the value comes
	// from (made in the function, or a parameter of it); entry reads by "get, or put this", remove by the call that removes it, values by a
	// loop over the values, and out has a function that puts into the map it gets. The control reads the other key (param: swaps the
	// arguments), or the other map (values, out).
	for _, w := range []string{"local", "param", "entry", "remove", "values", "out"} {
		out = append(out, "put-"+w)
	}
	// mapkey-<shape>: a function takes the keys of a map out, and the program reads them from its result: inverted to a map (invert), as
	// a list of entries (entries) or as a list of keys (list). The key is the source and the value a constant; the control has them the
	// other way round, and the second control reads something else of the same map, or the keys of another. Dart only (indexOnly). Unlike
	// callback--mapkey no closure is called, and unlike the Map.entries and Map.keys rows of stdlib the program's own function reads the map.
	for _, w := range []string{"invert", "entries", "list"} {
		out = append(out, "mapkey-"+w)
	}
	// wide-<shape>: a map or a list of one class is held under a wider static type, with dynamic elements, and an element is taken out, cast
	// and read: by another variable (map, list), as a copy (map-of) or as a parameter (arg). The flow reads the field with the source, the
	// first control the other field and the second the other element; in wide-arg, which reads in a function, the controls change the line
	// that makes the map. In wide-put and wide-put-arg the object goes the other way, in through the wider type (another variable, or a
	// parameter) from a function with a dynamic result, and is read through the map's own type; the controls read the other field and another
	// map. Dart only (indexOnly).
	for _, w := range []string{"map", "list", "map-of", "arg", "put", "put-arg"} {
		out = append(out, "wide-"+w)
	}
	return out
}

// fieldOnly names the languages of the field variants that not every language of the axis has.
func fieldOnly() map[string][]string {
	return map[string][]string{"iface-abstract-field": {"dart"}, "iface-getter": {"dart"}, "dyn-getter": {"dart"}, "dyn-field": {"dart"}, "dyn-method": {"dart"}, "dyn-method-two": {"dart"}}
}

// indexOnly names the languages of the index variants that not every language of the axis has.
func indexOnly() map[string][]string {
	return map[string][]string{"mapkey-invert": {"dart"}, "mapkey-entries": {"dart"}, "mapkey-list": {"dart"},
		"wide-map": {"dart"}, "wide-list": {"dart"}, "wide-map-of": {"dart"}, "wide-arg": {"dart"},
		"wide-put": {"dart"}, "wide-put-arg": {"dart"}}
}

// branchVariants are the variants of the branch axis: a constant condition in the same function (local), through a call (call) and a switch
// (switch); then a handler table, a list of (name, function value) elements where a constant name picks the function that is called
// (table-<way>: scan is a loop with an if on the name, find a function that returns the function value, call a function that finds and calls
// it). The flow picks the handler that writes the source; the control picks the other, so the first is a dead branch decided by the constant.
func branchVariants() []string {
	out := []string{"local", "call", "switch", "table-scan", "table-find", "table-call"}
	// fail-<way>: a function that returns a failure value (Go an error, Rust an Err, Dart a thrown exception) or a success value, and a caller
	// that passes the failure up (Go if err != nil, Rust ?, Dart a throw that is not caught). Only the failure carries the source, in its
	// message (fail-lib: a library wraps the message, fmt.Errorf, io::Error::new, Exception; fail-new: errors.New, a Box<dyn Error> made from a
	// String, a class of our own); the flow sinks the message and the control sinks the success value. fail-ok is the other pair: the success
	// value carries the source (the flow sinks it, the control sinks the success value of a call that got a constant).
	return append(out, "fail-lib", "fail-new", "fail-ok")
}

// fieldVariants are the variants of the field axis: a field written and read in one function (local), through a call (call) and nested
// (nested); then a container of structs that is copied by a function (copy-<way>: spread, builtin, extend, collect, loop) or that a function
// adds an element to (add-ret returns the grown container, add-inplace grows the one it is given). Only field a of the element has the
// source; the flow reads a and the control reads b. Then nest-<shape>: a container whose elements hold the source at another depth than the
// control's field (nest-struct-lit/set/for: a struct inside the element; nest-list-lit/call: a list inside the element; nest-lists-fld/top: a
// list of lists); the flow reads the field with the source, the control reads the other.
//
// Four read a field of a receiver whose static type does not show what the read runs: the receiver has an abstract type that
// declares an abstract field (iface-abstract-field) or a getter (iface-getter), or is dynamic (dyn-getter; dyn-field). The read runs a getter
// in all but dyn-field, which reads a plain field, to compare. The first control puts the source in the other field, and the second reads
// something else. Dart only (fieldOnly).
//
// In dyn-method and dyn-method-two a method of a dynamic receiver makes a new object from the fields of the receiver and returns it, where
// dyn-getter's getter returns the field itself, and a field of that object is read. In dyn-method-two a second class has a method of the
// same name that uses the other field. The first control puts the source in the other field, and the second reads the result for the other
// object. Dart only (fieldOnly).
func fieldVariants() []string {
	out := []string{"local", "call", "nested"}
	for _, w := range []string{"copy-spread", "copy-builtin", "copy-extend", "copy-collect", "copy-loop", "add-ret", "add-inplace"} {
		out = append(out, w)
	}
	for _, w := range []string{"struct-lit", "struct-set", "struct-for", "list-lit", "list-call", "lists-fld", "lists-top"} {
		out = append(out, "nest-"+w)
	}
	// mapval-write (a field of a map value written in place) and mapval-get (a field of a value taken out by its key): the control reads the other field.
	out = append(out, "mapval-write", "mapval-get")
	// wrap-<way>: the element is wrapped in an Option (wrap-option: tested and read in place; -call: a function returns it wrapped; -unwrap:
	// taken out with no test), a Result (wrap-result) or a Future (wrap-future); the flow reads field a, the control field b.
	for _, w := range []string{"option", "option-call", "option-unwrap", "result", "future"} {
		out = append(out, "wrap-"+w)
	}
	// async-<way>: an async body (Go: a goroutine's closure or a returned function value; Dart: an async function; Rust: an async fn) takes two
	// arguments, a that holds the source and a struct b that does not, and passes one field to the sink. The flow reads a (or a field of it), the
	// control a field of b, two or three levels down. await: awaited at once; later: the future (the function value) is kept and awaited later;
	// pat: b is taken apart by a pattern (Rust: in the parameter; Dart: an object pattern in the body); macro: a macro_rules! wraps the async fn
	// (Rust only).
	for _, w := range []string{"await", "later", "pat", "macro"} {
		out = append(out, "async-"+w)
	}
	// box-<put>-<take>: an object goes into the field n of a slot, a container of the fixture whose field has the type of its type parameter,
	// and a field of the object is read back. The object is put in by the constructor (new), a generic function (wrap) or an assignment
	// after the build (set), and taken out by the field or by get(). plain is new-field with a container that has no type parameter.
	// iface and embed are new-get with one thing more: get() is called through a generic interface or trait that the slot implements
	// (iface), or on a struct that embeds the slot (embed; Dart: a class that extends it; Rust has neither).
	for _, w := range []string{"new-field", "new-get", "wrap-field", "wrap-get", "set-field", "set-get", "plain", "iface", "embed"} {
		out = append(out, "box-"+w)
	}
	return append(out, "iface-abstract-field", "iface-getter", "dyn-getter", "dyn-field", "dyn-method", "dyn-method-two")
}

// closureVariants are the variants of the closure axis: a closure built in the same function (local) and returned by a call (call); then a
// chain of closures in a function-value field, where each step keeps the previous value and sets a new closure that calls a side closure and
// then the previous one, the way cleanup functions are stacked (chain-2, -3, -5: that many closures in the chain; chain-fn-3: a function
// does the chaining; chain-local-3: a local variable holds the function value instead of a field). The flow's innermost closure captures
// the source and the control's captures a constant.
//
// The write-* variants have a closure that writes a field of an object outside of it, a field of the method's receiver (self) or of an
// object the function got as a parameter (obj): called where it was made (direct), by a function it is passed to (arg), by the caller of
// the function that returns it (ret), through a holder's field (field) or out of a list (list). The controls read another field or
// another object, or call a sister function that does not call the closure.
//
// The pair-* variants have a function that returns two closures over one variable of its own, set writes it and get reads it: as two
// results (pair-ret) or in the fields of a struct or an object (pair-struct). It is called twice; the flow writes the source through the
// first pair and reads through it, and the control reads through the second.
//
// The cap-* variants have a closure that captures an object of which only one field holds the source: it returns one field (field), one of
// two closures over the object is called (two), or it returns the whole object and the caller reads a field (object). The controls read the
// other field or call the other closure, and the second control changes what the first does not: the closure's field or the object's
// arguments. Dart only (closureOnly).
func closureVariants() []string {
	return []string{"local", "call", "chain-2", "chain-3", "chain-5", "chain-fn-3", "chain-local-3",
		"write-self-direct", "write-self-arg", "write-self-ret", "write-self-field", "write-self-list",
		"write-obj-direct", "write-obj-arg", "write-obj-ret", "write-obj-field", "write-obj-list", "pair-ret", "pair-struct",
		"cap-field", "cap-two", "cap-object"}
}

// closureOnly names the languages of the closure variants that not every language of the axis has.
func closureOnly() map[string][]string {
	return map[string][]string{"cap-field": {"dart"}, "cap-two": {"dart"}, "cap-object": {"dart"}}
}

// depthVariants are the variants of the depth axis: the field chains of depth 1 to 5, a.b.c (fld), xs[i].a.b (elfld) and m[k].f.g
// (mapfld); a container of containers (elel-N has N container levels, N = 2 to 4, mixing slices and maps); and fields
// through a pointer or reference (ptr-1 to 4; ptr-4 is Rust's Rc<RefCell<S>>); a chain of closure captures (cap-1 to 3, the last one with a
// recursive closure); and one long path that mixes fields, pointers and elements (mix-5 to 7); and a shallow write with a deep read path (rd-3 to 5). Then, Go only
// (depthOnly): longer field chains (fld-6, -8); the chain written and read in functions of their own (fldfn-4, -6, -8); a chain with a map
// value and a slice element in its middle (fldmix-6, -8); and the fourth node of a type that contains itself (rec-4).
func depthVariants() []string {
	var out []string
	for _, k := range []string{"fld", "elfld", "mapfld"} {
		for n := 1; n <= 5; n++ {
			out = append(out, fmt.Sprintf("%s-%d", k, n))
		}
	}
	for n := 2; n <= 4; n++ {
		out = append(out, fmt.Sprintf("elel-%d", n))
	}
	for n := 1; n <= 4; n++ {
		out = append(out, fmt.Sprintf("ptr-%d", n))
	}
	for _, k := range []struct {
		name     string
		from, to int
	}{{"cap", 1, 3}, {"mix", 5, 7}, {"rd", 3, 5}} {
		for n := k.from; n <= k.to; n++ {
			out = append(out, fmt.Sprintf("%s-%d", k.name, n))
		}
	}
	return append(out, depthGo()...)
}

// depthGo are the depth variants that only Go has.
func depthGo() []string {
	return []string{"fld-6", "fld-8", "fldfn-4", "fldfn-6", "fldfn-8", "fldmix-6", "fldmix-8", "rec-4"}
}

// depthOnly names the languages of the depth variants that not every language of the axis has.
func depthOnly() map[string][]string {
	out := map[string][]string{}
	for _, v := range depthGo() {
		out[v] = []string{"go"}
	}
	return out
}

// comboVariants are the variants of the combo axis, two things in one path: a container of tuples or a map, the key side against the
// value side (elem-field-key and -val; elem-field-mapkey and -mapval); an element that holds a closure that captures a value with a
// field (elem-field-cap-field, rivus's most frequent cut-off shape); the same field of two values of one type (inst-field); and a write
// through a reference that a container holds: an element (alias-elem-index, -for, -pop, -into-iter, -iter-mut, -box: the reference is
// held in a list and written after it is read out in the way the name says) or the value of a map entry (alias-key-direct, -ref, -values,
// -iter), with a control that reads another variable or another key. Then the reverse: an element written, then read through another
// reference to the same element (elem-alias-ref: the reference is taken first; -late: after the write; -two: written through one reference,
// read through another; -call: a function returns the reference); the control reads the other field or the reference to another element.
func comboVariants() []string {
	return []string{"elem-field-key", "elem-field-val", "elem-field-mapkey", "elem-field-mapval", "elem-field-cap-field", "inst-field",
		"alias-elem-index", "alias-elem-for", "alias-elem-pop", "alias-elem-into-iter", "alias-elem-iter-mut", "alias-elem-box",
		"alias-key-direct", "alias-key-ref", "alias-key-values", "alias-key-iter",
		"elem-alias-ref", "elem-alias-late", "elem-alias-two", "elem-alias-call"}
}

// lookupVariants are the variants of the lookup axis, a selection by a key comparison, each through one mechanism only: a loop over a
// slice with an if on the key (scan); the same inside a function that returns the element (find); a map keyed by the compared key (map);
// the false side, where the flow finds the element and the control takes the not-found fallback (miss); a FIFO that appends and reads at
// buf[pos] with pos++ (fifo); Set/Get with a constant key over a slice of slots (constkey); and a std function that takes a predicate
// over a table of constant pairs (pred-<way>: find is slices.IndexFunc / firstWhere / Iterator::find, filter is where / Iterator::filter,
// named calls a named function from the closure that captures the source). The closure only compares the source with the key; the flow
// holds the source in a table value, the control holds constants.
func lookupVariants() []string {
	return []string{"scan", "find", "map", "miss", "fifo", "constkey", "pred-find", "pred-filter", "pred-named"}
}

// aliasVariants are the variants of the alias axis, two names for one storage location, each through one mechanism only: a reference to a
// local that is written through (local); the reference passed into a call (call); the reference kept in a container (held); and a
// reference to a field (field). The control writes through the alias of one variable and reads the other. Dart has no reference to a value, so
// its local is n/a and the others alias an object.
//
// set-<shape>: the second name is made inside a called function: a method of a holder keeps the object, the caller writes through the holder
// and reads the object by its first name (set-field; -method: the write is a method too; -nested: the holder keeps it in a nested field;
// -elem: in a list; -replace: a second call replaces the object before the write; -check: the sink is in a function that reads the object,
// sink_in: decls; -setter: the method is a setter, called by an assignment). The control gives the method the other object, or for replace
// reads the one that was replaced.
//
// ret-<shape>: a function returns its argument, or a method a field, as it is, and the caller writes through the result (ret-arg; -other: as
// arg, with a control that gets a new object; -get: a method returns the field; -chain: through two functions; -check: the sink is in a
// function that reads the object, sink_in: decls; -getter: a getter returns the field). The control calls a function that returns a copy, or for other a new object.
// held-<place>: an object is put into another place (generic: a field whose type is a type parameter; static: a static variable;
// global-list, global-map: an element of a global container), its field is written through that place and read from the original variable.
// The statics and global containers are shared by the flow and the control, so each function overwrites every slot before it writes.
// set-narrowed: a generic function narrows its argument of a type parameter to a concrete type and writes a field.
//
// ret-self-<use>: a method stores its argument in a field and returns its receiver; it is called twice in a chain (drop: the result is
// dropped; assign: it is assigned back, in Rust bound and read through), or once (once), and the field is read. The control swaps the two
// arguments of the chain, or for once calls the method on a second object. ret-ensure: a method returns the entry of a key of a map,
// making it first if it is not there; the control asks for another key (both then ask for the first one again, so that the entry that is
// read is there). ret-last: a method returns the last element of a list; the control the first. ret-second: a method returns two
// references and the caller writes through the second; the control takes the first.
//
// set-setter and ret-getter are Dart only: Go and Rust have no property syntax that calls a function, so theirs are n/a.
//
// new-<shape>: a called function makes one object and lets it out in two places; the caller writes through one and reads the other
// (new-store-ret: a holder and the return value; -two-args: two arguments; -two-res: two results; -loop: two lists, in a loop;
// -closure: a registered closure that captures it and the return value; -self: the object's own closure captures it; -check: the sink is
// in a function that reads the object, sink_in: decls). The control reads the object that another call, or another round, made.
func aliasVariants() []string {
	return []string{"local", "call", "held", "field", "set-field", "set-method", "set-nested", "set-elem", "set-replace", "set-check", "set-setter",
		"ret-arg", "ret-other", "ret-get", "ret-chain", "ret-check", "ret-getter",
		"new-store-ret", "new-two-args", "new-two-res", "new-loop", "new-closure", "new-self", "new-store-ret-check",
		"new-closure-check", "new-self-check",
		"held-generic", "held-static", "held-global-list", "held-global-map", "set-narrowed",
		"ret-self-drop", "ret-self-assign", "ret-self-once", "ret-ensure", "ret-last", "ret-second"}
}

// dynVariants are the variants of the dyn axis (DYN-a): a method called on an interface value that went through a std container, whose
// body the analysis does not read. The project defines an interface and an implementation whose method passes its argument to the sink
// (the variants have sink_in: decls). The value is put in a container and taken out again, asserted to the interface and its method is
// called with the source. The implementation value is stored as it is (no conversion to the interface first), except in Rust, where an Any
// downcasts only to the exact stored type, so it holds a Box<dyn Handler>. The container is <family>: scope (Go context.WithValue, Dart zone
// values; Rust n/a), store (Go sync.Map, Dart Expando, Rust a map keyed by TypeId) or any (Rust Box<dyn Any> and
// downcast_ref; Go and Dart n/a). The shape is <shape>: direct (put and take in one function, the call on the value taken out), split (a
// middleware puts, a handler takes out and calls), var (the value taken out is kept in a variable first) and impls (two implementations,
// only one passes its argument to the sink: the flow holds that one, the control the other, and the source is the argument of both). The
// other three controls pass a non-source argument to the same implementation.
func dynVariants() []string {
	var out []string
	for _, f := range []string{"scope", "store", "any"} {
		for _, s := range []string{"direct", "split", "var", "impls"} {
			out = append(out, f+"-"+s)
		}
	}
	return out
}

// optionsVariants are the variants of the options axis: functional options that a dependency (gomod.go) holds. An option captures
// the value, the dependency's New calls it, and the program reads the value back. <form>-<shape>: the form of an option is func (a
// func(*Config)), method (a function type with a method), err (a func(*Config) error) or wrap (a func wrapped in a struct). const: the control
// passes a constant; other: the value and a constant go to two options, and the control swaps them; unused: two options are built and New
// gets one of them, the control the other. into-const and into-other have an option that writes the stored value through a pointer (func
// only). Only Go has the idiom; Dart has named parameters and Rust builders, so they have no cells.
func optionsVariants() []string {
	var out []string
	for _, s := range []string{"const", "other", "unused"} {
		for _, f := range []string{"func", "method", "err", "wrap"} {
			out = append(out, f+"-"+s)
		}
	}
	return append(out, "into-const", "into-other")
}

// Types are the types of the set, in the order of the rows. A fixture has a pair for each of them, or, when its table names a type, for
// that one only (Table.PairTypes).
var Types = []string{"int", "string"}

// Table is templates/<lang>/axes/<axis>.json.
type Table struct {
	Axis     string    `json:"axis"`
	Type     string    `json:"type,omitempty"` // the one type of an axis that is natural with it only; "" is each of Types
	Variants []Variant `json:"variants"`
}

// PairTypes are the types of the pairs of the fixtures of the axis.
func (t Table) PairTypes() []string {
	if t.Type != "" {
		return []string{t.Type}
	}
	return Types
}

// Variant is one fixture of an axis. A variant that the language cannot express has NA (the reason, in the language's terms) and no
// lines; any other has Flow and Ctrl, and it may have Ctrl2, a second control.
//
// The lines are the body of the functions flow_<type>, ctrl_<type> and ctrl2_<type> (Bodies); Decls are the declarations the body uses (a type, a helper
// function), once for each type. Slots: {T} the type, {N} its capitalised name (Int, String), {L} its lower-case name (int, string), {U} its upper-case name (INT, STRING, for a Rust static), {SRC} and {SINK} the source and the sink
// of the type, {K} and {K2} two constants of the type, {PARSE:x} the text in the variable x read as the type (an int parses it, a string is x itself; Dart and Rust only). Each body has exactly one {SRC} and one {SINK} (a variant with SinkIn: the {SINK} is in Decls, see decls.go, and the bodies have none), and Ctrl differs from Flow in
// exactly one line. Ctrl2 has the rules of Ctrl and differs from it: with two controls a pair shows two things that do not carry the
// value (another object is read; a safe value is written). A variant without a second control leaves the key out: ctrl2 as [] or null is
// wrong. ImplicitCalls lists the implicit-call kinds (docs/SPEC.md §3) that the variant's calls may have; the other variants have
// none, and the take fails on an implicit call that no listed kind claims. Rust's async variants list async-poll: the executor's poll of an
// async fn is an implicit call.
type Variant struct {
	Name          string   `json:"name"`
	NA            string   `json:"n_a,omitempty"`
	ImplicitCalls []string `json:"implicit_calls,omitempty"`
	SinkIn        string   `json:"sink_in,omitempty"` // "decls" (SinkInDecls): the sink is in a decl'd function that the flow function reaches, see decls.go
	Imports       []string `json:"imports,omitempty"` // Go: packages the Decls and bodies use, merged into the fixture's import block
	Decls         []string `json:"decls,omitempty"`
	Flow          []string `json:"flow,omitempty"`
	Ctrl          []string `json:"ctrl,omitempty"`
	Ctrl2         keyLines `json:"ctrl2,omitempty"`
}

// keyLines are the lines of a key that a table may leave out. They are nil only without the key: a key with [] or null gives an empty
// slice, so that validateVariant can tell it from no key.
type keyLines []string

// UnmarshalJSON implements json.Unmarshaler. It is called for null too.
func (l *keyLines) UnmarshalJSON(b []byte) error {
	var lines []string
	if err := json.Unmarshal(b, &lines); err != nil {
		return err
	}
	if lines == nil {
		lines = []string{}
	}
	*l = lines
	return nil
}

// The roles of the functions of a pair: the prefix of a function's name and the end of its row's id.
const (
	RoleFlow  = "flow"
	RoleCtrl  = "ctrl"
	RoleCtrl2 = "ctrl2"
)

// Body is the lines of one function of a pair.
type Body struct {
	Role  string
	Lines []string
}

// Bodies lists the functions of each pair of v, in the order they are written: the flow, the control and, if v has one, the second
// control. It is the one list of a pair's functions, which everything that goes over them shares.
func (v Variant) Bodies() []Body {
	b := []Body{{RoleFlow, v.Flow}, {RoleCtrl, v.Ctrl}}
	if len(v.Ctrl2) > 0 {
		b = append(b, Body{RoleCtrl2, v.Ctrl2})
	}
	return b
}

// FuncName is the name of the function of a role in the pair of a type.
func FuncName(role, typ string) string { return role + "_" + typ }

// isPairFunc reports whether name is the name of a function of a pair.
func isPairFunc(name string) bool {
	role, _, ok := strings.Cut(name, "_")
	return ok && (role == RoleFlow || role == RoleCtrl || role == RoleCtrl2)
}

// ID is the id of the fixture of variant v of axis a.
func ID(axis, variant string) string { return axis + "--" + variant }

// PairID is the id of the pair of type typ of the fixture id.
func PairID(id, typ string) string { return id + "--" + typ }

// Load reads the tables of dir (templates/<lang>/axes), by axis. A missing directory has no tables.
func Load(dir string) (map[string]Table, error) {
	ents, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := map[string]Table{}
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		var t Table
		d := json.NewDecoder(strings.NewReader(string(b)))
		d.DisallowUnknownFields()
		if err := d.Decode(&t); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		if t.Axis+".json" != e.Name() {
			return nil, fmt.Errorf("%s: the axis is %q, and the file is named for it", e.Name(), t.Axis)
		}
		out[t.Axis] = t
	}
	return out, nil
}

var (
	nameRE = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	// slotRE matches a slot, with or without an argument (none has a space, so a composite literal such as {ID: 1} is not one).
	slotRE = regexp.MustCompile(`\{[A-Z0-9]+(:[^{}\s]*)?\}`)
	// parseRE is the one slot with an argument, a variable.
	parseRE = regexp.MustCompile(`\{PARSE:([a-z][A-Za-z0-9]*)\}`)
)

// slots are the slots of a body; a line with another one is wrong.
var slots = map[string]bool{"{T}": true, "{N}": true, "{L}": true, "{U}": true, "{SRC}": true, "{SINK}": true, "{K}": true, "{K2}": true}

// Validate checks the tables of lang against its plan (PlanFor): a known axis that lang has (a table of another axis would make fixtures
// and truth but no coverage cell), the variants of the plan in its order, and the shape of each pair. All problems are returned, in the
// order of the plan.
func Validate(lang string, tables map[string]Table) []string {
	var errs []string
	known := map[string]bool{}
	for _, p := range PlanFor(lang) {
		known[p.Axis] = true
		t, ok := tables[p.Axis]
		if !ok {
			continue // an axis not written yet has no table: the coverage says todo
		}
		if t.Type != "" && !slices.Contains(Types, t.Type) {
			errs = append(errs, fmt.Sprintf("%s: the type is %q, and the types are %v", p.Axis, t.Type, Types))
		}
		var names []string
		for _, v := range t.Variants {
			names = append(names, v.Name)
		}
		if strings.Join(names, ",") != strings.Join(p.Variants, ",") {
			errs = append(errs, fmt.Sprintf("%s: the variants are %v, the plan's are %v", p.Axis, names, p.Variants))
		}
		for _, v := range t.Variants {
			errs = append(errs, validateVariant(lang, p.Axis, v)...)
		}
	}
	for a := range tables {
		if !known[a] {
			errs = append(errs, fmt.Sprintf("%s: no such axis for %s", a, lang))
		}
	}
	sort.Strings(errs)
	return errs
}

func validateVariant(lang, axis string, v Variant) []string {
	id := ID(axis, v.Name)
	var errs []string
	bad := func(format string, a ...any) { errs = append(errs, id+": "+fmt.Sprintf(format, a...)) }
	if !nameRE.MatchString(v.Name) {
		bad("the variant name is not lower-case letters and digits in words joined by single hyphens")
	}
	if v.Ctrl2 != nil && len(v.Ctrl2) == 0 {
		bad("ctrl2 is empty: a variant without a second control has no ctrl2 key")
	}
	if v.NA != "" {
		if len(v.Flow)+len(v.Ctrl)+len(v.Ctrl2)+len(v.Decls)+len(v.Imports) > 0 {
			bad("n_a has no imports, decls, flow, ctrl or ctrl2")
		}
		return errs
	}
	parses := langs[lang].types["int"].Parse != ""
	lines := slices.Clone(v.Decls)
	for _, b := range v.Bodies() {
		lines = append(lines, b.Lines...)
	}
	for _, l := range lines {
		for _, s := range slotRE.FindAllString(l, -1) {
			// {PARSE:x} is a slot only where the language can fill it.
			if !slots[s] && !(parses && parseRE.FindString(s) == s) {
				bad("the slot %s in %q is unknown", s, l)
			}
		}
	}
	if v.SinkIn != "" && v.SinkIn != SinkInDecls {
		bad("sink_in is %q, and the only value is %q", v.SinkIn, SinkInDecls)
	}
	sinks := 1 // {SINK}s of a body: one, or none when the sink is in the decls
	if v.SinkIn == SinkInDecls {
		sinks = 0
		if !strings.Contains(strings.Join(v.Decls, "\n"), "{SINK}") {
			bad("sink_in is decls, and the decls have no {SINK}")
		}
	}
	for _, b := range v.Bodies() {
		text := strings.Join(b.Lines, "\n")
		if n := strings.Count(text, "{SRC}"); n != 1 {
			bad("%s has %d of {SRC}, not 1", b.Role, n)
		}
		if n := strings.Count(text, "{SINK}"); n != sinks {
			bad("%s has %d of {SINK}, not %d", b.Role, n, sinks)
		}
	}
	for _, c := range v.Bodies()[1:] {
		if len(v.Flow) != len(c.Lines) {
			bad("%s has %d lines, flow has %d: a control changes one line", c.Role, len(c.Lines), len(v.Flow))
			continue
		}
		diff := 0
		for i := range v.Flow {
			if v.Flow[i] != c.Lines[i] {
				diff++
			}
		}
		if diff != 1 {
			bad("%s differs from flow in %d lines, not 1", c.Role, diff)
		}
	}
	if len(v.Ctrl2) > 0 && slices.Equal(v.Ctrl, v.Ctrl2) {
		bad("ctrl2 is equal to ctrl")
	}
	return errs
}

// hostdepVariants are the variants of the hostdep axis: a closure of the fixture that captures a value is passed to a function of a hosted
// pub dependency (truth.DartPubCache), which calls it and hands back its result. The dependency runs it at once (direct), with an argument
// of its own (arg), after an await (async), through a second function of its own (relay: the captured value is read and the control returns
// a constant), behind an interface (iface) or later, from an object that keeps it (field). It can also put the function in a closure of its
// own before another function calls it, once (wrap) or twice (wrap-twice). Go has no table: its closures given to a dependency are in the
// dep axis. Rust has the shape too and has no table yet. Neither has cells.
func hostdepVariants() []string {
	return []string{"direct", "arg", "async", "relay", "iface", "field", "wrap", "wrap-twice"}
}

// throwdepVariants are the variants of the throwdep axis: a value reaches the caller inside an exception that a function of the hosted
// dependency throws or lets through. It throws the argument it was given (field), lets the throw of a closure of the fixture through
// (callback), or throws after it has suspended (async). The throwstd axis is the same for exceptions of std. Go and Rust have the
// throwdep shape too and have no table yet, so they have no cells.
func throwdepVariants() []string {
	return []string{"field", "callback", "async"}
}

// writerVariants are the ways a value is written to a destination held as an io.Writer and read back from the object behind it, Go only.
// The sink is the read-back (b.String(), rec.Body.String()), not the Write. branch-type and branch-buf join two destinations of two types
// and of one type, so that a miss tells which join is lost. In bufio, json-enc, gzip, csv and write-to, what is written to a wrapper (or
// copied by WriteTo) comes out of the writer behind it; gzip reads the text back with a gzip.Reader before the sink, and
// gzip-reader with gzip.NewReader, from a buffer that holds a full stream in the flow and in both controls. In box-field, bufio-copy and
// variadic the writer's origin is a field of a parameter put in a new struct, a bufio.Writer copied by value, or a ...io.Writer
// parameter; ctrl reads a buffer that nothing writes, and ctrl2 writes the constant.
func writerVariants() []string {
	return []string{"local", "branch-type", "branch-buf", "closure", "arg", "arg-file", "arg-2", "arg-other", "field", "multi", "shared", "recorder", "recorder-arg", "bufio", "json-enc", "gzip", "gzip-reader", "csv", "write-to", "box-field", "bufio-copy", "variadic"}
}

// deferVariants are the ways a deferred function reads a value that is set, or changed, after the defer statement, Go only: the variable
// itself (late, overwrite, early-return, panic, loop, func-var), a source that is in the variable before the statement (before), the named
// results (named-err, named-result), what a variable leads to (field, ptr-store, ptr-rebind, map-store, map-rebind) and the order in which
// the deferred functions run (order). Two are not such reads: in direct the sink call itself is deferred, and its argument is read at the
// statement; in recover the deferred function sinks what recover() returns, the value of the pair function's own panic (in panic, the
// recovered value is not read).
func deferVariants() []string {
	return []string{"late", "direct", "named-err", "overwrite", "before", "early-return", "panic", "recover", "loop", "named-result", "field", "ptr-store", "ptr-rebind", "map-store", "map-rebind", "func-var", "order"}
}

// callbackVariants are the ways a function of std calls a closure of the program with an element of a container, which the closure sinks:
// a predicate over a slice or list (slice-pred), the comparator of a sort (sort), a fold (fold; Go's std has none over a slice), and each
// entry of a map, read for a field of the value (mapval) or for the key (mapkey), and each entry of Go's sync.Map, read for a field of
// the value (syncmap; Dart has no such type). The control gives the same function another container, or puts the source where the closure
// does not read: for mapval and syncmap in the key, for mapkey in the value. In Dart only, the JSON decoder calls a reviver with each
// value of the text it decodes, and the closure sinks the value of the key "a" (reviver-decode: jsonDecode; reviver-codec: a JsonCodec
// made with the reviver); ctrl decodes a text of constants, and ctrl2 has the source under the other key. In Go only, fmt calls a
// method of the program, and the sink is in it (sink_in: decls): String on a pointer, slice, map or struct value (fmt-string-ptr,
// -slice, -map, -val), Error on an error (fmt-error) and Write of a writer of the program (fmt-write). Their controls put the source
// where the method does not read it (in fmt-write, write it to io.Discard) and, in ctrl2, have the constant in its place. Rust has
// the shape too and has no table yet, so it has no cells.
func callbackVariants() []string {
	return []string{"slice-pred", "sort", "fold", "mapval", "mapkey", "syncmap", "reviver-decode", "reviver-codec", "fmt-string-ptr", "fmt-string-slice", "fmt-string-map", "fmt-string-val", "fmt-error", "fmt-write"}
}

// lateVariants are the ways a function is registered or started before the variable that it reads is assigned, and runs after that: a
// function that waits on a gate, on another goroutine or thread or behind a future (task), a method started the same way (method-task), a
// timer (timer), a wrapper that runs a function once (once), a cleanup that a function returns and that is called later (cleanup), a local
// closure (local-fn), a finally block (finally), a future's completion callback (when-complete) and a destructor that reads a field set after
// the value was built (drop). The assignment comes before the read in every run. The control assigns the source to a second variable, object
// or field, which the function does not read. Go has no timer cell and Dart has no timer and no when-complete cell: the callback of
// time.AfterFunc, of Dart's Timer and of Future.whenComplete runs with no frame of the fixture below it, so the call has no site and the
// take fails on it, and that is no reason of the language for n/a. Rust's timer and Go's and Rust's when-complete are n/a, since their standard libraries have
// none. The deferred forms are in the defer axis.
func lateVariants() []string {
	return []string{"task", "method-task", "timer", "once", "cleanup", "local-fn", "finally", "when-complete", "drop"}
}

// bystanderVariants are the shapes in which the program declares a type that implements an interface, or extends a base class, of the
// standard library, and no code uses it: does the mere presence of the type change a result? Each shape is a pair of variants, <shape>
// with the type in its decls and <shape>-alone without it; the flow lines, the control lines and the other decls of the two are the same.
// The type implements an iterator (iter), a reader or a sink of text (text), a stream (stream), a list (list), or is a class with a
// getter of the same name as the one that a dynamic receiver is read by (dyn-recv), or extends Iterable beside a loop over the values of a
// map that writes into an object (values, Dart only). The controls read another map, buffer, stream, list or object (dyn-recv: swap the
// elements); the second control of values writes a constant. A shape that a language cannot write is n/a in both of its variants: without the type there is nothing
// to compare with.
func bystanderVariants() []string {
	var out []string
	for _, s := range []string{"iter", "text", "stream", "list", "dyn-recv", "values"} {
		out = append(out, s, s+"-alone")
	}
	return out
}

// depVariants are the variants of the dep axis, Go only: a closure of the program is given to a function of a dependency (gomod.go), which
// calls it. do: the closure's result goes through a field inside the dependency and comes back, and the control sinks the result of a
// second call, whose closure returns a constant. run: the closure returns a value that it captured, and the control returns another
// captured value, a constant. <way>-own is <way> with the same code of the dependency written in the fixture's decls: the lines are the same
// but for the names, so the pair of variants asks whether the place of the code changes a result. Dart's hostdep axis has the shape of run
// (direct), but none of its variants keeps the closure's result in a field, so do has no Dart twin. Rust has no table yet. Dart and Rust
// have no cells.
func depVariants() []string {
	return []string{"do", "run", "do-own", "run-own"}
}

// depfieldVariants are the variants of the depfield axis, Go only: the program gives a dependency (gomod.go) two values, the dependency keeps
// them in a deep field, and another method of it reads one back. <how>-<N>: N counts the fields after the receiver, as depth's fld-N does
// (c.cfg.net.addr is 3); set assigns the fields in a method (Configure), new builds them by a composite literal in the constructor. The control
// swaps the two arguments, so that the source is in the field beside the one read; the second control reads the other of two objects. The
// others keep the value a longer or wider way: in a list of structs (list), in a config that the client keeps whole, from which Prepare
// copies the address to a second struct (conn), handed on by Prepare through 30 fields (chain-30), in one of 30 fields that the reader puts
// into a slice (list-30), and set both directly and through six helpers that assign the same field again (two-paths; the run cannot tell
// which of the two carried the value). In emit-<N> the client is made with a function of the program that captures nothing (report, which
// has the sink, sink_in: decls), and another method (Flush) calls it with the address, N fields deep; the second control flushes the other
// object. Only Go has a table; Dart and Rust have no cells.
func depfieldVariants() []string {
	return []string{"set-3", "set-4", "set-5", "new-3", "new-4", "new-5", "list", "conn", "chain-30", "list-30", "two-paths", "emit-3", "emit-5"}
}

// requestVariants are the ways the host of an HTTP request is set before it is sent, Go only: after the request is made, on the request
// that is then given to a client (rewrite); in the url.URL literal that a request is then made with (literal); and in the Director
// (director) or the Rewrite (proxy-rewrite) of a reverse proxy. The sink is the host that the RoundTripper of the fixture saw, so nothing
// goes to the network. The control puts the source in the query, which does not decide where the request goes; the second control, which
// only proxy-rewrite has, sets a fixed host while the source is in a variable beside it.
func requestVariants() []string {
	return []string{"rewrite", "literal", "director", "proxy-rewrite"}
}

// chanVariants are the ways a value comes back over a channel, Go and Rust (Dart has no channel; stream is its axis): the channel for the
// reply is a field of the struct that is sent (reply), a channel is sent over a channel (of-chan), the result channel is an argument of
// the function that another goroutine or thread runs (param) or a field of a struct (field), and a function takes the value by a select
// over two channels, of which one is nil (select; Rust's std has no select). Rust sends with an mpsc::Sender. The control puts the source
// in the field that is not sent back (reply), reads the other channel, or gives the select the other channel.
func chanVariants() []string {
	return []string{"reply", "of-chan", "param", "field", "select"}
}

// originVariants are the ways another name is made for an object: a value is written through that name and read by the
// first one (copy-direct: the write is to the copy's own field, and the value is read through the copy; hold-copy: read
// through the holder of the copy; name-*: below). The control reads a second object, which gets no other name (copy-direct
// and hold-copy: the original, after a write that stays in the copy; copy-back*: below; bind-*-read: below), and the second
// control writes a constant. Go has all but hold-plain, hold-opts, hold-dyn, hold-await, elem-method, reg-*, vals-*,
// range-key-foreach, range-key-entries, keep-field, keep-completer and send-*; Dart has the hold-* ones but hold-atomic,
// elem-ret, elem-method, pair-plain, pair-wrap, pair-outer, reg-*, vals-*, range-key, range-key-foreach,
// range-key-entries, keep-map, keep-field, keep-completer and send-*, and Rust the hold-* ones but hold-atomic,
// hold-opts, hold-dyn and hold-await (originOnly).
//
// In the ctor-* variants the object goes into another one through a function that makes it: a method that returns the
// constructor's result (method); a function or method that takes the pointer out of the result and packs it again (repack,
// repack-method); the same from a constructor that returns a value (val-repack), whose result is also returned by its
// address (val-addr); an outer function that returns a value (ret-val); a method that wraps the result (method-wrap); a
// field assigned after the build (late-field); and functional options of the program, whose option holds the object (opts).
//
// In the copy-* variants a write through a new object may reach a struct that another function made. The struct is copied,
// and the copy shares what its pointer field points to: the copy in the same function (local), one returned by a function
// (ret), or returned inside a struct (wrap), in a slice of pointers (wrap-ptrs), in a slice of values (wrap-vals) or in a
// slice of values that is a list literal in a field of the result (wrap-list); a function copies the pointer field from one
// struct to another (field), or a struct field that holds the pointer (inner); and, as the other side of the local copy, a
// write to the copy's own field (direct). In addr nothing is copied: a function puts the address of a field of the struct
// into a field of another object, and the write is through that pointer.
//
// In the copy-back* variants the value is written before the copy is made, and read by the same name: a function copies the
// struct that its argument points to, and writes the copy back over it, after it changed another field (back) or nothing
// (back-same). The control calls a function that puts a new object into the copy before it writes it back, and the second
// control writes a constant.
//
// In the val-* and via-* variants the object is held by an implementation of an interface, and the write is a method call
// through the interface: the struct goes into the interface as a value, in the same function (val-local), as an argument
// (val-arg) or as a constructor's result (val-ctor); or the interface value first goes through a closure, a channel, a
// setter or a constructor of a holder (via-<way>), each with a pointer implementation (ptr) and a value one (val).
//
// In the name-* variants two names, h and k, stand for one holder of the object, a function or a library writes through one
// of them and the program reads through the other: a function writes through the pointer in the holder's field (arg),
// json.Unmarshal fills the object (json), or the read through k is deferred before the write through h (defer). In
// name-iface the holder's field is an interface, the write is a method call through k's field, and the program reads the
// object by its own name, not through h; its control reads a second object, and that of the other name-* variants a second
// holder.
//
// In the hold-* variants a constructor holds something other than a pointer to a struct, or is used in another way than by
// ctor-*: a map (map) or a *bytes.Buffer (buf), where the control reads a second one; the constructor makes the object
// itself and returns the holder and the object (both); the holder is held by another one (nested); the constructor holds a
// copy of the object, and the program reads through the holder while the control reads the original (copy); and the write
// is in a method of the holder (method). Go has one more: an atomic.Pointer of std holds the object, with no constructor or
// other function of the program, and the write is through what Load returns (atomic). Dart and Rust have one more: a
// function returns a holder of the object that it got (plain; Go has ctor-*). Dart has another: the constructor of the
// holder calls a function that it gets, which sets the field (opts; Go has ctor-opts). And in dyn the constructor puts its
// argument into a field of type dynamic, and the write goes through that field to a field of the object; unlike plain there
// is no function that returns the holder. Rust holds the object by &mut, and by Rc<RefCell<..>> where &mut cannot express
// the shape (both: the holder and the object are both returned); in copy the holder owns its copy. Dart also has await:
// there is no constructor of a holder, the object goes through a Future, and the write is through what await gives back.
//
// In the fill-* variants json.Unmarshal gets the address of a second variable that holds the same pointer or map as the
// first name, and fills what that leads to: a local variable (local), the pointer parameter of a function (arg), a map
// parameter (map) or a parameter of type any that holds the pointer (any). As the other side, the second variable is first
// given a new object, which is filled in place of the old one (rebind): the flow reads through the second variable and the
// control the first object. In one more there is no second variable: a struct whose field already holds the pointer is filled, so the
// decoder writes into the object that is there (field).
//
// In the pick-* variants a struct value that holds the pointer is chosen and a function writes through the pointer in it:
// by a branch that a tool cannot decide, of two fields of a struct (branch), by a loop over a map (range) or by an index
// into a slice, whose other element holds the control's object (index). pick-loop walks a list to its last node and writes
// a field of it; its control reads the head. pick-recv has no such struct value or function: an interface variable is
// assigned a struct that holds the pointer and then, on a branch only, another one, and the program writes through the pointer that a
// method with a value receiver returns; its control reads a third struct, which the variable never gets.
//
// In the ret-* variants a function hands the pointer back in its result, inside another value, or as a second result: as
// the second result, in the holder that was passed in, typed as an interface (2nd-iface) or as itself (2nd-ptr); as an
// element of an array, as the pointer (array) or in a struct (array-struct); in a struct returned as any (any); or two
// structs deep in a value returned by its address (addr-nested).
//
// In the ret-both-* variants a function returns two results that share one object, and the program writes through one and
// reads through the other. In five of them a constructor returns a log and an object that holds it, whose method writes the
// log: its last value is a field (iface), a struct (struct), the last element of a list (list) or of a list of structs
// (structs), and the object comes back as an interface, or as itself (ptr, else as iface). In wrap the two results are two
// holders of one object, which a second function hands on. The control reads through the results of a second call.
//
// In the ret-same-* variants a function makes one object and returns it under two names: as a pointer and as an interface
// that holds it (iface), as two interfaces (ifaces), or by itself and in a list (list). The program writes through one name
// and reads through the other. The control reads a result of a second call.
//
// In the self-* variants the object is held by an implementation of an interface whose method returns its receiver, and
// calls are chained on it: two writes (chain-2) or three (chain-3) in one expression, three with the result assigned back
// to a variable in between (assign), or a method that only returns the receiver and then a write (put). The last write
// stores the value.
//
// In the type-* variants a function writes through the pointer after it goes through named types and structs: in a named
// array type passed by value (array), in a struct that is converted to another named type (conv), or behind an interface
// two or six structs deep, where the write is a call of its method (nest-2, nest-6); or a function takes it as a value of
// its type parameter, narrows it to an interface and then to its concrete type, and writes (narrow-2). In the any-* variants, Go
// only, no other name is made: the program writes through type assertions on fields of type any and reads the same path again,
// behind two assertions (any-2), an assertion and a pointer field (any-ptr), one assertion (any-1), or one assertion and a struct
// field (any-fld, whose control reads the other field of that struct; that of the others reads the path of a second object).
//
// In the elem-* variants a function or a method returns an element of a list, the program writes through the result and
// reads the element through the list, and the control is about the other element: the list holds pointers (ret); it holds
// values and the address of one is returned, of a parameter (ret-addr) or of a field of the receiver (method-addr); or it
// holds an interface value, and the write is a method call at the end of a chain of calls on it (iface). In ret-in the list
// holds pointers, as in ret, and the address of a struct field of what the first one points to is returned; the program reads
// it through that element's own name, and the control through the other's. Dart's elements are
// references, so it has ret, and a method that returns an element of a field of the receiver (method), with no address taken.
// Three more differ from iface in one point each, and their entries have a name: the elements are appended (iface-append), the
// element is searched by its name (iface-find) or the two elements hold two types (iface-impls). In whole the search of
// iface-find returns the element itself, by value, and the program reaches the object through its field.
// In the add-* variants a method appends the elements of iface-append, which hold an interface value (add-iface) or a
// pointer to the type itself (add-ptr). In the addr-* variants an element of a list of values holds an object that is
// read through further fields and a search by name; a method searches the element and returns its address (addr-find),
// or the program indexes the list itself (addr-index). In the put-* variants of elem-* the caller makes the struct that is the
// element, and a function, not a method, puts it into the list: it stores it over the first of two elements (put-index),
// appends it (put-append) or appends a slice of them (put-spread).
//
// In the pair-* variants a function makes one object and puts it into two fields of its result; the program writes through one
// field and reads through the other. The result is used as it is (plain), returned once more by a second function (wrap), or
// put into a struct by it (outer). The control reads the same path of a second result.
//
// In the reg-* variants an object is registered in a list that a holder keeps, the program goes over the list and calls a method on
// each element that writes, and reads the object by its first name. The list holds a wrapper of the object, added by the method
// that registers it (wrap), stored over the one entry that it has (wrap-set) or added by a second method that the first one calls
// (wrap-2), or it holds the object itself (plain). The control reads a second object, which is not registered. In the reg-set-*
// variants the object is put into a Set and a loop writes a field of each element: the object is added by addAll of a list (all) or by
// add (add), or by a method of a holder whose other method loops (hub).
//
// In the put-* and get-* variants the object goes into a container, or comes out of one, inside a function, and the program writes
// through what the container holds: a function sends it on a channel (put-chan) or stores it in a slice (put-slice), or returns what
// it receives from a channel (get-chan). pair-list, unlike the other pair-*, has one object in a field and in a list of the result;
// the program writes through the list element and reads through the field, and the control writes to the other element.
// pair-array is the same with an array in place of the list. Three more put variants are less direct than put-slice and put-chan: the
// function stores into the first element of a slice of its argument that starts at the second (put-reslice), stores through a pointer
// to an array (put-array), or sends from a closure that it starts on a goroutine (put-chan-go). put-any, described below, has such
// a name too.
// In put-addr and put-sub the container is a field of another argument and what it holds is a reference into an array of the
// first: a function stores the address of one element (put-addr) or a slice of the whole array (put-sub), the program writes
// through it and reads the array, and the control reads the array of a second struct. Unlike put-slice, no object is put in a
// list; unlike elem-ret-addr and copy-addr, the address is neither returned nor that of a field that is not in an array.
//
// In the vals-* variants the program writes a field of an object that it reaches through the values of a map, the first of them
// (first) or each element of a list made of them (tolist), and reads the field by the key. The control reads the other field.
// In five more the values come back from a function (fn) or a getter (getter) as a lazy view, and the program takes the first of
// them (first) or each one (for); to compare, a getter returns a list field (getter-list), which is read by the index. Their
// control reads the other map or holder. In two more the object is taken out of the values by a method: reduce, whose callback
// keeps the first of two entries (reduce), or an explicit iterator over one entry (iterator). Their control reads the other map.
//
// In the new-* variants a function with no argument makes an object, puts it into a field of a second object and returns the second one,
// so that nobody but the function names the inner object. The program writes into the map of the inner object through the result and
// reads the same path again. The field has an interface type (iface-field), is also read by a method (iface-getter) or is a list that a
// method indexes (iface-elem), and, to compare, is a pointer (ptr-field). The control writes through a second result, and the second
// control writes to the other field or element of the same result.
//
// In keep-subs and keep-ask, unlike the others, no field is written: a method makes a channel with room for one value, keeps it in its
// receiver and returns it, and another method sends on the kept one later; the program receives from the one that it got. The channels
// are kept in a list that a publish goes over (subs) or in a map by a key that the reply names (ask). The control receives from the
// channel that the other call returned (of a second list, or under the second key), and the second control sends a constant.
// In the other keep-* variants what is kept and returned is a new object: a method keeps it in a map of its receiver by a key (map),
// or a function appends it to a package variable (list), and the program writes a field through the result and reads it from what
// was kept. In map-init, to compare, the value is in the object before it is kept, and the program writes nothing after the call.
// The control reads the object that the other call made, and the second control writes a constant, or passes one.
// Dart has map too, and two of its own: a method keeps the object in a field of its receiver (field), or a Completer, on which
// another method completes the kept one before the program awaits the returned one (completer). There the control reads a
// second receiver, and in completer it awaits the Completer that the second one returned.
//
// In the range-* variants the object goes into a container and a range loop takes it out again. It is the key of a map, and
// the loop writes through it (key), or the program writes by the object's own name and the loop reads (key-read), or one
// method registers it as a key and another one loops and writes (key-hub). To compare, it is the value of a map (val) or an
// element of a slice (slice). The control is about a second object, which is in no container. In two more no field is written: the
// loop sends on a channel that it reaches through the keys, the channel field of a registered client (key-send) or the key itself
// (key-chan), and the program receives from the registered channel. The control receives from a second channel, which is not
// registered and holds a constant, and the second control sends a constant. Dart has key, and takes the key out in two other
// ways: by the callback of forEach (key-foreach) and from the entries (key-entries).
//
// In the send-* variants (Dart) no field is written: a synchronous StreamController lies in a container, the program takes it
// out, adds a value to it and listens on it by its own name. It comes out by a loop over a list (list), by an index (index),
// by a loop over a set (set) or over the values of a map (map). The control listens on a second controller, which is in no
// container and gets a constant, and the second control adds a constant.
//
// In the bind-* variants no field of a holder gets the object: a pointer variable of the caller is bound to it, by a closure that
// assigns the captured variable (closure), by a function that gets the variable's address (ptr), or by a closure that sync.Once
// calls (once). The program writes through the variable and reads by the object's own name. The two *-read variants go the other
// way, write by the object's name and read through the variable; their control writes to the second object.
//
// In the repack-* variants a function takes a pointer out of a field of its argument and returns it in a new struct; the program
// writes through the new struct and reads through the argument. The function gets the argument (arg), is a method of it (method) or
// gets a list whose first element it is (elem), which holds the control's object too. The control reads through a second object of the argument's
// type.
// ctor-repack and ctor-repack-method differ: their function gets the object itself, and the program reads by the object's name.
//
// In put-any and the recv-* variants the program gets the object back as an interface value, out of a list or a channel that
// another function or goroutine filled, and writes through it: a function stores it in a []any (put-any); a goroutine sends it on
// a chan any and the received value goes into a field first (recv-any-fld), is received by a function (recv-any-fn) or is an
// argument (recv-any-arg); or a function sends it on a channel of an interface, whose method writes (recv-iface).
//
// In the any-map-* variants a map is held in nested maps of type map[string]any, as a JSON decoder makes them. The program goes down by
// type assertions, writes into the innermost map and reads that map by its own name: one level, to compare (1), two levels (2), or two
// levels walked by a loop (loop). The control reads a second map, which is put into no other.
//
// In the append-* variants there is no object: append to a slice that has room writes into the array that an older slice still shows,
// and the program reads the older slice. The append is to the empty start of a slice of two elements, as one expression (zero) or
// by a variable (zero-var), or to a slice with a length of one and room for one more (spare). The control cuts the capacity by a
// three-index slice, so append makes a new array and the value does not arrive.
//
// In the link-* variants (Go) the object is put into a field of a holder, mostly by a setter of it whose call is less direct than a
// method call: one setter calls another (two), a method value is called (value), or a method of an interface with two
// implementations, both in use, is called (impls). There are exceptions: in var and arg what is called is a plain function with no
// receiver, held in a variable or passed as an argument, and global calls the method directly, where only the object differs: it is
// a package variable. The program writes through the holder's field and reads by the object's own name; the control reads a second
// object and the second control writes a constant.
//
// In the begin-* variants (Go) a method returns a new object that holds its receiver, as Begin of a database does, and a method of
// the new object writes into the receiver, which the program reads by its own name. The two calls are in the same function (local),
// in a function of their own (fn) or in one expression (chain); to compare, a plain function makes the new object (plain). The
// control reads a second receiver and the second control writes a constant.
//
// In the conv-* variants (Go) a struct value is converted to another struct type, which copies it: what the copy points at is shared
// with the original, its value fields are not. The copy-* variants copy a struct of the same type by *a = *q. A function writes through the
// pointer of the converted copy in a local variable and the program reads the object by its own name (local) or through the original
// struct (src); the converted value is an argument (arg) or has a struct type without a name (anon); the struct holds an array of
// pointers (ptrs) or a map (map). The control reads a second object or a second struct, in ptrs the other element. To compare, the
// struct has a value field only (val): the program reads the copy, and the control the original, which the write does not change.
func originVariants() []string {
	return []string{"ctor-method", "ctor-repack", "ctor-repack-method", "ctor-val-repack", "ctor-val-addr", "ctor-ret-val", "ctor-method-wrap", "ctor-late-field", "ctor-opts", "copy-local", "copy-ret", "copy-field", "copy-direct", "copy-wrap", "copy-wrap-ptrs", "copy-wrap-vals", "copy-wrap-list", "copy-addr", "copy-inner", "copy-back", "copy-back-same",
		"val-local", "val-arg", "val-ctor", "via-closure-ptr", "via-closure-val", "via-chan-ptr", "via-chan-val", "via-set-ptr", "via-set-val", "via-ctor-ptr", "via-ctor-val",
		"name-arg", "name-iface", "name-json", "name-defer",
		"hold-plain", "hold-map", "hold-buf", "hold-both", "hold-nested", "hold-copy", "hold-method", "hold-atomic", "hold-opts", "hold-dyn", "hold-await",
		"fill-local", "fill-arg", "fill-map", "fill-any", "fill-rebind", "fill-field",
		"pick-branch", "pick-range", "pick-index", "pick-loop", "pick-recv",
		"ret-2nd-iface", "ret-2nd-ptr", "ret-array", "ret-array-struct", "ret-any", "ret-addr-nested", "ret-both-iface", "ret-both-struct", "ret-both-list", "ret-both-structs", "ret-both-ptr", "ret-both-wrap", "ret-same-iface", "ret-same-ifaces", "ret-same-list",
		"self-chain-2", "self-chain-3", "self-assign", "self-put",
		"type-array", "type-conv", "type-nest-2", "type-nest-6", "type-narrow-2", "type-any-2", "type-any-ptr", "type-any-1", "type-any-fld",
		"elem-ret", "elem-method", "elem-ret-in", "elem-ret-addr", "elem-method-addr", "elem-iface", "elem-iface-append", "elem-iface-find", "elem-whole", "elem-iface-impls", "elem-add-iface", "elem-add-ptr", "elem-addr-find", "elem-addr-index", "elem-put-index", "elem-put-append", "elem-put-spread",
		"pair-plain", "pair-wrap", "pair-outer",
		"reg-wrap", "reg-wrap-set", "reg-plain", "reg-wrap-2", "reg-set-all", "reg-set-add", "reg-set-hub",
		"put-chan", "put-slice", "put-addr", "put-sub", "get-chan", "put-reslice", "put-array", "put-chan-go", "pair-list", "pair-array",
		"vals-first", "vals-tolist", "vals-fn-first", "vals-fn-for", "vals-getter-first", "vals-getter-for", "vals-getter-list", "vals-reduce", "vals-iterator",
		"new-iface-field", "new-iface-getter", "new-iface-elem", "new-ptr-field",
		"keep-subs", "keep-ask", "keep-map", "keep-map-init", "keep-list", "keep-field", "keep-completer",
		"range-key", "range-key-read", "range-key-hub", "range-val", "range-slice",
		"range-key-send", "range-key-chan", "range-key-foreach", "range-key-entries",
		"bind-closure", "bind-ptr", "bind-once", "bind-closure-read", "bind-ptr-read",
		"repack-arg", "repack-method", "repack-elem",
		"put-any", "recv-any-fld", "recv-any-fn", "recv-any-arg", "recv-iface",
		"any-map-1", "any-map-2", "any-map-loop",
		"append-zero", "append-zero-var", "append-spare",
		"send-list", "send-index", "send-set", "send-map",
		"link-two", "link-var", "link-arg", "link-value", "link-impls", "link-global",
		"begin-local", "begin-fn", "begin-chain", "begin-plain",
		"conv-local", "conv-src", "conv-arg", "conv-anon", "conv-ptrs", "conv-map", "conv-val"}
}

// originOnly names the languages of the origin variants that not every language of the axis has.
func originOnly() map[string][]string {
	only := map[string][]string{"hold-plain": {"dart", "rust"}, "hold-opts": {"dart"}, "hold-dyn": {"dart"}, "hold-await": {"dart"}, "hold-atomic": {"go"}}
	for _, v := range originVariants() {
		if !strings.HasPrefix(v, "hold-") && !strings.HasPrefix(v, "elem-") {
			only[v] = []string{"go"}
		}
	}
	only["elem-ret"] = []string{"go", "dart"}
	only["elem-method"] = []string{"dart"}
	for _, v := range []string{"pair-plain", "pair-wrap", "pair-outer"} {
		only[v] = []string{"go", "dart"}
	}
	for _, v := range []string{"reg-wrap", "reg-wrap-set", "reg-plain", "reg-wrap-2", "reg-set-all", "reg-set-add", "reg-set-hub"} {
		only[v] = []string{"dart"}
	}
	for _, v := range []string{"vals-first", "vals-tolist", "vals-fn-first", "vals-fn-for", "vals-getter-first", "vals-getter-for", "vals-getter-list", "vals-reduce", "vals-iterator"} {
		only[v] = []string{"dart"}
	}
	for _, v := range []string{"elem-ret-in", "elem-ret-addr", "elem-method-addr", "elem-iface", "elem-iface-append", "elem-iface-find", "elem-whole", "elem-iface-impls", "elem-add-iface", "elem-add-ptr", "elem-addr-find", "elem-addr-index", "elem-put-index", "elem-put-append", "elem-put-spread"} {
		only[v] = []string{"go"}
	}
	only["range-key"] = []string{"go", "dart"}
	for _, v := range []string{"range-key-foreach", "range-key-entries"} {
		only[v] = []string{"dart"}
	}
	only["keep-map"] = []string{"go", "dart"}
	for _, v := range []string{"keep-field", "keep-completer", "send-list", "send-index", "send-set", "send-map"} {
		only[v] = []string{"dart"}
	}
	return only
}

// fnvalVariants are the ways a function value that the code names is mixed with one that comes from a package variable or a default, Go
// only: the value is passed to the function that is reached, and run sinks it. A function replaces a nil argument with a default
// (nil-default); a function returns a named function on one branch and a package variable's on the other (pick); one parameter gets a
// named function from one caller and a package variable from another (callers). The control reaches safe, which has the type of run and
// does not pass its argument on; the second control passes a constant.
func fnvalVariants() []string {
	return []string{"nil-default", "pick", "callers"}
}

// twiceVariants are the ways one place is written two times in a row and then read: first a string made from the parameter, then the
// parameter itself, so that a tool which treats the two writes as one, or drops the second as a repeat, is wrong. The place is a variable
// through its address (ref, n/a in Dart), a field of a local object (fld), a field of an object that is reached through another one
// (ptrfld) or a field that a setter method writes (setter). In fld-trim the first write is the parameter trimmed, and in fld-cut the second
// is the parameter without its first byte. The control calls a function whose second write is a constant, and the second control passes a
// constant.
func twiceVariants() []string {
	return []string{"ref", "fld", "ptrfld", "setter", "fld-trim", "fld-cut"}
}
