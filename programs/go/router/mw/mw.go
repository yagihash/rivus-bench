// Package mw is a router with a middleware chain: the request goes down through next, the response comes back up through the return values,
// and a per-request bag carries values between the layers.
package mw

import "strings"

// Req is a request; Resp is what the handler gives back and the middleware rewrite on the way up.
type Req struct{ Path, Header, Body, Token string }
type Resp struct {
	Status int
	Text   string
}

// Out is where the middleware report: the entry gives it the fake writes.
type Out interface {
	Log(line string)
	Metric(n int)
	Err(text string)
}

type slot struct{ k, v string }

// Ctx is the per-request bag: read by key, created on first use, never iterated.
type Ctx struct{ slots []slot }

func (c *Ctx) at(k string) int {
	for i := 0; i < len(c.slots); i++ {
		if c.slots[i].k == k {
			return i
		}
	}
	c.slots = append(c.slots, slot{k: k})
	return len(c.slots) - 1
}

func (c *Ctx) Set(k, v string) {
	i := c.at(k)
	c.slots[i].v = v
}

func (c *Ctx) Get(k string) string {
	i := c.at(k)
	return c.slots[i].v
}

// Handler answers a request; a Middleware wraps one.
type Handler func(c *Ctx, r Req) Resp
type Middleware func(next Handler) Handler

// Chain wraps h in the middleware, the first of which is the outermost.
func Chain(h Handler, ms ...Middleware) Handler {
	for i := len(ms) - 1; i >= 0; i-- {
		h = ms[i](h)
	}
	return h
}

type route struct {
	pat string
	h   Handler
}

// Router matches the path against a table, in order: "/x" is exact, and "/x/:id" takes the rest of the path as the parameter id.
type Router struct{ routes []route }

func (rr *Router) Add(pat string, h Handler) {
	rr.routes = append(rr.routes, route{pat, h})
}

// Serve is the innermost Handler of a chain.
func (rr *Router) Serve(c *Ctx, r Req) Resp {
	for _, e := range rr.routes {
		pre, wild := strings.CutSuffix(e.pat, ":id")
		if e.pat == r.Path || wild && strings.HasPrefix(r.Path, pre) {
			if wild {
				c.Set("id", strings.TrimPrefix(r.Path, pre))
			}
			return e.h(c, r)
		}
	}
	return Resp{Status: 404, Text: "no route"}
}
