// Package flight holds a group that runs one call at a time for each key: a caller that arrives while the call of its key is running
// waits for it and gets its result.
// It is a dependency of the benchmark (docs/SPEC.md §11), written for this repository: not the program's own code.
package flight

import "sync"

// call is one call of fn: the record the callers of a key share.
type call struct {
	wg   sync.WaitGroup
	val  any
	err  error
	dups int
}

// Group is a set of keys, each with at most one call running. Its zero value is ready.
type Group struct {
	mu    sync.Mutex
	calls map[string]*call
}

// Do calls fn and returns its results, unless a call of key is running: then it waits for that call and returns its results. shared
// reports whether more than one caller got them.
func (g *Group) Do(key string, fn func() (any, error)) (v any, err error, shared bool) {
	g.mu.Lock()
	if g.calls == nil {
		g.calls = map[string]*call{}
	}
	if c, ok := g.calls[key]; ok {
		c.dups++
		g.mu.Unlock()
		c.wg.Wait()
		return c.val, c.err, true
	}
	c := new(call)
	c.wg.Add(1)
	g.calls[key] = c
	g.mu.Unlock()

	g.run(c, key, fn)
	return c.val, c.err, c.dups > 0
}

// run fills the record with what fn returns and takes the key out, so that the next Do calls its own fn.
func (g *Group) run(c *call, key string, fn func() (any, error)) {
	defer func() {
		g.mu.Lock()
		delete(g.calls, key)
		g.mu.Unlock()
		c.wg.Done()
	}()
	c.val, c.err = fn()
}
