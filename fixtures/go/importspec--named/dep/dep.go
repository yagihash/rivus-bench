package dep

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

var Ready bool

func init() {rt.P("dep/dep.go:7:6 init")
	Ready = true
}
