package ptake

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/yagihash/rivus-bench/harness/programs"
)

// edgeCtxs is the context table of docs/SPEC.md §8 read from the hops: an edge of a hop needs one of its contexts in ctxs. An edge
// with several contexts is one that several rows of the table list. An edge of programs.Edges that is not here is in noCtxEdges.
var edgeCtxs = map[string][]string{
	"dispatch":      {"iface", "bound-dyn"},
	"generic-bind":  {"generic"},
	"closure-call":  {"closure"},
	"capture":       {"closure", "thread", "mpsc", "scope"}, // Rust: the capture hop names the closure that std runs
	"field-store":   {"field"},
	"field-load":    {"field"},
	"elem-store":    {"elem"},
	"elem-load":     {"elem"},
	"ref-store":     {"ref"},
	"ref-load":      {"ref"},
	"chan-send":     {"chan", "mpsc"},
	"chan-recv":     {"chan", "mpsc"},
	"stream-add":    {"listen", "listen-async", "awaitfor"},
	"stream-event":  {"listen", "listen-async", "awaitfor"},
	"then-callback": {"then"},
	"return-result": {"return", "go", "wg", "await", "then", "thread", "scope"},
}

// noCtxEdges are the edges that decide no context, each with its reason.
var noCtxEdges = map[string]string{
	"arg-param": "most rows of the table list it",
	"unwind":    "not a step of the value: the function that the unwind of a try context runs (SPEC §8)",
}

// kindCtxs is the same for the implicit call that a hop is: the kind of the calls row at the hop's site and callee.
var kindCtxs = map[string][]string{
	"go":           {"go", "wg", "chan"},
	"thread-spawn": {"thread", "mpsc"},
	"thread-scope": {"scope"},
	"await-std":    {"then"}, // not of the streamEntries, see implicitCall.ctxs
}

// implicitCall is what the calls row of a hop says about an implicit call; the zero value is a hop that is none.
type implicitCall struct{ Kind, ViaEntry string }

// streamEntries are the entries of an await-std call to which SPEC gives no context: the SDK stream consumers that SPEC §3 names.
var streamEntries = []string{"Stream.toList", "Stream.firstWhere"}

// ctxs are the contexts of which a row with the call on its path names one. await-std is also the kind of the calls that the
// streamEntries start, which ask for none; every other entry asks for then, also one that SPEC does not name.
func (c implicitCall) ctxs() []string {
	if c.Kind == "await-std" && slices.Contains(streamEntries, c.ViaEntry) {
		return nil
	}
	return kindCtxs[c.Kind]
}

// position is a site or a callee that is in a file: <file>:<line>:<col>, then the callee's name. A callee of std is a name alone.
var position = regexp.MustCompile(`^([^ :]+):\d+:\d+`)

// otherFileCtxs is the rule of docs/SPEC.md §8 for a hop into another file than its site: the contexts of which the row names one,
// none for a hop that stays in its file. In Go a directory is a package, so the other file is of the same package (file) or of
// another one (pkg). The files of Dart and Rust do not follow the Go layout, so there either of the two will do for a hop; which of
// the two a row names is compared with the Go program (checkLayout).
func (h hop) otherFileCtxs(lang string) []string {
	site, callee := position.FindStringSubmatch(h.Site), position.FindStringSubmatch(h.Callee)
	switch {
	case site == nil || callee == nil || site[1] == callee[1]:
		return nil
	case lang != "go":
		return []string{"file", "pkg"}
	case path.Dir(site[1]) == path.Dir(callee[1]):
		return []string{"file"}
	}
	return []string{"pkg"}
}

// checkCtxs checks that the ctxs of an entry of reach.json agree with its via, and that the program declares those of a reached entry in
// uses.ctxs (declared): lang is the program's language, hops are those of the via, in its order, and calls are the implicit calls that
// those hops are.
//
// A context that a hop needs and ctxs does not have is an error. The other direction, a context that nothing on the path gives, cannot be
// decided for a reached entry, and is not checked: via names only the layers that a template marks, not every step of the path, and no
// edge gives call alone, nor does a path need a hop to go into another file or package. It is decided for a control, which has no path:
// its ctxs must be empty.
func checkCtxs(lang, id string, declared []string, e programs.Entry, hops []hop, calls []implicitCall) error {
	bad := func(why string) error {
		return fmt.Errorf("%s: ctxs %v does not agree with via %v: %s", id, e.Ctxs, e.Via, why)
	}
	if !e.Reached {
		if len(e.Ctxs) > 0 {
			return bad("a control has no path, so no context")
		}
		return nil
	}
	var wrong []string
	for _, c := range e.Ctxs {
		if !slices.Contains(declared, c) {
			wrong = append(wrong, fmt.Sprintf("uses.ctxs %v does not declare %q", declared, c))
		}
	}
	need := func(what, layer string, any []string) {
		if len(any) > 0 && !slices.ContainsFunc(any, func(c string) bool { return slices.Contains(e.Ctxs, c) }) {
			layer, _ = programs.SplitVia(layer)
			wrong = append(wrong, fmt.Sprintf("the %s at layer %q needs %q", what, layer, strings.Join(any, "|")))
		}
	}
	for i, h := range hops {
		need(h.Edge+" hop", e.Via[i], edgeCtxs[h.Edge])
		need(calls[i].Kind+" call", e.Via[i], calls[i].ctxs())
		need(h.Edge+" hop into another file", e.Via[i], h.otherFileCtxs(lang))
	}
	if len(wrong) > 0 {
		return bad(strings.Join(wrong, "; "))
	}
	return nil
}

// checkDeclared checks that every context that uses.ctxs declares is named by a reached entry: a program does not claim a context that
// none of its rows has.
func checkDeclared(r *programs.Reach) error {
	var unused []string
	for _, c := range r.Uses.Ctxs {
		if !slices.ContainsFunc(r.Reach, func(e programs.Entry) bool { return e.Reached && slices.Contains(e.Ctxs, c) }) {
			unused = append(unused, c)
		}
	}
	if len(unused) > 0 {
		return fmt.Errorf("uses.ctxs declares %q, which no reached entry names", unused)
	}
	return nil
}

// layoutCtxs are the contexts that SPEC §8 defines by the Go layout of a program, in every language.
var layoutCtxs = []string{"file", "pkg"}

// checkLayout checks the reach.json r of a program in another language than Go against goReach, that of the program in Go: the entries
// of one scenario, source and sink that both reach name the same of layoutCtxs. An entry that only one of the two has or reaches is not
// compared.
func checkLayout(r, goReach *programs.Reach) error {
	layout := func(e programs.Entry) (out []string) {
		for _, c := range layoutCtxs {
			if slices.Contains(e.Ctxs, c) {
				out = append(out, c)
			}
		}
		return out
	}
	key := func(e programs.Entry) string { return e.Scenario + "--" + e.From + "--" + e.To }
	inGo := map[string][]string{}
	for _, e := range goReach.Reach {
		if e.Reached {
			inGo[key(e)] = layout(e)
		}
	}
	var errs []error
	for _, e := range r.Reach {
		want, ok := inGo[key(e)]
		if got := layout(e); ok && e.Reached && !slices.Equal(got, want) {
			errs = append(errs, fmt.Errorf("%s: ctxs names %q of %q, but the Go program names %q (SPEC §8: the Go layout)", key(e), got, layoutCtxs, want))
		}
	}
	return errors.Join(errs...)
}
