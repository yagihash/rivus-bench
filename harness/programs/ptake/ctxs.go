package ptake

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
)

// edgeCtxs is the context table of docs/SPEC.md §8 read from the hops, for the edges that have one context whatever the language and
// the call. capture, chan-send, chan-recv, stream-add, stream-event and return-result are decided in hopCtxs.
var edgeCtxs = map[string]string{
	"arg-param":     "call",
	"dispatch":      "iface",
	"generic-bind":  "generic",
	"closure-call":  "closure",
	"field-store":   "field",
	"field-load":    "field",
	"elem-store":    "elem",
	"elem-load":     "elem",
	"ref-store":     "ref",
	"ref-load":      "ref",
	"then-callback": "then",
}

// chanCtxs is the context of chan-send and chan-recv in the languages that have channels.
var chanCtxs = map[string]string{"go": "chan", "rust": "mpsc"}

// kindCtxs is the context of the implicit call that a hop is: the kind of the calls row at the hop's site and callee. A kind that is
// not here (tostring, call, ...) gives none.
var kindCtxs = map[string]string{
	"go":           "go",
	"thread-spawn": "thread",
	"thread-scope": "scope",
	"await-std":    "then", // not of the streamEntries, see implicitCall.ctx
}

// implicitCall is what the calls row of a hop says about an implicit call; the zero value is a hop that is none.
type implicitCall struct{ Kind, ViaEntry string }

// streamEntries are the entries of an await-std call to which SPEC gives no context: the SDK stream consumers that SPEC §3 names.
var streamEntries = []string{"Stream.toList", "Stream.firstWhere"}

// ctx is the context that the call adds, "" for none. await-std is also the kind of the calls that the streamEntries start, which give
// none; every other entry gives then, also one that SPEC does not name.
func (c implicitCall) ctx() string {
	if c.Kind == "await-std" && slices.Contains(streamEntries, c.ViaEntry) {
		return ""
	}
	return kindCtxs[c.Kind]
}

// spawnCall is the call of a capture hop, which has no callee of its own: the implicit call of the run that calls the closure at the
// hop's site. implicit is keyed by "<site> <callee>". Calls that give different contexts are an error.
func spawnCall(site string, implicit map[string]implicitCall) (implicitCall, error) {
	var found implicitCall
	for _, key := range SortedKeys(implicit) {
		_, callee, _ := strings.Cut(key, " ")
		c := implicit[key]
		if !strings.HasPrefix(callee, site+" ") || c.ctx() == "" {
			continue
		}
		if found.ctx() != "" && found.ctx() != c.ctx() {
			return implicitCall{}, fmt.Errorf("the capture hop at %s is run by calls of the kinds %q and %q: no single context", site, found.Kind, c.Kind)
		}
		found = c
	}
	return found, nil
}

// position is a site or a callee that is in a file: <file>:<line>:<col>, then the callee's name. A callee of std is a name alone.
var position = regexp.MustCompile(`^([^ :]+):(\d+):(\d+)`)

// layoutCtx is the context of a hop into another file than its site, "" for a hop that stays in its file. In Go a directory is a
// package, so the other file is of the same package (file) or of another one (pkg).
func (h hop) layoutCtx() string {
	site, callee := position.FindStringSubmatch(h.Site), position.FindStringSubmatch(h.Callee)
	switch {
	case site == nil || callee == nil || site[1] == callee[1]:
		return ""
	case path.Dir(site[1]) == path.Dir(callee[1]):
		return "file"
	}
	return "pkg"
}

// layoutCtxs are the contexts that SPEC §8 defines by the Go layout of a program, in every language.
var layoutCtxs = []string{"file", "pkg"}

// ctxsOf is the ctxs of a reached row (docs/SPEC.md §8): the sorted set of the contexts of its hops, where calls are the implicit
// calls that the hops are and srcs the text of the program's files. goRow is the ctxs of the row of the Go program with the same
// scenario, source and sink, which gives file and pkg in place of the hops; nil where there is none (in Go itself too), and then the
// hops give them by their directories. An edge without a single context is an error.
func ctxsOf(lang string, hops []hop, calls []implicitCall, srcs map[string][]byte, goRow []string) ([]string, error) {
	set := map[string]bool{}
	for i, h := range hops {
		cs, err := h.ctxs(lang, calls[i], srcs)
		if err != nil {
			return nil, err
		}
		if goRow == nil {
			cs = append(cs, h.layoutCtx())
		}
		for _, c := range cs {
			if c != "" {
				set[c] = true
			}
		}
	}
	for _, c := range layoutCtxs {
		if slices.Contains(goRow, c) {
			set[c] = true
		}
	}
	return append([]string{}, SortedKeys(set)...), nil
}

// ctxs are the contexts of one hop and of the implicit call that it is, "" among them for none.
func (h hop) ctxs(lang string, c implicitCall, srcs map[string][]byte) ([]string, error) {
	noAnswer := fmt.Errorf("the %s hop at %s: no context is known for the edge in %s", h.Edge, h.Site, lang)
	switch h.Edge {
	case "capture":
		if c.Kind == "thread-spawn" || c.Kind == "thread-scope" {
			return []string{c.ctx()}, nil
		}
		return []string{"closure", c.ctx()}, nil
	case "return-result":
		if c.ctx() != "" {
			return []string{c.ctx()}, nil
		}
		return []string{"return"}, nil
	case "chan-send", "chan-recv":
		if ch, ok := chanCtxs[lang]; ok {
			return []string{ch, c.ctx()}, nil
		}
	case "stream-add": // the context is that of the stream-event which takes the value out
		return []string{c.ctx()}, nil
	case "stream-event":
		s, err := streamCtx(h.Site, srcs)
		return []string{s, c.ctx()}, err
	default:
		if e, ok := edgeCtxs[h.Edge]; ok {
			return []string{e, c.ctx()}, nil
		}
	}
	return nil, noAnswer
}

// streamCtx is the context of a stream-event hop, read from the program text at its site: awaitfor of an await for, listen of a
// .listen(. SPEC §8 makes listen-async the listener of a StreamController that is not sync: true; no program has one, so a program with
// a .listen( hop that creates such a controller is an error, and whoever adds it extends this rule.
func streamCtx(site string, srcs map[string][]byte) (string, error) {
	g := position.FindStringSubmatch(site)
	if g == nil {
		return "", fmt.Errorf("the stream-event hop at %q has no position", site)
	}
	var line, col int
	fmt.Sscan(g[2], &line)
	fmt.Sscan(g[3], &col)
	lines := strings.Split(string(srcs[g[1]]), "\n")
	if line < 1 || line > len(lines) || col < 1 || col > len(lines[line-1]) {
		return "", fmt.Errorf("the stream-event hop at %s: the position is not in the file", site)
	}
	before, at := lines[line-1][:col-1], lines[line-1][col-1:]
	switch {
	case strings.HasPrefix(at, "await for ") || strings.HasSuffix(before, "await ") && strings.HasPrefix(at, "for "):
		return "awaitfor", nil
	case strings.HasPrefix(at, ".listen(") || strings.HasSuffix(before, ".") && strings.HasPrefix(at, "listen("):
		for _, f := range SortedKeys(srcs) {
			if asyncController(string(srcs[f])) {
				return "", fmt.Errorf("the stream-event hop at %s is a .listen( and %s creates a StreamController without sync: true: the take has no rule for listen-async", site, f)
			}
		}
		return "listen", nil
	}
	return "", fmt.Errorf("the stream-event hop at %s: the text there is neither an await for nor a .listen(", site)
}

var controllerRE = regexp.MustCompile(`\bStreamController(?:<[^()]*?>)?(?:\.broadcast|\.new)?\(`)

// asyncController says whether the text creates a StreamController whose arguments do not have sync: true.
func asyncController(src string) bool {
	for _, m := range controllerRE.FindAllStringIndex(src, -1) {
		depth, end := 1, m[1]
		for ; end < len(src) && depth > 0; end++ {
			switch src[end] {
			case '(':
				depth++
			case ')':
				depth--
			}
		}
		if !strings.Contains(src[m[1]:end], "sync: true") {
			return true
		}
	}
	return false
}

// goRows reads the flow truth of a Go program and returns the ctxs of its reached rows by id.
func goRows(file string) (map[string][]string, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("the truth of the Go program, which gives file and pkg (take Go first): %w", err)
	}
	out := map[string][]string{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(nil, len(b)+1)
	for sc.Scan() {
		var row struct {
			ID   string   `json:"id"`
			Flow bool     `json:"flow"`
			Ctxs []string `json:"ctxs"`
		}
		if err := json.Unmarshal(sc.Bytes(), &row); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		if row.Flow {
			out[row.ID] = append([]string{}, row.Ctxs...)
		}
	}
	return out, sc.Err()
}
