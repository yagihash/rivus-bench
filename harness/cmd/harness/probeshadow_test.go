package main

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/axes"
)

func TestShadowedProbeIsRejected(t *testing.T) {
	for _, l := range []string{"final p = 1;", "var sink = 2;", "int d = 3;", "let mut t = 1;", "a, p := f()", "t := 1", "Pair p = f();", "List<int> d = [];", "var (p, x) = f();", "final (a, p) = f();", "list.map((p) => p);", "xs.map((p, i) { return i; });", "xs.map(p => 1);", "} catch (p) {", "} on E catch (e, p) {", "f((int p) => 1);", "case [var p, _]:"} {
		if !(shadowed(l) != "") {
			t.Errorf("%q should be rejected", l)
		}
	}
	for _, l := range []string{"p(1);", "final q = p;", "sink(x);", "final s = source();", "x := t(1)", "return p;", "return p(1);", "await d(1);", "x = p;", "foo(p, 1);"} {
		if shadowed(l) != "" {
			t.Errorf("%q should be allowed", l)
		}
	}
}

func TestAxesShadowedProbeIsRejected(t *testing.T) {
	check := func(v axes.Variant) []string {
		return checkAxesProbeShadow(map[string]axes.Table{"alias": {Axis: "alias", Variants: []axes.Variant{v}}})
	}
	for _, v := range []axes.Variant{
		{Flow: []string{"final p = a;"}},
		{Ctrl: []string{"final p = Obj{N}({K2});"}},
		{Flow: []string{"{T} d = {SRC};"}},
		{Decls: []string{"void f{N}() {", "  final p = 1;", "}"}},
		{Decls: []string{"class A{N} {", "  void m() {", "    var t = 1;", "  }", "}"}},
		{Decls: []string{"class A{N} {", "  void m({T} p) {}", "}"}},
		{Decls: []string{"{T} f{N}({T} sink) => sink;"}},
	} {
		if len(check(v)) == 0 {
			t.Errorf("%q should be rejected", strings.Join(append(append(v.Decls, v.Flow...), v.Ctrl...), " / "))
		}
	}
	for _, v := range []axes.Variant{
		{Decls: []string{"class Pr{N} {", "  final Pr{N} p;", "  {T} d = 0;", "  Pr{N}(this.p);", "  int get t => d;", "}"}},
		{Decls: []string{"int t(int x) => x;", "{T} d = {K};"}},
		{Decls: []string{"class A{N}", "    extends B {", "  {T} p;", "}"}},
		{Flow: []string{"final r = a;", "set{N}(r, {SRC});"}},
	} {
		if errs := check(v); len(errs) > 0 {
			t.Errorf("should be allowed: %v", errs)
		}
	}
}
