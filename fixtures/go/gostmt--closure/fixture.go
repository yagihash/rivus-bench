package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"


// The goroutine runs a function literal that writes a variable of the spawner; the
// spawner reads it after the hand-off.
func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
	x := 1
	done := make(chan struct{})
	rt.G(12); go func() {rt.P("fixture.go:12:15 func-lit")
		rt.T(5)
		if rt.D() {
			x = 2
		}
		close(done)
	}()
	<-done
	rt.T(10 + x)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_go_capture() {rt.P("fixture.go:25:6 flow_go_capture")
	ch := make(chan int)
	a := source()
	u := 20
	_ = u
	rt.G(30); go func() {rt.P("fixture.go:30:15 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:37:6 ctrl_1")
	ch := make(chan int)
	a := 10
	u := source()
	_ = u
	rt.G(42); go func() {rt.P("fixture.go:42:15 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_go_capture": flow_go_capture,
	"ctrl_1": ctrl_1,
}
