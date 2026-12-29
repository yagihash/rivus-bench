// A fixture whose std makes a call on a goroutine of its own, for TestStdGoroutineCall (../../gostdgo_test.go).
package main

import (
	"sync"
	"time"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

var wg sync.WaitGroup

func late() {rt.P("fixture.go:13:6 late")
}

func fixture() {rt.P("fixture.go:16:6 fixture")
	wg.Add(1)
	time.AfterFunc(0, then(late, wg.Done))
	wg.Wait()
}
