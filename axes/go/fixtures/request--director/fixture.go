package main

import (
	"net/http"
	"net/http/httptest"
	"net/http/httputil"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// request--director: for each type a flow function and its control, which differs from it in one line.

type rec struct {
	host string
}

func (r *rec) RoundTrip(req *http.Request) (*http.Response, error) {rt.P("fixture.go:17:15 rec.RoundTrip")
	r.host = req.URL.Host
	return &http.Response{StatusCode: 200, Body: http.NoBody, Request: req}, nil
}

func flow_string() {rt.P("fixture.go:22:6 flow_string")
	r := &rec{}
	p := &httputil.ReverseProxy{Transport: r, Director: func(req *http.Request) {rt.P("fixture.go:24:54 func-lit")
		req.URL.Host = sourceString()
	}}
	p.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "http://example.invalid/", nil))
	sinkString(r.host)
}

func ctrl_string() {rt.P("fixture.go:31:6 ctrl_string")
	r := &rec{}
	p := &httputil.ReverseProxy{Transport: r, Director: func(req *http.Request) {rt.P("fixture.go:33:54 func-lit")
		req.URL.RawQuery = sourceString()
	}}
	p.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "http://example.invalid/", nil))
	sinkString(r.host)
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
