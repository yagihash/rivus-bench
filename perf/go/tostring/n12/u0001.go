package main

import "fmt"

type C5 struct {
	v int
}

func (c *C5) Num() int {
	return c.v
}

func bucket5(pool []Numer) {
	v := 0
	v += site5(pool, 5)
	sink(5, v)
}

type s_C5 struct {
	v string
}

func (c *s_C5) String() string {
	return c.v
}

func s_bucket5(pool []fmt.Stringer) {
	v := ""
	v += s_site5(pool, 5)
	sinkString(5, v)
}

type C6 struct {
	v int
}

func (c *C6) Num() int {
	return c.v
}

func bucket6(pool []Numer) {
	v := 0
	v += site6(pool, 6)
	sink(6, v)
}

type s_C6 struct {
	v string
}

func (c *s_C6) String() string {
	return c.v
}

func s_bucket6(pool []fmt.Stringer) {
	v := ""
	v += s_site6(pool, 6)
	sinkString(6, v)
}

type C7 struct {
	v int
}

func (c *C7) Num() int {
	return 1
}

func bucket7(pool []Numer) {
	v := 0
	v += site7(pool, 7)
	sink(7, v)
}

type s_C7 struct {
	v string
}

func (c *s_C7) String() string {
	return "a"
}

func s_bucket7(pool []fmt.Stringer) {
	v := ""
	v += s_site7(pool, 7)
	sinkString(7, v)
}

type C8 struct {
	v int
}

func (c *C8) Num() int {
	return c.v
}

func bucket8(pool []Numer) {
	v := 0
	v += site0(pool, 8)
	sink(8, v)
}

type s_C8 struct {
	v string
}

func (c *s_C8) String() string {
	return c.v
}

func s_bucket8(pool []fmt.Stringer) {
	v := ""
	v += s_site0(pool, 8)
	sinkString(8, v)
}

type C9 struct {
	v int
}

func (c *C9) Num() int {
	return c.v
}

func bucket9(pool []Numer) {
	v := 0
	v += site1(pool, 9)
	sink(9, v)
}

type s_C9 struct {
	v string
}

func (c *s_C9) String() string {
	return c.v
}

func s_bucket9(pool []fmt.Stringer) {
	v := ""
	v += s_site1(pool, 9)
	sinkString(9, v)
}
