package truth

import (
	"errors"
	"testing"
)

// dep-callback claims the calls that a dependency made and no other, and no other kind claims them.
func TestResolveGoDepCallback(t *testing.T) {
	src := []byte("package main\n\nfunc f() {\n\tdep.Run(func() {})\n}\n")
	edge := func(via string) []Edge { return []Edge{{Line: 4, Callee: "fixture.go:4:10 func-lit", Via: via}} }

	res, err := Resolve(src, []string{"dep-callback"}, edge("dep"))
	if err != nil {
		t.Fatal(err)
	}
	if r := res[0]; r.Kind != "dep-callback" || !r.Implicit || r.Line != 4 || r.Col != 2 || r.Via != "" || r.ViaEntry != "" {
		t.Errorf("%+v", r)
	}
	for _, c := range []struct {
		via   string
		kinds []string
	}{
		{"dep", nil},
		{"dep", []string{"std-callback"}},
		{"dep", []string{"tostring"}},
		{"std", []string{"dep-callback"}},
		{"", []string{"dep-callback"}},
	} {
		if _, err := Resolve(src, c.kinds, edge(c.via)); err == nil {
			t.Errorf("via %q was accepted with implicit_calls %v", c.via, c.kinds)
		}
	}
	// a listed kind that is not observed is told as such
	var missing *NotObservedError
	if _, err := Resolve(src, []string{"dep-callback"}, nil); !errors.As(err, &missing) {
		t.Errorf("%v", err)
	}
}
