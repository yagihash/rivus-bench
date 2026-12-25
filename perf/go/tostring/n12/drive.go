package main

import "fmt"

type Numer interface{ Num() int }

func build0(pool []Numer) {
	pool[0] = &C0{v: source(0)}
	pool[1] = &C1{v: source(1)}
	pool[2] = &C2{v: source(2)}
	pool[3] = &C3{v: source(3)}
	pool[4] = &C4{v: source(4)}
	o5 := &C5{v: source(5)}
	o5.v = 1
	pool[5] = o5
	pool[6] = &C6{v: source(6)}
	pool[7] = &C7{v: source(7)}
	pool[8] = &C8{v: source(8)}
	pool[9] = &C9{v: source(9)}
	pool[10] = &C10{v: source(10)}
	o11 := &C11{v: source(11)}
	o11.v = 1
	pool[11] = o11
}

func run0(pool []Numer) {
	bucket0(pool)
	bucket1(pool)
	bucket2(pool)
	bucket3(pool)
	bucket4(pool)
	bucket5(pool)
	bucket6(pool)
	bucket7(pool)
	bucket8(pool)
	bucket9(pool)
	bucket10(pool)
	bucket11(pool)
}

func quiet0(pool []Numer) {
	sink(12, pool[1].Num())
	sink(13, pool[7].Num())
}

func drive() {
	pool := make([]Numer, 12)
	build0(pool)
	run0(pool)
	quiet0(pool)
}

func s_build0(pool []fmt.Stringer) {
	pool[0] = &s_C0{v: sourceString(0)}
	pool[1] = &s_C1{v: sourceString(1)}
	pool[2] = &s_C2{v: sourceString(2)}
	pool[3] = &s_C3{v: sourceString(3)}
	pool[4] = &s_C4{v: sourceString(4)}
	o5 := &s_C5{v: sourceString(5)}
	o5.v = "a"
	pool[5] = o5
	pool[6] = &s_C6{v: sourceString(6)}
	pool[7] = &s_C7{v: sourceString(7)}
	pool[8] = &s_C8{v: sourceString(8)}
	pool[9] = &s_C9{v: sourceString(9)}
	pool[10] = &s_C10{v: sourceString(10)}
	o11 := &s_C11{v: sourceString(11)}
	o11.v = "a"
	pool[11] = o11
}

func s_run0(pool []fmt.Stringer) {
	s_bucket0(pool)
	s_bucket1(pool)
	s_bucket2(pool)
	s_bucket3(pool)
	s_bucket4(pool)
	s_bucket5(pool)
	s_bucket6(pool)
	s_bucket7(pool)
	s_bucket8(pool)
	s_bucket9(pool)
	s_bucket10(pool)
	s_bucket11(pool)
}

func s_quiet0(pool []fmt.Stringer) {
	sinkString(12, pool[1].String())
	sinkString(13, pool[7].String())
}

func s_drive() {
	pool := make([]fmt.Stringer, 12)
	s_build0(pool)
	s_run0(pool)
	s_quiet0(pool)
}
