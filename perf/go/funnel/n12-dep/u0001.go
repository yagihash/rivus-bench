package main

import "example.invalid/funnellib"

func site5() {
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

func s_site5() {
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

func site6() {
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

func s_site6() {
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

func site7() {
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

func s_site7() {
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

func site8() {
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

func s_site8() {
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

func site9() {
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

func s_site9() {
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
