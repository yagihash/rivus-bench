package main

import (
	"fmt"
	"regexp"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type a struct{ n int }

func (x *a) at(i int) int {rt.P("at")
	return x.n + i
}

func (x *a) step() {rt.P("step")
	x.n++
}

func (x *a) next() *a {rt.P("next")
	return x
}

type b struct{}

func (b) at(i int) int {rt.P("b.at")
	return i
}

type s struct{}

func (s) String() string {rt.P("String")
	return ""
}

func two(i, j int) {rt.P("two")
}

func fixture() {rt.P("fixture")
	x, y := &a{}, b{}
	two(x.at(1), x.at(2))
	_ = x.at(x.at(3))
	for x.step(); x.n < 3; x.step() {
	}
	_, _ = x.at(4), y.at(5)
	_, _ = fmt.Sprint(s{}), fmt.Sprintln(s{})
	_, _ = func() int {rt.P("lit")
		return x.at(6) + x.at(7)
	}(), x.at(8)
	load()
	both()
}

func clean() {rt.P("clean")
	_ = recover()
}

func pattern(bad bool) string {rt.P("pattern")
	if bad {
		return "("
	}
	return "a"
}

// load panics in some runs and returns in the others: clean is one row, at the return.
func load() *regexp.Regexp {rt.P("load")
	defer clean()
	return regexp.MustCompile(pattern(rt.D()))
}

// Either call of MustCompile can panic: the site of clean is the return, not a call.
func both() (*regexp.Regexp, *regexp.Regexp) {rt.P("both")
	defer clean()
	return regexp.MustCompile(pattern(rt.D())), regexp.MustCompile(pattern(rt.D()))
}

func chain() {rt.P("chain")
	x := &a{}
	x.next().next()
}
