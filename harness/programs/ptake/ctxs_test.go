package ptake

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/programs"
)

func TestCheckCtxs(t *testing.T) {
	via := []string{"dec", "put=Store.Put"}
	hops := []hop{{Edge: "arg-param"}, {Edge: "field-store"}}
	for _, c := range []struct {
		name  string
		e     programs.Entry
		kinds []string
		want  []string // parts of the error; none: no error
	}{
		{"agrees", programs.Entry{Reached: true, Via: via, Ctxs: []string{"call", "field"}}, []string{"", ""}, nil},
		{"a context that via does not name is not decided", programs.Entry{Reached: true, Via: via, Ctxs: []string{"call", "elem", "field"}}, []string{"", ""}, nil},
		{"a context of an edge is missing", programs.Entry{Reached: true, Via: via, Ctxs: []string{"call"}}, []string{"", ""},
			[]string{"r--a--b", "ctxs [call]", "via [dec put=Store.Put]", `the field-store hop at layer "put" needs "field"`}},
		{"a context of an implicit call is missing", programs.Entry{Reached: true, Via: via, Ctxs: []string{"field"}}, []string{"go", ""},
			[]string{`the go call at layer "dec" needs "go|wg|chan"`}},
		{"a context that the program does not declare", programs.Entry{Reached: true, Via: via, Ctxs: []string{"field", "ref"}}, []string{"", ""},
			[]string{`uses.ctxs [call elem field] does not declare "ref"`}},
		{"a control with a context has one too many", programs.Entry{Ctxs: []string{"call"}}, nil, []string{"r--a--b", "ctxs [call]", "via []"}},
		{"a control without one", programs.Entry{}, nil, nil},
	} {
		h := hops
		if !c.e.Reached {
			h = nil
		}
		err := checkCtxs("r--a--b", []string{"call", "elem", "field"}, c.e, h, c.kinds)
		if (err == nil) != (len(c.want) == 0) {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		for _, w := range c.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: %q does not have %q", c.name, err, w)
			}
		}
	}
}

func TestCheckCtxsOtherFile(t *testing.T) {
	declared := []string{"call", "file", "pkg"}
	for _, c := range []struct {
		name, callee string
		ctxs         []string
		ok           bool
	}{
		{"the same file", "a.go:9:1 Put", []string{"call"}, true},
		{"another file of the package", "b.go:9:1 Put", []string{"call"}, false},
		{"another file, named file", "b.go:9:1 Put", []string{"call", "file"}, true},
		{"another package, named pkg", "store/b.go:9:1 Put", []string{"call", "pkg"}, true},
		{"a callee of std has no file", "std::thread::spawn", []string{"call"}, true},
		{"no callee", "", []string{"call"}, true},
	} {
		e := programs.Entry{Reached: true, Via: []string{"put"}, Ctxs: c.ctxs}
		err := checkCtxs("r--a--b", declared, e, []hop{{Edge: "arg-param", Site: "a.go:3:4", Callee: c.callee}}, []string{""})
		if c.ok && err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		if !c.ok && (err == nil || !strings.Contains(err.Error(), `the arg-param hop into another file at layer "put" needs "file|pkg"`)) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}
