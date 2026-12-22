package main

import (
	"maps"
	"slices"
	"strings"
)

type Ctx struct {
	a0    map[int]bool
	a1    map[int]bool
	w     map[int]bool
	spare map[int]bool
}

func newCtx() *Ctx {
	return &Ctx{
		a0:    map[int]bool{},
		a1:    map[int]bool{},
		w:     map[int]bool{},
		spare: map[int]bool{},
	}
}

func each(times int, body func(int)) {
	for i := 0; i < times; i++ {
		body(i)
	}
}

func sum(s map[int]bool) int {
	t := 0
	for v := range s {
		t += v
	}
	return t
}

func drive() {
	c := newCtx()
	c.a0[source(0)] = true
	c.a1[source(1)] = true
	c.w[source(2)] = true
	c.w = map[int]bool{1: true}
	for r := 0; r < 2; r++ {
		f0(c, 3)
	}
	sink(0, sum(c.a0))
	sink(1, sum(c.a1))
	sink(2, sum(c.w))
	sink(3, sum(c.spare))
}

type s_Ctx struct {
	a0    map[string]bool
	a1    map[string]bool
	w     map[string]bool
	spare map[string]bool
}

func s_newCtx() *s_Ctx {
	return &s_Ctx{
		a0:    map[string]bool{},
		a1:    map[string]bool{},
		w:     map[string]bool{},
		spare: map[string]bool{},
	}
}

func s_each(times int, body func(int)) {
	for i := 0; i < times; i++ {
		body(i)
	}
}

func s_join(s map[string]bool) string {
	return strings.Join(slices.Sorted(maps.Keys(s)), "")
}

func s_drive() {
	c := s_newCtx()
	c.a0[sourceString(0)] = true
	c.a1[sourceString(1)] = true
	c.w[sourceString(2)] = true
	c.w = map[string]bool{"a": true}
	for r := 0; r < 2; r++ {
		s_f0(c, 3)
	}
	sinkString(0, s_join(c.a0))
	sinkString(1, s_join(c.a1))
	sinkString(2, s_join(c.w))
	sinkString(3, s_join(c.spare))
}
