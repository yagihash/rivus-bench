package main

import (
	"scalebench/bench"
	"scalebench/p0"
)

func run_int() {
	p0.C0(bench.Source(0), bench.Source(1))
}

func run_string() {
	p0.SC0(bench.SourceString(0), bench.SourceString(1))
}

var lanes = []lane{
	{"int", 2, run_int},
	{"string", 2, run_string},
}
