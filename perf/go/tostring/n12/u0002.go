package main

import "fmt"

type C10 struct {
	v int
}

func (c *C10) Num() int {
	return c.v
}

func bucket10(pool []Numer) {
	v := 0
	v += site2(pool, 10)
	sink(10, v)
}

type s_C10 struct {
	v string
}

func (c *s_C10) String() string {
	return c.v
}

func s_bucket10(pool []fmt.Stringer) {
	v := ""
	v += s_site2(pool, 10)
	sinkString(10, v)
}

type C11 struct {
	v int
}

func (c *C11) Num() int {
	return c.v
}

func bucket11(pool []Numer) {
	v := 0
	v += site3(pool, 11)
	sink(11, v)
}

type s_C11 struct {
	v string
}

func (c *s_C11) String() string {
	return c.v
}

func s_bucket11(pool []fmt.Stringer) {
	v := ""
	v += s_site3(pool, 11)
	sinkString(11, v)
}
