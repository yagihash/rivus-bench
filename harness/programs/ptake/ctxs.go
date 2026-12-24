package ptake

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/yagihash/rivus-bench/harness/programs"
)

// edgeCtxs is the context table of docs/SPEC.md §8 read from the hops: an edge of a hop needs one of its contexts in ctxs. An edge
// with several contexts is one that several rows of the table list. arg-param is in most rows of the table, so it decides none and is
// not here.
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
	"stream-add":    {"listen", "awaitfor"},
	"stream-event":  {"listen", "awaitfor"},
	"then-callback": {"then"},
	"return-result": {"return", "go", "wg", "await", "then", "thread", "scope"},
}

// kindCtxs is the same for the implicit call that a hop is: the kind of the calls row at the hop's site and callee.
var kindCtxs = map[string][]string{
	"go":           {"go", "wg", "chan"},
	"thread-spawn": {"thread", "mpsc"},
	"thread-scope": {"scope"},
	"await-std":    {"then"},
}

// position is a site or a callee that is in a file: <file>:<line>:<col>, then the callee's name. A callee of std is a name alone.
var position = regexp.MustCompile(`^([^ :]+):\d+:\d+`)

// otherFileCtxs is the rule of docs/SPEC.md §8 for a hop into another file than its site: the contexts of which the row names one,
// none for a hop that stays in its file. In Go a directory is a package, so the other file is of the same package (file) or of
// another one (pkg). The files of Dart and Rust do not follow the Go layout, so there either of the two will do.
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

// checkCtxs checks that the ctxs of an entry of reach.json agree with its via, and that the program declares those of a reached entry
// in uses.ctxs
// (declared): lang is the program's language, hops are those of the via, in its order, and kinds are the implicit-call kinds of their calls ("" for a hop that is
// none).
//
// A context that a hop needs and ctxs does not have is an error. The other direction, a context that nothing on the path gives, cannot
// be decided for a reached entry, and is not checked: via names only the layers that a template marks, not every step of the path, and
// no edge gives call alone, nor does a path need a hop to go into another file or package. It is decided for a control, which has no path: its ctxs must be empty.
func checkCtxs(lang, id string, declared []string, e programs.Entry, hops []hop, kinds []string) error {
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
		need(kinds[i]+" call", e.Via[i], kindCtxs[kinds[i]])
		need(h.Edge+" hop into another file", e.Via[i], h.otherFileCtxs(lang))
	}
	if len(wrong) > 0 {
		return bad(strings.Join(wrong, "; "))
	}
	return nil
}
