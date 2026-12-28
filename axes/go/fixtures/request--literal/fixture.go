package main

import (
	"net/http"
	"net/url"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// request--literal: for each type a flow function and its control, which differs from it in one line.

type rec struct {
	host string
}

func (r *rec) RoundTrip(req *http.Request) (*http.Response, error) {rt.P("fixture.go:16:15 rec.RoundTrip")
	r.host = req.URL.Host
	return &http.Response{StatusCode: 200, Body: http.NoBody, Request: req}, nil
}

func flow_string() {rt.P("fixture.go:21:6 flow_string")
	r := &rec{}
	c := &http.Client{Transport: r}
	u := &url.URL{Scheme: "http", Host: sourceString(), RawQuery: "c20"}
	c.Do(&http.Request{Method: "GET", URL: u})
	sinkString(r.host)
}

func ctrl_string() {rt.P("fixture.go:29:6 ctrl_string")
	r := &rec{}
	c := &http.Client{Transport: r}
	u := &url.URL{Scheme: "http", Host: "c20", RawQuery: sourceString()}
	c.Do(&http.Request{Method: "GET", URL: u})
	sinkString(r.host)
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
