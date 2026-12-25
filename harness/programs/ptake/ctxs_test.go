package ptake

import (
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/programs"
)

// hopRow is one hop and the implicit call that it is, with the program text where the take reads it.
type hopRow struct {
	name, lang string
	h          hop
	call       implicitCall
	text       string // the text of a.dart, for a stream-event
	want       string // the ctxs, comma separated
	err        string // a part of the error; empty: no error
}

func TestCtxsOf(t *testing.T) {
	await := func(entry string) implicitCall { return implicitCall{"await-std", entry} }
	call := func(kind string) implicitCall { return implicitCall{Kind: kind} }
	at := func(edge, callee string) hop { return hop{Edge: edge, Site: "a.go:1:1", Callee: callee} }
	ev := func(col string) hop { return hop{Edge: "stream-event", Site: "a.dart:1:" + col} }
	const sync = "c = StreamController<List<int>>(onListen: f(), sync: true);"
	for _, c := range []hopRow{
		{name: "one edge one context", h: at("arg-param", "a.go:9:1 F"), want: "call"},
		{name: "a callee of std has no file", h: at("arg-param", "std::thread::spawn"), want: "call"},
		{name: "Go: another file of the package", h: at("dispatch", "b.go:9:1 F"), want: "file,iface"},
		{name: "Go: another package", h: at("field-load", "s/b.go:9:1 F"), want: "field,pkg"},
		{name: "stream-add gives none", lang: "dart", h: at("stream-add", ""), want: ""},
		{name: "chan in Go", h: at("chan-send", ""), want: "chan"},
		{name: "chan in Rust", lang: "rust", h: at("chan-recv", ""), want: "mpsc"},
		{name: "chan in Dart", lang: "dart", h: at("chan-recv", ""), err: "no context is known"},
		{name: "unwind has no answer", h: at("unwind", ""), err: "no context is known"},
		{name: "a new edge has no answer", h: at("teleport", ""), err: "teleport"},
		{name: "a go call", h: at("arg-param", ""), call: call("go"), want: "call,go"},
		{name: "a tostring call adds none", h: at("closure-call", ""), call: call("tostring"), want: "closure"},
		{name: "a return", h: at("return-result", ""), want: "return"},
		{name: "a return from a thread", lang: "rust", h: at("return-result", ""), call: call("thread-spawn"), want: "thread"},
		{name: "a return by then", lang: "dart", h: at("return-result", ""), call: await("Future.then"), want: "then"},
		{name: "a return of Stream.toList", lang: "dart", h: at("return-result", ""), call: await("Stream.toList"), want: "return"},
		{name: "a capture", lang: "rust", h: at("capture", ""), want: "closure"},
		{name: "a capture of a thread", lang: "rust", h: at("capture", ""), call: call("thread-spawn"), want: "thread"},
		{name: "a capture of a scoped thread", lang: "rust", h: at("capture", ""), call: call("thread-scope"), want: "scope"},
		{name: "await for", lang: "dart", h: ev("7"), text: "await for (final e in s) {}", want: "awaitfor"},
		{name: "await for, marked at for", lang: "dart", h: ev("7"), text: "await for (final e in s) {}"[0:0] + "      await for (final e in s) {}", want: "awaitfor"},
		{name: "listen", lang: "dart", h: ev("3"), text: "s.listen(f);\n" + sync, want: "listen"},
		{name: "listen without sync: true", lang: "dart", h: ev("3"), text: "s.listen(f);\nc = StreamController<int>();", err: "a.dart creates a StreamController without sync: true"},
		{name: "a broadcast controller without sync: true", lang: "dart", h: ev("3"), text: "s.listen(f);\nc = StreamController.broadcast(onCancel: g());", err: "listen-async"},
		{name: "another text", lang: "dart", h: ev("1"), text: "s.forEach(f);", err: "neither an await for nor a .listen("},
		{name: "a position out of the file", lang: "dart", h: ev("99"), text: "x", err: "not in the file"},
	} {
		if c.lang == "" {
			c.lang = "go"
		}
		got, err := ctxsOf(c.lang, []hop{c.h}, []implicitCall{c.call}, map[string][]byte{"a.dart": []byte(c.text)}, nil)
		switch {
		case c.err == "" && (err != nil || strings.Join(got, ",") != c.want || got == nil):
			t.Errorf("%s: %q, %v; want %q", c.name, got, err, c.want)
		case c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)):
			t.Errorf("%s: error %v, want %q in it", c.name, err, c.err)
		}
	}
}

// The set of a row is that of all its hops; file and pkg come from the Go row where there is one, also where no hop goes into another file.
func TestCtxsOfRow(t *testing.T) {
	hops := []hop{{Edge: "arg-param", Site: "a.rs:1:1", Callee: "b.rs:2:2 f"}, {Edge: "field-store"}, {Edge: "arg-param"}}
	calls := []implicitCall{{}, {}, {}}
	for _, c := range []struct {
		name  string
		goRow []string
		want  []string
	}{
		{"no Go row: the directories", nil, []string{"call", "field", "file"}},
		{"the Go row has neither", []string{"call"}, []string{"call", "field"}},
		{"the Go row has pkg", []string{"call", "iface", "pkg"}, []string{"call", "field", "pkg"}},
	} {
		got, err := ctxsOf("rust", hops, calls, nil, c.goRow)
		if err != nil || !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, %v; want %q", c.name, got, err, c.want)
		}
	}
}

func TestSpawnCall(t *testing.T) {
	implicit := map[string]implicitCall{
		"a.rs:1:1 a.rs:5:5 closure":  {Kind: "thread-scope"},
		"a.rs:2:2 a.rs:6:6 closure":  {Kind: "std-callback"},
		"a.rs:3:3 a.rs:5:50 closure": {Kind: "thread-spawn"},
	}
	for site, want := range map[string]string{"a.rs:5:5": "thread-scope", "a.rs:6:6": "", "a.rs:7:7": ""} {
		if c, err := spawnCall(site, implicit); err != nil || c.Kind != want {
			t.Errorf("%s: %q, %v; want %q", site, c.Kind, err, want)
		}
	}
	implicit["a.rs:4:4 a.rs:5:5 closure"] = implicitCall{Kind: "thread-spawn"}
	if _, err := spawnCall("a.rs:5:5", implicit); err == nil {
		t.Error("two spawns with different contexts: no error")
	}
}

// Every edge that a layer of a program may have gives its contexts in some language, but unwind, which no program has and which has none.
func TestEveryEdgeIsKnown(t *testing.T) {
	for _, edge := range programs.Edges {
		h := hop{Edge: edge, Site: "a.dart:1:1"}
		_, err := h.ctxs("go", implicitCall{}, map[string][]byte{"a.dart": []byte("await for (;;) {}")})
		if (err != nil) != (edge == "unwind") {
			t.Errorf("%s: %v", edge, err)
		}
	}
}
