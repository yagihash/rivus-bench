package main

import "fmt"

type C0 struct {
	v int
}

func (c *C0) Num() int {
	return c.v
}

func bucket0(pool []Numer) {
	v := 0
	v += site0(pool, 0)
	sink(0, v)
}

type s_C0 struct {
	v string
}

func (c *s_C0) String() string {
	return c.v
}

func s_bucket0(pool []fmt.Stringer) {
	v := ""
	v += s_site0(pool, 0)
	sinkString(0, v)
}

type C1 struct {
	v int
}

func (c *C1) Num() int {
	return 1
}

func bucket1(pool []Numer) {
	v := 0
	v += site1(pool, 1)
	sink(1, v)
}

type s_C1 struct {
	v string
}

func (c *s_C1) String() string {
	return "a"
}

func s_bucket1(pool []fmt.Stringer) {
	v := ""
	v += s_site1(pool, 1)
	sinkString(1, v)
}

type C2 struct {
	v int
}

func (c *C2) Num() int {
	return c.v
}

func bucket2(pool []Numer) {
	v := 0
	v += site2(pool, 2)
	sink(2, v)
}

type s_C2 struct {
	v string
}

func (c *s_C2) String() string {
	return c.v
}

func s_bucket2(pool []fmt.Stringer) {
	v := ""
	v += s_site2(pool, 2)
	sinkString(2, v)
}

type C3 struct {
	v int
}

func (c *C3) Num() int {
	return c.v
}

func bucket3(pool []Numer) {
	v := 0
	v += site3(pool, 3)
	sink(3, v)
}

type s_C3 struct {
	v string
}

func (c *s_C3) String() string {
	return c.v
}

func s_bucket3(pool []fmt.Stringer) {
	v := ""
	v += s_site3(pool, 3)
	sinkString(3, v)
}

type C4 struct {
	v int
}

func (c *C4) Num() int {
	return c.v
}

func bucket4(pool []Numer) {
	v := 0
	v += site4(pool, 4)
	sink(4, v)
}

type s_C4 struct {
	v string
}

func (c *s_C4) String() string {
	return c.v
}

func s_bucket4(pool []fmt.Stringer) {
	v := ""
	v += s_site4(pool, 4)
	sinkString(4, v)
}
