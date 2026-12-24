package main

import "example.invalid/funnellib"

var seen int

var s_seen string

func site0() {
	c0 := source(0)
	c1 := 1
	c2 := 1
	c3 := 1
	sink(0, funnellib.Run(func() int {
		seen = c1
		seen = c2
		seen = c3
		return c0
	}))
}

func s_site0() {
	c0 := sourceString(0)
	c1 := "a"
	c2 := "a"
	c3 := "a"
	sinkString(0, funnellib.SRun(func() string {
		s_seen = c1
		s_seen = c2
		s_seen = c3
		return c0
	}))
}

func site1() {
	c0 := source(2)
	c1 := 1
	c2 := 1
	c3 := 1
	funnellib.Run(func() int {
		seen = c1
		seen = c2
		seen = c3
		return c0
	})
}

func s_site1() {
	c0 := sourceString(2)
	c1 := "a"
	c2 := "a"
	c3 := "a"
	funnellib.SRun(func() string {
		s_seen = c1
		s_seen = c2
		s_seen = c3
		return c0
	})
}

func site2() {
	c0 := 1
	c1 := 1
	c2 := 1
	c3 := 1
	funnellib.Run(func() int {
		seen = c1
		seen = c2
		seen = c3
		return c0
	})
}

func s_site2() {
	c0 := "a"
	c1 := "a"
	c2 := "a"
	c3 := "a"
	funnellib.SRun(func() string {
		s_seen = c1
		s_seen = c2
		s_seen = c3
		return c0
	})
}

func site3() {
	c0 := 1
	c1 := 1
	c2 := 1
	c3 := 1
	funnellib.Run(func() int {
		seen = c1
		seen = c2
		seen = c3
		return c0
	})
}

func s_site3() {
	c0 := "a"
	c1 := "a"
	c2 := "a"
	c3 := "a"
	funnellib.SRun(func() string {
		s_seen = c1
		s_seen = c2
		s_seen = c3
		return c0
	})
}

func site4() {
	c0 := 1
	c1 := 1
	c2 := 1
	c3 := 1
	funnellib.Run(func() int {
		seen = c1
		seen = c2
		seen = c3
		return c0
	})
}

func s_site4() {
	c0 := "a"
	c1 := "a"
	c2 := "a"
	c3 := "a"
	funnellib.SRun(func() string {
		s_seen = c1
		s_seen = c2
		s_seen = c3
		return c0
	})
}
