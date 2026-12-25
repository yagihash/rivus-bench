package main

import "fmt"

type Numer interface{ Num() int }

func build0(pool []Numer) {
	pool[0] = &C0{v: source(0)}
	pool[1] = &C1{v: source(1)}
	pool[2] = &C2{v: source(2)}
}

func run0(pool []Numer) {
	bucket0(pool)
	bucket1(pool)
	bucket2(pool)
}

func quiet0(pool []Numer) {
	sink(3, pool[1].Num())
}

func drive() {
	pool := make([]Numer, 3)
	build0(pool)
	run0(pool)
	quiet0(pool)
}

func s_build0(pool []fmt.Stringer) {
	pool[0] = &s_C0{v: sourceString(0)}
	pool[1] = &s_C1{v: sourceString(1)}
	pool[2] = &s_C2{v: sourceString(2)}
}

func s_run0(pool []fmt.Stringer) {
	s_bucket0(pool)
	s_bucket1(pool)
	s_bucket2(pool)
}

func s_quiet0(pool []fmt.Stringer) {
	sinkString(3, pool[1].String())
}

func s_drive() {
	pool := make([]fmt.Stringer, 3)
	s_build0(pool)
	s_run0(pool)
	s_quiet0(pool)
}
