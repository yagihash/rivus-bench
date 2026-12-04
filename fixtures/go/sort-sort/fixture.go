package main

import (
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type S []int

func (s S) Len() int {rt.P("fixture.go:11:12 S.Len")
	rt.T(10)
	return len(s)
}

func (s S) Less(i, j int) bool {rt.P("fixture.go:16:12 S.Less")
	rt.T(11)
	if rt.D() {
		rt.T(12)
		return true
	}
	rt.T(13)
	return false
}

func (s S) Swap(i, j int) {rt.P("fixture.go:26:12 S.Swap")
	rt.T(14)
	s[i], s[j] = s[j], s[i]
}

func fixture() {rt.P("fixture.go:31:6 fixture")
	rt.T(1)
	s := S{3, 1, 2}
	sort.Sort(s)
	rt.T(2)
	sort.Stable(s)
	rt.T(3)
}
