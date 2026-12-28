package main

import (
	"net/http"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// request--rewrite: for each type a flow function and its control, which differs from it in one line.

type rec struct {
	host string
}

func (r *rec) RoundTrip(req *http.Request) (*http.Response, error) {rt.P("fixture.go:15:15 rec.RoundTrip")
	r.host = req.URL.Host
	return &http.Response{StatusCode: 200, Body: http.NoBody, Request: req}, nil
}

func flow_string() {rt.P("fixture.go:20:6 flow_string")
	r := &rec{}
	c := &http.Client{Transport: r}
	req, err := http.NewRequest("GET", "http://example.invalid/", nil)
	if err != nil {
		return
	}
	req.URL.Host = sourceString()
	c.Do(req)
	sinkString(r.host)
}

func ctrl_string() {rt.P("fixture.go:32:6 ctrl_string")
	r := &rec{}
	c := &http.Client{Transport: r}
	req, err := http.NewRequest("GET", "http://example.invalid/", nil)
	if err != nil {
		return
	}
	req.URL.RawQuery = sourceString()
	c.Do(req)
	sinkString(r.host)
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
