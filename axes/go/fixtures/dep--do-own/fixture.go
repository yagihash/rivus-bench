package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// dep--do-own: for each type a flow function and its control, which differs from it in one line.

type callInt struct {
	wg   sync.WaitGroup
	val  any
	err  error
	dups int
}

type GroupInt struct {
	mu    sync.Mutex
	calls map[string]*callInt
}

func (g *GroupInt) Do(key string, fn func() (any, error)) (v any, err error, shared bool) {rt.P("fixture.go:23:20 GroupInt.Do")
	g.mu.Lock()
	if g.calls == nil {
		g.calls = map[string]*callInt{}
	}
	if c, ok := g.calls[key]; ok {
		c.dups++
		g.mu.Unlock()
		c.wg.Wait()
		return c.val, c.err, true
	}
	c := new(callInt)
	c.wg.Add(1)
	g.calls[key] = c
	g.mu.Unlock()

	g.run(c, key, fn)
	return c.val, c.err, c.dups > 0
}

func (g *GroupInt) run(c *callInt, key string, fn func() (any, error)) {rt.P("fixture.go:43:20 GroupInt.run")
	defer func() {rt.P("fixture.go:44:8 func-lit")
		g.mu.Lock()
		delete(g.calls, key)
		g.mu.Unlock()
		c.wg.Done()
	}()
	c.val, c.err = fn()
}

func flow_int() {rt.P("fixture.go:53:6 flow_int")
	var g GroupInt
	x, _, _ := g.Do("k", func() (any, error) {rt.P("fixture.go:55:23 func-lit")
		return source(), nil
	})
	y, _, _ := g.Do("k2", func() (any, error) {rt.P("fixture.go:58:24 func-lit")
		return 20, nil
	})
	_, _ = x, y
	sink(x.(int))
}

func ctrl_int() {rt.P("fixture.go:65:6 ctrl_int")
	var g GroupInt
	x, _, _ := g.Do("k", func() (any, error) {rt.P("fixture.go:67:23 func-lit")
		return source(), nil
	})
	y, _, _ := g.Do("k2", func() (any, error) {rt.P("fixture.go:70:24 func-lit")
		return 20, nil
	})
	_, _ = x, y
	sink(y.(int))
}

type callString struct {
	wg   sync.WaitGroup
	val  any
	err  error
	dups int
}

type GroupString struct {
	mu    sync.Mutex
	calls map[string]*callString
}

func (g *GroupString) Do(key string, fn func() (any, error)) (v any, err error, shared bool) {rt.P("fixture.go:89:23 GroupString.Do")
	g.mu.Lock()
	if g.calls == nil {
		g.calls = map[string]*callString{}
	}
	if c, ok := g.calls[key]; ok {
		c.dups++
		g.mu.Unlock()
		c.wg.Wait()
		return c.val, c.err, true
	}
	c := new(callString)
	c.wg.Add(1)
	g.calls[key] = c
	g.mu.Unlock()

	g.run(c, key, fn)
	return c.val, c.err, c.dups > 0
}

func (g *GroupString) run(c *callString, key string, fn func() (any, error)) {rt.P("fixture.go:109:23 GroupString.run")
	defer func() {rt.P("fixture.go:110:8 func-lit")
		g.mu.Lock()
		delete(g.calls, key)
		g.mu.Unlock()
		c.wg.Done()
	}()
	c.val, c.err = fn()
}

func flow_string() {rt.P("fixture.go:119:6 flow_string")
	var g GroupString
	x, _, _ := g.Do("k", func() (any, error) {rt.P("fixture.go:121:23 func-lit")
		return sourceString(), nil
	})
	y, _, _ := g.Do("k2", func() (any, error) {rt.P("fixture.go:124:24 func-lit")
		return "c20", nil
	})
	_, _ = x, y
	sinkString(x.(string))
}

func ctrl_string() {rt.P("fixture.go:131:6 ctrl_string")
	var g GroupString
	x, _, _ := g.Do("k", func() (any, error) {rt.P("fixture.go:133:23 func-lit")
		return sourceString(), nil
	})
	y, _, _ := g.Do("k2", func() (any, error) {rt.P("fixture.go:136:24 func-lit")
		return "c20", nil
	})
	_, _ = x, y
	sinkString(y.(string))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
