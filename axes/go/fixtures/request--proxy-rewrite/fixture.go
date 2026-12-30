package main

import (
	"net/http"
	"net/http/httptest"
	"net/http/httputil"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// request--proxy-rewrite: for each type a flow function and two controls, each of which differs from it in one line.

type rec struct {
	host string
}

func (r *rec) RoundTrip(req *http.Request) (*http.Response, error) {rt.P("fixture.go:17:15 rec.RoundTrip")
	r.host = req.URL.Host
	return &http.Response{StatusCode: 200, Body: http.NoBody, Request: req}, nil
}

func flow_string() {rt.P("fixture.go:22:6 flow_string")
	r := &rec{}
	s, k := sourceString(), "c20"
	_, _ = s, k
	p := &httputil.ReverseProxy{Transport: r, Rewrite: func(pr *httputil.ProxyRequest) {rt.P("fixture.go:26:53 func-lit")
		pr.Out.URL.Host = s
	}}
	p.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "http://example.invalid/", nil))
	sinkString(r.host)
}

func ctrl_string() {rt.P("fixture.go:33:6 ctrl_string")
	r := &rec{}
	s, k := sourceString(), "c20"
	_, _ = s, k
	p := &httputil.ReverseProxy{Transport: r, Rewrite: func(pr *httputil.ProxyRequest) {rt.P("fixture.go:37:53 func-lit")
		pr.Out.URL.RawQuery = s
	}}
	p.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "http://example.invalid/", nil))
	sinkString(r.host)
}

func ctrl2_string() {rt.P("fixture.go:44:6 ctrl2_string")
	r := &rec{}
	s, k := sourceString(), "c20"
	_, _ = s, k
	p := &httputil.ReverseProxy{Transport: r, Rewrite: func(pr *httputil.ProxyRequest) {rt.P("fixture.go:48:53 func-lit")
		pr.Out.URL.Host = k
	}}
	p.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "http://example.invalid/", nil))
	sinkString(r.host)
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
