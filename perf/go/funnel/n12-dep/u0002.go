package main

import "example.invalid/funnellib"

func site10() {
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

func s_site10() {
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

func site11() {
	c0 := source(1)
	c1 := 1
	c2 := 1
	c3 := 1
	sink(1, funnellib.Run(func() int {
		seen = c1
		seen = c2
		seen = c3
		return c0
	}))
}

func s_site11() {
	c0 := sourceString(1)
	c1 := "a"
	c2 := "a"
	c3 := "a"
	sinkString(1, funnellib.SRun(func() string {
		s_seen = c1
		s_seen = c2
		s_seen = c3
		return c0
	}))
}
