package main

var seen int

var s_seen string

func site0() {
	c0 := source(0)
	sink(0, Run(func() int {
		return c0
	}))
}

func s_site0() {
	c0 := sourceString(0)
	sinkString(0, SRun(func() string {
		return c0
	}))
}

func site1() {
	c0 := source(2)
	Run(func() int {
		return c0
	})
}

func s_site1() {
	c0 := sourceString(2)
	SRun(func() string {
		return c0
	})
}

func site2() {
	c0 := source(1)
	sink(1, Run(func() int {
		return c0
	}))
}

func s_site2() {
	c0 := sourceString(1)
	sinkString(1, SRun(func() string {
		return c0
	}))
}
