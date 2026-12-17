package main

import (
	"fmt"

	"github.com/yagihash/rivus-bench/programs/go/router/mw"
)

func allow(tok string) bool {
	return true
}

func deny(tok string) bool {
	return false
}

// user answers /users/:id with the user of the request and the id; the body is echoed. A handler may fail, and then Recover answers.
func user(c *mw.Ctx, r mw.Req) mw.Resp {
	if d() {
		panic("failed: " + r.Body)
	}
	u := c.Get("user")
	id := c.Get("id")
	return mw.Resp{Status: 200, Text: "user " + u + " id " + id + " body " + r.Body}
}

// health answers /health, and forgets who asked.
func health(c *mw.Ctx, r mw.Req) mw.Resp {
	c.Set("user", "-")
	return mw.Resp{Status: 200, Text: "ok"}
}

// report is the deferred call of Recover: it turns a panic into a 500 and reports the panic value.
func report(out mw.Out, resp *mw.Resp) {
	if v := recover(); v != nil {
		out.Err(fmt.Sprint(v))
		*resp = mw.Resp{Status: 500, Text: "internal"}
	}
}

// recoverMW answers 500 when an inner layer panics.
func recoverMW(out mw.Out) mw.Middleware {
	return func(next mw.Handler) mw.Handler {
		return func(c *mw.Ctx, r mw.Req) (resp mw.Resp) {
			defer report(out, &resp)
			return next(c, r)
		}
	}
}

// serve builds the router and the chain, handles one request and writes the response.
func serve(check func(string) bool, used int, req mw.Req) {
	e := newEffects()
	rtr := &mw.Router{}
	rtr.Add("/health", health)
	rtr.Add("/users/:id", user)
	h := mw.Chain(rtr.Serve, recoverMW(e), mw.Log(e), mw.Auth(check, e), mw.Limit(used, 100))
	resp := h(&mw.Ctx{}, req)
	e.Respond(resp)
}

func request(path string) mw.Req {
	return mw.Req{Path: path, Header: sourceString("s-hdr"), Body: sourceString("s-body"), Token: sourceString("s-tok")}
}

// rtOk is a user request that passes the auth and the limit.
func rtOk() {
	serve(allow, 0, request("/users/"+sourceString("s-id")))
}

// rtDeny is a user request that the auth refuses.
func rtDeny() {
	serve(deny, 0, request("/users/7"))
}

// rtLimit is a health request of a client whose quota is the source.
func rtLimit() {
	serve(allow, source("s-n"), request("/health"))
}

// rtTable builds a table of two handlers that each write a captured value, and calls the one named "hot" through the middleware closure.
func rtTable() {
	hot := sourceString("s-hot")
	cold := sourceString("s-cold")
	tab := []mw.Named{
		{Name: "hot", Run: func(b *mw.Box) {
			b.Out = hot
		}},
		{Name: "cold", Run: func(b *mw.Box) {
			b.Out = cold
		}},
	}
	var b mw.Box
	run := mw.Pick(tab, "hot")
	run(&b)
	newEffects().Tab(b.Out)
}
